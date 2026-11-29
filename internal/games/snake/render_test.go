package snake

import (
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// A 30×20 screen centres the 12×12 board: the box spans columns 8-21 and
// rows 4-17, the HUD is row 2 above a blank row and logical (col, row) is
// screen (9+col, 5+row).
func TestDrawCentresTheBoardInTheCommonFrame(t *testing.T) {
	screen := render.NewBufferScreen(30, 20)
	Draw(screen, 3, []Position{{X: 11, Y: 11}}, []Position{{X: 0, Y: 0}}, nil)

	rows, colors := screen.Rows(), screen.Colors()
	for _, c := range []struct {
		x, y int
		want rune
	}{{8, 4, '┌'}, {21, 4, '┐'}, {8, 17, '└'}, {21, 17, '┘'}, {21, 16, '│'}, {9, 4, '─'}} {
		if got := rows[c.y][c.x]; got != c.want {
			t.Errorf("(%d,%d) = %q, want %q", c.x, c.y, got, c.want)
		}
	}
	if got := string(rows[2][9:17]); got != "Score: 3" {
		t.Errorf("HUD = %q, want %q", got, "Score: 3")
	}
	if rows[16][20] != '█' || colors[16][20] != render.ColorGreen {
		t.Errorf("body at (20,16) = %q %v, want green █", rows[16][20], colors[16][20])
	}
	if rows[5][9] != '•' || colors[5][9] != render.ColorRed {
		t.Errorf("food at (9,5) = %q %v, want red •", rows[5][9], colors[5][9])
	}
}

func TestDrawLightsTheCrashInYellow(t *testing.T) {
	screen := render.NewBufferScreen(30, 20)
	Draw(screen, 0, []Position{{X: 1, Y: 0}, {X: 0, Y: 0}}, nil, []Position{{X: 1, Y: 0}, {X: 0, Y: 0}})
	colors := screen.Colors()
	for _, x := range []int{9, 10} {
		if colors[5][x] != render.ColorYellow {
			t.Errorf("crash cell (%d,5) = %v, want yellow", x, colors[5][x])
		}
	}
}
