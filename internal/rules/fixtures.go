package rules

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lyra/internal/providers"
)

// FixtureDoer serves saved responses keyed by HTTP step `as`. It is the only
// way rules test offline; it performs no network I/O.
type FixtureDoer struct {
	Provider  string
	Responses map[string]*providers.Response
}

func (f *FixtureDoer) Do(ctx context.Context, req *providers.Request) (*providers.Response, error) {
	if req == nil {
		return nil, errors.New("nil request")
	}
	if r, ok := f.Responses[req.Name]; ok && r != nil {
		// Return a shallow copy so a rule step cannot mutate the map's response.
		cp := *r
		cp.Header = r.Header.Clone()
		cp.Body = append([]byte(nil), r.Body...)
		return &cp, nil
	}
	return nil, &providers.Error{Class: providers.ClassRule, Provider: f.Provider, Message: "missing fixture for http step " + req.Name}
}

// LoadFixture reads one fixture file. Relative paths resolve inside rule.Dir;
// the CLI may pass an absolute path. The path is never taken from a browser.
func LoadFixture(rule *Rule, path string) (*providers.Response, error) {
	if rule == nil {
		return nil, errors.New("nil rule")
	}
	p := path
	if !filepath.IsAbs(p) {
		p = filepath.Join(rule.Dir, p)
	}
	clean, err := filepath.Abs(p)
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(path) {
		rd, _ := filepath.Abs(rule.Dir)
		if clean != rd && !strings.HasPrefix(clean, rd+string(filepath.Separator)) {
			return nil, errors.New("fixture path escapes the rule directory")
		}
	}
	b, err := os.ReadFile(clean)
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(clean))
	ct := "application/json"
	switch ext {
	case ".txt", ".lrc":
		ct = "text/plain; charset=utf-8"
	case ".html", ".htm":
		ct = "text/html"
	case ".png":
		ct = "image/png"
	case ".jpg", ".jpeg":
		ct = "image/jpeg"
	case ".webp":
		ct = "image/webp"
	}
	h := http.Header{}
	h.Set("Content-Type", ct)
	return &providers.Response{Status: 200, Header: h, Body: b, URL: "fixture://" + filepath.Base(clean), FromRule: true}, nil
}

func (r *Rule) fixtureDoer(t RuleTest, overrides map[string]*providers.Response) (*FixtureDoer, error) {
	responses := map[string]*providers.Response{}
	for as, spec := range r.Fixtures {
		if overrides != nil {
			if ov, ok := overrides[as]; ok {
				responses[as] = ov
				continue
			}
		}
		resp, err := LoadFixture(r, spec.Path)
		if err != nil {
			return nil, fmt.Errorf("fixtures[%s]: %w", as, err)
		}
		if spec.Status > 0 {
			resp.Status = spec.Status
		}
		if spec.ContentType != "" {
			resp.Header.Set("Content-Type", spec.ContentType)
		}
		responses[as] = resp
	}
	for as, p := range t.Fixtures {
		if overrides != nil {
			if _, ok := overrides[as]; ok {
				continue
			}
		}
		resp, err := LoadFixture(r, p)
		if err != nil {
			return nil, fmt.Errorf("test %q fixture[%s]: %w", t.Name, as, err)
		}
		responses[as] = resp
	}
	for as, ov := range overrides {
		responses[as] = ov
	}
	return &FixtureDoer{Provider: r.ID, Responses: responses}, nil
}

type TestResult struct {
	Name       string `json:"name"`
	Section    string `json:"section"`
	Passed     bool   `json:"passed"`
	ErrorClass string `json:"error_class,omitempty"`
	Error      string `json:"error,omitempty"`
	Candidates int    `json:"candidates"`
	Lyrics     bool   `json:"lyrics"`
}

func classOf(err error) string {
	if err == nil {
		return ""
	}
	var pe *providers.Error
	if errors.As(err, &pe) {
		return string(pe.Class)
	}
	return "error"
}

func inputMap(m map[string]any) map[string]any {
	out := map[string]any{"title": "", "artist": "", "album": "", "duration_ms": int64(0)}
	for k, v := range m {
		out[k] = v
	}
	return out
}

// RunTest runs one declared fixture test and returns a result. Tests must use
// saved fixtures; they never touch the network or the library.
func (r *Rule) RunTest(ctx context.Context, t RuleTest) TestResult {
	res := TestResult{Name: t.Name, Section: t.Section}
	doer, err := r.fixtureDoer(t, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	e := NewEngine(r, doer)
	env := map[string]any{"input": inputMap(t.Input)}
	if t.Candidate != nil {
		env["candidate"] = t.Candidate
	}
	var runErr error
	switch t.Section {
	case "search":
		var cands []providers.Candidate
		cands, env, runErr = e.Search(ctx, searchInputFromMap(t.Input))
		res.Candidates = len(cands)
	case "detail":
		if t.Candidate == nil {
			runErr = &providers.Error{Class: providers.ClassRule, Provider: r.ID, Message: "detail test needs candidate"}
			break
		}
		c0, err := CandidateFromMap(r, "", t.Candidate)
		if err != nil {
			runErr = err
			break
		}
		c, _, err := e.Detail(ctx, env, c0)
		runErr = err
		_ = c
	case "lyrics":
		if t.Candidate == nil {
			runErr = &providers.Error{Class: providers.ClassRule, Provider: r.ID, Message: "lyrics test needs candidate"}
			break
		}
		c0, err := CandidateFromMap(r, "", t.Candidate)
		if err != nil {
			runErr = err
			break
		}
		l, _, err := e.Lyrics(ctx, env, c0)
		runErr = err
		res.Lyrics = l.LRC != ""
	default:
		runErr = e.RunSection(ctx, t.Section, env)
	}
	if runErr != nil {
		res.ErrorClass = classOf(runErr)
		res.Error = runErr.Error()
	} else if t.ExpectLyrics && !res.Lyrics {
		res.Error = "expected lyrics but got none"
		res.ErrorClass = "test_failed"
	} else if t.ExpectCandidates != nil && *t.ExpectCandidates != res.Candidates {
		res.Error = fmt.Sprintf("expected %d candidates, got %d", *t.ExpectCandidates, res.Candidates)
		res.ErrorClass = "test_failed"
	}
	if t.ExpectError != "" {
		want := string(normalizeErrorClass(t.ExpectError))
		res.Passed = runErr != nil && (res.ErrorClass == want || res.ErrorClass == t.ExpectError)
		if runErr == nil {
			res.Error = "expected error " + t.ExpectError + " but test succeeded"
			res.ErrorClass = ""
		}
	} else {
		res.Passed = runErr == nil && res.Error == ""
	}
	return res
}

func searchInputFromMap(m map[string]any) providers.SearchInput {
	in := providers.SearchInput{}
	if v, ok := m["title"]; ok {
		in.Title = mustString(v)
	}
	if v, ok := m["artist"]; ok {
		in.Artist = mustString(v)
	}
	if v, ok := m["album"]; ok {
		in.Album = mustString(v)
	}
	if v, ok := m["duration_ms"]; ok {
		if n, err := toInt(v); err == nil {
			in.DurationMS = n
		}
	}
	return in
}

// RunTestWithFixture is the CLI convenience behind `rules test ID --fixture`.
// It uses the first HTTP as of the chosen section (or search when section is
// empty). If a declared test exists, its input/candidate seed is used so a
// fixture can exercise templates needing those values.
func (r *Rule) RunTestWithFixture(ctx context.Context, section, fixturePath string) TestResult {
	if section == "" {
		section = "search"
	}
	t := RuleTest{Name: "cli-fixture", Section: section, Input: map[string]any{"title": "", "artist": ""}}
	if len(r.Tests) > 0 {
		for _, cand := range r.Tests {
			if cand.Section == section {
				t.Input, t.Candidate = cand.Input, cand.Candidate
				break
			}
		}
	}
	as := r.firstHTTPAs(section)
	if as == "" {
		return TestResult{Name: t.Name, Section: section, Error: "section has no http step", ErrorClass: "test_failed"}
	}
	resp, err := LoadFixture(r, fixturePath)
	if err != nil {
		return TestResult{Name: t.Name, Section: section, Error: err.Error(), ErrorClass: "test_failed"}
	}
	doer, err := r.fixtureDoer(t, map[string]*providers.Response{as: resp})
	if err != nil {
		return TestResult{Name: t.Name, Section: section, Error: err.Error(), ErrorClass: "test_failed"}
	}
	e := NewEngine(r, doer)
	env := map[string]any{"input": inputMap(t.Input)}
	if t.Candidate != nil {
		env["candidate"] = t.Candidate
	}
	var runErr error
	result := TestResult{Name: t.Name, Section: section}
	switch section {
	case "search":
		cands, _, err := e.Search(ctx, searchInputFromMap(t.Input))
		runErr = err
		result.Candidates = len(cands)
	case "lyrics":
		if t.Candidate == nil {
			runErr = errors.New("lyrics fixture test needs a candidate seed in tests")
			break
		}
		c0, err := CandidateFromMap(r, "", t.Candidate)
		if err != nil {
			runErr = err
			break
		}
		l, _, err := e.Lyrics(ctx, env, c0)
		runErr = err
		result.Lyrics = l.LRC != ""
	case "detail":
		if t.Candidate == nil {
			runErr = errors.New("detail fixture test needs a candidate seed in tests")
			break
		}
		c0, err := CandidateFromMap(r, "", t.Candidate)
		if err != nil {
			runErr = err
			break
		}
		_, _, runErr = e.Detail(ctx, env, c0)
	default:
		runErr = e.RunSection(ctx, section, env)
	}
	if runErr != nil {
		result.ErrorClass = classOf(runErr)
		result.Error = runErr.Error()
	} else {
		result.Passed = true
	}
	return result
}

func (r *Rule) firstHTTPAs(section string) string {
	steps, err := r.section(section)
	if err != nil {
		return ""
	}
	var find func([]Step) string
	find = func(ss []Step) string {
		for _, st := range ss {
			if st.HTTP != nil {
				return st.HTTP.As
			}
			if st.Foreach != nil {
				if as := find(st.Foreach.Do); as != "" {
					return as
				}
			}
		}
		return ""
	}
	return find(steps)
}

// Time helper used by caller tests that want to pin stream behavior.
var _ = time.Second
