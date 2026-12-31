package main

import (
	"strings"
	"testing"
)

// Doing what the coach says, step by step, must finish the practice job.
func TestCoachLeadsToTheEnd(t *testing.T) {
	for seed := int64(0); seed < 50; seed++ {
		g := NewGame(seed)
		g.Practise()
		g.Continue()
		g.Tick(10000) // no clock
		for _, step := range g.Job.Solution {
			want := strings.Fields(step)[0]
			switch {
			case want == "look":
				want = "sticky note"
			case step == g.Job.Clues[0]:
				want = "password"
			}
			if hint := g.Coach(); !strings.Contains(hint, want) || len([]rune(hint)) > minCols-2 {
				t.Fatalf("seed %d: before %q the coach says %q", seed, step, hint)
			}
			enter(g, step)
		}
		if g.Mode != Won || g.Score != 0 {
			t.Fatalf("seed %d: mode %v score %d", seed, g.Mode, g.Score)
		}
		if g.Continue(); g.Level != 0 || g.Mode != Brief || !g.Timed() {
			t.Fatal("practice should lead into the first real job")
		}
	}
}

func TestPracticeCannotBeLost(t *testing.T) {
	g := NewGame(1)
	g.Practise()
	g.Continue()
	enter(g, "nmap")
	for i := 0; i < 20; i++ {
		enter(g, "ssh toybox")
		enter(g, "wrong")
	}
	if g.Mode != Playing {
		t.Errorf("mode %v after wrong guesses", g.Mode)
	}
}

func TestTimeOption(t *testing.T) {
	for in, want := range map[string]float64{"": 0, "off": noLimit, "240": 240} {
		if got, err := parseLimit(in); got != want || err != nil {
			t.Errorf("%q: got %v, %v", in, got, err)
		}
	}
	for _, in := range []string{"5", "-1", "9999", "soon"} {
		if _, err := parseLimit(in); err == nil {
			t.Errorf("%q was accepted", in)
		}
	}
	for _, level := range []int{0, 7} { // every round, not just the first
		g := NewGame(1)
		g.Limit = 240
		g.load(level)
		if g.Left != 240 {
			t.Errorf("level %d: %v seconds, want 240", level, g.Left)
		}
	}
	g := NewGame(1)
	g.Limit = noLimit
	g.load(0)
	g.Continue()
	rang := false
	for i := 0; i < 1000; i++ {
		g.Tick(1)
		rang = rang || g.Ringing > 0
	}
	if g.Mode != Playing || !rang {
		t.Errorf("no clock: mode %v, phone rang %v", g.Mode, rang)
	}
	for _, step := range g.Job.Solution {
		enter(g, step)
	}
	if g.Mode != Won || g.Score != cleanBonus {
		t.Errorf("no clock: mode %v, score %d", g.Mode, g.Score)
	}
}
