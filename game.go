package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

type Mode int

const (
	Title Mode = iota
	Brief
	Playing
	Won
	Lost
)

const (
	crackTime   = 4.0
	crackAlert  = 40
	wrongPass   = 12
	wrongDelete = 20
	ringTime    = 12.0 // seconds you have to pick up the phone
	ringPenalty = 15.0
	cleanBonus  = 200
	speedUp     = 0.85 // time limit multiplier each time round the jobs
	loseDelay   = 1.0  // seconds before a key press can leave the losing screen
	nowhere     = -1
)

type Kind int

const (
	Plain Kind = iota
	Echo
	Good
	Bad
	Dim
)

type Line struct {
	Text string
	Kind Kind
}

// Game is all the rules, with no drawing. Runes and keys go in, state comes out.
type Game struct {
	rng   *rand.Rand
	Mode  Mode
	Time  float64 // for animation
	Level int
	Score int
	Best  int
	Ended float64 // Time at which the last job was lost
	Why   string  // why the last job was lost
	Gain  []string
	Limit float64 // seconds per job; 0 for each job's own, noLimit for no clock

	Job     *Job
	Left    float64
	Alert   float64 // 0..100; the clock runs up to twice as fast
	Lines   []Line
	Input   string
	History []string
	histAt  int
	quitBy  float64 // a second Ctrl-C before this Time leaves the game
	Scanned bool
	Conn    *Host
	Asking  *Host // waiting for this host's password
	Crack   *Host
	CrackT  float64
	Listed  bool  // has seen the files on the current machine
	Opened  *File // last file read
	Seen    [numThings]bool
	Played  float64 // seconds since the job began
	Done    bool    // the target file has been dealt with

	Gaze int // thing the player is looking towards, or nowhere for the screen
	View int // thing being held up close, or nowhere
	Text []string

	RingAt   float64 // time left on the clock at which the phone rings
	Ringing  float64 // seconds before it stops
	KeyFlash float64
	KeyAt    int
}

func NewGame(seed int64) *Game {
	return &Game{rng: rand.New(rand.NewSource(seed)), Gaze: nowhere, View: nowhere}
}

func (g *Game) load(level int) {
	var job *Job
	if level == practiceLevel {
		job = practiceJob(g.rng) // has no clock
	} else {
		job = makers[level%len(makers)](g.rng)
		job.Time = math.Round(job.Time * math.Pow(speedUp, float64(level/len(makers))))
		if g.Limit != 0 {
			job.Time = max(0, g.Limit)
		}
	}
	*g = Game{rng: g.rng, Mode: Brief, Time: g.Time, Level: level, Score: g.Score, Best: g.Best, Limit: g.Limit,
		Job: job, Left: job.Time, Gaze: nowhere, View: nowhere,
		RingAt: job.Time * (0.45 + 0.25*g.rng.Float64())}
	g.print(Dim, "DeskOS 3.1    type help if you're stuck")
}

func (g *Game) print(k Kind, text ...string) {
	for _, t := range text {
		g.Lines = append(g.Lines, Line{t, k})
	}
}

// Timed reports whether the current job has a clock.
func (g *Game) Timed() bool { return g.Job.Time > 0 }

// Practise starts the practice job from the title or losing screen.
func (g *Game) Practise() {
	if g.Mode == Title || g.Mode == Lost && g.Time >= g.Ended+loseDelay {
		g.Score = 0
		g.load(practiceLevel)
	}
}

// Continue is space or Enter on any screen that is waiting.
func (g *Game) Continue() {
	if g.Mode == Lost && g.Time < g.Ended+loseDelay {
		return // still typing when the clock ran out
	}
	switch g.Mode {
	case Title, Lost:
		g.Score = 0
		g.load(0)
	case Brief:
		g.Mode = Playing
	case Won:
		g.load(g.Level + 1)
	}
}

func (g *Game) Tick(dt float64) {
	g.Time += dt
	g.KeyFlash -= dt
	if g.Mode != Playing {
		return
	}
	g.Played += dt
	if g.Timed() {
		g.Left -= dt * (1 + g.Alert/100)
	} else if g.Level != practiceLevel && g.Played >= quietRing && g.Played-dt < quietRing {
		g.Ringing = ringTime
	}
	if g.Crack != nil {
		if g.CrackT += dt; g.CrackT >= crackTime {
			h := g.Crack
			g.Crack = nil
			g.print(Good, fmt.Sprintf("cracked! password: %s", h.Password))
			h.Password = ""
			g.raise(crackAlert)
		}
	}
	if g.RingAt > 0 && g.Left < g.RingAt {
		g.RingAt, g.Ringing = 0, ringTime
	}
	if g.Ringing > 0 {
		if g.Ringing -= dt; g.Ringing <= 0 && !g.Timed() {
			g.print(Dim, "You missed a call.")
		} else if g.Ringing <= 0 {
			g.Left -= ringPenalty
			g.print(Bad, fmt.Sprintf("You let it ring. Someone came to look: -%.0fs", ringPenalty))
		}
	}
	if g.Mode == Playing && g.Timed() && g.Left <= 0 {
		g.Left = 0
		g.lose("TIME'S UP")
	}
}

func (g *Game) raise(by float64) {
	g.Alert = math.Min(100, g.Alert+by)
	if g.practising() {
		g.Alert = math.Min(90, g.Alert) // can't lose
	}
	if g.Alert >= 100 {
		g.lose("TRACED")
	}
}

func (g *Game) lose(why string) {
	g.Mode, g.Why, g.View, g.Ringing = Lost, why, nowhere, 0
	g.Ended = g.Time
	g.Best = max(g.Best, g.Score)
}

// answer names the file the player was after, for the losing screen.
func (g *Game) answer() string {
	for _, h := range g.Job.Hosts {
		for _, f := range h.Files {
			if f.Target {
				return fmt.Sprintf("you were after %s on %s", f.Name, h.Name)
			}
		}
	}
	return "you had it! you just had to exit"
}

func (g *Game) win() {
	g.Mode, g.View, g.Ringing = Won, nowhere, 0
	if g.practising() {
		g.Gain = []string{"That's all there is to it.", "Next time, the clock is running."}
		if g.Limit == noLimit {
			g.Gain = g.Gain[:1]
		}
		return
	}
	secs := int(math.Ceil(g.Left))
	gain := secs * 10
	g.Gain = []string{fmt.Sprintf("%d seconds left  +%d", secs, gain)}
	if !g.Timed() {
		g.Gain[0] = "no clock, no time bonus"
	}
	clean := true
	for _, h := range g.Job.Hosts {
		clean = clean && !h.Logged
	}
	if clean {
		gain += cleanBonus
		g.Gain = append(g.Gain, fmt.Sprintf("no traces left  +%d", cleanBonus))
	} else {
		g.Gain = append(g.Gain, "you left traces  +0")
	}
	g.Score += gain
	g.Best = max(g.Best, g.Score)
}

// Look moves the player's attention along the desk; the screen is one stop.
func (g *Game) Look(by int) {
	g.View = nowhere
	g.Gaze = (g.Gaze+1+by+numThings+1)%(numThings+1) - 1
}

func (g *Game) Inspect(thing int) {
	g.Gaze, g.View = thing, thing
	g.Seen[thing] = true
	g.Text = g.Job.Things[thing]
	if thing == Phone && g.Ringing > 0 {
		g.Ringing = 0
		g.Text = g.Job.Tip
		g.Job.Things[Phone] = append([]string{"The last caller said:", ""}, g.Job.Tip...)
	}
}

func (g *Game) Type(r rune) {
	g.Gaze, g.View = nowhere, nowhere
	g.KeyFlash, g.KeyAt = 0.12, int(r)
	if g.Crack == nil && len(g.Input) < 60 && r >= ' ' && r < 127 {
		g.Input += string(r)
	}
}

func (g *Game) Backspace() {
	g.Gaze, g.View = nowhere, nowhere
	if g.Input != "" {
		g.Input = g.Input[:len(g.Input)-1]
	}
}

func (g *Game) Recall(by int) {
	if g.Asking != nil || len(g.History) == 0 {
		return
	}
	g.histAt = max(0, min(len(g.History), g.histAt+by))
	g.Input = ""
	if g.histAt < len(g.History) {
		g.Input = g.History[g.histAt]
	}
}

func (g *Game) Enter() {
	if g.View != nowhere {
		g.Gaze, g.View = nowhere, nowhere
		return
	}
	if g.Gaze != nowhere {
		g.Inspect(g.Gaze)
		return
	}
	if g.Crack != nil {
		return
	}
	in := strings.TrimSpace(g.Input)
	g.print(Echo, g.Prompt()+in)
	g.Input = ""
	if g.Asking != nil {
		g.tryPassword(in)
		return
	}
	if in != "" {
		g.History = append(g.History, in)
		g.histAt = len(g.History)
		g.run(in)
	}
}

func (g *Game) tryPassword(in string) {
	h := g.Asking
	g.Asking = nil
	switch {
	case in == "":
		g.print(Dim, "cancelled")
	case strings.EqualFold(strings.ReplaceAll(in, " ", ""), h.Password):
		g.enterHost(h)
	default:
		g.print(Bad, fmt.Sprintf("Permission denied.  +%d alert", wrongPass))
		g.raise(wrongPass)
	}
}

func (g *Game) enterHost(h *Host) {
	g.Conn, h.Logged, g.Listed = h, true, false
	g.print(Good, "Welcome to "+h.Name)
}
