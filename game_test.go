package main

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func start(t *testing.T, level int, seed int64) *Game {
	t.Helper()
	g := NewGame(seed)
	g.load(level)
	g.Continue()
	g.RingAt = 0 // tests that want the phone ring it themselves
	return g
}

func enter(g *Game, line string) {
	for _, r := range line {
		g.Type(r)
	}
	g.Enter()
}

// Every shuffled job must be winnable from what the desk and screen show,
// with nothing guessed: each clue has to appear before the password is typed.
func TestEveryJobIsSolvableFromItsClues(t *testing.T) {
	for level := range makers {
		for seed := int64(0); seed < 500; seed++ {
			g := start(t, level, seed)
			job := g.Job
			pass := strings.Join(job.Clues, "")
			shown := ""
			for _, step := range job.Solution {
				if step == pass {
					for _, c := range job.Clues {
						if !strings.Contains(strings.ToLower(shown), c) {
							t.Fatalf("%s seed %d: clue %q never shown", job.Title, seed, c)
						}
					}
				}
				from := len(g.Lines)
				enter(g, step)
				for _, l := range g.Lines[from:] {
					shown += l.Text + "\n"
				}
				if g.View != nowhere {
					shown += strings.Join(g.Text, "\n")
				}
				g.Tick(3)
			}
			if g.Mode != Won || g.Alert != 0 || len(g.Gain) != 2 || !strings.Contains(g.Gain[1], "200") {
				t.Fatalf("%s seed %d: mode %v alert %v gain %v\n%v", job.Title, seed, g.Mode, g.Alert, g.Gain, g.Lines)
			}
		}
	}
}

func TestJobsAreWellFormed(t *testing.T) {
	for level := range makers {
		for seed := int64(0); seed < 500; seed++ {
			g := start(t, level, seed)
			pic := photos[g.Job.Shot]
			for _, row := range pic {
				if len(row) != 9 || len(pic) != 8 {
					t.Fatalf("photo %q does not fit its frame", g.Job.Shot)
				}
			}
			targets, names := 0, map[string]bool{}
			for _, h := range g.Job.Hosts {
				if names[h.Name] {
					t.Fatalf("seed %d: two machines called %s", seed, h.Name)
				}
				names[h.Name] = true
				files := map[string]bool{}
				for _, f := range h.Files {
					if files[f.Name] {
						t.Fatalf("seed %d: two files called %s", seed, f.Name)
					}
					files[f.Name] = true
					if f.Target {
						targets++
					}
				}
			}
			if targets != 1 {
				t.Fatalf("seed %d: %d targets", seed, targets)
			}
			if n := 27 + len(g.Job.Goal); n > minCols {
				t.Errorf("goal too long for the top bar (%d): %s", n, g.Job.Goal)
			}
			for i, th := range append(g.Job.Things[:], g.Job.Tip, g.Job.Brief) {
				if widest(th) > 60 || len(th) == 0 {
					t.Errorf("thing %d does not fit or is empty: %q", i, th)
				}
			}
		}
	}
}

func TestCrackIsNoisy(t *testing.T) {
	g := start(t, 0, 1)
	for i, h := range g.Job.Hosts {
		if h.Password == "" {
			continue
		}
		enter(g, "nmap")
		enter(g, "hydra "+h.Name)
		g.Tick(crackTime + 0.1)
		if h.Password != "" {
			t.Fatalf("host %d not cracked", i)
		}
	}
	if g.Alert != 2*crackAlert {
		t.Errorf("alert %v after two cracks, want %v", g.Alert, 2*crackAlert)
	}
	before := g.Left
	g.Tick(1)
	if used := before - g.Left; used < 1.79 || used > 1.81 {
		t.Errorf("clock used %.2fs per second at 80 alert, want 1.8", used)
	}
}

func TestLosing(t *testing.T) {
	g := start(t, 0, 1)
	for g.Mode == Playing {
		g.Tick(1)
	}
	if g.Continue(); g.Mode != Lost {
		t.Error("a key pressed as time ran out skipped the result")
	}
	g.Tick(loseDelay + 0.1)
	if g.Why != "TIME'S UP" {
		t.Errorf("ran out of time, got %q", g.Why)
	}
	g = start(t, 0, 1)
	host := strings.TrimPrefix(g.Job.Solution[3], "ssh ")
	enter(g, "nmap")
	for i := 0; i < 20 && g.Mode == Playing; i++ {
		enter(g, "ssh "+host)
		enter(g, "nope")
	}
	if g.Why != "TRACED" {
		t.Errorf("guessed wrong until caught, got %q", g.Why)
	}
}

func TestPhone(t *testing.T) {
	ring := func() *Game {
		g := start(t, 0, 1)
		g.RingAt = g.Left - 1
		g.Tick(2)
		if g.Ringing <= 0 {
			t.Fatal("phone did not ring")
		}
		return g
	}
	g := ring()
	g.Inspect(Phone)
	if g.Ringing > 0 || g.Text[0] != g.Job.Tip[0] {
		t.Error("answering did not give the tip")
	}
	g = ring()
	before := g.Left
	g.Tick(ringTime)
	if got := before - g.Left; got < ringTime+ringPenalty-0.1 {
		t.Errorf("ignoring the phone cost %.1fs", got)
	}
}

func TestLookingAround(t *testing.T) {
	g := start(t, 0, 1)
	seen := map[int]bool{}
	for i := 0; i <= numThings; i++ {
		seen[g.Gaze] = true
		g.Look(1)
	}
	if len(seen) != numThings+1 || g.Gaze != nowhere {
		t.Errorf("visited %d stops and ended at %d", len(seen), g.Gaze)
	}
	for _, size := range [][2]int{{80, 24}, {110, 34}, {200, 60}} {
		l := layout(size[0], size[1])
		for i, r := range l.Things {
			if got := l.ThingAt(l.OX+r.x+r.w/2, l.OY+(r.y+r.h/2)/2); got != i {
				t.Errorf("%v: clicking the %s hit %d", size, thingNames[i], got)
			}
			for j, o := range l.Things {
				if i < j && r.x < o.x+o.w && o.x < r.x+r.w && r.y < o.y+o.h && o.y < r.y+r.h {
					t.Errorf("%v: %s overlaps %s", size, thingNames[i], thingNames[j])
				}
			}
		}
	}
}

func TestDrawsEveryScreen(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	for _, size := range [][2]int{{30, 8}, {80, 24}, {200, 60}} {
		s.SetSize(size[0], size[1])
		g := NewGame(1)
		draw(s, g)
		for level := range makers {
			g.load(level)
			draw(s, g)
			g.Continue()
			for i := 0; i < numThings; i++ {
				g.Inspect(i)
				draw(s, g)
			}
			g.Gaze, g.View = nowhere, nowhere
			for i := 0; i < 40; i++ {
				enter(g, "help")
			}
			draw(s, g)
			g.win()
			draw(s, g)
			g.lose("TIME'S UP")
			draw(s, g)
		}
	}
}

func TestTargetPhotoNumberGivesNothingAway(t *testing.T) {
	rank := [3]int{}
	for seed := int64(0); seed < 600; seed++ {
		g := start(t, 0, seed)
		for _, h := range g.Job.Hosts {
			target, lower := "", 0
			for _, f := range h.Files {
				if f.Target {
					target = f.Name
				}
			}
			for _, f := range h.Files {
				if target != "" && strings.HasPrefix(f.Name, "img_") && f.Name < target {
					lower++
				}
			}
			if target != "" {
				rank[lower]++
			}
		}
	}
	for i, n := range rank {
		if n < 150 {
			t.Errorf("target is number %d of 3 only %d times in 600", i+1, n)
		}
	}
}

func TestOpenSaysWhichFile(t *testing.T) {
	g := start(t, 0, 1)
	for _, step := range g.Job.Solution[2:7] {
		enter(g, step)
	}
	out := g.Lines[len(g.Lines)-2:]
	name := strings.TrimPrefix(g.Job.Solution[6], "cat ")
	word := strings.Fields(g.Job.Goal)[2]
	if !strings.Contains(out[0].Text, name) || !strings.Contains(strings.ToLower(out[1].Text), word) {
		t.Errorf("goal %q, but opening %s showed %v", g.Job.Goal, name, out)
	}
}
