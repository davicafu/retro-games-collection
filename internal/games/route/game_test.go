package route

import (
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// emptyGame is a level 1 game with no cables, its source at src pouring
// towards out and the cursor on the top left cell.
func emptyGame(src, out grid.Point) *Game {
	g := NewGame(Config{Rand: rand.New(rand.NewSource(1))})
	g.cells = [Rows][Cols]Piece{}
	g.source, g.sourceOut = src, out
	g.cells[src.Y][src.X] = Source
	g.cursor = grid.Point{}
	return g
}

// lay puts p on cell c, as the player would with the cursor.
func lay(g *Game, c grid.Point, p Piece) {
	g.queue[0] = p
	g.Step(Input{Cursor: &c, Lay: true})
}

// flow steps until the stream starts and then n pieces further, each
// taking its full fill time.
func flow(g *Game, pieces int) {
	for g.Countdown() > 0 {
		g.Step(Input{})
	}
	for range (pieces + 1) * FlowTicks(g.Level()) {
		g.Step(Input{})
	}
}

func TestLevelTuning(t *testing.T) {
	if CountdownTicks(1) != 20*60 || FlowTicks(1) != 2*60 || RequiredPieces(1) != 8 {
		t.Fatalf("level 1: countdown %d, flow %d, required %d; want 20 s, 2 s a piece and 8 cables",
			CountdownTicks(1), FlowTicks(1), RequiredPieces(1))
	}
	for l := 1; l < 20; l++ {
		if CountdownTicks(l+1) > CountdownTicks(l) || FlowTicks(l+1) > FlowTicks(l) || RequiredPieces(l+1) < RequiredPieces(l) {
			t.Fatalf("level %d must be no easier than level %d", l+1, l)
		}
	}
	if CountdownTicks(99) < 10*60 || FlowTicks(99) < 45 || RequiredPieces(99) > 30 {
		t.Fatalf("late levels must stay playable: countdown %d, flow %d, required %d", CountdownTicks(99), FlowTicks(99), RequiredPieces(99))
	}
}

func TestANewGameHasASourceOffTheEdgeAndAQueueOfNextPieces(t *testing.T) {
	for seed := int64(1); seed <= 50; seed++ {
		g := NewGame(Config{Rand: rand.New(rand.NewSource(seed))})
		src, out := g.Source()
		if src.X < 1 || src.X > Cols-2 || src.Y < 1 || src.Y > Rows-2 {
			t.Fatalf("seed %d: source %+v on the edge", seed, src)
		}
		if g.Piece(src) != Source || abs(out.X)+abs(out.Y) != 1 {
			t.Fatalf("seed %d: source cell %v pouring %+v", seed, g.Piece(src), out)
		}
		if len(g.Queue()) != QueueLen || g.Countdown() != CountdownTicks(1) || g.Level() != 1 || g.Required() != 8 {
			t.Fatalf("seed %d: queue %d, countdown %d, level %d, required %d", seed, len(g.Queue()), g.Countdown(), g.Level(), g.Required())
		}
	}
}

func TestArrowsMoveTheCursorWithinTheGrid(t *testing.T) {
	g := emptyGame(grid.Point{X: 5, Y: 4}, East)
	g.Step(Input{Move: West})
	g.Step(Input{Move: North})
	if g.Cursor() != (grid.Point{}) {
		t.Fatalf("cursor left the grid: %+v", g.Cursor())
	}
	g.Step(Input{Move: East})
	g.Step(Input{Move: South})
	if g.Cursor() != (grid.Point{X: 1, Y: 1}) {
		t.Fatalf("cursor %+v, want 1,1", g.Cursor())
	}
	g.Step(Input{Cursor: &grid.Point{X: Cols, Y: 0}})
	if g.Cursor() != (grid.Point{X: 1, Y: 1}) {
		t.Fatalf("a cursor off the grid must be ignored, got %+v", g.Cursor())
	}
}

func TestLayingPutsTheNextPieceOnTheCursorAndShiftsTheQueue(t *testing.T) {
	g := emptyGame(grid.Point{X: 5, Y: 4}, East)
	q := g.Queue()
	g.Step(Input{Lay: true})
	if g.Piece(grid.Point{}) != q[0] {
		t.Fatalf("cell holds %v, want the queue's head %v", g.Piece(grid.Point{}), q[0])
	}
	if got := g.Queue(); len(got) != QueueLen || got[0] != q[1] || got[QueueLen-2] != q[QueueLen-1] {
		t.Fatalf("queue %v did not shift from %v", got, q)
	}
	if g.Score() != 0 {
		t.Fatalf("laying on an empty cell scored %d", g.Score())
	}
}

func TestLayingOverAnUnusedCableReplacesItAtACost(t *testing.T) {
	g := emptyGame(grid.Point{X: 5, Y: 4}, East)
	c := grid.Point{X: 1, Y: 1}
	lay(g, c, Horizontal)
	lay(g, c, Vertical)
	if g.Piece(c) != Vertical || g.Score() != 0 {
		t.Fatalf("cell %v score %d, want the vertical laid over it and the score floored at 0", g.Piece(c), g.Score())
	}
	g.score = 100
	lay(g, c, Cross)
	if g.Piece(c) != Cross || g.Score() != 100-PointsReplace {
		t.Fatalf("cell %v score %d, want the cross for %d points", g.Piece(c), g.Score(), PointsReplace)
	}
}

func TestTheSourceAndCablesTheStreamReachedCannotBeReplaced(t *testing.T) {
	src := grid.Point{X: 2, Y: 3}
	g := emptyGame(src, East)
	lay(g, src, Vertical)
	if g.Piece(src) != Source {
		t.Fatalf("the source was replaced by %v", g.Piece(src))
	}
	next := grid.Point{X: 3, Y: 3}
	lay(g, next, Horizontal)
	flow(g, 0) // the source is full, the stream enters the cable
	lay(g, next, Vertical)
	if g.Piece(next) != Horizontal {
		t.Fatalf("the cable the stream is in was replaced by %v", g.Piece(next))
	}
}

func TestTheStreamStartsAfterTheCountdown(t *testing.T) {
	g := emptyGame(grid.Point{X: 2, Y: 3}, East)
	for range CountdownTicks(1) - 1 {
		g.Step(Input{})
	}
	if g.Flowing() || g.Countdown() != 1 {
		t.Fatalf("flowing %v with %d ticks left, want 1 tick of countdown left", g.Flowing(), g.Countdown())
	}
	g.Step(Input{})
	if !g.Flowing() || len(g.Trail()) != 1 || g.Trail()[0].Cell != (grid.Point{X: 2, Y: 3}) {
		t.Fatalf("flowing %v trail %+v, want the stream filling the source", g.Flowing(), g.Trail())
	}
}

func TestTheStreamFollowsTheCablesAndScoresEachOne(t *testing.T) {
	g := emptyGame(grid.Point{X: 2, Y: 3}, East)
	lay(g, grid.Point{X: 3, Y: 3}, Horizontal)
	lay(g, grid.Point{X: 4, Y: 3}, SouthWest)
	lay(g, grid.Point{X: 4, Y: 4}, Vertical)
	flow(g, 2)
	trail := g.Trail()
	if len(trail) != 4 || g.Crossed() != 2 || g.Score() != 2*PointsPiece {
		t.Fatalf("trail %+v crossed %d score %d, want the stream in the vertical after crossing 2", trail, g.Crossed(), g.Score())
	}
	if last := trail[3]; last.Cell != (grid.Point{X: 4, Y: 4}) || last.In != North || last.Out != South {
		t.Fatalf("stream in %+v, want entering 4,4 from the north", last)
	}
	if g.Leaking() || g.Over() {
		t.Fatalf("no leak yet")
	}
}

func TestALeakBeforeTheRouteIsCompleteEndsTheRun(t *testing.T) {
	g := emptyGame(grid.Point{X: 2, Y: 3}, East)
	lay(g, grid.Point{X: 3, Y: 3}, Vertical) // does not take the stream from the west
	flow(g, 0)
	if !g.Leaking() || g.Over() {
		t.Fatalf("leaking %v over %v, want the leak shown before the end", g.Leaking(), g.Over())
	}
	if at, _ := g.Leak(); at != (grid.Point{X: 3, Y: 3}) {
		t.Fatalf("leak at %+v, want 3,3", at)
	}
	for range LeakTicks {
		g.Step(Input{Move: East, Lay: true})
	}
	if !g.Over() || g.Cursor() != (grid.Point{X: 3, Y: 3}) || g.Piece(grid.Point{X: 4, Y: 3}) != None {
		t.Fatalf("over %v cursor %+v; input during the leak must be ignored", g.Over(), g.Cursor())
	}
}

func TestALeakAfterTheRouteIsCompletePassesTheLevel(t *testing.T) {
	g := emptyGame(grid.Point{X: 1, Y: 3}, East)
	for x := 2; x < Cols; x++ {
		lay(g, grid.Point{X: x, Y: 3}, Horizontal)
	}
	flow(g, Cols-2)
	if !g.Leaking() || !g.Passed() || g.Crossed() != Cols-2 {
		t.Fatalf("leaking %v passed %v crossed %d, want the stream out of the right edge after 8", g.Leaking(), g.Passed(), g.Crossed())
	}
	if _, inside := g.Leak(); inside {
		t.Fatalf("the leak is off the grid")
	}
	for range BetweenTicks {
		g.Step(Input{})
	}
	if g.Over() || g.Level() != 2 || g.Crossed() != 0 || g.Countdown() != CountdownTicks(2) || len(g.Trail()) != 0 {
		t.Fatalf("over %v level %d crossed %d countdown %d, want level 2 freshly laid out", g.Over(), g.Level(), g.Crossed(), g.Countdown())
	}
	laid := 0
	for y := range Rows {
		for x := range Cols {
			if g.Piece(grid.Point{X: x, Y: y}) != None {
				laid++
			}
		}
	}
	if laid != 1 || g.Score() != (Cols-2)*PointsPiece {
		t.Fatalf("%d cells taken and score %d, want only the new source and the score kept", laid, g.Score())
	}
}

func TestTheStreamCrossesACrossTwiceForABonus(t *testing.T) {
	g := emptyGame(grid.Point{X: 1, Y: 2}, East)
	lay(g, grid.Point{X: 2, Y: 2}, Horizontal)
	lay(g, grid.Point{X: 3, Y: 2}, Cross)
	lay(g, grid.Point{X: 4, Y: 2}, SouthWest)
	lay(g, grid.Point{X: 4, Y: 3}, NorthWest)
	lay(g, grid.Point{X: 3, Y: 3}, NorthEast)
	flow(g, 6)
	if g.Crossed() != 6 || g.Score() != 6*PointsPiece+PointsCross {
		t.Fatalf("crossed %d score %d, want 6 crossings and the cross bonus", g.Crossed(), g.Score())
	}
	if at, _ := g.Leak(); !g.Leaking() || at != (grid.Point{X: 3, Y: 1}) {
		t.Fatalf("leak at %+v, want above the cross", at)
	}
}

func TestRushStartsTheStreamAndSpeedsItUp(t *testing.T) {
	g := emptyGame(grid.Point{X: 2, Y: 3}, East)
	lay(g, grid.Point{X: 3, Y: 3}, Horizontal)
	g.Step(Input{Rush: true})
	if !g.Flowing() || !g.Rushed() {
		t.Fatalf("flowing %v rushed %v, want the stream started at once", g.Flowing(), g.Rushed())
	}
	for range 2 * RushFlowTicks {
		g.Step(Input{})
	}
	if g.Crossed() != 1 {
		t.Fatalf("crossed %d, want one cable after two rushed fills", g.Crossed())
	}
}
