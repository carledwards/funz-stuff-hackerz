package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/gdamore/tcell/v2"
)

type Color struct{ R, G, B float64 }

func (c Color) mul(k float64) Color { return Color{c.R * k, c.G * k, c.B * k} }
func (c Color) mix(d Color, k float64) Color {
	return Color{c.R + (d.R-c.R)*k, c.G + (d.G-c.G)*k, c.B + (d.B-c.B)*k}
}

func rgb(c Color) tcell.Color {
	q := func(v float64) int32 { return min(255, max(0, int32(v))) }
	return tcell.NewRGBColor(q(c.R), q(c.G), q(c.B))
}

const (
	minCols, minLines = 80, 24
	maxCols, maxLines = 110, 34
	side              = 16 // columns either side of the monitor
)

var (
	colWall   = Color{58, 62, 84}
	colDesk   = Color{140, 94, 58}
	colFront  = Color{102, 66, 42}
	colBezel  = Color{186, 180, 160}
	colScreen = Color{8, 22, 18}
	colGold   = Color{255, 208, 72}
	colRed    = Color{240, 70, 60}
	colGreen  = Color{110, 240, 140}
	colPaper  = Color{246, 238, 214}
	colInk    = Color{44, 40, 52}
)

var palette = map[byte]Color{
	'R': {214, 58, 50}, 'W': {244, 240, 228}, 'g': {170, 168, 160}, 'k': {34, 34, 42}, 'b': {120, 78, 44},
	'B': {86, 54, 30}, 'S': {150, 200, 230}, 'G': {104, 160, 84}, 'o': {214, 150, 80}, 'Y': {252, 226, 96},
	'y': {214, 184, 64}, 'c': {70, 150, 200}, 'C': {50, 110, 160}, 'd': {80, 44, 24}, 'L': {120, 130, 150},
}

// Sprites are two pixels to a terminal cell vertically, one horizontally.
var sprites = [numThings][]string{
	Calendar: {
		"RRRRRRRRRRRR",
		"RRWRRRRRRWRR",
		"RRRRRRRRRRRR",
		"WWWWWWWWWWWW",
		"WgWgWgWgWgWW",
		"WWWWWWWWWWWW",
		"WgWgWRRRWgWW",
		"WWWWWRgRWWWW",
		"WgWgWRRRWgWW",
		"WWWWWWWWWWWW",
		"WgWgWgWWWWWW",
		"WWWWWWWWWWWW",
	},
	Photo: {
		"bbbbbbbbbbb",
		"bSSSSSSSSSb",
		"bSSoSSSoSSb",
		"bSSoooooSSb",
		"bSSokokoSSb",
		"bSSoooooSSb",
		"bSSSokoSSSb",
		"bGGoooooGGb",
		"bGGoooooGGb",
		"bbbbbbbbbbb",
		"..B.....B..",
	},
	Mug: {
		"cccccc..",
		"cddddc..",
		"cccccccc",
		"cWWWWc.c",
		"cccccc.c",
		"cccccccc",
		"CCCCCC..",
	},
	Phone: {
		"kkkk.....kkkk",
		"kkkkkkkkkkkkk",
		"kkkkkkkkkkkkk",
		"...LLLLLLL...",
		"..LLWLWLWLL..",
		"..LLWLWLWLL..",
		".LLLWLWLWLLL.",
		".LLLLLLLLLLL.",
	},
	Note: {
		"YYYYYYY",
		"YkkkkYY",
		"YYYYYYY",
		"YkkkYYY",
		"YYYYYYY",
		"YkkkkkY",
		"yyyyyyy",
	},
	CheatSheet: {
		"WWWWRRWWWWW",
		"WWWWWWWWWWW",
		"WkkWggggggW",
		"WWWWWWWWWWW",
		"WkkkWgggggW",
		"WWWWWWWWWWW",
		"WkkWgggggWW",
		"WWWWWWWWWWW",
		"WkkkWggggWW",
		"WWWWWWWWWWW",
		"WkkWgggggWW",
		"WWWWWWWWWWW",
	},
}

// photos are what can be inside the picture frame.
var photos = map[string][]string{
	"dog": {
		"SSSSSSSSS",
		"SSoSSSoSS",
		"SSoooooSS",
		"SSokokoSS",
		"SSoooooSS",
		"SSSokoSSS",
		"GGoooooGG",
		"GGoooooGG",
	},
	"cat": {
		"SSSSSSSSS",
		"SLSSSSSLS",
		"SLLSSSLLS",
		"SLLLLLLLS",
		"SLYkLYkLS",
		"SLLLRLLLS",
		"GGLWWWLGG",
		"GLLLLLLLG",
	},
	"parrot": {
		"SSSRRRSSS",
		"SSRRkRYYS",
		"SSRRRRYSS",
		"SCCRRRSSS",
		"SCCCRRSSS",
		"SSCCRRSSS",
		"bbbbbbbbb",
		"GGCCGGGGG",
	},
	"sandwich": {
		"WWWWWWWWW",
		"WWoooooWW",
		"WoooooooW",
		"WGGGGGGGW",
		"WRRRRRRRW",
		"WYYYYYYYW",
		"WoooooooW",
		"ggggggggg",
	},
	"team": {
		"SSSSSSSSS",
		"SoSSoSSoS",
		"SoSSoSSoS",
		"RRRRRRRRR",
		"RRRRRRRRR",
		"SRSSRSSRS",
		"kkkbbbkkk",
		"bbbbbbbbb",
	},
}

type rect struct{ x, y, w, h int }

func (r rect) has(x, y int) bool { return x >= r.x && y >= r.y && x < r.x+r.w && y < r.y+r.h }

// Layout places everything for a given scene size. Monitor and Text are in
// cells; Things are in pixels.
type Layout struct {
	W, H          int
	OX, OY        int
	Monitor, Text rect
	Desk          int // pixel row where the desk begins
	Things        [numThings]rect
}

func layout(sw, sh int) Layout {
	w, h := min(sw, maxCols), min(sh, maxLines)
	l := Layout{W: w, H: h, OX: (sw - w) / 2, OY: (sh - h) / 2, Desk: 2 * (h - 8)}
	l.Monitor = rect{side, 1, w - 2*side, h - 9}
	l.Text = rect{side + 2, 2, w - 2*side - 4, h - 11}
	at := [numThings][2]int{
		Calendar:   {2, 4},
		Photo:      {2, l.Desk - 9},
		Mug:        {11, l.Desk + 3},
		Phone:      {w - 14, l.Desk - 1},
		Note:       {w - side - 2, l.Desk - 13},
		CheatSheet: {w - 12, 4},
	}
	for i, sp := range sprites {
		if i != Drawer {
			l.Things[i] = rect{at[i][0], at[i][1], len(sp[0]), len(sp)}
		}
	}
	l.Things[Drawer] = rect{w/2 - 11, 2 * (h - 3), 22, 4}
	return l
}

// ThingAt finds what is under a mouse click, or nowhere.
func (l Layout) ThingAt(x, y int) int {
	x, y = x-l.OX, 2*(y-l.OY)
	for i, r := range l.Things {
		if r.has(x, y) || r.has(x, y+1) {
			return i
		}
	}
	return nowhere
}

type picture struct {
	w, h int
	pix  []Color
}

func (p *picture) set(x, y int, c Color) {
	if x >= 0 && y >= 0 && x < p.w && y < p.h {
		p.pix[y*p.w+x] = c
	}
}

func (p *picture) fill(r rect, c Color) {
	for y := r.y; y < r.y+r.h; y++ {
		for x := r.x; x < r.x+r.w; x++ {
			p.set(x, y, c)
		}
	}
}

func (p *picture) outline(r rect, c Color) {
	p.fill(rect{r.x - 1, r.y - 1, r.w + 2, 1}, c)
	p.fill(rect{r.x - 1, r.y + r.h, r.w + 2, 1}, c)
	p.fill(rect{r.x - 1, r.y, 1, r.h}, c)
	p.fill(rect{r.x + r.w, r.y, 1, r.h}, c)
}

func draw(s tcell.Screen, g *Game) {
	sw, sh := s.Size()
	canvas.begin(s)
	s = &canvas
	s.Clear()
	defer s.Show()
	if sw < minCols || sh < minLines {
		text(s, 0, 0, fmt.Sprintf("Need %dx%d, have %dx%d", minCols, minLines, sw, sh), tcell.StyleDefault)
		return
	}
	l := layout(sw, sh)
	drawRoom(s, l, g)
	if g.Job != nil {
		drawScreen(s, l, g)
	}
	drawBars(s, l, g)
	drawPanels(s, l, g)
}

func drawRoom(s tcell.Screen, l Layout, g *Game) {
	p := &picture{l.W, 2 * l.H, make([]Color, l.W*2*l.H)}
	p.fill(rect{0, 0, l.W, l.Desk}, colWall)
	m := rect{l.Monitor.x, 2 * l.Monitor.y, l.Monitor.w, 2 * l.Monitor.h}
	for y := 0; y < l.Desk; y++ { // the monitor lights up the wall
		for x := 0; x < l.W; x++ {
			dx := math.Max(0, math.Max(float64(m.x-x), float64(x-m.x-m.w)))
			glow := colScreen.mix(colGreen, 0.5)
			if g.Alert > 0 {
				glow = glow.mix(colRed, g.Alert/100)
			}
			p.set(x, y, colWall.mix(glow, 0.35*math.Exp(-dx/7)))
		}
	}
	for y := l.Desk; y < 2*l.H; y++ {
		for x := 0; x < l.W; x++ {
			c := colDesk
			if y >= 2*(l.H-3) {
				c = colFront
			} else if (x*3+y*17+x/9*5)%23 == 0 {
				c = c.mul(0.93)
			}
			p.set(x, y, c)
		}
	}
	p.fill(rect{l.W/2 - 7, l.Desk - 2, 14, 4}, colBezel.mul(0.7)) // stand
	p.fill(m, colBezel)
	p.fill(rect{m.x, m.y + m.h - 1, m.w, 1}, colBezel.mul(0.75))
	p.fill(rect{l.Text.x - 1, 2 * l.Text.y, l.Text.w + 2, 2 * l.Text.h}, colScreen)

	kb := rect{l.W/2 - 17, l.Desk + 3, 34, 7}
	p.fill(kb, colBezel.mul(0.8))
	for row := 0; row < 3; row++ {
		for col := 0; col < 16; col++ {
			c := colPaper
			if g.KeyFlash > 0 && (g.KeyAt*7)%48 == row*16+col {
				c = colGold
			}
			p.set(kb.x+1+col*2+row%2, kb.y+1+row*2, c)
		}
	}

	d := l.Things[Drawer]
	p.fill(d, colFront.mul(0.8))
	p.fill(rect{d.x + 8, d.y + 1, 6, 1}, colGold.mul(0.8))
	for i, sp := range sprites {
		r := l.Things[i]
		if i == Phone && g.Ringing > 0 {
			r.x += int(math.Round(math.Sin(g.Time * 50)))
		}
		for y, line := range sp {
			for x := range line {
				if c, ok := palette[line[x]]; ok {
					p.set(r.x+x, r.y+y, c)
				}
			}
		}
	}
	if g.Job != nil {
		in := l.Things[Photo]
		for y, line := range photos[g.Job.Shot] {
			for x := range line {
				p.set(in.x+1+x, in.y+1+y, palette[line[x]])
			}
		}
		if !g.Job.Marked {
			c := l.Things[Calendar]
			p.fill(rect{c.x + 5, c.y + 6, 3, 3}, palette['W'])
			p.set(c.x+6, c.y+6, palette['g'])
			p.set(c.x+6, c.y+8, palette['g'])
		}
	}
	if g.Ringing > 0 && int(g.Time*6)%2 == 0 {
		p.outline(l.Things[Phone], colRed)
	}
	if g.Mode == Playing && g.Gaze != nowhere {
		p.outline(l.Things[g.Gaze], colGold.mul(0.8+0.2*math.Sin(g.Time*8)))
	}
	for y := 0; y < l.H; y++ {
		for x := 0; x < l.W; x++ {
			st := tcell.StyleDefault.Foreground(rgb(p.pix[2*y*l.W+x])).Background(rgb(p.pix[(2*y+1)*l.W+x]))
			s.SetContent(l.OX+x, l.OY+y, '▀', nil, st)
		}
	}
}

func wrap(t string, w int) (out []string) {
	for len(t) > w {
		cut := strings.LastIndex(t[:w+1], " ")
		if cut <= 0 {
			cut = w
		}
		out = append(out, t[:cut])
		t = strings.TrimPrefix(t[cut:], " ")
	}
	return append(out, t)
}

func drawScreen(s tcell.Screen, l Layout, g *Game) {
	base := tcell.StyleDefault.Background(rgb(colScreen))
	styles := map[Kind]tcell.Style{
		Plain: base.Foreground(rgb(colGreen)),
		Echo:  base.Foreground(tcell.NewRGBColor(230, 240, 230)),
		Good:  base.Foreground(rgb(colGold)).Bold(true),
		Bad:   base.Foreground(rgb(colRed)).Bold(true),
		Dim:   base.Foreground(tcell.NewRGBColor(80, 150, 105)),
	}
	var rows []Line
	for _, ln := range g.Lines {
		for _, t := range wrap(ln.Text, l.Text.w) {
			rows = append(rows, Line{t, ln.Kind})
		}
	}
	if g.Crack != nil {
		n := int(g.CrackT / crackTime * 20)
		rows = append(rows, Line{fmt.Sprintf("cracking [%-20s]", strings.Repeat("#", n)), Bad})
	} else {
		cursor := " "
		if g.Gaze == nowhere && int(g.Time*3)%2 == 0 {
			cursor = "_"
		}
		for _, t := range wrap(g.Prompt()+g.Input+cursor, l.Text.w) {
			rows = append(rows, Line{t, Echo})
		}
	}
	rows = rows[max(0, len(rows)-l.Text.h):]
	for i, r := range rows {
		text(s, l.OX+l.Text.x, l.OY+l.Text.y+i, r.Text, styles[r.Kind])
	}
}

func drawBars(s tcell.Screen, l Layout, g *Game) {
	bar := tcell.StyleDefault.Background(tcell.NewRGBColor(16, 20, 32)).Foreground(tcell.NewRGBColor(225, 225, 215))
	fill := func(y int) { text(s, l.OX, l.OY+y, strings.Repeat(" ", l.W), bar) }
	fill(0)
	fill(l.H - 1)
	if g.Job == nil {
		return
	}
	secs := int(math.Ceil(g.Left))
	face := fmt.Sprintf("%d:%02d", secs/60, secs%60)
	if !g.Timed() {
		face = "-:--"
	}
	clock := bar.Foreground(rgb(colGold)).Bold(true)
	if g.Timed() && secs <= 15 && int(g.Time*4)%2 == 0 {
		clock = bar.Foreground(rgb(colRed)).Bold(true)
	}
	text(s, l.OX+1, l.OY, face, clock)
	text(s, l.OX+8, l.OY, "alert", bar)
	for i := 0; i < 10; i++ {
		c := Color{60, 66, 80}
		if float64(i)*10 < g.Alert {
			c = colRed
		}
		text(s, l.OX+14+i, l.OY, "■", bar.Foreground(rgb(c)))
	}
	text(s, l.OX+27, l.OY, g.Job.Goal, bar)

	hint := " ← → look around    type to use the computer    TAB completes"
	switch {
	case g.Ringing > 0 && g.View == nowhere && g.Gaze != Phone:
		hint = " THE PHONE IS RINGING!   ← → to look at it, then ENTER"
	case g.View != nowhere:
		hint = " ENTER put it back    ← → look at something else"
	case g.Gaze != nowhere:
		hint = fmt.Sprintf(" looking at the %s    ENTER take a closer look", thingNames[g.Gaze])
	}
	if g.practising() {
		if g.Mode == Playing {
			text(s, l.OX+1, l.OY+l.H-1, g.Coach(), bar.Foreground(rgb(colGold)).Bold(true))
		}
		return
	}
	text(s, l.OX, l.OY+l.H-1, hint, bar)
	score := fmt.Sprintf("score %d ", g.Score)
	text(s, l.OX+l.W-len(score), l.OY+l.H-1, score, bar)
}

func drawPanels(s tcell.Screen, l Layout, g *Game) {
	dark := tcell.StyleDefault.Background(tcell.NewRGBColor(16, 20, 32)).Foreground(tcell.NewRGBColor(235, 235, 225))
	cx := l.OX + l.W/2
	lit := func(lines ...string) {
		w, h := widest(lines)+6, len(lines)+4
		for w%2 == 0 || len(perimeter(w, h))%chaseGap != 0 {
			w++
		}
		y := l.OY + max(1, (l.H-8-h)/2)
		box(s, cx-w/2, y, w, h, dark)
		for i, t := range lines {
			st := dark
			if i == 0 {
				st = dark.Foreground(rgb(colGold)).Bold(true)
			}
			text(s, cx-w/2+(w-len([]rune(t)))/2, y+2+i, t, st)
		}
		chaseLights(s, cx-w/2, y, w, h, dark, g.Time)
	}
	switch g.Mode {
	case Title:
		lit("H A C K E R Z", "",
			"One desk. One computer. Not much time.", "",
			"The clues are on the screen",
			"and all around it.", "",
			"press SPACE to start", "",
			"P practice, no clock    ESC quit")
	case Brief:
		name, begin := fmt.Sprintf("JOB %d: %s", g.Level+1, g.Job.Title), "No clock. SPACE to begin"
		if g.practising() {
			name = g.Job.Title
		}
		if g.Timed() {
			begin = fmt.Sprintf("%.0f seconds. SPACE to start the clock", g.Job.Time)
		}
		lines := append([]string{name, ""}, g.Job.Brief...)
		lit(append(lines, "", begin)...)
	case Won:
		lines := append([]string{"JOB DONE!", ""}, g.Gain...)
		if g.practising() {
			lit(append(lines, "", "SPACE for your first real job")...)
			return
		}
		lit(append(lines, "", fmt.Sprintf("score %d", g.Score), "", "SPACE for the next job")...)
	case Lost:
		lit(g.Why, "", g.answer(), "",
			fmt.Sprintf("jobs done %d    score %d    best %d", g.Level, g.Score, g.Best), "",
			"SPACE try again    P practice    ESC quit")
	case Playing:
		if g.View == nowhere {
			return
		}
		paper := tcell.StyleDefault.Background(rgb(colPaper)).Foreground(rgb(colInk))
		w, h := max(30, widest(g.Text)+6), len(g.Text)+4
		x, y := cx-w/2, l.OY+max(1, (l.H-8-h)/2)
		box(s, x, y, w, h, paper)
		text(s, x+2, y, strings.ToUpper(thingNames[g.View]), paper.Foreground(tcell.NewRGBColor(170, 90, 50)).Bold(true))
		for i, t := range g.Text {
			text(s, x+3, y+2+i, t, paper)
		}
	}
}

func widest(lines []string) (w int) {
	for _, t := range lines {
		w = max(w, len([]rune(t)))
	}
	return w
}

func box(s tcell.Screen, x, y, w, h int, st tcell.Style) {
	for i := 0; i < h; i++ {
		text(s, x, y+i, strings.Repeat(" ", w), st)
	}
}

func text(s tcell.Screen, x, y int, str string, st tcell.Style) {
	for _, r := range str {
		s.SetContent(x, y, r, nil, st)
		x++
	}
}
