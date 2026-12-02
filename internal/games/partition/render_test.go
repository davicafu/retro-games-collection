package partition

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// drawn renders g on an 80x24 screen and returns the screen and the frame.
func drawn(g *Game) (*render.BufferScreen, render.Frame) {
	s := render.NewBufferScreen(80, 24)
	Draw(s, g)
	return s, render.CenterFrame(s, Width, Height)
}

func at(s *render.BufferScreen, f render.Frame, p grid.Point) (rune, render.Color) {
	x, y := f.Cell(p.X, p.Y)
	return s.Rows()[y][x], s.Colors()[y][x]
}

func TestTheFieldFitsAnEightyByTwentyFourScreenAndAPhoneHeldUpright(t *testing.T) {
	s, f := drawn(gameWith([]Enemy{far}))
	if f.X+f.Width+2 > 80 || f.Y+4+f.Height > 24 || f.Width+2 > 42 {
		t.Fatalf("frame %+v does not fit 80x24 and 42 columns", f)
	}
	hud := string(s.Rows()[f.Y])
	for _, want := range []string{"Score 0", "Level 1", "Lives 3", "0%/75%"} {
		if !strings.Contains(hud, want) {
			t.Errorf("HUD %q misses %q", hud, want)
		}
	}
}

func TestEachPieceIsDrawnInItsColour(t *testing.T) {
	g := gameWith([]Enemy{{Cell: pt(10, 10), Vel: pt(1, 1)}}, Enemy{Cell: pt(5, 17), Vel: pt(1, -1)})
	hold(g, Down, 6) // the line starts at (20,2)
	hold(g, grid.Point{}, 5)
	s, f := drawn(g)
	for _, c := range []struct {
		name  string
		p     grid.Point
		glyph rune
		color render.Color
	}{
		{"claimed", pt(0, 0), glyphClaimed, render.ColorBlue},
		{"open", pt(30, 10), ' ', render.ColorDefault},
		{"line", pt(20, 2), glyphLine, render.ColorCyan},
		{"player", g.Player(), glyphPlayer, render.ColorCyan},
		{"scanner", g.Scanners()[0].Cell, glyphScanner, render.ColorRed},
		{"crawler", g.Crawlers()[0].Cell, glyphCrawler, render.ColorRed},
	} {
		if glyph, color := at(s, f, c.p); glyph != c.glyph || color != c.color {
			t.Errorf("%s at %v drawn %q in %d, want %q in %d", c.name, c.p, glyph, color, c.glyph, c.color)
		}
	}
}

func TestACrashLightsThePlayerAndTheLineInYellow(t *testing.T) {
	g := gameWith([]Enemy{{Cell: pt(23, 5), Vel: pt(-1, -1)}})
	hold(g, Down, 6)
	hold(g, grid.Point{}, 12) // the scanner hits the line at tick 18
	s, f := drawn(g)
	for _, p := range []grid.Point{pt(20, 3), g.Player()} {
		if _, color := at(s, f, p); color != render.ColorYellow {
			t.Errorf("cell %v drawn in %d during the crash, want yellow", p, color)
		}
	}
}
