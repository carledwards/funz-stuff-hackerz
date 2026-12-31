// Hackerz: a desk, a pretend computer and a ticking clock. Everything is
// make-believe; the game never touches real files, machines or networks.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gdamore/tcell/v2"
)

const frame = time.Second / 30

func main() {
	seed := flag.Int64("seed", time.Now().UnixNano(), "the same seed gives the same jobs")
	limit := flag.String("time", "", "seconds for every job, or off for no clock (default: 100 to 120, shrinking each round)")
	practice := flag.Bool("practice", false, "go straight to the practice job")
	flag.Parse()
	secs, err := parseLimit(*limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	g := NewGame(*seed)
	g.Limit = secs
	if *practice {
		g.Practise()
	}
	if err := play(g); err != nil {
		fmt.Fprintln(os.Stderr, "funz-stuff-hackerz:", err)
		os.Exit(1)
	}
}

func run(s tcell.Screen, g *Game) {
	events, quit := make(chan tcell.Event, 64), make(chan struct{})
	defer close(quit)
	go s.ChannelEvents(events, quit)
	ticker := time.NewTicker(frame)
	defer ticker.Stop()
	last, pressed := time.Now(), false
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return
			}
			switch ev := ev.(type) {
			case *tcell.EventResize:
				s.Sync()
			case *tcell.EventKey:
				if handleKey(g, ev) {
					return
				}
			case *tcell.EventMouse:
				down := ev.Buttons()&tcell.Button1 != 0
				if down && !pressed && g.Mode == Playing {
					x, y := ev.Position()
					click(g, layout(s.Size()), x, y)
				}
				pressed = down
			}
			draw(s, g) // straight away, so typing feels instant
		case now := <-ticker.C:
			g.Tick(min(now.Sub(last).Seconds(), 0.25))
			last = now
			draw(s, g)
		}
	}
}

func click(g *Game, l Layout, x, y int) {
	if thing := l.ThingAt(x, y); g.View == nowhere && thing != nowhere {
		g.Inspect(thing)
	} else {
		g.Gaze, g.View = nowhere, nowhere
	}
}

func handleKey(g *Game, ev *tcell.EventKey) (quit bool) {
	if g.Mode != Playing {
		switch {
		case ev.Key() == tcell.KeyEscape, ev.Key() == tcell.KeyCtrlC:
			return true
		case ev.Key() == tcell.KeyEnter && g.Mode != Lost && g.Mode != Won, ev.Key() == tcell.KeyRune && ev.Rune() == ' ':
			g.Continue()
		case ev.Rune() == 'p', ev.Rune() == 'P':
			g.Practise()
		}
		return false
	}
	switch ev.Key() {
	case tcell.KeyCtrlC:
		return g.Interrupt()
	case tcell.KeyCtrlD:
		if g.Input == "" && g.Conn != nil && g.Asking == nil && g.Crack == nil {
			g.Gaze, g.View, g.Input = nowhere, nowhere, "exit"
			g.Enter()
		}
	case tcell.KeyCtrlL:
		g.Lines = nil
	case tcell.KeyCtrlU:
		g.Input = ""
	case tcell.KeyCtrlW:
		g.EraseWord()
	case tcell.KeyEscape:
		g.Gaze, g.View = nowhere, nowhere
	case tcell.KeyLeft:
		g.Look(-1)
	case tcell.KeyRight:
		g.Look(1)
	case tcell.KeyUp:
		g.Recall(-1)
	case tcell.KeyDown:
		g.Recall(1)
	case tcell.KeyTab:
		g.Complete()
	case tcell.KeyEnter:
		g.Enter()
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		g.Backspace()
	case tcell.KeyRune:
		g.Type(ev.Rune())
	}
	return false
}
