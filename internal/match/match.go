// Package match is pure: it normalizes metadata and applies the hard gates
// before any score can lead to an automatic write. No I/O happens here.
package match

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/width"

	"lyra/internal/providers"
)

// Local is the local evidence. A title parsed from a filename must not be put
// here by callers: that value is only a search term, never an automatic-write
// justification.
type Local struct {
	Title      string
	Artists    []string
	Album      string
	DurationMS int64
}

// Options are the calibrated thresholds. Hard gates remain even when scores
// are lowered.
type Options struct {
	DurationToleranceMS int64
	AutoScore           float64
	MinMargin           float64
}

type ScoreParts struct {
	Title    float64 `json:"title"`
	Artist   float64 `json:"artist"`
	Duration float64 `json:"duration"`
	Album    float64 `json:"album"`
}

type Evaluation struct {
	Index        int        `json:"index"`
	Score        float64    `json:"score"`
	Parts        ScoreParts `json:"parts"`
	HardGates    bool       `json:"hard_gates"`
	Reasons      []string   `json:"reasons"`
	TitleMarkers []string   `json:"title_markers,omitempty"`
	LocalMarkers []string   `json:"local_markers,omitempty"`
}

type Result struct {
	Evaluations []Evaluation `json:"evaluations"`
	Best        int          `json:"best"`
	Auto        bool         `json:"auto"`
	Reason      string       `json:"reason"`
	Score       float64      `json:"score"`
	Margin      float64      `json:"margin"`
}

var (
	transformer = transform.Chain(norm.NFKC, width.Fold, norm.NFC)
	featRe      = regexp.MustCompile(`(?i)\b(feat\.?|ft\.?|featuring)\b.*$`)
	parenRe     = regexp.MustCompile(`\(([^()]*)\)`)
)

var markerTokens = []struct {
	key   string
	token string
}{
	{"live", "live"}, {"live", "现场"}, {"live", "演唱会"}, {"live", "concert"},
	{"remix", "remix"}, {"remix", "混音"},
	{"dj", "dj"},
	{"instrumental", "伴奏"}, {"instrumental", "纯音乐"}, {"instrumental", "instrumental"},
	{"karaoke", "卡拉ok"}, {"karaoke", "karaoke"}, {"karaoke", "卡拉OK"},
	{"cover", "cover"}, {"cover", "翻唱"},
	{"demo", "demo"},
	{"acoustic", "acoustic"}, {"unplugged", "unplugged"},
	{"tv_size", "tv size"}, {"tv_size", "tvsize"},
	{"edit", "edit"},
	{"original_singer", "原唱"},
	{"piano", "钢琴版"}, {"piano", "piano version"},
	{"female", "女声版"}, {"male", "男声版"},
	{"chorus", "合唱"},
	{"rock", "摇滚版"},
	{"healing", "治愈版"},
	{"accompaniment", "消音"},
	{"versioned", "版"},
}

// Normalize applies NFKC, width folding, case folding, punctuation unification,
// whitespace collapse, and drops feat./ft./featuring tails.
func Normalize(s string) string {
	out, _, err := transform.String(transformer, s)
	if err != nil {
		out = s
	}
	out = strings.ToLower(out)
	var b strings.Builder
	for _, r := range out {
		switch {
		case r == '\'' || r == '’' || r == '‘' || r == '`':
			// Apostrophes are removed so don't/don’t compare equal.
			continue
		case unicode.IsPunct(r) || unicode.IsSymbol(r) || unicode.IsSpace(r) || unicode.IsControl(r):
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func normalizeText(s string) string {
	s, _, _ = transform.String(transformer, s)
	return strings.ToLower(s)
}

func featRemoved(s string) string {
	s = normalizeText(s)
	s = featRe.ReplaceAllString(s, "")
	return s
}

func markerKeyPresent(text, token string) bool {
	if token == "" {
		return false
	}
	if isASCIIAlphaNum(token) {
		re := regexp.MustCompile(`(^|[^a-z0-9])` + regexp.QuoteMeta(token) + `([^a-z0-9]|$)`)
		return re.MatchString(text)
	}
	return strings.Contains(text, token)
}

func isASCIIAlphaNum(s string) bool {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') {
			return false
		}
	}
	return s != ""
}

func extractMarkers(text string) map[string]bool {
	base := featRemoved(text)
	out := map[string]bool{}
	for _, m := range parenRe.FindAllStringSubmatch(base, -1) {
		content := strings.TrimSpace(m[1])
		if content == "" {
			continue
		}
		local := map[string]bool{}
		for _, mt := range markerTokens {
			if markerKeyPresent(content, mt.token) {
				local[mt.key] = true
			}
		}
		if len(local) == 0 {
			// Unknown parentheticals are version evidence too. Keeping them
			// makes the guard conservative instead of guessing.
			out["other:"+Normalize(content)] = true
		}
		for k := range local {
			out[k] = true
		}
	}
	withoutParens := parenRe.ReplaceAllString(base, " ")
	for _, mt := range markerTokens {
		if markerKeyPresent(withoutParens, mt.token) {
			out[mt.key] = true
		}
	}
	// Strip known ASCII marker tokens from the base title as well, so
	// "Song (Live)" and "Song" share a base comparison.
	return out
}

// BaseTitle removes parentheses, feature tails, and recognized version tokens.
func BaseTitle(title string) string {
	s := featRemoved(title)
	s = parenRe.ReplaceAllString(s, " ")
	s = featRe.ReplaceAllString(s, " ")
	for _, mt := range markerTokens {
		if isASCIIAlphaNum(mt.token) {
			re := regexp.MustCompile(`(^|[^a-z0-9])` + regexp.QuoteMeta(mt.token) + `([^a-z0-9]|$)`)
			s = re.ReplaceAllString(s, " ")
		} else {
			s = strings.ReplaceAll(s, mt.token, " ")
		}
	}
	return Normalize(s)
}

func markerList(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// SplitArtists splits an artist string according to the plan's separators.
func SplitArtists(s string) []string {
	s = normalizeText(s)
	s = featRe.ReplaceAllString(s, " ")
	// Normalize separators that may be surrounded by spaces.
	repl := strings.NewReplacer("/", "\x00", ";", "\x00", "&", "\x00", ",", "\x00", "、", "\x00", "×", "\x00", " x ", "\x00")
	s = repl.Replace(s)
	parts := strings.Split(s, "\x00")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func artistSet(artists []string) map[string]bool {
	out := map[string]bool{}
	for _, a := range artists {
		for _, part := range SplitArtists(a) {
			if p := Normalize(part); p != "" {
				out[p] = true
			}
		}
	}
	return out
}

// Evaluate applies the hard gates and computes the weighted score.
func Evaluate(local Local, cand providers.Candidate, opt Options) Evaluation {
	ev := Evaluation{Index: -1}
	if opt.DurationToleranceMS <= 0 {
		opt.DurationToleranceMS = 4000
	}
	localMarkers := map[string]bool{}
	for k := range extractMarkers(local.Title) {
		localMarkers[k] = true
	}
	for k := range extractMarkers(local.Album) {
		localMarkers[k] = true
	}
	candMarkers := map[string]bool{}
	for k := range extractMarkers(cand.Title) {
		candMarkers[k] = true
	}
	for k := range extractMarkers(cand.Album) {
		candMarkers[k] = true
	}
	ev.TitleMarkers, ev.LocalMarkers = markerList(candMarkers), markerList(localMarkers)

	localTitle := BaseTitle(local.Title)
	candTitle := BaseTitle(cand.Title)
	localArtists := artistSet(local.Artists)
	candArtists := artistSet(cand.Artists)
	localPrimary := ""
	if len(local.Artists) > 0 {
		localPrimary = Normalize(local.Artists[0])
	}

	fail := func(reason string) {
		ev.HardGates = false
		ev.Reasons = append(ev.Reasons, reason)
	}

	if localTitle == "" {
		fail("local_title_missing")
	} else if candTitle == "" || localTitle != candTitle {
		fail("title_mismatch")
	}
	if len(localArtists) == 0 {
		fail("local_artist_missing")
	} else if len(candArtists) == 0 {
		fail("candidate_artist_missing")
	} else {
		inter := 0
		for a := range localArtists {
			if candArtists[a] {
				inter++
			}
		}
		if inter == 0 {
			fail("artist_no_intersection")
		}
		// Role guard from M0: a candidate listing the target artist as an
		// extra (e.g. a TV-show live performance) is not the target release.
		if len(cand.Artists) > 0 {
			parts := SplitArtists(cand.Artists[0])
			candPrimary := ""
			if len(parts) > 0 {
				candPrimary = Normalize(parts[0])
			}
			if candPrimary != "" && !localArtists[candPrimary] {
				fail("artist_primary_not_local")
			}
		}
		_ = localPrimary
	}
	if local.DurationMS <= 0 {
		fail("local_duration_missing")
	} else if cand.DurationMS <= 0 {
		fail("candidate_duration_missing")
	} else {
		diff := local.DurationMS - cand.DurationMS
		if diff < 0 {
			diff = -diff
		}
		if diff > opt.DurationToleranceMS {
			fail("duration_mismatch")
		}
		// Score uses closeness; the hard gate above is absolute.
		ev.Parts.Duration = clamp01(1 - float64(diff)/float64(opt.DurationToleranceMS))
	}
	if !sameSet(localMarkers, candMarkers) {
		for k := range candMarkers {
			if !localMarkers[k] {
				fail("candidate_extra_marker:" + k)
			}
		}
		for k := range localMarkers {
			if !candMarkers[k] {
				fail("candidate_missing_marker:" + k)
			}
		}
	}
	ev.Parts.Title = similarity(localTitle, candTitle)
	ev.Parts.Artist = artistSimilarity(localArtists, candArtists)
	ev.Parts.Album = albumSimilarity(Normalize(local.Album), Normalize(cand.Album))
	ev.Score = round4(0.45*ev.Parts.Title + 0.25*ev.Parts.Artist + 0.20*ev.Parts.Duration + 0.10*ev.Parts.Album)
	ev.HardGates = len(ev.Reasons) == 0
	return ev
}

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func round4(v float64) float64 {
	return float64(int64(v*10000+0.5)) / 10000
}

func artistSimilarity(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if b[k] {
			inter++
		}
	}
	return clamp01(2 * float64(inter) / float64(len(a)+len(b)))
}

func albumSimilarity(a, b string) float64 {
	if a == "" || b == "" {
		return 0
	}
	return similarity(a, b)
}

// Rank evaluates all candidates and applies the auto-write conditions: a
// passing winner at/above AutoScore and a margin of at least MinMargin.
func Rank(local Local, cands []providers.Candidate, opt Options) Result {
	res := Result{Best: -1}
	if opt.AutoScore <= 0 {
		opt.AutoScore = 0.90
	}
	if opt.MinMargin <= 0 {
		opt.MinMargin = 0.08
	}
	for i, c := range cands {
		ev := Evaluate(local, c, opt)
		ev.Index = i
		res.Evaluations = append(res.Evaluations, ev)
	}
	if len(cands) == 0 {
		res.Reason = "no_candidates"
		return res
	}
	// Best is the highest scoring candidate; ties keep the earlier source
	// order (stable, deterministic).
	best := 0
	for i := 1; i < len(res.Evaluations); i++ {
		if res.Evaluations[i].Score > res.Evaluations[best].Score {
			best = i
		}
	}
	res.Best = best
	res.Score = res.Evaluations[best].Score
	second := 0.0
	for i, ev := range res.Evaluations {
		if i != best && ev.Score > second {
			second = ev.Score
		}
	}
	res.Margin = res.Score - second
	if !res.Evaluations[best].HardGates {
		res.Reason = "hard_gates:" + strings.Join(res.Evaluations[best].Reasons, ",")
		return res
	}
	if res.Score < opt.AutoScore {
		res.Reason = "score_below_threshold"
		return res
	}
	if res.Margin < opt.MinMargin {
		res.Reason = "margin_below_threshold"
		return res
	}
	res.Auto = true
	res.Reason = "auto"
	return res
}

// --- similarity -----------------------------------------------------------

func similarity(a, b string) float64 {
	if a == b {
		if a == "" {
			return 0
		}
		return 1
	}
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 || len(rb) == 0 {
		return 0
	}
	d := levenshtein(ra, rb)
	max := len(ra)
	if len(rb) > max {
		max = len(rb)
	}
	return clamp01(1 - float64(d)/float64(max))
}

func levenshtein(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min3(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}
