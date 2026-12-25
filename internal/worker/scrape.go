package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"lyra/internal/acoustid"
	"lyra/internal/catalog"
	"lyra/internal/match"
	"lyra/internal/priority"
	"lyra/internal/providers"
	"lyra/internal/rules"
	"lyra/internal/writer"
)

type scrapePayload struct {
	Budget   int    `json:"budget"`
	Provider string `json:"provider"`
	TrackID  int64  `json:"track_id"`
}

type candidatesPayload struct {
	TrackID int64  `json:"track_id"`
	Field   string `json:"field"`
	Budget  int    `json:"budget"`
}

type candidateState struct {
	c           providers.Candidate
	env         map[string]any
	ev          match.Evaluation
	detailRun   bool
	candidateID int64
}

func (w *Worker) jobScrape(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p scrapePayload
	if err := json.Unmarshal([]byte(j.PayloadJSON), &p); err != nil {
		return jobResult{}, fmt.Errorf("invalid scrape payload: %w", err)
	}
	budgetN := p.Budget
	if budgetN <= 0 {
		budgetN = w.Cfg.Limits.RequestsPerRun
	}
	runID, err := w.Store.CreateRun(ctx, "scrape", int64(budgetN))
	if err != nil {
		return jobResult{}, err
	}
	run := catalog.Run{ID: runID, Trigger: "scrape", Budget: int64(budgetN)}
	limiter := providers.NewLimiter(w.Cfg.Limits.GlobalRPS)
	budget := providers.NewBudget(budgetN)
	rts, _ := w.loadProviders(ctx, limiter, budget)
	aid, aidHTTP := w.newAcoustIDClient(limiter, budget)
	prio := priority.Load(w.Cfg)
	if p.Provider != "" {
		var only []*providerRuntime
		for _, rt := range rts {
			if rt.rule.ID == p.Provider {
				only = append(only, rt)
			}
		}
		rts = only
	}
	if len(rts) == 0 {
		run.Errors++
		run.ExitState = "config_error"
		run.Detail = "no enabled providers"
		_ = w.Store.FinishRun(ctx, run)
		return jobResult{}, errors.New("no_enabled_providers")
	}
	tracks, err := w.scrapeTracks(ctx, p.TrackID)
	if err != nil {
		run.Errors++
		run.ExitState = "failed"
		run.Detail = err.Error()
		_ = w.Store.FinishRun(ctx, run)
		return jobResult{}, err
	}
	attempted := 0
	written := 0
	var lastErr error
	for _, item := range tracks {
		if err := ctx.Err(); err != nil {
			run.ExitState = "canceled"
			_ = w.Store.FinishRun(ctx, run)
			return jobResult{Result: map[string]any{"attempted": attempted, "written": written}}, err
		}
		if budget.Left() <= 0 {
			break
		}
		attempted++
		didWrite, err := w.scrapeOne(ctx, item, rts, prio, budget, aid)
		if err != nil {
			run.Errors++
			lastErr = err
			_ = w.Store.UpdateTrackState(ctx, item.ID, "error", "scrape_error:"+err.Error())
		}
		if didWrite {
			written++
			run.Written++
			run.Verified++
		}
		for _, rt := range rts {
			w.persistHealth(ctx, rt)
		}
	}
	// Sum per-provider request counters into the run.
	var reqs int64
	for _, rt := range rts {
		reqs += rt.client.Snapshot().Requests
	}
	if aidHTTP != nil {
		reqs += aidHTTP.Snapshot().Requests
	}
	run.Requests = reqs
	run.ExitState = "ok"
	if run.Errors > 0 {
		run.ExitState = "partial"
		if written == 0 && run.Errors >= int64(attempted) {
			run.ExitState = "failed"
		}
	}
	if lastErr != nil {
		run.Detail = lastErr.Error()
	}
	_ = w.Store.FinishRun(ctx, run)
	_ = w.saveDailySnapshot(ctx, attempted, written)
	res := map[string]any{"attempted": attempted, "written": written, "run_id": runID}
	return jobResult{Result: res}, nil
}

func (w *Worker) scrapeTracks(ctx context.Context, trackID int64) ([]catalog.TrackItem, error) {
	if trackID > 0 {
		t, err := w.Store.GetTrack(ctx, trackID)
		if err != nil {
			return nil, err
		}
		tags, _ := w.Store.Tags(ctx, t.ID)
		item := catalog.TrackItem{ID: t.ID, RootID: t.RootID, RootPath: t.Root, RelPath: t.RelPath, Format: t.Format, DurationMS: t.DurationMS,
			Size: t.Size, MtimeNS: t.MtimeNS, FileSig: t.FileSig, State: t.State, StateReason: t.StateReason,
			CoverState: t.CoverState, LyricsState: t.LyricsState, AlbumID: t.AlbumID}
		for _, tag := range tags {
			switch tag.Field {
			case "title":
				if item.Title == "" {
					item.Title = tag.Value
				}
			case "artist":
				item.Artists = append(item.Artists, tag.Value)
			case "album":
				if item.Album == "" {
					item.Album = tag.Value
				}
			case "year":
				if item.Year == "" {
					item.Year = tag.Value
				}
			case "genre":
				if item.Genre == "" {
					item.Genre = tag.Value
				}
			}
		}
		return []catalog.TrackItem{item}, nil
	}
	var out []catalog.TrackItem
	page := 1
	for {
		items, total, err := w.Store.ListTracks(ctx, catalog.TrackFilter{Page: page, PageSize: 200})
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			switch it.State {
			case "new", "queued", "error", "no_match":
				blocked, _ := w.Store.TrackAutoBlocked(ctx, it.ID)
				if blocked {
					continue
				}
				out = append(out, it)
			}
		}
		if int64(page*200) >= total || len(items) == 0 {
			break
		}
		page++
	}
	return out, nil
}

// jobCandidates is the per-track manual candidate search. It only fills the
// review candidate list for one field and never invokes the writer, even when
// the local field already exists. This is deliberately separate from jobScrape
// so a manual search cannot silently write tags/cover/lyrics.
func (w *Worker) jobCandidates(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p candidatesPayload
	if err := json.Unmarshal([]byte(j.PayloadJSON), &p); err != nil {
		return jobResult{}, fmt.Errorf("invalid candidates payload: %w", err)
	}
	switch p.Field {
	case "tags", "cover", "lyrics", "missing":
	default:
		return jobResult{}, fmt.Errorf("invalid candidate field %q", p.Field)
	}
	if p.TrackID <= 0 {
		return jobResult{}, errors.New("track_required")
	}
	budgetN := p.Budget
	if budgetN <= 0 {
		budgetN = w.Cfg.Limits.RequestsPerRun
	}
	limiter := providers.NewLimiter(w.Cfg.Limits.GlobalRPS)
	budget := providers.NewBudget(budgetN)
	rts, _ := w.loadProviders(ctx, limiter, budget)
	if len(rts) == 0 {
		return jobResult{}, errors.New("no_enabled_providers")
	}
	tracks, err := w.scrapeTracks(ctx, p.TrackID)
	if err != nil {
		return jobResult{}, err
	}
	if len(tracks) == 0 {
		return jobResult{}, errors.New("track_not_found")
	}
	item := tracks[0]
	local := match.Local{Title: item.Title, Artists: item.Artists, Album: item.Album, DurationMS: item.DurationMS}
	searchTitle := local.Title
	if strings.TrimSpace(searchTitle) == "" {
		searchTitle = strings.TrimSuffix(filepath.Base(item.RelPath), filepath.Ext(item.RelPath))
	}
	input := providers.SearchInput{Title: searchTitle, Artist: strings.Join(local.Artists, " "), Album: local.Album, DurationMS: local.DurationMS, TrackID: item.ID}
	prio := priority.Load(w.Cfg)
	fields := []string{p.Field}
	if p.Field == "missing" {
		fields = w.missingCandidateFields(ctx, item)
	}
	for _, field := range fields {
		w.collectFieldCandidates(ctx, item, rts, prio, budget, local, containsHan(searchTitle), input, field)
	}
	return jobResult{TrackID: item.ID, Result: map[string]any{"field": p.Field, "fields": fields, "candidate_only": true}}, nil
}

// missingCandidateFields picks only fields that are genuinely absent and
// still have no review candidates. It is used by the automatic prefetch on a
// track page; existing fields and existing candidate lists are never
// re-queried by that prefetch.
func (w *Worker) missingCandidateFields(ctx context.Context, item catalog.TrackItem) []string {
	if blocked, _ := w.Store.TrackAutoBlocked(ctx, item.ID); blocked {
		return nil
	}
	cands, _ := w.Store.CandidatesForTrack(ctx, item.ID)
	have := map[string]bool{}
	for _, c := range cands {
		have[c.Kind] = true
	}
	var out []string
	if (strings.TrimSpace(item.Title) == "" || len(item.Artists) == 0 || strings.TrimSpace(item.Album) == "") && !have["tags"] {
		out = append(out, "tags")
	}
	if item.CoverState == "missing" && !have["cover"] {
		out = append(out, "cover")
	}
	if item.LyricsState == "missing" && w.Cfg.Write.LyricsSidecar && !have["lyrics"] {
		out = append(out, "lyrics")
	}
	return out
}

func (w *Worker) scrapeOne(ctx context.Context, item catalog.TrackItem, rts []*providerRuntime, prio priority.Resolved, budget *providers.Budget, aid *acoustid.Client) (bool, error) {
	if blocked, _ := w.Store.TrackAutoBlocked(ctx, item.ID); blocked {
		_ = w.Store.UpdateTrackState(ctx, item.ID, "blacklisted", "candidate_rejected")
		_ = w.Store.SetTrackAutoSuppressed(ctx, item.ID)
		return false, nil
	}
	local := match.Local{Title: item.Title, Artists: item.Artists, Album: item.Album, DurationMS: item.DurationMS}
	// The optional fingerprint stage is only used when embedded identity is
	// incomplete. It supplies local search/match evidence; it never writes and
	// the normal tags chain still has to pass its own gates.
	if aid != nil && item.RootPath != "" && item.RelPath != "" && (strings.TrimSpace(local.Title) == "" || len(local.Artists) == 0) {
		if results, err := aid.Identify(ctx, filepath.Join(item.RootPath, filepath.FromSlash(item.RelPath))); err == nil {
			applyAcoustIDLocal(&local, results, w.Cfg.Match.DurationToleranceMS)
		}
	}
	searchTitle := local.Title
	if strings.TrimSpace(searchTitle) == "" {
		searchTitle = strings.TrimSuffix(filepath.Base(item.RelPath), filepath.Ext(item.RelPath))
	}
	input := providers.SearchInput{Title: searchTitle, Artist: strings.Join(local.Artists, " "), Album: local.Album, DurationMS: local.DurationMS, TrackID: item.ID}
	cjk := containsHan(searchTitle)
	opt := matchOptions(w.Cfg)
	var all []*candidateState
	providerErrs := 0
	var winner *candidateState
	var winnerRT *providerRuntime
	for _, rt := range w.orderRuntimesFor(rts, prio, "tags", cjk) {
		if budget.Left() <= 0 {
			break
		}
		states, rank, err := w.rankProvider(ctx, item, rt, input, local, budget, "tags")
		w.persistHealth(ctx, rt)
		if err != nil {
			cls := classifyProviderError(rt.client, err)
			if cls == providers.ClassBlocked || cls == providers.ClassRateLimit {
				continue
			}
			providerErrs++
			continue
		}
		if len(states) == 0 {
			continue
		}
		all = append(all, states...)
		if rank.Auto {
			winner, winnerRT = states[rank.Best], rt
			break
		}
	}
	if winner != nil {
		return w.autoWrite(ctx, item, rts, prio, winnerRT, winner, budget, local, cjk)
	}
	// A tag candidate can exist without being trustworthy enough to write. In
	// that case still collect cover/lyrics candidates for the review screen,
	// but never materialize or write them: auto writes remain gated by a tags
	// winner. Only missing fields are searched, so existing embedded/external
	// content is not gratuitously replaced by candidate lists.
	w.collectMissingFieldCandidates(ctx, item, rts, prio, budget, local, cjk, input)
	if len(all) == 0 {
		if providerErrs > 0 {
			_ = w.Store.UpdateTrackState(ctx, item.ID, "error", "provider_error")
			return false, errors.New("provider_error")
		}
		_ = w.Store.UpdateTrackState(ctx, item.ID, "no_match", "no_candidates")
		return false, nil
	}
	rank := match.Rank(local, stateCandidates(all), opt)
	_ = w.Store.UpdateTrackState(ctx, item.ID, "needs_review", rank.Reason)
	return false, nil
}

// rankProvider performs one source's search -> optional detail -> hard-gate
// scoring -> candidate persistence. It is shared by the three source chains.
func (w *Worker) rankProvider(ctx context.Context, item catalog.TrackItem, rt *providerRuntime, input providers.SearchInput, local match.Local, budget *providers.Budget, kind string) ([]*candidateState, match.Result, error) {
	if budget.Left() <= 0 {
		return nil, match.Result{Reason: "budget_exhausted"}, nil
	}
	cands, env, err := rt.engine.Search(ctx, input)
	if err != nil {
		return nil, match.Result{}, err
	}
	var states []*candidateState
	for _, c := range cands {
		if c.ProviderID == "" {
			continue
		}
		rejected, _ := w.Store.CandidateRejected(ctx, item.ID, rt.rule.ID, c.ProviderID)
		if rejected {
			continue
		}
		st := &candidateState{c: c, env: cloneEnv(env), detailRun: false}
		st.env["candidate"] = rules.CandidateMap(c)
		st.ev = match.Evaluate(local, c, matchOptions(w.Cfg))
		states = append(states, st)
	}
	if len(rt.rule.Detail) > 0 {
		for _, st := range states {
			if onlyDurationMissing(st.ev) {
				w.detailState(ctx, rt, st, local)
			}
		}
	}
	if len(states) == 0 {
		return nil, match.Result{Reason: "no_candidates"}, nil
	}
	rank := match.Rank(local, stateCandidates(states), matchOptions(w.Cfg))
	if rank.Auto && len(rt.rule.Detail) > 0 {
		top := states[rank.Best]
		if !top.detailRun {
			w.detailState(ctx, rt, top, local)
			rank = match.Rank(local, stateCandidates(states), matchOptions(w.Cfg))
		}
	}
	for i, st := range states {
		detail := map[string]any{
			"fields": rules.CandidateMap(st.c), "hard_gates": st.ev.HardGates,
			"reasons": st.ev.Reasons, "score_parts": st.ev.Parts, "margin": rank.Margin,
			"rank": i, "provider": rt.rule.ID,
		}
		b, _ := json.Marshal(detail)
		id, err := w.Store.InsertCandidate(ctx, catalog.Candidate{
			TrackID: item.ID, Kind: kind, Provider: rt.rule.ID, ProviderID: st.c.ProviderID,
			Score: st.ev.Score, DetailJSON: string(b), ProviderURL: st.c.ProviderURL, RuleSHA: rt.rule.SHA,
		})
		if err != nil {
			return states, rank, err
		}
		st.candidateID = id
	}
	return states, rank, nil
}

type coverChoice struct {
	data        []byte
	provider    string
	providerID  string
	candidateID int64
	ruleSHA     string
}

type lyricsChoice struct {
	text        string
	provider    string
	providerID  string
	candidateID int64
	ruleSHA     string
}

// findCover walks the independent cover chain. The tags winner is not used.
func (w *Worker) findCover(ctx context.Context, item catalog.TrackItem, rts []*providerRuntime, prio priority.Resolved, budget *providers.Budget, local match.Local, cjk bool, input providers.SearchInput) (*coverChoice, error) {
	for _, rt := range w.orderRuntimesFor(rts, prio, "cover", cjk) {
		if budget.Left() <= 0 {
			return nil, nil
		}
		states, rank, err := w.rankProvider(ctx, item, rt, input, local, budget, "cover")
		if err != nil {
			classifyProviderError(rt.client, err)
			w.persistHealth(ctx, rt)
			continue
		}
		if len(states) == 0 || !rank.Auto {
			w.persistHealth(ctx, rt)
			continue
		}
		st := states[rank.Best]
		c := st.c
		env := cloneEnv(st.env)
		if len(rt.rule.Cover) > 0 {
			newEnv, err := rt.engine.RunExtra(ctx, "cover", env, c)
			if err != nil {
				classifyProviderError(rt.client, err)
				w.persistHealth(ctx, rt)
				continue
			}
			env = newEnv
			if m, ok := env["candidate"].(map[string]any); ok {
				if c2, err := rules.CandidateFromMap(rt.rule, c.ProviderID, m); err == nil {
					c = c2
				}
			}
		}
		if c.CoverURL == "" {
			w.persistHealth(ctx, rt)
			continue
		}
		data, derr := w.downloadAsset(ctx, rt, c.CoverURL)
		w.persistHealth(ctx, rt)
		if derr != nil {
			classifyProviderError(rt.client, derr)
			continue
		}
		if _, verr := writer.ValidateCoverData(data); verr != nil {
			continue
		}
		return &coverChoice{data: data, provider: rt.rule.ID, providerID: c.ProviderID, candidateID: st.candidateID, ruleSHA: rt.rule.SHA}, nil
	}
	return nil, nil
}

// findLyrics walks the independent lyrics chain and only accepts a timed LRC.
func (w *Worker) findLyrics(ctx context.Context, item catalog.TrackItem, rts []*providerRuntime, prio priority.Resolved, budget *providers.Budget, local match.Local, cjk bool, input providers.SearchInput) (*lyricsChoice, error) {
	for _, rt := range w.orderRuntimesFor(rts, prio, "lyrics", cjk) {
		if budget.Left() <= 0 {
			return nil, nil
		}
		states, rank, err := w.rankProvider(ctx, item, rt, input, local, budget, "lyrics")
		if err != nil {
			classifyProviderError(rt.client, err)
			w.persistHealth(ctx, rt)
			continue
		}
		if len(states) == 0 || !rank.Auto {
			w.persistHealth(ctx, rt)
			continue
		}
		st := states[rank.Best]
		l, _, err := rt.engine.Lyrics(ctx, cloneEnv(st.env), st.c)
		w.persistHealth(ctx, rt)
		if err != nil {
			classifyProviderError(rt.client, err)
			continue
		}
		if !l.Timeline || strings.TrimSpace(l.LRC) == "" {
			continue
		}
		return &lyricsChoice{text: l.LRC, provider: rt.rule.ID, providerID: st.c.ProviderID, candidateID: st.candidateID, ruleSHA: rt.rule.SHA}, nil
	}
	return nil, nil
}

// collectMissingFieldCandidates runs the independent cover/lyrics chains in
// candidate-only mode after the tags chain failed its auto gate. The normal
// writer path is intentionally not invoked; this only fills the review UI.
func (w *Worker) collectMissingFieldCandidates(ctx context.Context, item catalog.TrackItem, rts []*providerRuntime, prio priority.Resolved, budget *providers.Budget, local match.Local, cjk bool, input providers.SearchInput) {
	if item.CoverState == "missing" {
		w.collectFieldCandidates(ctx, item, rts, prio, budget, local, cjk, input, "cover")
	}
	if item.LyricsState == "missing" && w.Cfg.Write.LyricsSidecar {
		w.collectFieldCandidates(ctx, item, rts, prio, budget, local, cjk, input, "lyrics")
	}
}

func (w *Worker) collectFieldCandidates(ctx context.Context, item catalog.TrackItem, rts []*providerRuntime, prio priority.Resolved, budget *providers.Budget, local match.Local, cjk bool, input providers.SearchInput, kind string) {
	for _, rt := range w.orderRuntimesFor(rts, prio, kind, cjk) {
		if budget.Left() <= 0 {
			return
		}
		states, _, err := w.rankProvider(ctx, item, rt, input, local, budget, kind)
		if err != nil {
			classifyProviderError(rt.client, err)
		} else if kind == "lyrics" && len(rt.rule.Lyrics) > 0 {
			// Candidate-only review needs the lyric text to be useful; the
			// automatic path fetches lyrics only for its winner, so enrich the
			// manual/search candidates here. The preview is derived data and
			// is never used as library write justification by itself.
			for _, st := range states {
				w.attachLyricsPreview(ctx, rt, st)
			}
		}
		w.persistHealth(ctx, rt)
	}
}

// attachLyricsPreview stores the provider's normalized lyric text in the
// candidate detail so the review card can show actual lyrics instead of only
// tag-like search metadata. It never writes the library.
func (w *Worker) attachLyricsPreview(ctx context.Context, rt *providerRuntime, st *candidateState) {
	if st == nil || st.candidateID == 0 {
		return
	}
	env := cloneEnv(st.env)
	env["detail"] = rules.CandidateMap(st.c)
	l, _, err := rt.engine.Lyrics(ctx, env, st.c)
	preview := map[string]any{"ok": err == nil, "lrc": l.LRC, "timeline": l.Timeline, "format": l.Format}
	if err != nil {
		preview["error"] = err.Error()
	}
	row, gerr := w.Store.GetCandidate(ctx, st.candidateID)
	if gerr != nil {
		return
	}
	var detail map[string]any
	if json.Unmarshal([]byte(row.DetailJSON), &detail) != nil {
		return
	}
	detail["preview"] = preview
	b, merr := json.Marshal(detail)
	if merr != nil {
		return
	}
	_ = w.Store.UpdateCandidateDetail(ctx, st.candidateID, string(b))
}

func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func cloneEnv(env map[string]any) map[string]any {
	out := make(map[string]any, len(env))
	for k, v := range env {
		out[k] = v
	}
	return out
}

func stateCandidates(states []*candidateState) []providers.Candidate {
	out := make([]providers.Candidate, len(states))
	for i, s := range states {
		out[i] = s.c
	}
	return out
}

func onlyDurationMissing(ev match.Evaluation) bool {
	if ev.HardGates || len(ev.Reasons) != 1 {
		return false
	}
	return ev.Reasons[0] == "candidate_duration_missing"
}

func (w *Worker) detailState(ctx context.Context, rt *providerRuntime, st *candidateState, local match.Local) {
	c, env, err := rt.engine.Detail(ctx, st.env, st.c)
	if err != nil {
		classifyProviderError(rt.client, err)
		st.detailRun = true
		return
	}
	st.c = c
	st.env = env
	st.env["candidate"] = rules.CandidateMap(c)
	st.ev = match.Evaluate(local, c, matchOptions(w.Cfg))
	st.detailRun = true
}

func (w *Worker) autoWrite(ctx context.Context, item catalog.TrackItem, rts []*providerRuntime, prio priority.Resolved, rt *providerRuntime, st *candidateState, budget *providers.Budget, local match.Local, cjk bool) (bool, error) {
	c := st.c
	fields := map[string][]string{}
	if c.Title != "" {
		fields["title"] = []string{c.Title}
	}
	if len(c.Artists) > 0 {
		fields["artists"] = append([]string(nil), c.Artists...)
	}
	if c.Album != "" {
		fields["album"] = []string{c.Album}
	}
	if c.AlbumArtist != "" {
		fields["album_artist"] = []string{c.AlbumArtist}
	}
	if c.Year != "" {
		fields["year"] = []string{c.Year}
	}
	if c.Genre != "" {
		fields["genre"] = []string{c.Genre}
	}
	if c.TrackNumber > 0 {
		fields["track_number"] = []string{fmt.Sprint(c.TrackNumber)}
	}
	if c.DiscNumber > 0 {
		fields["disc_number"] = []string{fmt.Sprint(c.DiscNumber)}
	}
	req := writer.Request{
		TrackID: item.ID, Mode: "fill", Fields: fields, Provider: rt.rule.ID,
		CandidateID: st.candidateID, RuleSHA: rt.rule.SHA, RunID: 0, RequestedBy: "worker",
		// Automatic writes prefer in-file tags/media; explicit manual actions
		// remain the "save separately" path for cover.* and .lrc sidecars.
		CoverTarget: "embedded", LyricsTarget: "embedded",
	}
	input := providers.SearchInput{Title: local.Title, Artist: strings.Join(local.Artists, " "), Album: local.Album, DurationMS: local.DurationMS, TrackID: item.ID}
	if strings.TrimSpace(input.Title) == "" {
		input.Title = strings.TrimSuffix(filepath.Base(item.RelPath), filepath.Ext(item.RelPath))
	}
	var cover *coverChoice
	if item.CoverState == "missing" {
		dir := filepath.ToSlash(filepath.Dir(item.RelPath))
		if dir == "." {
			dir = ""
		}
		multi, _ := w.Store.DirectoryHasMultipleAlbums(ctx, item.RootID, dir)
		if !multi {
			var err error
			cover, err = w.findCover(ctx, item, rts, prio, budget, local, cjk, input)
			if err != nil {
				return false, err
			}
			if cover != nil {
				req.Cover = &writer.CoverInput{Data: cover.data}
				req.CoverProvider, req.CoverCandidateID, req.CoverRuleSHA = cover.provider, cover.candidateID, cover.ruleSHA
			}
		}
	}
	var lyrics *lyricsChoice
	if item.LyricsState == "missing" && w.Cfg.Write.LyricsSidecar {
		var err error
		lyrics, err = w.findLyrics(ctx, item, rts, prio, budget, local, cjk, input)
		if err != nil {
			return false, err
		}
		if lyrics != nil {
			req.Lyrics = &writer.LyricsInput{Text: lyrics.text}
			req.LyricsProvider, req.LyricsCandidateID, req.LyricsRuleSHA = lyrics.provider, lyrics.candidateID, lyrics.ruleSHA
		}
	}
	res, err := w.Writer.Apply(ctx, req)
	if err != nil {
		_ = w.Store.UpdateTrackState(ctx, item.ID, "error", "write_failed:"+err.Error())
		return false, err
	}
	_ = w.Store.UpdateTrackState(ctx, item.ID, "matched_auto", "")
	_ = w.Store.SetProviderID(ctx, item.ID, rt.rule.ID, "track", c.ProviderID, rt.rule.SHA)
	if cover != nil && changedContains(res.Changed, "cover") {
		_ = w.Store.SetProviderID(ctx, item.ID, cover.provider, "cover", cover.providerID, cover.ruleSHA)
	}
	if lyrics != nil && changedContains(res.Changed, "lyrics") {
		_ = w.Store.SetProviderID(ctx, item.ID, lyrics.provider, "lyrics", lyrics.providerID, lyrics.ruleSHA)
	}
	return true, nil
}

func changedContains(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

func (w *Worker) downloadAsset(ctx context.Context, rt *providerRuntime, rawURL string) ([]byte, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("empty asset url")
	}
	resp, err := rt.client.Do(ctx, &providers.Request{
		Name: "asset", Method: "GET", URL: rawURL, Mode: "bytes",
		MaxBytes: w.Cfg.Limits.AssetMaxBytes, CacheTTL: 7 * 24 * time.Hour,
	})
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (w *Worker) saveDailySnapshot(ctx context.Context, attempted, written int) error {
	st, err := w.Store.Stats(ctx, catalog.StatsOptions{WorkerAvailable: true})
	if err != nil {
		return err
	}
	tag := map[string]any{}
	for k, v := range st.TagCoverage {
		tag[k] = v.Percent
	}
	payload := map[string]any{
		"tracks": st.TrackCount, "cover_percent": st.Cover.TracksPercent,
		"lyrics_percent": st.Lyrics.Percent, "tag_percent": tag,
		"scraped_tracks": attempted, "written": written,
	}
	return w.Store.SaveStatsDaily(ctx, time.Now().Format("2006-01-02"), payload)
}
