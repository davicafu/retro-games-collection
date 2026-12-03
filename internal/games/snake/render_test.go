package snake

import (
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// A 30×20 screen centres the 12×12 board, each cell two columns wide so it
// is square: the box spans columns 2-27 and rows 4-17, the HUD is row 2
// above a blank row and logical (col, row) is screen (3+2*col, 5+row).
func TestDrawCentresTheBoardInTheCommonFrame(t *testing.T) {
	screen := render.NewBufferScreen(30, 20)
	Draw(screen, 3, []Position{{X: 11, Y: 11}}, []Position{{X: 0, Y: 0}}, nil)

	rows, colors := screen.Rows(), screen.Colors()
	for _, c := range []struct {
		x, y int
		want rune
	}{{2, 4, '┌'}, {27, 4, '┐'}, {2, 17, '└'}, {27, 17, '┘'}, {27, 16, '│'}, {3, 4, '─'}} {
		if got := rows[c.y][c.x]; got != c.want {
			t.Errorf("(%d,%d) = %q, want %q", c.x, c.y, got, c.want)
		}
	}
	if got := string(rows[2][3:11]); got != "Score: 3" {
		t.Errorf("HUD = %q, want %q", got, "Score: 3")
	}
	for _, x := range []int{25, 26} {
		if rows[16][x] != '█' || colors[16][x] != render.ColorGreen {
			t.Errorf("body at (%d,16) = %q %v, want green █", x, rows[16][x], colors[16][x])
		}
	}
	if rows[5][3] != '•' || colors[5][3] != render.ColorRed {
		t.Errorf("food at (3,5) = %q %v, want red •", rows[5][3], colors[5][3])
	}
}

func TestDrawLightsTheCrashInYellow(t *testing.T) {
	screen := render.NewBufferScreen(30, 20)
	Draw(screen, 0, []Position{{X: 1, Y: 0}, {X: 0, Y: 0}}, nil, []Position{{X: 1, Y: 0}, {X: 0, Y: 0}})
	colors := screen.Colors()
	for _, x := range []int{3, 4, 5, 6} {
		if colors[5][x] != render.ColorYellow {
			t.Errorf("crash cell (%d,5) = %v, want yellow", x, colors[5][x])
		}
	}
}
