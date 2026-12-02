package burst

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

func TestDrawShowsTheClusterTheLauncherAndTheAimGuide(t *testing.T) {
	g := layoutGame(Red, Blue, "RY", ".GB")
	screen := render.NewBufferScreen(80, 24)
	Draw(screen, g)
	f := render.CenterFrame(screen, Width, Rows)
	at := func(col, row int) render.Cell {
		x, y := f.Cell(col, row)
		return render.Cell{Rune: screen.Rows()[y][x], Color: screen.Colors()[y][x]}
	}
	text := func(col, row, n int) string {
		var s []rune
		for i := range n {
			s = append(s, at(col+i, row).Rune)
		}
		return string(s)
	}
	// The top row starts at the wall; the second is shifted half a packet.
	if got := text(0, 0, 4); got != sprites[Red]+sprites[Yellow] {
		t.Errorf("top row %q", got)
	}
	if got := text(3, 1, 4); got != sprites[Green]+sprites[Blue] {
		t.Errorf("second row %q, want it shifted one column", got)
	}
	if at(0, 0).Color != colours[Red] || at(3, 1).Color != colours[Green] {
		t.Errorf("packets drawn in the wrong colours")
	}
	if got := text(Cols, Rows-1, 2); got != sprites[Red] {
		t.Errorf("loaded packet on the launcher %q, want %q", got, sprites[Red])
	}
	if snap := screen.Snapshot(); !strings.Contains(snap, "next "+sprites[Blue]) || !strings.Contains(snap, "Lv 1  Score: 0") {
		t.Errorf("HUD or next packet missing:\n%s", snap)
	}
	// Straight up, the guide's dots run up the launcher's column.
	for k := 1; k <= GuideDots; k++ {
		if c := at(Cols, Rows-1-k); c.Rune != glyphGuide || c.Color != colorPlayer {
			t.Errorf("guide dot %d is %q", k, c.Rune)
		}
	}
}

func TestDrawShowsTheLoweredCeiling(t *testing.T) {
	g := layoutGame(None, None, "RY......GB")
	for range ShotsPerDrop(1) {
		land(t, g)
	}
	screen := render.NewBufferScreen(80, 24)
	Draw(screen, g)
	f := render.CenterFrame(screen, Width, Rows)
	x, y := f.Cell(0, 0)
	if c := screen.Rows()[y][x]; c != glyphCeiling {
		t.Errorf("the lowered ceiling's row shows %q", c)
	}
	x, y = f.Cell(0, 1)
	if c := screen.Rows()[y][x]; c != []rune(sprites[Red])[0] {
		t.Errorf("the cluster must hang one row lower, got %q", c)
	}
}
