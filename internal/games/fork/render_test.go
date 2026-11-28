package fork

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// drawn renders g on an 80x24 screen and returns the screen, the frame and
// the HUD row.
func drawn(g *Game) (*render.BufferScreen, render.Frame, string) {
	s := render.NewBufferScreen(80, 24)
	Draw(s, g)
	f := render.CenterFrame(s, 2*(g.Width()-2), g.Height()-2)
	return s, f, string(s.Rows()[f.Y])
}

// at returns the 2 characters and the colour drawn for arena cell p.
func at(s *render.BufferScreen, f render.Frame, p grid.Point) (string, render.Color) {
	x, y := f.Cell(2*(p.X-1), p.Y-1)
	return string(s.Rows()[y][x : x+2]), s.Colors()[y][x]
}

func TestDrawFitsTheArenaOnAn80x24Screen(t *testing.T) {
	g := NewGame(Config{Rand: rand.New(rand.NewSource(1))})
	s, f, hud := drawn(g)
	if f.X < 0 || f.Y < 0 || f.X+f.Width+2 > 80 || f.Y+4+f.Height > 24 {
		t.Fatalf("frame %+v does not fit 80x24", f)
	}
	for _, want := range []string{"Level 1", "Score: 0", strings.Repeat(string(glyphLife), StartLives), "Bombs 1", "Range 2"} {
		if !strings.Contains(hud, want) {
			t.Fatalf("HUD %q missing %q", hud, want)
		}
	}
	// The arena's border is the box: the first drawn cell is inside it.
	if got, _ := at(s, f, pt(2, 2)); got != spritePillar {
		t.Fatalf("cell (2,2) = %q, want a pillar", got)
	}
}

func TestDrawShowsEveryPieceInItsColour(t *testing.T) {
	g := newTestGame(
		"##########",
		"#P=BRE.wc#",
		"#........#",
		"##########",
	)
	g.bombs = []Bomb{{Cell: pt(1, 2), Fuse: FuseTicks, Range: 1}}
	g.cells[2][3].fire = 1
	s, f, _ := drawn(g)
	cases := []struct {
		p      grid.Point
		sprite string
		color  render.Color
	}{
		{pt(1, 1), spritePlayer, render.ColorCyan},
		{pt(2, 1), spriteBlock, render.ColorDefault},
		{pt(3, 1), spriteBombUp, render.ColorYellow},
		{pt(4, 1), spriteRangeUp, render.ColorYellow},
		{pt(5, 1), spriteExit, render.ColorDefault}, // shut: daemons are left
		{pt(7, 1), spriteDaemon[KindWanderer], render.ColorRed},
		{pt(8, 1), spriteDaemon[KindChaser], render.ColorRed},
		{pt(1, 2), spriteBomb, render.ColorYellow},
		{pt(3, 2), spriteFire, render.ColorRed},
		{pt(2, 2), "  ", render.ColorDefault},
	}
	for _, c := range cases {
		if sprite, color := at(s, f, c.p); sprite != c.sprite || color != c.color {
			t.Fatalf("%v = %q colour %d, want %q colour %d", c.p, sprite, color, c.sprite, c.color)
		}
	}
	g.daemons = nil
	if s, f, _ = drawn(g); true {
		if _, color := at(s, f, pt(5, 1)); color != colorExitOpen {
			t.Fatalf("open exit colour %d, want %d", color, colorExitOpen)
		}
	}
}

func TestDrawReadyUntilTheFirstInput(t *testing.T) {
	g := NewGame(Config{Rand: rand.New(rand.NewSource(1))})
	if s, _, _ := drawn(g); !strings.Contains(s.Snapshot(), bannerReady) {
		t.Fatalf("%q missing before the first input", bannerReady)
	}
	g.Step(Input{Dir: Down})
	if s, _, _ := drawn(g); strings.Contains(s.Snapshot(), bannerReady) {
		t.Fatalf("%q still shown while playing", bannerReady)
	}
}
