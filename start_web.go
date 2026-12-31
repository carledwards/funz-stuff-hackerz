//go:build js

package main

import (
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

// play runs the game in a browser. Quitting goes back to the title screen.
func play(g *Game) error {
	s := newWebScreen()
	s.listen(func(name string, down, ctrl bool) bool {
		ev := webKey(name, ctrl)
		if ev == nil {
			return false
		}
		if down {
			s.post(ev)
		}
		return true
	}, func() {})
	for {
		run(s, g)
		limit := g.Limit
		g = NewGame(time.Now().UnixNano())
		g.Limit = limit
	}
}

var webKeys = map[string]tcell.Key{
	"Enter": tcell.KeyEnter, "Tab": tcell.KeyTab, "Escape": tcell.KeyEscape,
	"Backspace": tcell.KeyBackspace2,
	"ArrowLeft": tcell.KeyLeft, "ArrowRight": tcell.KeyRight,
	"ArrowUp": tcell.KeyUp, "ArrowDown": tcell.KeyDown,
}

// webKey turns the browser's name for a key into a terminal key press, or nil
// to leave it to the browser. Only the Ctrl keys the game uses are taken.
func webKey(name string, ctrl bool) *tcell.EventKey {
	if k, ok := webKeys[name]; ok {
		return tcell.NewEventKey(k, 0, tcell.ModNone)
	}
	r := []rune(name)
	switch {
	case len(r) != 1:
		return nil
	case !ctrl:
		return tcell.NewEventKey(tcell.KeyRune, r[0], tcell.ModNone)
	case strings.Contains("cdluw", strings.ToLower(name)):
		return tcell.NewEventKey(tcell.KeyCtrlA+tcell.Key(strings.ToLower(name)[0]-'a'), 0, tcell.ModCtrl)
	}
	return nil
}
