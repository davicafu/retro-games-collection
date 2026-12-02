package firewall

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// drawn renders g on an 80x24 screen and returns the playfield rows (the
// map and the legend under it), their colours and the HUD row.
func drawn(t *testing.T, g *Game) (rows []string, colors [][]render.Color, hud string) {
	t.Helper()
	s := render.NewBufferScreen(80, 24)
	Draw(s, g)
	all, cs := s.Rows(), s.Colors()
	f := render.CenterFrame(s, 2*g.Width(), g.Height()+1)
	for row := 0; row <= g.Height(); row++ {
		x, y := f.Cell(0, row)
		rows = append(rows, string(all[y][x:x+2*g.Width()]))
		colors = append(colors, cs[y][x:x+2*g.Width()])
	}
	return rows, colors, string(all[f.Y])
}

// sprite is the two characters drawn for cell (x, y) and their colour.
func sprite(rows []string, colors [][]render.Color, x, y int) (string, render.Color) {
	return string([]rune(rows[y])[2*x : 2*x+2]), colors[y][2*x]
}

func TestDrawTheMapTwoCharactersPerCell(t *testing.T) {
	g := newTestGame(corridor)
	g.credits = 100
	build(g, pt(8, 2), Scanner) // out of reach: at rest
	build(g, pt(9, 0), Throttle)
	g.Step(Input{Call: true})
	g.packets[0].HP = 100
	steps(g, 40, Input{}) // the first probe on (1,1), the second just in
	build(g, pt(2, 0), Filter)
	g.Step(Input{Cursor: &grid.Point{}})
	rows, colors, _ := drawn(t, g)
	for _, c := range []struct {
		x, y  int
		want  string
		color render.Color
	}{
		{0, 0, spriteCursor, colorCursor},
		{5, 1, spritePath, colorPath},
		{9, 1, spriteServer, colorServer},
		{2, 0, spriteFilter, colorFiring},
		{8, 2, spriteScanner, colorScanner},
		{9, 0, spriteThrottle, colorThrottle},
		{1, 1, spriteProbe, colorHit},
		{0, 1, spriteProbe, colorPacket},
	} {
		if got, color := sprite(rows, colors, c.x, c.y); got != c.want || color != c.color {
			t.Errorf("cell (%d,%d) = %q in %v, want %q in %v\n%s", c.x, c.y, got, color, c.want, c.color, strings.Join(rows, "\n"))
		}
	}
	steps(g, HitFlash, Input{})
	rows, colors, _ = drawn(t, g)
	if got, color := sprite(rows, colors, 2, 0); got != spriteFilter || color != colorFilter {
		t.Errorf("a filter at rest = %q in %v, want %q in %v", got, color, spriteFilter, colorFilter)
	}
}

func TestTheEntryAndTheCursorOnADefenceAreMarked(t *testing.T) {
	g := newTestGame(corridor)
	build(g, pt(4, 2), Filter)
	rows, colors, _ := drawn(t, g)
	if got, color := sprite(rows, colors, 0, 1); got != spriteEntry || color != colorEntry {
		t.Errorf("entry = %q in %v, want %q in %v", got, color, spriteEntry, colorEntry)
	}
	if got, color := sprite(rows, colors, 4, 2); got != spriteFilter || color != colorCursor {
		t.Errorf("cursor on a filter = %q in %v, want the filter in %v", got, color, colorCursor)
	}
}

func TestTheHUDShowsWaveIntegrityCreditsNextWaveAndScore(t *testing.T) {
	g := newTestGame(Maps[0])
	steps(g, 61, Input{})
	if _, _, hud := drawn(t, g); !strings.Contains(hud, "Wave 0  ♥20  $30  Next 9s  Score 0") {
		t.Fatalf("HUD %q", hud)
	}
	g.Step(Input{Call: true})
	if _, _, hud := drawn(t, g); !strings.Contains(hud, "Wave 1  ♥20  $45  Sending  Score 25") {
		t.Fatalf("HUD while sending %q", hud)
	}
}

func TestTheLegendUnderTheMapShowsTheKeysAndCosts(t *testing.T) {
	g := newTestGame(Maps[0])
	rows, _, _ := drawn(t, g)
	legend := strings.TrimSpace(rows[g.Height()])
	want := "1 " + spriteFilter + " $10   2 " + spriteScanner + " $30   3 " + spriteThrottle + " $20   x sell"
	if legend != want {
		t.Fatalf("legend %q, want %q", legend, want)
	}
}

func TestAFullMapFitsEightyByTwentyFour(t *testing.T) {
	for _, m := range Maps {
		g := newTestGame(m)
		f := render.CenterFrame(render.NewBufferScreen(80, 24), 2*g.Width(), g.Height()+1)
		if f.Width+2 != 42 || f.Y+f.Height+4 > 24 {
			t.Fatalf("frame %+v does not fit 80x24 in 42 columns", f)
		}
	}
}
