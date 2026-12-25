package rules

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lyra/internal/providers"
)

const fixtureRule = `
version: 1
id: fixturetest
name: Fixture Test
enabled: false
rate_per_sec: 10
base_url: https://example.invalid
allowed_hosts: [example.invalid]
headers: {User-Agent: "lyra-test"}
search:
  - http:
      as: res
      path: /search
      query: {q: "{{ input.title }}"}
      assert: {status: 200, json_paths: [items]}
  - when:
      condition: "res.code != 0"
      then: {error: risk_control}
  - bind:
      from: res.items
      to: candidates
      fields:
        provider_id: {from: id, as: string}
        title: {from: name}
        artists: {from: "artists[*].name", as: list}
        cover_url: {template: "https://example.invalid/{{ id }}.jpg"}
        duration_s: {from: dur, as: int}
  - bind:
      from: res.extra
      to: detail
      fields:
        clean: {from: label, transforms: [{strip_bom: true}, {replace: {"{x}": "y"}}]}
        clock: {from: clock, transforms: [clock_to_sec]}
        fallback: {from: none, transforms: [{coalesce: "res.code"}]}
tests:
  - name: success
    section: search
    input: {title: x, artist: y}
    fixtures: {res: fixtures/ok.json}
    expect_candidates: 1
  - name: risk
    section: search
    input: {title: x, artist: y}
    fixtures: {res: fixtures/risk.json}
    expect_error: risk_control
`

func writeFixtureRule(t *testing.T) (string, *Rule) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	ok := `{"code":0,"items":[{"id":42,"name":"Title","artists":[{"name":"A"},{"name":"B"}],"dur":267}],"extra":{"label":"\ufeff{x}","clock":"00:04:27"}}`
	risk := `{"code":-462,"message":"risk control"}`
	if err := os.WriteFile(filepath.Join(dir, "fixtures/ok.json"), []byte(ok), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fixtures/risk.json"), []byte(risk), 0o644); err != nil {
		t.Fatal(err)
	}
	rp := filepath.Join(dir, "fixturetest.yaml")
	if err := os.WriteFile(rp, []byte(fixtureRule), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := LoadFile(rp)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return dir, r
}

func TestFixtureMappingAndClassification(t *testing.T) {
	_, r := writeFixtureRule(t)
	for _, tc := range r.Tests {
		res := r.RunTest(context.Background(), tc)
		if !res.Passed {
			t.Fatalf("test %s failed: %+v", tc.Name, res)
		}
	}
	// Success mapping: verify normalized fields and detail transforms.
	doer, err := r.fixtureDoer(RuleTest{Fixtures: map[string]string{"res": "fixtures/ok.json"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	e := NewEngine(r, doer)
	cands, env, err := e.Search(context.Background(), providersSearch("x", "y"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cands) != 1 {
		t.Fatalf("candidates=%d", len(cands))
	}
	c := cands[0]
	if c.ProviderID != "42" || c.Title != "Title" || strings.Join(c.Artists, ",") != "A,B" {
		t.Fatalf("unexpected candidate: %+v", c)
	}
	if c.DurationMS != 267000 {
		t.Fatalf("duration_ms=%d", c.DurationMS)
	}
	if c.CoverURL != "https://example.invalid/42.jpg" {
		t.Fatalf("template cover=%q", c.CoverURL)
	}
	// The original seconds-unit field remains available to later sections
	// (e.g. a lyrics template), even after normalization to duration_ms.
	if CandidateMap(c)["duration_s"] != int64(267) {
		t.Fatalf("duration_s alias lost: %v", CandidateMap(c)["duration_s"])
	}
	detail, _ := env["detail"].(map[string]any)
	if detail["clean"] != "y" {
		t.Fatalf("strip_bom+replace=%q", detail["clean"])
	}
	if detail["clock"] != "267" {
		t.Fatalf("clock_to_sec=%v (%T)", detail["clock"], detail["clock"])
	}
	if detail["fallback"] != "0" {
		t.Fatalf("coalesce=%v", detail["fallback"])
	}
}

func providersSearch(title, artist string) (in providers.SearchInput) {
	in.Title, in.Artist = title, artist
	return
}

func TestUnknownVerbAndFieldsRejected(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"unknown verb": `version: 1
id: bad
name: Bad
rate_per_sec: 1
base_url: https://example.invalid
allowed_hosts: [example.invalid]
search:
  - fetch: {as: x}
`,
		"unknown http field": `version: 1
id: bad
name: Bad
rate_per_sec: 1
base_url: https://example.invalid
allowed_hosts: [example.invalid]
search:
  - http: {as: x, path: /, bogus: true}
`,
		"host not allowed": `version: 1
id: bad
name: Bad
rate_per_sec: 1
base_url: https://other.invalid
allowed_hosts: [example.invalid]
search:
  - http: {as: x, path: /}
`,
		"bad condition": `version: 1
id: bad
name: Bad
rate_per_sec: 1
base_url: https://example.invalid
allowed_hosts: [example.invalid]
search:
  - when: {condition: "x === 1", then: {error: schema_error}}
`,
		"bad transform": `version: 1
id: bad
name: Bad
rate_per_sec: 1
base_url: https://example.invalid
allowed_hosts: [example.invalid]
search:
  - bind: {from: x, to: candidates, fields: {title: {from: name, transforms: [eval_js]}}}
`,
	}
	for name, yaml := range cases {
		p := filepath.Join(dir, strings.ReplaceAll(name, " ", "_")+".yaml")
		if err := os.WriteFile(p, []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadFile(p); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
}

func TestLoadAllDisablesOnlyBadSource(t *testing.T) {
	dir := t.TempDir()
	_, r := writeFixtureRule(t)
	good, _ := os.ReadFile(r.Path)
	_ = os.WriteFile(filepath.Join(dir, "good.yaml"), good, 0o644)
	_ = os.MkdirAll(filepath.Join(dir, "fixtures"), 0o755)
	for _, f := range []string{"ok.json", "risk.json"} {
		b, _ := os.ReadFile(filepath.Join(r.Dir, "fixtures", f))
		_ = os.WriteFile(filepath.Join(dir, "fixtures", f), b, 0o644)
	}
	_ = os.WriteFile(filepath.Join(dir, "bad.yaml"), []byte("version: 1\nid: bad\nname: Bad\nstatus: draft\n"), 0o644)
	rs, errs := LoadAll(dir, "")
	if len(rs) != 1 || rs[0].ID != "fixturetest" {
		t.Fatalf("good source lost: %v", rs)
	}
	if len(errs) != 1 || errs[0].ID != "bad" {
		t.Fatalf("bad source error missing: %v", errs)
	}
}

func TestConditionParser(t *testing.T) {
	env := map[string]any{"a": float64(0), "s": "000000", "nested": map[string]any{"v": float64(-462)}}
	ok, err := evalCond(`a != 0 or nested.v == -462 and s == '000000'`, env)
	if err != nil || !ok {
		t.Fatalf("expected true, got %v err=%v", ok, err)
	}
	ok, err = evalCond(`nested.v != 0 and s != ''`, env)
	if err != nil || !ok {
		t.Fatalf("nested condition false: %v %v", ok, err)
	}
}

func evalCond(expr string, env map[string]any) (bool, error) {
	n, err := ParseCondition(expr)
	if err != nil {
		return false, err
	}
	return EvalCondition(n, env)
}

func TestTemplateWhitelist(t *testing.T) {
	if _, err := RenderTemplate("{{ candidate.provider_id }}", map[string]any{"candidate": map[string]any{"provider_id": "x"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := RenderTemplate("{{ env('SECRET') }}", map[string]any{}); err == nil {
		t.Fatal("function-call expression must be rejected")
	}
	if _, err := RenderTemplate("{{ missing.value }}", map[string]any{}); err == nil {
		t.Fatal("missing template variable must error")
	}
}
