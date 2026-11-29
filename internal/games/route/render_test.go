package route

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// cellAt returns the three characters and colours cell c is drawn with.
func cellAt(screen *render.BufferScreen, c grid.Point) (string, []render.Color) {
	f := render.CenterFrame(screen, PlayCols, Rows)
	x, y := f.Cell(3*c.X, c.Y)
	return string(screen.Rows()[y][x : x+3]), screen.Colors()[y][x : x+3]
}

func TestTheGameFitsAPhoneHeldUpright(t *testing.T) {
	if w := PlayCols + 2; w > 38 {
		t.Fatalf("the frame is %d columns wide, want at most 38", w)
	}
	if h := Rows + 4; h > 24 {
		t.Fatalf("the frame is %d rows high, want at most 24", h)
	}
}

func TestCablesAreDrawnWithBoxCharactersThreeColumnsWide(t *testing.T) {
	g := emptyGame(grid.Point{X: 0, Y: 0}, East)
	want := map[Piece]string{
		Horizontal: "═══", Vertical: " ║ ", NorthEast: " ╚═", NorthWest: "═╝ ",
		SouthEast: " ╔═", SouthWest: "═╗ ", Cross: "═╬═",
	}
	x := 1
	for p := range want {
		lay(g, grid.Point{X: x, Y: 2}, p)
		x++
	}
	screen := render.NewBufferScreen(80, 24)
	Draw(screen, g)
	for x := 1; x < len(want)+1; x++ {
		c := grid.Point{X: x, Y: 2}
		if got, _ := cellAt(screen, c); got != want[g.Piece(c)] {
			t.Errorf("%v drawn %q, want %q", g.Piece(c), got, want[g.Piece(c)])
		}
	}
	if got, _ := cellAt(screen, grid.Point{X: 5, Y: 5}); got != " · " {
		t.Errorf("an empty cell drawn %q", got)
	}
	if _, colors := cellAt(screen, g.Cursor()); colors[1] != colorCursor {
		t.Errorf("the cursor cell drawn in %v, want the cursor colour", colors)
	}
	g.cursor = grid.Point{X: 5, Y: 5}
	Draw(screen, g)
	if got, colors := cellAt(screen, g.Cursor()); got != "[ ]" || colors[0] != colorCursor {
		t.Errorf("the cursor on an empty cell drawn %q in %v", got, colors)
	}
}

func TestTheHUDQueueAndCountdownAreShown(t *testing.T) {
	g := emptyGame(grid.Point{X: 2, Y: 3}, East)
	g.queue = []Piece{Cross, Vertical, Horizontal, NorthEast, SouthWest}
	screen := render.NewBufferScreen(80, 24)
	Draw(screen, g)
	snap := screen.Snapshot()
	for _, want := range []string{"Level 1  Score 0  Route 0/8", "Next", "►═╬═", " ║ ", "Flow", " 20s", spriteSource[East]} {
		if !strings.Contains(snap, want) {
			t.Fatalf("screen missing %q:\n%s", want, snap)
		}
	}
	g.Step(Input{Rush: true})
	Draw(screen, g)
	if snap := screen.Snapshot(); !strings.Contains(snap, "fast") {
		t.Fatalf("a rushed stream must say so:\n%s", snap)
	}
}

func TestTheFilledPartIsColouredAsTheStreamPasses(t *testing.T) {
	g := emptyGame(grid.Point{X: 2, Y: 3}, East)
	c := grid.Point{X: 3, Y: 3}
	lay(g, c, Horizontal)
	g.cursor = grid.Point{}
	flow(g, 0) // the stream just entered the cable from the west
	screen := render.NewBufferScreen(80, 24)
	g.progress = FlowTicks(1) / 2
	Draw(screen, g)
	if _, colors := cellAt(screen, c); colors[0] != colorStream || colors[1] != colorStream || colors[2] == colorStream {
		t.Fatalf("half-filled cable coloured %v, want its west two thirds in the stream colour", colors)
	}
	g.progress = 0
	Draw(screen, g)
	if _, colors := cellAt(screen, c); colors[0] != colorStream || colors[1] == colorStream {
		t.Fatalf("a cable the stream just entered coloured %v, want only its west end", colors)
	}
}

func TestALeakIsDrawnInTheHazardColour(t *testing.T) {
	g := emptyGame(grid.Point{X: 2, Y: 3}, East)
	g.cursor = grid.Point{}
	flow(g, 0)
	screen := render.NewBufferScreen(80, 24)
	Draw(screen, g)
	if got, colors := cellAt(screen, grid.Point{X: 3, Y: 3}); got != string(glyphLeak)+string(glyphLeak)+string(glyphLeak) || colors[1] != colorHazard {
		t.Fatalf("leak drawn %q in %v", got, colors)
	}
}

func TestPassingALevelShowsABanner(t *testing.T) {
	g := emptyGame(grid.Point{X: 1, Y: 3}, East)
	for x := 2; x < Cols; x++ {
		lay(g, grid.Point{X: x, Y: 3}, Horizontal)
	}
	flow(g, Cols-2)
	screen := render.NewBufferScreen(80, 24)
	Draw(screen, g)
	if snap := screen.Snapshot(); !strings.Contains(snap, "LEVEL 1 ROUTED") {
		t.Fatalf("no banner:\n%s", snap)
	}
}
