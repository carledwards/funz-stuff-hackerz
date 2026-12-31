//go:build !js

package main

import "github.com/gdamore/tcell/v2"

func play(g *Game) error {
	s, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := s.Init(); err != nil {
		return err
	}
	defer s.Fini()
	s.EnableMouse(tcell.MouseButtonEvents)
	run(s, g)
	return nil
}
