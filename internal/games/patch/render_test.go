package patch

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/motion"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// testFrame is the frame Draw uses on the 80x24 test screen.
var testFrame = render.CenterFrame(render.NewBufferScreen(80, 24), testCols, testRows)

func draw(g *Game) *render.BufferScreen {
	s := render.NewBufferScreen(80, 24)
	Draw(s, g)
	return s
}

// cellAt is the glyph and colour drawn at a playfield cell.
func cellAt(s *render.BufferScreen, col, row int) (rune, render.Color) {
	x, y := testFrame.Cell(col, row)
	return s.Rows()[y][x], s.Colors()[y][x]
}

func TestDrawFitsOn80x24WithTheHUD(t *testing.T) {
	if testFrame.X < 0 || testFrame.Y < 0 || testFrame.X+testCols+2 > 80 || testFrame.Y+4+testRows > 24 {
		t.Fatalf("frame %+v does not fit 80x24", testFrame)
	}
	g := quietGame()
	g.score, g.spares = 1250, 1
	s := draw(g)
	hud := string(s.Rows()[testFrame.Y])
	for _, want := range []string{"Wave 1", "Score: 1250", "Patches 10 10 10", "Spares 1"} {
		if !strings.Contains(hud, want) {
			t.Fatalf("HUD %q missing %q", hud, want)
		}
	}
	if r, _ := cellAt(s, 0, testRows); r != '─' {
		t.Fatalf("box bottom border missing, got %q:\n%s", r, s.Snapshot())
	}
}

func TestDrawSitesOnTheBottomRowInTheirColours(t *testing.T) {
	g := quietGame()
	g.sites[1].Up = false
	g.sites[8].Patches = 0
	s := draw(g)
	cases := []struct {
		site  int
		glyph string
		color render.Color
	}{
		{0, spriteUplink, colorPlayer}, {2, spriteServer, colorServer},
		{1, spriteRubble, render.ColorDefault}, {8, spriteUplink, render.ColorDefault},
	}
	for _, c := range cases {
		col := g.Sites()[c.site].Col
		var got []rune
		for dx := -1; dx <= 1; dx++ {
			r, color := cellAt(s, col+dx, testRows-1)
			if color != c.color {
				t.Fatalf("site %d drawn in colour %d, want %d", c.site, color, c.color)
			}
			got = append(got, r)
		}
		if string(got) != c.glyph {
			t.Fatalf("site %d = %q, want %q", c.site, string(got), c.glyph)
		}
	}
}

func TestDrawExploitsWithRedTrailsAndHalfCellHeads(t *testing.T) {
	e := Exploit{Body: motion.Body{Pos: at(10, 6)}, From: at(10, 0)}
	e.Pos.Y -= CellH / 4 // upper half of row 6
	g := quietGame(e)
	s := draw(g)
	if r, c := cellAt(s, 10, 6); r != glyphHeadHigh || c != colorHazard {
		t.Fatalf("head = %q colour %d, want %q red", r, c, glyphHeadHigh)
	}
	for row := 0; row < 6; row++ {
		if r, c := cellAt(s, 10, row); r != glyphTrail || c != colorHazard {
			t.Fatalf("trail at row %d = %q colour %d, want %q red", row, r, c, glyphTrail)
		}
	}
	g.exploits[0].Pos.Y += CellH / 2
	if r, _ := cellAt(draw(g), 10, 6); r != glyphHeadLow {
		t.Fatalf("head in the lower half = %q, want %q", r, glyphHeadLow)
	}
}

func TestDrawPatchesBurstsAndTheCrosshair(t *testing.T) {
	g := quietGame()
	g.patches = []Patch{{Body: motion.Body{Pos: at(40, 10)}}}
	g.bursts = []Burst{{Pos: at(20, 5), Age: BurstGrowTicks}}
	g.aim = Cell{Col: 50, Row: 4}
	s := draw(g)
	if r, c := cellAt(s, 40, 10); r != glyphPatch || c != colorShot {
		t.Fatalf("patch = %q colour %d, want %q yellow", r, c, glyphPatch)
	}
	for _, cell := range []Cell{{20, 5}, {23, 5}, {17, 5}, {20, 4}, {20, 6}} {
		if r, c := cellAt(s, cell.Col, cell.Row); r == ' ' || c != colorShot {
			t.Fatalf("burst missing at %+v: %q colour %d", cell, r, c)
		}
	}
	for _, cell := range []Cell{{25, 5}, {20, 3}, {20, 7}} {
		if r, _ := cellAt(s, cell.Col, cell.Row); r != ' ' {
			t.Fatalf("burst drawn outside its radius at %+v: %q", cell, r)
		}
	}
	if r, c := cellAt(s, 50, 4); r != glyphCrosshair || c != colorPlayer {
		t.Fatalf("crosshair = %q colour %d, want %q cyan", r, c, glyphCrosshair)
	}
}

func TestDrawBannersAtTheStartAndEndOfAWave(t *testing.T) {
	g := NewGame(Config{Cols: testCols, Rows: testRows, Rand: zeroRand{}})
	if snap := draw(g).Snapshot(); !strings.Contains(snap, "WAVE 1") {
		t.Fatalf("no wave banner before the first exploit:\n%s", snap)
	}
	g = NewGame(Config{Cols: testCols, Rows: testRows, Rand: zeroRand{}, Exploits: []Exploit{}})
	g.Step(Input{})
	if snap := draw(g).Snapshot(); !strings.Contains(snap, "WAVE 1 SECURED") || !strings.Contains(snap, "BONUS 750") {
		t.Fatalf("no cleared banner with the bonus:\n%s", snap)
	}
}
