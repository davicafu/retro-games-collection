package swap

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// drawn renders g on a w×24 screen and returns the screen, the frame and
// the HUD row.
func drawn(g *Game, w int) (*render.BufferScreen, render.Frame, string) {
	s := render.NewBufferScreen(w, 24)
	Draw(s, g)
	f := render.CenterFrame(s, Cols*cellWidth, Rows*cellHeight)
	return s, f, string(s.Rows()[f.Y])
}

// cellAt returns the top row of the characters drawn for board cell p and
// the colours of its bracket and its token.
func cellAt(s *render.BufferScreen, f render.Frame, p grid.Point) (string, render.Color, render.Color) {
	x, y := f.Cell(p.X*cellWidth, p.Y*cellHeight)
	row := []rune(string(s.Rows()[y]))
	return string(row[x : x+cellWidth]), s.Colors()[y][x], s.Colors()[y][x+1]
}

func TestDrawFitsAPhoneUprightAndAnEightyByTwentyFourScreen(t *testing.T) {
	g := newTestGame(&script{values: []int{0}}, base...)
	for _, w := range []int{80, 42} {
		_, f, hud := drawn(g, w)
		if f.X < 0 || f.X+f.Width+2 > w || f.Y+4+f.Height > 24 {
			t.Fatalf("frame %+v does not fit %dx24", f, w)
		}
		for _, want := range []string{"Score 0", "1:00"} {
			if !strings.Contains(hud, want) {
				t.Fatalf("HUD %q missing %q", hud, want)
			}
		}
	}
}

func TestDrawShowsTokensTheCursorTheSelectionAndClearingLines(t *testing.T) {
	g := newTestGame(&script{values: []int{0, 1, 2}}, swapBoard()...)
	s, f, _ := drawn(g, 80)
	if got, bracket, token := cellAt(s, f, pt(0, 0)); got != "["+tokenSprite(0)+"]" || bracket != colorCursor || token != tokenColor[0] {
		t.Fatalf("cursor cell = %q in %v/%v, want [%s] in cyan around the token's colour", got, bracket, token, tokenSprite(0))
	}
	if got, _, token := cellAt(s, f, pt(1, 0)); got != " "+tokenSprite(1)+" " || token != tokenColor[1] {
		t.Fatalf("cell (1,0) = %q in %v, want token 1 alone", got, token)
	}
	g.Step(Input{Tap: &grid.Point{X: 2, Y: 6}})
	s, f, _ = drawn(g, 80)
	if got, bracket, _ := cellAt(s, f, pt(2, 6)); got != "►"+tokenSprite(0)+"◄" || bracket != colorCursor {
		t.Fatalf("selected cell = %q in %v, want ►%s◄ in cyan", got, bracket, tokenSprite(0))
	}
	g.Step(Input{Move: pt(0, 1)})
	s, f, _ = drawn(g, 80)
	if got, _, token := cellAt(s, f, pt(0, 7)); got != " "+spriteClearing+" " || token != colorClearing {
		t.Fatalf("clearing cell = %q in %v, want %s in yellow", got, token, spriteClearing)
	}
}

func TestTheHUDAnnouncesCombosAndShuffles(t *testing.T) {
	g := newTestGame(&script{values: []int{0, 1, 2}}, swapBoard()...)
	g.Step(Input{Tap: &grid.Point{X: 2, Y: 6}})
	g.Step(Input{Tap: &grid.Point{X: 2, Y: 7}})
	steps(g, ClearTicks+FallTicks)
	if _, _, hud := drawn(g, 42); !strings.Contains(hud, "Combo x2") {
		t.Fatalf("HUD %q does not show the combo", hud)
	}
	g = newTestGame(&script{values: []int{0}}, base...)
	g.shuffle = 1
	if _, _, hud := drawn(g, 42); !strings.Contains(hud, "Shuffle") {
		t.Fatalf("HUD %q does not announce the shuffle", hud)
	}
}
