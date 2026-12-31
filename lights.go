package main

import (
	"math"

	"github.com/gdamore/tcell/v2"
)

// Marquee lights, borrowed from funz-stuff-maze-runner.

const (
	chaseGap   = 4    // one bright bulb in every four
	chaseSpeed = 11.0 // bulbs per second
	chaseHue   = 0.15 // trips round the colour wheel per second
)

func chaseLights(s tcell.Screen, x, y, w, h int, st tcell.Style, now float64) {
	bulbs := perimeter(w, h)
	step := int(now * chaseSpeed)
	for i, b := range bulbs {
		behind := ((step-i)%chaseGap + chaseGap) % chaseGap // 0 is the bright one
		glow := [chaseGap]float64{1, 0.5, 0.25, 0.14}[behind]
		col := hue(float64(i)/float64(len(bulbs)) - now*chaseHue).mul(glow)
		s.SetContent(x+b[0], y+b[1], '●', nil, st.Foreground(rgb(col)))
	}
}

// perimeter lists bulb positions clockwise from the top left. Cells are twice
// as tall as they are wide, so bulbs use every other column but every row.
func perimeter(w, h int) (at [][2]int) {
	for x := 0; x < w; x += 2 {
		at = append(at, [2]int{x, 0})
	}
	for y := 1; y < h-1; y++ {
		at = append(at, [2]int{w - 1, y})
	}
	for x := w - 1; x >= 0; x -= 2 {
		at = append(at, [2]int{x, h - 1})
	}
	for y := h - 2; y > 0; y-- {
		at = append(at, [2]int{0, y})
	}
	return at
}

func hue(turn float64) Color {
	channel := func(shift float64) float64 {
		t := turn + shift
		t -= math.Floor(t)
		return 255 * math.Max(0, math.Min(1, math.Abs(t*6-3)-1))
	}
	return Color{channel(0), channel(2.0 / 3), channel(1.0 / 3)}
}
