package snake

import (
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// A 30×20 screen centres the 12×12 board: the box spans columns 8-21 and
// rows 3-16, the HUD is row 2 and logical (col, row) is screen (9+col, 4+row).
func TestDrawCentresTheBoardInTheCommonFrame(t *testing.T) {
	screen := render.NewBufferScreen(30, 20)
	Draw(screen, 3, []Position{{X: 11, Y: 11}}, []Position{{X: 0, Y: 0}})

	rows, colors := screen.Rows(), screen.Colors()
	for _, c := range []struct {
		x, y int
		want rune
	}{{8, 3, '┌'}, {21, 3, '┐'}, {8, 16, '└'}, {21, 16, '┘'}, {21, 15, '│'}, {9, 3, '─'}} {
		if got := rows[c.y][c.x]; got != c.want {
			t.Errorf("(%d,%d) = %q, want %q", c.x, c.y, got, c.want)
		}
	}
	if got := string(rows[2][9:17]); got != "Score: 3" {
		t.Errorf("HUD = %q, want %q", got, "Score: 3")
	}
	if rows[15][20] != '█' || colors[15][20] != render.ColorGreen {
		t.Errorf("body at (20,15) = %q %v, want green █", rows[15][20], colors[15][20])
	}
	if rows[4][9] != '•' || colors[4][9] != render.ColorRed {
		t.Errorf("food at (9,4) = %q %v, want red •", rows[4][9], colors[4][9])
	}
}
