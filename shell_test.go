package main

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// inside starts the photo job, already logged in to the right machine.
func inside(t *testing.T) *Game {
	g := start(t, 0, 1)
	for _, step := range g.Job.Solution[2:5] {
		enter(g, step)
	}
	if g.Conn == nil {
		t.Fatal("not logged in")
	}
	return g
}

func output(g *Game, line string) string {
	from := len(g.Lines) + 1 // skip the echoed command
	enter(g, line)
	var out []string
	for _, l := range g.Lines[from:] {
		out = append(out, l.Text)
	}
	return strings.Join(out, "\n")
}

func TestShellHabits(t *testing.T) {
	g := inside(t)
	word := strings.Fields(g.Job.Goal)[2]
	target := strings.TrimPrefix(g.Job.Solution[6], "cat ")
	for line, want := range map[string]string{
		"ls -la":                 target,
		"ls *.jpg":               target,
		"cat *":                  "--- " + target,
		"cat ./" + target:        strings.ToUpper(word),
		"cat img_????.jpg":       target,
		"grep " + word + " *":    target + ": ",
		"grep -i '" + word + "'": target + ": ",
		"cat * | grep " + word:   strings.ToUpper(word),
		"ls | grep todo":         "todo.txt",
		"open " + target:         strings.ToUpper(word),
		"cat nope.txt":           "cat: nope.txt: No such file",
		"frobnicate":             "command not found",
		"scp " + target + " me:": "careful!",
		"sudo rm *":              "sudoers",
		"history":                "cat nope.txt",
	} {
		if line == "history" {
			continue // depends on order; checked below
		}
		if got := output(g, line); !strings.Contains(got, want) {
			t.Errorf("%q gave %q, want it to contain %q", line, got, want)
		}
	}
	if got := output(g, "ls | grep todo"); strings.Contains(got, "img") {
		t.Errorf("grep let other lines through: %q", got)
	}
	if got := output(g, "history"); !strings.Contains(got, "ls | grep todo") {
		t.Errorf("history gave %q", got)
	}
	if g.Alert != 0 {
		t.Errorf("looking around raised the alert to %v", g.Alert)
	}
}

func TestSSHWithUser(t *testing.T) {
	g := start(t, 0, 1)
	enter(g, "nmap")
	enter(g, "ssh root@printer")
	if g.Conn == nil || g.Conn.Name != "printer" {
		t.Error("ssh user@host did not connect")
	}
}

func TestRmStarWorksButIsLoud(t *testing.T) {
	g := inside(t)
	enter(g, "rm -rf *")
	if !g.Done || len(g.Conn.Files) != 0 || g.Alert != 3*wrongDelete {
		t.Errorf("done %v, %d files left, alert %v", g.Done, len(g.Conn.Files), g.Alert)
	}
}

func TestScpCopiesTheTarget(t *testing.T) {
	for _, tail := range []string{"", " .", " me:", " ~/stolen"} {
		g := start(t, 1, 1)
		for _, step := range g.Job.Solution {
			if strings.HasPrefix(step, "scp ") {
				step += tail
			}
			enter(g, step)
		}
		if g.Mode != Won {
			t.Errorf("scp FILE%s: not won", tail)
		}
	}
}

func TestCompletion(t *testing.T) {
	g := start(t, 0, 1)
	complete := func(in, want string) {
		t.Helper()
		g.Input = in
		if g.Complete(); g.Input != want {
			t.Errorf("%q completed to %q, want %q", in, g.Input, want)
		}
	}
	complete("nm", "nmap ")
	complete("ssh pri", "ssh pri") // must not give a host away before nmap
	enter(g, "")                   // clear
	g.Input = ""
	enter(g, "nmap")
	complete("ssh pri", "ssh printer ")
	complete("ssh me@pri", "ssh me@printer ")
	g.Input = ""
	enter(g, "ssh printer")
	complete("cat st", "cat status.txt ")
	complete("grep load st", "grep load status.txt ")
}

func TestControlKeys(t *testing.T) {
	g := inside(t)
	press := func(k tcell.Key) bool { return handleKey(g, tcell.NewEventKey(k, 0, tcell.ModCtrl)) }
	g.Input = "rm img_1"
	if press(tcell.KeyCtrlC) || g.Input != "" {
		t.Error("Ctrl-C should cancel the line and keep playing")
	}
	if press(tcell.KeyCtrlC) {
		t.Error("one Ctrl-C on an empty line should only warn")
	}
	if !press(tcell.KeyCtrlC) {
		t.Error("a second Ctrl-C should quit")
	}
	g.Input = "cat img_1 img_2"
	if press(tcell.KeyCtrlW); g.Input != "cat img_1 " {
		t.Errorf("Ctrl-W left %q", g.Input)
	}
	press(tcell.KeyCtrlU)
	if press(tcell.KeyCtrlD); g.Conn != nil {
		t.Error("Ctrl-D did not log out")
	}
}
