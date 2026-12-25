package rules

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"lyra/internal/providers"
)

type Engine struct {
	Rule *Rule
	Doer providers.Doer
}

func NewEngine(r *Rule, doer providers.Doer) *Engine { return &Engine{Rule: r, Doer: doer} }

type execCtx struct {
	e        *Engine
	env      map[string]any
	section  string
	deferred *providers.Error
}

func (x *execCtx) deferSchema(class providers.ErrorClass, msg string) {
	if x.deferred == nil {
		x.deferred = &providers.Error{Class: class, Provider: x.e.Rule.ID, Message: msg}
	}
}

// RunSection executes one YAML section with env as the whitelisted variable
// scope. A missing asserted JSON path is deferred just long enough for a
// following `when` step to classify API-level errors (e.g. risk_control).
func (e *Engine) RunSection(ctx context.Context, section string, env map[string]any) error {
	steps, err := e.Rule.section(section)
	if err != nil {
		return err
	}
	x := &execCtx{e: e, env: env, section: section}
	if err := x.runSteps(ctx, steps); err != nil {
		return err
	}
	if x.deferred != nil {
		return x.deferred
	}
	return nil
}

func (r *Rule) section(name string) ([]Step, error) {
	switch name {
	case "search":
		return r.Search, nil
	case "detail":
		return r.Detail, nil
	case "album":
		return r.Album, nil
	case "album_search":
		return r.AlbumSearch, nil
	case "lyrics":
		return r.Lyrics, nil
	case "cover":
		return r.Cover, nil
	}
	return nil, fmt.Errorf("unknown section %q", name)
}

func (x *execCtx) runSteps(ctx context.Context, steps []Step) error {
	for i, st := range steps {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := x.runStep(ctx, st); err != nil {
			return err
		}
		_ = i
	}
	return nil
}

func (x *execCtx) runStep(ctx context.Context, st Step) error {
	switch {
	case st.HTTP != nil:
		return x.stepHTTP(ctx, st.HTTP)
	case st.Bind != nil:
		return x.stepBind(st.Bind)
	case st.When != nil:
		return x.stepWhen(st.When)
	case st.Assert != nil:
		return x.stepAssert(st.Assert)
	case st.Raise != nil:
		return &providers.Error{Class: normalizeErrorClass(st.Raise.Error), Provider: x.e.Rule.ID, Message: st.Raise.Message}
	case st.Sign != nil:
		return x.stepSign(st.Sign)
	case st.Foreach != nil:
		return x.stepForeach(ctx, st.Foreach)
	}
	return fmt.Errorf("empty rule step")
}

func (x *execCtx) stepHTTP(ctx context.Context, h *HTTPConfig) error {
	base := h.BaseURL
	if base == "" {
		base = x.e.Rule.BaseURL
	}
	rawURL := ""
	if h.URL != "" {
		u, err := RenderTemplate(h.URL, x.env)
		if err != nil {
			return x.schemaErr("url template: " + err.Error())
		}
		rawURL = u
	} else {
		p, err := RenderTemplate(h.Path, x.env)
		if err != nil {
			return x.schemaErr("path template: " + err.Error())
		}
		rawURL = strings.TrimRight(base, "/") + "/" + strings.TrimLeft(p, "/")
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return x.schemaErr("invalid rendered URL")
	}
	q := url.Values{}
	for k, v := range h.Query {
		sv, err := x.renderQueryValue(v)
		if err != nil {
			return x.schemaErr(fmt.Sprintf("query %s: %v", k, err))
		}
		q.Set(k, sv)
	}
	headers := http.Header{}
	for k, v := range h.Headers {
		rv, err := RenderTemplate(v, x.env)
		if err != nil {
			return x.schemaErr(fmt.Sprintf("header %s: %v", k, err))
		}
		headers.Set(k, rv)
	}
	method := strings.ToUpper(h.Method)
	if method == "" {
		method = http.MethodGet
	}
	var body []byte
	if len(h.Form) > 0 {
		form := url.Values{}
		for k, v := range h.Form {
			sv, err := x.renderQueryValue(v)
			if err != nil {
				return x.schemaErr(fmt.Sprintf("form %s: %v", k, err))
			}
			form.Set(k, sv)
		}
		body = []byte(form.Encode())
		headers.Set("Content-Type", "application/x-www-form-urlencoded")
	} else if h.Body != nil {
		b, err := x.renderBody(h.Body)
		if err != nil {
			return x.schemaErr("body: " + err.Error())
		}
		body = b
		if headers.Get("Content-Type") == "" {
			headers.Set("Content-Type", "application/json")
		}
	}
	mode := strings.ToLower(h.Response)
	if mode == "" {
		mode = "json"
	}
	ttl := time.Duration(h.CacheTTLS * float64(time.Second))
	if ttl == 0 {
		switch x.section {
		case "search":
			ttl = 30 * 24 * time.Hour
		default:
			ttl = 7 * 24 * time.Hour
		}
	}
	if x.e.Doer == nil {
		return &providers.Error{Class: providers.ClassRule, Provider: x.e.Rule.ID, Message: "no HTTP doer configured"}
	}
	resp, err := x.e.Doer.Do(ctx, &providers.Request{
		Name: h.As, Method: method, URL: u.String(), Query: q, Headers: headers, Body: body,
		Mode: mode, MaxBytes: h.MaxBytes, Timeout: time.Duration(h.TimeoutS * float64(time.Second)),
		CacheTTL: ttl, NoCache: h.NoCache,
	})
	if err != nil {
		// A deferred assertion error should not hide a real transport/API error.
		return err
	}
	if resp == nil {
		return x.schemaErr("empty HTTP response")
	}
	if resp.Status < 200 || resp.Status > 299 {
		cls := providers.ClassBlocked
		if h.Assert != nil && h.Assert.OnFail != "" {
			cls = normalizeErrorClass(h.Assert.OnFail)
		}
		return &providers.Error{Class: cls, Provider: x.e.Rule.ID, Message: fmt.Sprintf("HTTP %d", resp.Status), HTTPStatus: resp.Status}
	}
	var parsed any
	switch mode {
	case "json":
		if err := json.Unmarshal(resp.Body, &parsed); err != nil {
			return x.schemaErr("response is not valid JSON")
		}
	case "text":
		parsed = string(resp.Body)
	case "bytes":
		parsed = resp.Body
	}
	x.env[h.As] = parsed
	if h.Assert != nil {
		if err := x.applyAssert(h.Assert, resp, parsed, h.As, true); err != nil {
			return err
		}
	}
	return nil
}

func (x *execCtx) schemaErr(msg string) error {
	return &providers.Error{Class: providers.ClassSchema, Provider: x.e.Rule.ID, Message: msg}
}

func (x *execCtx) renderQueryValue(v any) (string, error) {
	switch t := v.(type) {
	case nil:
		return "", nil
	case string:
		return RenderTemplate(t, x.env)
	case map[string]any, []any:
		b, err := json.Marshal(t)
		if err != nil {
			return "", err
		}
		return string(b), nil
	default:
		return stringify(v)
	}
}

func (x *execCtx) renderBody(v any) ([]byte, error) {
	switch t := v.(type) {
	case string:
		s, err := RenderTemplate(t, x.env)
		if err != nil {
			return nil, err
		}
		return []byte(s), nil
	case map[string]any:
		rendered := map[string]any{}
		for k, val := range t {
			rv, err := x.renderAny(val)
			if err != nil {
				return nil, err
			}
			rendered[k] = rv
		}
		return json.Marshal(rendered)
	default:
		return json.Marshal(t)
	}
}

func (x *execCtx) renderAny(v any) (any, error) {
	switch t := v.(type) {
	case string:
		return RenderTemplate(t, x.env)
	case map[string]any:
		out := map[string]any{}
		for k, val := range t {
			rv, err := x.renderAny(val)
			if err != nil {
				return nil, err
			}
			out[k] = rv
		}
		return out, nil
	case []any:
		out := make([]any, 0, len(t))
		for _, val := range t {
			rv, err := x.renderAny(val)
			if err != nil {
				return nil, err
			}
			out = append(out, rv)
		}
		return out, nil
	default:
		return v, nil
	}
}

func (x *execCtx) applyAssert(a *AssertConfig, resp *providers.Response, parsed any, name string, httpStep bool) error {
	cls := providers.ClassSchema
	if a.OnFail != "" {
		cls = normalizeErrorClass(a.OnFail)
	}
	fail := func(msg string) error {
		return &providers.Error{Class: cls, Provider: x.e.Rule.ID, Message: msg}
	}
	if httpStep {
		if a.Status > 0 && resp.Status != a.Status {
			return fail(fmt.Sprintf("assert status %d != %d", resp.Status, a.Status))
		}
		if a.ContentType != "" && resp.Header != nil {
			ct := strings.ToLower(resp.Header.Get("Content-Type"))
			if !strings.Contains(ct, strings.ToLower(a.ContentType)) {
				return fail("assert content_type mismatch")
			}
		}
		if a.Magic != "" {
			want, ok := magicBytes(a.Magic)
			if !ok || len(resp.Body) < len(want) || !strings.EqualFold(hex.EncodeToString(resp.Body[:len(want)]), hex.EncodeToString(want)) {
				return fail("assert magic mismatch")
			}
		}
		if a.TextStartsWith != "" {
			if !strings.HasPrefix(string(resp.Body), a.TextStartsWith) {
				return fail("assert text_starts_with mismatch")
			}
		}
		if a.TextContains != "" {
			if !strings.Contains(string(resp.Body), a.TextContains) {
				return fail("assert text_contains mismatch")
			}
		}
		if a.JSONPaths != nil && name != "" {
			// parsed is the response object for the http step.
			if !assertPathsPresent(parsed, a.JSONPaths) {
				x.deferSchema(cls, "assert json_paths mismatch for "+name)
			}
		}
	} else {
		// Standalone assert checks the current env scope.
		for _, p := range a.JSONPaths {
			if v, ok := GetPath(x.env, p); !ok || v == nil {
				x.deferSchema(cls, "assert json_paths mismatch: "+p)
			}
		}
	}
	return nil
}

func assertPathsPresent(root any, paths []string) bool {
	for _, p := range paths {
		v, ok := GetPath(root, p)
		if !ok || v == nil {
			return false
		}
	}
	return true
}

func magicBytes(m string) ([]byte, bool) {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case "jpeg", "jpg":
		return []byte{0xff, 0xd8}, true
	case "png":
		return []byte{0x89, 0x50, 0x4e, 0x47}, true
	case "gif":
		return []byte("GIF8"), true
	case "webp":
		return []byte("RIFF"), true
	}
	b, err := hex.DecodeString(strings.TrimSpace(m))
	if err != nil {
		return nil, false
	}
	return b, true
}

func (x *execCtx) stepAssert(a *AssertConfig) error {
	if a.JSONPaths == nil && a.TextStartsWith == "" && a.TextContains == "" {
		return x.schemaErr("standalone assert requires json_paths or text checks")
	}
	return x.applyAssert(a, &providers.Response{Status: 0}, nil, "", false)
}

func (x *execCtx) stepWhen(w *WhenConfig) error {
	n, err := ParseCondition(w.Condition)
	if err != nil {
		return x.schemaErr("condition: " + err.Error())
	}
	ok, err := EvalCondition(n, x.env)
	if err != nil {
		return x.schemaErr("condition: " + err.Error())
	}
	action := (*WhenAction)(nil)
	if ok {
		action = &w.Then
	} else if w.Else != nil {
		action = w.Else
	}
	if action != nil && action.Error != "" {
		return &providers.Error{Class: normalizeErrorClass(action.Error), Provider: x.e.Rule.ID, Message: action.Message}
	}
	return nil
}

func (x *execCtx) stepSign(s *SignConfig) error {
	base, err := RenderTemplate(s.Value, x.env)
	if err != nil {
		return x.schemaErr("sign.value: " + err.Error())
	}
	type kv struct{ name, value string }
	var parts []kv
	for _, p := range s.Params {
		var sv string
		switch v := p.Value.(type) {
		case string:
			sv, err = RenderTemplate(v, x.env)
		default:
			sv = mustString(v)
		}
		if err != nil {
			return x.schemaErr("sign param: " + err.Error())
		}
		parts = append(parts, kv{p.Name, sv})
	}
	if s.Sort {
		sort.SliceStable(parts, func(i, j int) bool { return parts[i].name < parts[j].name })
	}
	sep := s.Separator
	var joined strings.Builder
	for _, p := range parts {
		if joined.Len() > 0 {
			joined.WriteString(sep)
		}
		joined.WriteString(p.value)
	}
	input := base + joined.String()
	algo := strings.ToLower(s.Algorithm)
	var out string
	switch algo {
	case "md5":
		out = hex.EncodeToString(md5sum([]byte(input)))
	case "sha1":
		sum := sha1Sum([]byte(input))
		out = hex.EncodeToString(sum)
	case "sha256":
		sum := sha256Sum([]byte(input))
		out = hex.EncodeToString(sum)
	case "hmac_sha1":
		out = hex.EncodeToString(hmac1([]byte(s.Key), []byte(input)))
	case "hmac_sha256":
		out = hex.EncodeToString(hmac256([]byte(s.Key), []byte(input)))
	case "base64":
		out = base64.StdEncoding.EncodeToString([]byte(input))
	case "urlencode":
		out = urlQueryEscape(input)
	case "hex":
		out = hex.EncodeToString([]byte(input))
	}
	if s.Encoding == "base64" && (algo == "md5" || algo == "sha1" || algo == "sha256" || algo == "hmac_sha1" || algo == "hmac_sha256") {
		raw, _ := hex.DecodeString(out)
		out = base64.StdEncoding.EncodeToString(raw)
	}
	x.env[s.As] = out
	return nil
}

func (x *execCtx) stepForeach(ctx context.Context, f *ForeachConfig) error {
	roots, ok := x.resolvePaths(f.From)
	if !ok {
		x.deferSchema(providers.ClassSchema, "foreach.from missing")
		return nil
	}
	root := roots[0]
	list, ok := root.([]any)
	if !ok {
		x.deferSchema(providers.ClassSchema, "foreach.from is not a list")
		return nil
	}
	var collected []any
	prev, hadPrev := x.env[f.As]
	for _, item := range list {
		x.env[f.As] = item
		if err := x.runSteps(ctx, f.Do); err != nil {
			return err
		}
		if f.Out != "" {
			if v, ok := x.env[f.Out]; ok {
				collected = append(collected, v)
			}
		}
	}
	if hadPrev {
		x.env[f.As] = prev
	} else {
		delete(x.env, f.As)
	}
	if f.Out != "" {
		x.env[f.Out] = collected
	}
	return nil
}

func (x *execCtx) resolvePaths(paths StringList) ([]any, bool) {
	if len(paths) == 0 {
		return nil, false
	}
	out := make([]any, 0, len(paths))
	for _, p := range paths {
		v, ok := GetPath(x.env, p)
		if !ok {
			return nil, false
		}
		out = append(out, v)
	}
	return out, true
}

func (x *execCtx) stepBind(b *BindConfig) error {
	var root any
	hasRoot := false
	if len(b.From) > 0 {
		// Bind uses a single source root; a list means "coalesce/choose first"
		// for the bind. Field-level from lists do the per-field coalescing.
		roots, ok := x.resolvePaths(b.From[:1])
		if !ok {
			x.deferSchema(providers.ClassSchema, "bind.from missing: "+b.From[0])
			return nil
		}
		root, hasRoot = roots[0], true
	}
	switch b.To {
	case "candidates":
		return x.bindCandidates(b, root, hasRoot)
	case "candidate":
		base := map[string]any{}
		if cur, ok := x.env["candidate"]; ok {
			if cm, ok := cur.(map[string]any); ok {
				for k, v := range cm {
					base[k] = v
				}
			}
		}
		if err := fillMap(base, b.Fields, root, hasRoot, x.env); err != nil {
			return x.schemaErr(err.Error())
		}
		x.env["candidate"] = base
	case "lyrics":
		m := map[string]any{}
		if err := fillMap(m, b.Fields, root, hasRoot, x.env); err != nil {
			return x.schemaErr(err.Error())
		}
		x.env["lyrics"] = m
	default:
		// For detail, album_detail, etc. a list input yields a list output.
		if hasRoot {
			if list, ok := root.([]any); ok && b.To != "detail" {
				var out []any
				for _, item := range list {
					m := map[string]any{}
					if err := fillMap(m, b.Fields, item, true, x.env); err != nil {
						return x.schemaErr(err.Error())
					}
					out = append(out, m)
				}
				x.env[b.To] = out
				return nil
			}
		}
		m := map[string]any{}
		if err := fillMap(m, b.Fields, root, hasRoot, x.env); err != nil {
			return x.schemaErr(err.Error())
		}
		x.env[b.To] = m
	}
	return nil
}

func (x *execCtx) bindCandidates(b *BindConfig, root any, hasRoot bool) error {
	if !hasRoot {
		x.deferSchema(providers.ClassSchema, "bind.from missing for candidates")
		return nil
	}
	var items []any
	switch v := root.(type) {
	case []any:
		items = v
	case []map[string]any:
		for _, m := range v {
			items = append(items, m)
		}
	default:
		// A single object is a one-result search.
		items = []any{v}
	}
	var list []any
	if cur, ok := x.env["candidates"]; ok {
		if l, ok := cur.([]any); ok {
			list = l
		}
	}
	for _, item := range items {
		m := map[string]any{}
		if err := fillMap(m, b.Fields, item, true, x.env); err != nil {
			return x.schemaErr(err.Error())
		}
		list = append(list, m)
	}
	x.env["candidates"] = list
	return nil
}

func fillMap(dst map[string]any, fields map[string]FieldSpec, root any, hasRoot bool, env map[string]any) error {
	for name, spec := range fields {
		v, err := evalField(spec, root, hasRoot, env)
		if err != nil {
			return err
		}
		dst[name] = v
	}
	return nil
}

func evalField(spec FieldSpec, root any, hasRoot bool, env map[string]any) (any, error) {
	var v any
	found := false
	if spec.Const != nil {
		v, found = spec.Const, true
	} else if spec.Template != "" {
		ctx := map[string]any{}
		for k, x := range env {
			ctx[k] = x
		}
		if hasRoot {
			if m, ok := asMap(root); ok {
				for k, x := range m {
					ctx[k] = x
				}
			}
		}
		s, err := RenderTemplate(spec.Template, ctx)
		if err != nil {
			return nil, err
		}
		v, found = s, true
	} else {
		for _, p := range spec.From {
			if hasRoot {
				if x, ok := GetPath(root, p); ok {
					v, found = x, true
					break
				}
			}
			if x, ok := GetPath(env, p); ok {
				v, found = x, true
				break
			}
		}
	}
	if !found {
		v = nil
	}
	var err error
	v, err = ApplyTransforms(v, spec.Transforms, env)
	if err != nil {
		return nil, err
	}
	v, err = evalAs(v, spec.As)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// --- normalized session helpers ------------------------------------------

// Search runs the search section and converts bound maps to candidates.
func (e *Engine) Search(ctx context.Context, input providers.SearchInput) ([]providers.Candidate, map[string]any, error) {
	env := map[string]any{
		"input": map[string]any{
			"title": input.Title, "artist": input.Artist, "album": input.Album, "duration_ms": input.DurationMS, "track_id": input.TrackID,
		},
		"candidates": []any{},
	}
	if err := e.RunSection(ctx, "search", env); err != nil {
		return nil, env, err
	}
	cands, err := CandidatesFromEnv(e.Rule, env)
	if err != nil {
		return nil, env, err
	}
	return cands, env, nil
}

// Detail runs the detail section for one candidate and merges the result.
func (e *Engine) Detail(ctx context.Context, env map[string]any, c providers.Candidate) (providers.Candidate, map[string]any, error) {
	if env == nil {
		env = map[string]any{}
	}
	env["candidate"] = CandidateMap(c)
	if err := e.RunSection(ctx, "detail", env); err != nil {
		return c, env, err
	}
	c2, err := CandidateFromMap(e.Rule, c.ProviderID, mapOf(env["candidate"]))
	if err != nil {
		return c, env, err
	}
	return c2, env, nil
}

// RunExtra runs album/album_search/cover sections, returning the env.
func (e *Engine) RunExtra(ctx context.Context, section string, env map[string]any, c providers.Candidate) (map[string]any, error) {
	if env == nil {
		env = map[string]any{}
	}
	env["candidate"] = CandidateMap(c)
	if err := e.RunSection(ctx, section, env); err != nil {
		return env, err
	}
	return env, nil
}

// Lyrics runs the lyrics section against a candidate and returns normalized
// lyrics. env may be the env returned by Detail (so detail.* is available).
func (e *Engine) Lyrics(ctx context.Context, env map[string]any, c providers.Candidate) (providers.Lyrics, map[string]any, error) {
	if env == nil {
		env = map[string]any{}
	}
	env["candidate"] = CandidateMap(c)
	if err := e.RunSection(ctx, "lyrics", env); err != nil {
		return providers.Lyrics{}, env, err
	}
	m := mapOf(env["lyrics"])
	out := providers.Lyrics{}
	if m != nil {
		out.LRC = strings.TrimSpace(mustString(m["lrc"]))
		out.Format = strings.TrimSpace(mustString(m["format"]))
	}
	out.Timeline = lrcTimelineRe.MatchString(out.LRC)
	return out, env, nil
}

func mapOf(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

// CandidatesFromEnv converts the bound candidate maps and attaches provider
// identity. Errors are schema errors (never silently dropped rows).
func CandidatesFromEnv(r *Rule, env map[string]any) ([]providers.Candidate, error) {
	v, ok := env["candidates"]
	if !ok {
		return []providers.Candidate{}, nil
	}
	list, ok := v.([]any)
	if !ok {
		return nil, &providers.Error{Class: providers.ClassSchema, Provider: r.ID, Message: "candidates is not a list"}
	}
	out := make([]providers.Candidate, 0, len(list))
	for _, it := range list {
		m, ok := it.(map[string]any)
		if !ok {
			return nil, &providers.Error{Class: providers.ClassSchema, Provider: r.ID, Message: "candidate is not an object"}
		}
		pid, _ := stringField(m, "provider_id")
		c, err := CandidateFromMap(r, pid, m)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// CandidateMap renders a candidate back into the whitelisted template scope.
func CandidateMap(c providers.Candidate) map[string]any {
	m := map[string]any{}
	for k, v := range c.Extra {
		m[k] = v
	}
	put := func(k string, v any) {
		if v != nil && v != "" {
			m[k] = v
		}
	}
	put("provider_id", c.ProviderID)
	put("provider_url", c.ProviderURL)
	put("title", c.Title)
	if len(c.Artists) > 0 {
		m["artists"] = c.Artists
	}
	put("album", c.Album)
	put("album_id", c.AlbumID)
	put("album_artist", c.AlbumArtist)
	if c.DurationMS > 0 {
		m["duration_ms"] = c.DurationMS
		m["duration_s"] = c.DurationMS / 1000
	}
	put("cover_url", c.CoverURL)
	put("lyric_url", c.LyricURL)
	put("release_date", c.ReleaseDate)
	if c.ReleaseMS > 0 {
		m["release_ms"] = c.ReleaseMS
	}
	put("year", c.Year)
	put("genre", c.Genre)
	if c.TrackNumber > 0 {
		m["track_number"] = c.TrackNumber
	}
	if c.DiscNumber > 0 {
		m["disc_number"] = c.DiscNumber
		m["disc"] = c.DiscNumber
	}
	if c.ReleaseDate != "" {
		m["release"] = c.ReleaseDate
		m["time_public"] = c.ReleaseDate
	}
	return m
}

// CandidateFromMap normalizes destination names. Unknown fields are preserved
// in Extra for later sections (e.g. album_mid/song_id) but are never written
// to tags unless a canonical field is mapped.
func CandidateFromMap(r *Rule, providerID string, m map[string]any) (providers.Candidate, error) {
	if m == nil {
		m = map[string]any{}
	}
	c := providers.Candidate{Provider: r.ID, RuleSHA: r.SHA}
	if providerID == "" {
		providerID, _ = stringField(m, "provider_id")
	}
	c.ProviderID = providerID
	c.Title, _ = stringField(m, "title")
	if v, ok := m["artists"]; ok {
		list, err := toList(v)
		if err != nil {
			return c, &providers.Error{Class: providers.ClassSchema, Provider: r.ID, Message: "artists: " + err.Error()}
		}
		c.Artists = list
	}
	c.Album, _ = stringField(m, "album")
	c.AlbumID, _ = stringField(m, "album_id")
	c.AlbumArtist, _ = stringField(m, "album_artist")
	c.ReleaseDate, _ = stringField(m, "release_date")
	c.Year, _ = stringField(m, "year")
	c.Genre, _ = stringField(m, "genre")
	c.CoverURL, _ = stringField(m, "cover_url")
	c.LyricURL, _ = stringField(m, "lyric_url")
	c.ProviderURL, _ = stringField(m, "provider_url")
	if v, ok := m["release_ms"]; ok {
		c.ReleaseMS, _ = toInt(v)
	} else if v, ok := m["publish_ms"]; ok {
		c.ReleaseMS, _ = toInt(v)
	} else if v, ok := m["pubtime_s"]; ok {
		if n, err := toInt(v); err == nil {
			c.ReleaseMS = n * 1000
		}
	}
	if c.ReleaseDate == "" && c.ReleaseMS > 0 {
		c.ReleaseDate = epochDate(c.ReleaseMS)
	}
	if c.Year == "" && c.ReleaseDate != "" && len(c.ReleaseDate) >= 4 {
		c.Year = c.ReleaseDate[:4]
	}
	if v, ok := m["duration_ms"]; ok {
		n, err := toInt(v)
		if err != nil {
			return c, &providers.Error{Class: providers.ClassSchema, Provider: r.ID, Message: "duration_ms is not numeric"}
		}
		c.DurationMS = n
	} else if v, ok := m["duration_s"]; ok {
		n, err := toInt(v)
		if err != nil {
			return c, &providers.Error{Class: providers.ClassSchema, Provider: r.ID, Message: "duration_s is not numeric"}
		}
		c.DurationMS = n * 1000
	}
	if v, ok := m["track_number"]; ok {
		if n, err := toInt(v); err == nil {
			c.TrackNumber = int(n)
		}
	}
	if v, ok := m["disc_number"]; ok {
		if n, err := toInt(v); err == nil {
			c.DiscNumber = int(n)
		}
	} else if v, ok := m["disc"]; ok {
		if n, err := toInt(v); err == nil {
			c.DiscNumber = int(n)
		}
	}
	c.Extra = map[string]any{}
	canonical := map[string]bool{
		"provider_id": true, "provider_url": true, "title": true, "artists": true, "album": true, "album_id": true,
		"album_artist": true, "duration_ms": true, "duration_s": true, "cover_url": true, "lyric_url": true,
		"release_date": true, "release_ms": true, "year": true, "genre": true, "track_number": true,
		"disc_number": true, "disc": true, "publish_ms": true, "pubtime_s": true,
	}
	for k, v := range m {
		if !canonical[k] {
			c.Extra[k] = v
		}
	}
	return c, nil
}

func stringField(m map[string]any, key string) (string, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return "", false
	}
	s, err := stringify(v)
	if err != nil {
		return "", false
	}
	return s, true
}

// --- fixture test runner --------------------------------------------------

var lrcTimelineRe = regexp.MustCompile(`\[\d{1,3}:\d{2}(?:[.:]\d{1,3})?\]`)
