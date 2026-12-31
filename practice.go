package main

import (
	"fmt"
	"math/rand"
	"strconv"
)

const (
	practiceLevel = -1
	noLimit       = -1.0
	quietRing     = 45.0 // with no clock, seconds until the phone rings
)

// parseLimit reads the -time option: seconds per job, or "off".
func parseLimit(s string) (float64, error) {
	if s == "" {
		return 0, nil
	}
	if s == "off" {
		return noLimit, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 10 || n > 3600 {
		return 0, fmt.Errorf("-time wants a number of seconds from 10 to 3600, or off (got %q)", s)
	}
	return float64(n), nil
}

func practiceJob(r *rand.Rand) *Job {
	pass := pick(r, []string{"bananas", "penguin", "teapot", "wizard"})
	ids := shuffled(r, "list_1.txt", "list_2.txt")
	j := &Job{
		Title: "PRACTICE",
		Verb:  "delete",
		Goal:  "delete the shopping list from toybox",
		Brief: []string{
			"A quick run-through of how it all works.",
			"There's no clock, and you can't lose.",
			"",
			"Follow the gold hints along the bottom.",
		},
		Tip: []string{"\"Sorry, wrong number.\""},
	}
	dressDesk(r, j)
	j.Things[Note] = []string{"\"toybox password: " + pass + "\""}
	j.Hosts = []*Host{
		{Name: "toybox", Password: pass, Files: shuffled(r,
			&File{Name: ids[0], Target: true, Text: []string{"SHOPPING: eggs, glitter, rope"}},
			&File{Name: ids[1], Text: []string{"CHORES: hide the rope"}})},
		{Name: "toaster", Files: []*File{{Name: "status.txt", Text: []string{"toasting"}}}},
	}
	j.Clues = []string{pass}
	j.Solution = []string{"look note", "nmap", "ssh toybox", pass, "ls", "cat " + ids[0], "rm " + ids[0], "history -c", "exit"}
	return j
}

func (g *Game) practising() bool { return g.Job != nil && g.Level == practiceLevel }

// Coach says what to do next in the practice job.
func (g *Game) Coach() string {
	box := g.Job.Hosts[0]
	switch {
	case g.View == Note:
		return "Remember that password! Now just start typing: nmap"
	case g.View != nowhere:
		return "Press ENTER to put it back"
	case g.Gaze == Note:
		return "That's the sticky note. Press ENTER to read it"
	case !g.Seen[Note]:
		return "Press the ← arrow until the sticky note lights up"
	case !g.Scanned:
		return "Type nmap and press ENTER to find machines"
	case g.Asking != nil:
		return "Type the password from the sticky note, then ENTER"
	case g.Conn == nil && g.Done:
		return "" // finished
	case g.Conn != box:
		return "Type ssh toybox to log in (or ssh toy, then TAB)"
	case g.Done && box.Logged:
		return "Got it! Type history -c to erase your traces for a bonus"
	case g.Done:
		return "Now type exit to finish the job"
	case !g.Listed:
		return "You're in! Type ls to see the files"
	case g.Opened == nil:
		return "Type cat list_1.txt to read one, or cat * to read them all"
	case !g.Opened.Target:
		return "Those are chores. Try the other list"
	}
	return "That's the one! Type rm " + g.Opened.Name
}
