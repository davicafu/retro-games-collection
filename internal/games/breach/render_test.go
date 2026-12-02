package breach

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// The virus's glyphs, as render.HalfBlock draws it.
const (
	glyphVirusHigh      = '▀'
	glyphVirusLow       = '▄'
	glyphVirusHighLeft  = '▘'
	glyphVirusHighRight = '▝'
	glyphVirusLowLeft   = '▖'
	glyphVirusLowRight  = '▗'
)

func drawRows(g *Game) [][]rune {
	screen := render.NewBufferScreen(80, 24)
	Draw(screen, g)
	return screen.Rows()
}

// testFrame is the frame Draw uses on the 80x24 test screen for the test playfield.
var testFrame = render.CenterFrame(render.NewBufferScreen(80, 24), testWidth, testHeight)

func cellAt(rows [][]rune, col, row int) rune {
	sx, sy := testFrame.Cell(col, row)
	return rows[sy][sx]
}

func hud(rows [][]rune) string { return string(rows[testFrame.Y]) }

func TestDrawHUDShowsLevelScoreLivesAndWide(t *testing.T) {
	// Real playfield width: the test one is too narrow for the full HUD.
	g := NewGame(Config{Width: 40, Height: testHeight, Levels: Campaign})
	g.level = 9
	g.lives = MaxLives
	g.score = 9990
	g.wideTicks = 10
	h := hud(drawRows(g))
	for _, want := range []string{"Level 10/10", "Score: 9990", strings.Repeat(string(glyphLife), MaxLives), "WIDE"} {
		if !strings.Contains(h, want) {
			t.Fatalf("HUD %q missing %q", h, want)
		}
	}
}

func TestDrawVirusAndInjector(t *testing.T) {
	g := newTestGame(farBrick)
	rows := drawRows(g)
	col, row := g.BallCell()
	if got := cellAt(rows, col, row); got != glyphVirusLow {
		t.Fatalf("riding virus cell = %q, want %q sitting on the injector", got, glyphVirusLow)
	}
	x, w := g.Paddle()
	for c := x; c < x+w; c++ {
		if got := cellAt(rows, c, paddleRow); got != glyphInjector {
			t.Fatalf("injector column %d = %q, want %q", c, got, glyphInjector)
		}
	}
	if got := cellAt(rows, x+w, paddleRow); got != ' ' {
		t.Fatalf("cell right of the injector = %q, want empty", got)
	}
}

func TestDrawBlocksShowTheirStrength(t *testing.T) {
	cases := []struct {
		brick Brick
		want  string
	}{
		{Brick{X: 0, Y: 2, HP: 3}, "▐██▌"},
		{Brick{X: 4, Y: 2, HP: 2}, "▐▓▓▌"},
		{Brick{X: 8, Y: 2, HP: 1}, "▐░░▌"},
		{Brick{X: 12, Y: 2, Solid: true}, "▐╳╳▌"},
	}
	g := newTestGame()
	for _, c := range cases {
		g.bricks = append(g.bricks, c.brick)
	}
	rows := drawRows(g)
	for _, c := range cases {
		x := c.brick.X
		got := string([]rune{cellAt(rows, x, 2), cellAt(rows, x+1, 2), cellAt(rows, x+2, 2), cellAt(rows, x+3, 2)})
		if got != c.want {
			t.Fatalf("block %+v = %q, want %q", c.brick, got, c.want)
		}
	}
}

func TestDrawBlocksAreColouredByTheHitsLeft(t *testing.T) {
	cases := []struct {
		brick Brick
		want  render.Color
	}{
		{Brick{X: 0, Y: 2, HP: 3}, render.ColorRed},
		{Brick{X: 4, Y: 2, HP: 2}, render.ColorMagenta},
		{Brick{X: 8, Y: 2, HP: 1}, render.ColorBlue},
		{Brick{X: 12, Y: 2, Solid: true}, render.ColorWhite},
	}
	g := newTestGame()
	for _, c := range cases {
		g.bricks = append(g.bricks, c.brick)
	}
	screen := render.NewBufferScreen(80, 24)
	Draw(screen, g)
	colors := screen.Colors()
	for _, c := range cases {
		for i := 0; i < BrickWidth; i++ {
			x, y := testFrame.Cell(c.brick.X+i, c.brick.Y)
			if got := colors[y][x]; got != c.want {
				t.Fatalf("block %+v cell %d colour = %d, want %d", c.brick, i, got, c.want)
			}
		}
	}
}

func TestDrawLevelBannerAndLaunchHintOnlyBeforeLaunch(t *testing.T) {
	g := NewGame(Config{Width: testWidth, Height: testHeight, Levels: Campaign})
	g.level = 2
	if snap := string(drawRowsFlat(g)); !strings.Contains(snap, "LEVEL 3") || !strings.Contains(snap, launchHint) {
		t.Fatalf("banner or launch hint missing before launch:\n%s", snap)
	}
	g.Step(Input{Launch: true})
	if snap := string(drawRowsFlat(g)); strings.Contains(snap, "LEVEL 3") || strings.Contains(snap, launchHint) {
		t.Fatalf("banner and hint must disappear once the virus is launched")
	}
}

func drawRowsFlat(g *Game) []rune {
	var out []rune
	for _, r := range drawRows(g) {
		out = append(out, r...)
		out = append(out, '\n')
	}
	return out
}

func TestDrawDrops(t *testing.T) {
	g := newTestGame(farBrick)
	g.drops = []Drop{{Col: 3, Y: 5*SubCells + SubCells/2, Kind: PowerUpWide}, {Col: 12, Y: 7*SubCells + SubCells/2, Kind: PowerUpLife}}
	rows := drawRows(g)
	if got := cellAt(rows, 3, 5); got != glyphWide {
		t.Fatalf("wide drop = %q, want %q", got, glyphWide)
	}
	if got := cellAt(rows, 12, 7); got != glyphLife {
		t.Fatalf("life drop = %q, want %q", got, glyphLife)
	}
}

// TestVirusIsDrawnInTheHalfOfTheCellItIsIn doubles the virus's vertical
// resolution on screen: terminal cells are about twice as tall as wide.
func TestVirusIsDrawnInTheHalfOfTheCellItIsIn(t *testing.T) {
	cases := []struct {
		subRow int
		want   rune
	}{
		{0, glyphVirusHigh},
		{SubCells/2 - 1, glyphVirusHigh},
		{SubCells / 2, glyphVirusLow},
		{SubCells - 1, glyphVirusLow},
	}
	for _, c := range cases {
		g := newTestGame(farBrick)
		place(g, 10, 5, 0, 0)
		g.by = 5*SubCells + c.subRow
		if got := cellAt(drawRows(g), 10, 5); got != c.want {
			t.Fatalf("sub-row %d: virus = %q, want %q", c.subRow, got, c.want)
		}
	}
}

func TestDrawCatchDropHUDAndHeldVirus(t *testing.T) {
	g := newTestGame(farBrick)
	g.drops = []Drop{{Col: 3, Y: 5*SubCells + SubCells/2, Kind: PowerUpCatch}}
	if got := cellAt(drawRows(g), 3, 5); got != glyphCatch {
		t.Fatalf("catch drop = %q, want %q", got, glyphCatch)
	}

	wide := NewGame(Config{Width: 40, Height: testHeight, Levels: Campaign})
	wide.catching = true
	if h := hud(drawRows(wide)); !strings.Contains(h, "CATCH") {
		t.Fatalf("HUD %q missing CATCH while a Catch waits", h)
	}

	wide.catching, wide.holding = false, true
	snap := string(drawRowsFlat(wide))
	if strings.Contains(snap, "LEVEL 1") || !strings.Contains(snap, launchHint) {
		t.Fatalf("a held virus shows the launch hint without the level banner:\n%s", snap)
	}
}

// TestVirusIsDrawnInTheHalfColumnItIsIn doubles the virus's horizontal
// resolution too: near a cell's edge it is drawn across two cells, half in
// each, unless the other cell is a wall or a block.
func TestVirusIsDrawnInTheHalfColumnItIsIn(t *testing.T) {
	cases := []struct {
		name      string
		col, subX int
		bricks    []Brick
		want      map[int]rune // column -> glyph on the virus's row
	}{
		{"centred", 10, SubCells / 2, nil, map[int]rune{9: ' ', 10: glyphVirusHigh, 11: ' '}},
		{"left edge", 10, SubCells/4 - 1, nil, map[int]rune{9: glyphVirusHighRight, 10: glyphVirusHighLeft, 11: ' '}},
		{"right edge", 10, 3 * SubCells / 4, nil, map[int]rune{9: ' ', 10: glyphVirusHighRight, 11: glyphVirusHighLeft}},
		{"against the wall", 0, 0, nil, map[int]rune{0: glyphVirusHigh, 1: ' '}},
		{"against a block", 10, SubCells - 1, []Brick{{X: 11, Y: 5, HP: 1}}, map[int]rune{10: glyphVirusHigh, 11: glyphBlockL}},
	}
	for _, c := range cases {
		g := newTestGame(append([]Brick{farBrick}, c.bricks...)...)
		place(g, c.col, 5, 0, 0)
		g.bx = c.col*SubCells + c.subX
		g.by = 5*SubCells + 1 // upper half
		rows := drawRows(g)
		for col, want := range c.want {
			if got := cellAt(rows, col, 5); got != want {
				t.Errorf("%s: column %d = %q, want %q", c.name, col, got, want)
			}
		}
	}

	g := newTestGame(farBrick)
	place(g, 10, 5, 0, 0)
	g.bx, g.by = 10*SubCells, 5*SubCells+SubCells-1 // lower half, left edge
	rows := drawRows(g)
	if got := string([]rune{cellAt(rows, 9, 5), cellAt(rows, 10, 5)}); got != string([]rune{glyphVirusLowRight, glyphVirusLowLeft}) {
		t.Errorf("lower half across two cells = %q, want %q", got, string([]rune{glyphVirusLowRight, glyphVirusLowLeft}))
	}
}
