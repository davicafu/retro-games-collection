package root

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// drawn renders g on an 80×24 screen and returns the glyph and colour of
// the playfield cell at p.
func drawn(g *Game) (*render.BufferScreen, func(p grid.Point) (rune, render.Color)) {
	screen := render.NewBufferScreen(80, 24)
	f := Draw(screen, g)
	return screen, func(p grid.Point) (rune, render.Color) {
		x, y := f.Cell(p.X, p.Y)
		return screen.Rows()[y][x], screen.Colors()[y][x]
	}
}

func TestTheHUDShowsLevelHealthKitsAndScoreWithTheMessageBelow(t *testing.T) {
	g := gameFrom("#@d..#")
	g.kits, g.score = 2, 340
	g.Move(right)
	screen, _ := drawn(g)
	rows := screen.Rows()
	f := render.CenterFrame(screen, Cols, Rows)
	if hud := string(rows[f.Y]); !strings.Contains(hud, "Lvl 1  HP 18/20  Kits 2  Score 340") {
		t.Fatalf("HUD row %q", hud)
	}
	if msg := string(rows[f.Y+1]); !strings.Contains(msg, "You hit the daemon. A daemon hits you") {
		t.Fatalf("message row %q", msg)
	}
}

func TestYouAreCyanMonstersRedAndKitsYellow(t *testing.T) {
	g := gameFrom("#@.w.+#")
	_, cell := drawn(g)
	for _, c := range []struct {
		p     grid.Point
		glyph rune
		color render.Color
	}{
		{grid.Point{X: 1, Y: 0}, '@', render.ColorCyan},
		{grid.Point{X: 3, Y: 0}, 'w', render.ColorRed},
		{grid.Point{X: 5, Y: 0}, '+', render.ColorYellow},
		{grid.Point{X: 2, Y: 0}, '.', render.ColorDefault},
		{grid.Point{X: 0, Y: 0}, '#', render.ColorWhite},
	} {
		if r, col := cell(c.p); r != c.glyph || col != c.color {
			t.Errorf("%v drawn %q in %d, want %q in %d", c.p, r, col, c.glyph, c.color)
		}
	}
}

func TestRememberedCellsAreBlueEmptyOfMonstersAndUnseenOnesBlank(t *testing.T) {
	g := gameFrom(
		"#@........w#",
		"#########.##",
	)
	g.seen[0][10] = true // the worm's cell, seen before but out of sight now
	_, cell := drawn(g)
	if r, col := cell(grid.Point{X: 10, Y: 0}); r != '.' || col != render.ColorBlue {
		t.Fatalf("remembered cell drawn %q in %d, want a blue floor without the worm", r, col)
	}
	if r, _ := cell(grid.Point{X: 9, Y: 1}); r != ' ' {
		t.Fatalf("an unseen cell is drawn %q", r)
	}
}
