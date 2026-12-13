// Command factoryhack is a small roguelike dungeon crawler for the terminal.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"

	"github.com/bryanesmith/factoryhack/game"
	"github.com/gdamore/tcell/v2"
)

func main() {
	seed := flag.Uint64("seed", 0, "dungeon seed (0 picks a random one)")
	flag.Parse()
	if *seed == 0 {
		*seed = rand.Uint64()
	}
	if err := run(game.New(*seed)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(g *game.Game) error {
	s, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := s.Init(); err != nil {
		return err
	}
	defer s.Fini()

	for {
		draw(s, g)
		switch ev := s.PollEvent().(type) {
		case *tcell.EventResize:
			s.Sync()
		case *tcell.EventKey:
			if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC || ev.Rune() == 'q' {
				return nil
			}
			g.Step(actionFor(ev))
		}
	}
}

// actionFor maps arrow keys and vi keys (hjkl, plus yubn for diagonals).
func actionFor(ev *tcell.EventKey) game.Action {
	switch ev.Key() {
	case tcell.KeyUp:
		return game.MoveN
	case tcell.KeyDown:
		return game.MoveS
	case tcell.KeyLeft:
		return game.MoveW
	case tcell.KeyRight:
		return game.MoveE
	}
	switch ev.Rune() {
	case 'k':
		return game.MoveN
	case 'j':
		return game.MoveS
	case 'h':
		return game.MoveW
	case 'l':
		return game.MoveE
	case 'y':
		return game.MoveNW
	case 'u':
		return game.MoveNE
	case 'b':
		return game.MoveSW
	case 'n':
		return game.MoveSE
	case '.':
		return game.Wait
	}
	return game.None
}

// draw shows the message line, the map below it, and a status line.
func draw(s tcell.Screen, g *game.Game) {
	s.Clear()
	text(s, 0, 0, g.Message)
	m := g.Map
	for y := range m.H {
		for x := range m.W {
			if c := glyph(m, game.Point{X: x, Y: y}); c != ' ' {
				s.SetContent(x, y+1, c, nil, tcell.StyleDefault)
			}
		}
	}
	if g.Rat != nil {
		s.SetContent(g.Rat.X, g.Rat.Y+1, 'r', nil, tcell.StyleDefault)
	}
	s.SetContent(g.Player.X, g.Player.Y+1, '@', nil, tcell.StyleDefault.Bold(true))
	text(s, 0, m.H+1, fmt.Sprintf("Seed: %d  Turn: %d  Depth: %d  HP: %d  (q to quit)", g.Seed, g.Turn, g.Depth, g.HP))
	s.Show()
}

// glyph draws floor as '.', stairs as '>', walls next to floor as '#', and
// solid rock as blank.
func glyph(m *game.Map, p game.Point) rune {
	switch m.At(p) {
	case game.Floor:
		return '.'
	case game.Stairs:
		return '>'
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if m.At(game.Point{X: p.X + dx, Y: p.Y + dy}) != game.Wall {
				return '#'
			}
		}
	}
	return ' '
}

func text(s tcell.Screen, x, y int, str string) {
	for i, c := range str {
		s.SetContent(x+i, y, c, nil, tcell.StyleDefault)
	}
}
