package scan

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

func draw(g *Game) (*render.BufferScreen, render.Frame) {
	s := render.NewBufferScreen(80, 24)
	Draw(s, g)
	return s, render.CenterFrame(s, PlayfieldCols, PlayfieldRows)
}

// glyph is the rune and colour drawn for a sector.
func glyph(s *render.BufferScreen, f render.Frame, g *Game, c Cell) (rune, render.Color) {
	x, y := place(f, g, c)
	return s.Rows()[y][x], s.Colors()[y][x]
}

func TestTheBoardFitsAnEightyByTwentyFourScreenAndAPhone(t *testing.T) {
	for _, n := range []int{1, 5, 12} {
		g := NewGame(Config{Rand: &scripted{}})
		g.load(n)
		s, f := draw(g)
		if f.X+PlayfieldCols+2 > 80 || f.Y+PlayfieldRows+4 > 24 {
			t.Fatalf("frame %+v does not fit 80x24", f)
		}
		if PlayfieldCols+2 > 50 {
			t.Fatalf("frame is %d columns, wider than a phone held upright", PlayfieldCols+2)
		}
		for _, c := range []Cell{{0, 0}, {g.Cols() - 1, g.Rows() - 1}} {
			if r, _ := glyph(s, f, g, c); r != glyphUnscanned {
				t.Fatalf("disk %d: sector %v drawn as %q:\n%s", n, c, r, s.Snapshot())
			}
		}
	}
}

func TestSectorsAreDrawnAsScanned(t *testing.T) {
	g := newDisk()
	tap(g, firstScan)
	g.Step(Input{Tap: &Cell{0, 0}, SwitchMode: true})
	g.Step(Input{SwitchMode: true})
	s, f := draw(g)
	cases := []struct {
		cell  Cell
		r     rune
		color render.Color
	}{
		{Cell{0, 0}, glyphFlag, colorFlag},
		{Cell{8, 0}, glyphUnscanned, render.ColorDefault},
		{Cell{4, 4}, glyphUnscanned, render.ColorDefault}, // corrupted, hidden
		{Cell{4, 8}, glyphClean, render.ColorDefault},
		{Cell{8, 2}, '2', countColors[2]},
	}
	for _, c := range cases {
		if r, color := glyph(s, f, g, c.cell); r != c.r || color != c.color {
			t.Errorf("sector %v drawn %q in %v, want %q in %v", c.cell, r, color, c.r, c.color)
		}
	}
}

func TestTheCursorIsBracketedInCyan(t *testing.T) {
	g := newDisk()
	s, f := draw(g)
	x, y := place(f, g, g.Cursor())
	if s.Rows()[y][x-1] != '[' || s.Rows()[y][x+1] != ']' || s.Colors()[y][x-1] != colorPlayer {
		t.Fatalf("cursor at %v not bracketed in cyan:\n%s", g.Cursor(), s.Snapshot())
	}
}

func TestALostDiskShowsEveryCorruptedSectorInRed(t *testing.T) {
	g := newDisk()
	tap(g, firstScan)
	g.Step(Input{Tap: &Cell{3, 3}, SwitchMode: true}) // a wrong flag
	g.Step(Input{SwitchMode: true})
	tap(g, Cell{4, 4})
	s, f := draw(g)
	for _, c := range corrupted {
		if r, color := glyph(s, f, g, c); r != glyphCorrupted || color != colorHazard {
			t.Errorf("corrupted sector %v drawn %q in %v, want %q in red", c, r, color, glyphCorrupted)
		}
	}
	if r, _ := glyph(s, f, g, Cell{3, 3}); r != glyphWrongFlag {
		t.Errorf("wrong flag drawn %q, want %q", r, glyphWrongFlag)
	}
	x, y := place(f, g, Cell{4, 4})
	if s.Rows()[y][x-1] != '[' || s.Colors()[y][x-1] != colorHazard {
		t.Errorf("the scanned corrupted sector is not bracketed in red:\n%s", s.Snapshot())
	}
}

func TestTheHUDShowsTheDiskTheSectorsLeftTheTimeAndTheMode(t *testing.T) {
	g := newDisk()
	tap(g, firstScan)
	for range 65 * 60 {
		g.Step(Input{})
	}
	g.Step(Input{Tap: &Cell{0, 0}, SwitchMode: true})
	s, f := draw(g)
	hud := string(s.Rows()[f.Y])
	for _, want := range []string{"Disk 1", "Left 9", "1:05", "Score 0", "FLAG"} {
		if !strings.Contains(hud, want) {
			t.Errorf("HUD %q missing %q", hud, want)
		}
	}
	g.Step(Input{SwitchMode: true})
	s, f = draw(g)
	if hud := string(s.Rows()[f.Y]); !strings.Contains(hud, "SCAN") {
		t.Errorf("HUD %q missing SCAN", hud)
	}
}

func TestAClearedDiskIsAnnounced(t *testing.T) {
	g := newDisk()
	clearAll(g)
	s, _ := draw(g)
	if !strings.Contains(s.Snapshot(), "DISK 1 CLEAN") {
		t.Fatalf("cleared disk not announced:\n%s", s.Snapshot())
	}
}
