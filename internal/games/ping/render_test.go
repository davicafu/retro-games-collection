package ping

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

func drawn(g *Game) (*render.BufferScreen, render.Frame) {
	s := render.NewBufferScreen(80, 24)
	Draw(s, g)
	return s, render.CenterFrame(s, CourtWidth, CourtHeight)
}

func TestTheCourtFitsAnEightyByTwentyFourScreenUpright(t *testing.T) {
	_, f := drawn(newTestGame(false))
	if f.X < 0 || f.Y < 0 || f.X+f.Width+2 > 80 || f.Y+4+f.Height > 24 {
		t.Fatalf("frame %+v does not fit 80x24", f)
	}
	if f.Width+2 > 42 {
		t.Fatalf("frame is %d columns, more than a phone held upright", f.Width+2)
	}
}

func TestTheHUDShowsTheSetThePointsAndTheScore(t *testing.T) {
	g := newTestGame(false)
	g.pts = [2]int{3, 5}
	s, f := drawn(g)
	if hud := string(s.Rows()[f.Y]); !strings.Contains(hud, "Set 1") || !strings.Contains(hud, "3-5") || !strings.Contains(hud, "Score: 0") {
		t.Fatalf("HUD %q misses the set, the points or the score", hud)
	}
	g = newTestGame(true)
	g.pts = [2]int{2, 6}
	s, f = drawn(g)
	if hud := string(s.Rows()[f.Y]); !strings.Contains(hud, "Top 6") || !strings.Contains(hud, "2 Bottom") {
		t.Fatalf("two-player HUD %q misses the points", hud)
	}
}

func TestYourPaddleIsCyanTheRivalRedAndTheBallDrawn(t *testing.T) {
	g := newTestGame(false)
	place(g, 5, 6, 0, 0)
	s, f := drawn(g)
	bx, top := g.Paddles()
	x, y := f.Cell(bx, bottomRow)
	if s.Colors()[y][x] != render.ColorCyan || s.Rows()[y][x] != glyphBottom {
		t.Fatalf("your paddle drawn %q in colour %d", s.Rows()[y][x], s.Colors()[y][x])
	}
	x, y = f.Cell(top, topRow)
	if s.Colors()[y][x] != render.ColorRed || s.Rows()[y][x] != glyphTop {
		t.Fatalf("the rival drawn %q in colour %d", s.Rows()[y][x], s.Colors()[y][x])
	}
	x, y = f.Cell(5, 6)
	if s.Rows()[y][x] != '▄' || s.Colors()[y][x] != colorBall {
		t.Fatalf("ball cell shows %q in colour %d", s.Rows()[y][x], s.Colors()[y][x])
	}
}

// The ball glides in half-cell steps, as Breach's virus does, instead of
// jumping a whole cell.
func TestTheBallIsDrawnInTheHalfCellItIsIn(t *testing.T) {
	cases := []struct {
		name   string
		bx, by int
		want   map[int]rune // column -> glyph on row 6
	}{
		{"upper half", 5*SubCells + SubCells/2, 6*SubCells + 1, map[int]rune{4: ' ', 5: '▀', 6: ' '}},
		{"lower half", 5*SubCells + SubCells/2, 6*SubCells + SubCells - 1, map[int]rune{4: ' ', 5: '▄', 6: ' '}},
		{"left edge", 5 * SubCells, 6*SubCells + 1, map[int]rune{4: '▝', 5: '▘', 6: ' '}},
		{"right edge", 6*SubCells - 1, 6*SubCells + 1, map[int]rune{4: ' ', 5: '▝', 6: '▘'}},
		{"against the wall", 0, 6*SubCells + 1, map[int]rune{0: '▀', 1: ' '}},
	}
	for _, c := range cases {
		g := newTestGame(false)
		place(g, 0, 0, 0, 0)
		g.bx, g.by = c.bx, c.by
		s, f := drawn(g)
		for col, want := range c.want {
			x, y := f.Cell(col, 6)
			if got := s.Rows()[y][x]; got != want {
				t.Errorf("%s: column %d = %q, want %q", c.name, col, got, want)
			}
		}
	}
}
