package match

import (
	"testing"

	"lyra/internal/providers"
)

func TestNormalize(t *testing.T) {
	cases := []struct{ in, want string }{
		{"  ＡＢＣ　Song  ", "abc song"},
		{"Don’t  Stop", "dont stop"},
		{"Song feat. Someone", "song feat someone"},
		{"A/B", "a b"},
	}
	for _, c := range cases {
		if got := Normalize(c.in); got != c.want {
			t.Errorf("Normalize(%q)=%q want %q", c.in, got, c.want)
		}
	}
	if got := BaseTitle("Song feat. Someone"); got != "song" {
		t.Errorf("BaseTitle removed no feat: %q", got)
	}
}

func baseLocal() Local {
	return Local{Title: "江南", Artists: []string{"林俊杰"}, Album: "第二天堂", DurationMS: 267000}
}

func TestHardGates(t *testing.T) {
	opt := Options{DurationToleranceMS: 4000, AutoScore: 0.90, MinMargin: 0.08}
	local := baseLocal()
	cand := providers.Candidate{Title: "江南", Artists: []string{"林俊杰"}, Album: "第二天堂", DurationMS: 267000}
	ev := Evaluate(local, cand, opt)
	if !ev.HardGates {
		t.Fatalf("exact candidate failed gates: %v", ev.Reasons)
	}
	if ev.Score < 0.99 {
		t.Fatalf("exact candidate score=%v", ev.Score)
	}

	live := cand
	live.Title = "江南 (Live)"
	ev = Evaluate(local, live, opt)
	if ev.HardGates {
		t.Fatal("candidate with extra Live marker passed")
	}

	// Featured artist listed first must not pass as the local primary artist.
	role := cand
	role.Artists = []string{"林忆莲", "林俊杰"}
	ev = Evaluate(local, role, opt)
	if ev.HardGates {
		t.Fatal("candidate with a different primary artist passed")
	}

	// Missing candidate duration must never auto-write.
	noDur := cand
	noDur.DurationMS = 0
	if Evaluate(local, noDur, opt).HardGates {
		t.Fatal("missing candidate duration passed")
	}

	// Duration outside 4 s fails; inside passes.
	slow := cand
	slow.DurationMS = 271001
	if Evaluate(local, slow, opt).HardGates {
		t.Fatal("duration +4001ms passed")
	}
	slow.DurationMS = 271000
	if !Evaluate(local, slow, opt).HardGates {
		t.Fatal("duration +4000ms failed")
	}

	// 原唱 in a parenthetical is version evidence, not the same release.
	orig := cand
	orig.Title = "晴天 (原唱 周杰伦)"
	local2 := baseLocal()
	local2.Title = "晴天"
	local2.Artists = []string{"周杰伦"}
	if Evaluate(local2, orig, opt).HardGates {
		t.Fatal("candidate with 原唱 marker passed a plain local title")
	}
}

func TestFeatIsNotTitleDifference(t *testing.T) {
	local := baseLocal()
	local.Title = "Song feat. Guest"
	local.Artists = []string{"Singer"}
	cand := providers.Candidate{Title: "Song", Artists: []string{"Singer"}, DurationMS: local.DurationMS}
	ev := Evaluate(local, cand, Options{DurationToleranceMS: 4000})
	if !ev.HardGates {
		t.Fatalf("feat should be split out: %v", ev.Reasons)
	}
}

func TestRankAutoAndMargin(t *testing.T) {
	opt := Options{DurationToleranceMS: 4000, AutoScore: 0.90, MinMargin: 0.08}
	local := Local{Title: "江南", Artists: []string{"林俊杰"}, Album: "第二天堂", DurationMS: 267000}
	c1 := providers.Candidate{ProviderID: "a", Title: "江南", Artists: []string{"林俊杰"}, Album: "第二天堂", DurationMS: 267000}
	r := Rank(local, []providers.Candidate{c1}, opt)
	if !r.Auto {
		t.Fatalf("single exact candidate not auto: %+v", r)
	}
	// Two identical candidates: no margin, no automatic write.
	r = Rank(local, []providers.Candidate{c1, c1}, opt)
	if r.Auto {
		t.Fatal("tied candidates must not auto-write")
	}
	// No candidates is no_match, not a fake success.
	r = Rank(local, nil, opt)
	if r.Auto || r.Reason != "no_candidates" {
		t.Fatalf("empty rank=%+v", r)
	}
}
