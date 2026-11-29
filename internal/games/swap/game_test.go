package swap

import (
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// script is a Rand that hands out its values in order, round and round.
type script struct {
	values []int
	i      int
}

func (s *script) Intn(n int) int {
	v := s.values[s.i%len(s.values)] % n
	s.i++
	return v
}

func pt(x, y int) grid.Point { return grid.Point{X: x, Y: y} }

// base holds no line and no swap that makes one: every row runs a..f and
// each row starts two kinds on from the one above.
var base = []string{
	"abcdefab",
	"cdefabcd",
	"efabcdef",
	"abcdefab",
	"cdefabcd",
	"efabcdef",
	"abcdefab",
	"cdefabcd",
}

// newTestGame deals the given rows, a letter per token from 'a' (kind 0),
// and refills from rng alone.
func newTestGame(rng Rand, rows ...string) *Game {
	g := NewGame(Config{Rand: rand.New(rand.NewSource(1))})
	g.rng = rng
	for y, row := range rows {
		for x, c := range row {
			g.board[y][x] = Kind(c - 'a')
		}
	}
	return g
}

// withRows is base with the given rows replaced, keyed by row index.
func withRows(rows map[int]string) []string {
	out := append([]string(nil), base...)
	for y, row := range rows {
		out[y] = row
	}
	return out
}

func steps(g *Game, n int) {
	for range n {
		g.Step(Input{})
	}
}

// settle steps g until its cascade ends, failing after a generous bound.
func settle(t *testing.T, g *Game) {
	t.Helper()
	for range 10 * 60 {
		if !g.Busy() {
			return
		}
		g.Step(Input{})
	}
	t.Fatal("the cascade never settled")
}

func TestANewBoardHoldsNoLineAndAtLeastOneSwap(t *testing.T) {
	for seed := range int64(50) {
		g := NewGame(Config{Rand: rand.New(rand.NewSource(seed))})
		if n := countLines(g); n != 0 {
			t.Fatalf("seed %d: the new board already lines up %d tokens", seed, n)
		}
		if !g.hasSwap() {
			t.Fatalf("seed %d: the new board has no swap", seed)
		}
		for y := range Rows {
			for x := range Cols {
				if k := g.Token(pt(x, y)); k < 0 || k >= Kinds {
					t.Fatalf("seed %d: token %v is %d, want a kind", seed, pt(x, y), k)
				}
			}
		}
	}
}

func countLines(g *Game) int {
	_, n := g.lines()
	return n
}

func TestArrowsMoveTheCursorWithinTheBoard(t *testing.T) {
	g := newTestGame(&script{values: []int{0}}, base...)
	if g.Cursor() != pt(0, 0) {
		t.Fatalf("cursor starts at %v, want (0,0)", g.Cursor())
	}
	g.Step(Input{Move: pt(1, 0)})
	g.Step(Input{Move: pt(0, 1)})
	if g.Cursor() != pt(1, 1) {
		t.Fatalf("cursor at %v, want (1,1)", g.Cursor())
	}
	g.Step(Input{Move: pt(0, -1)})
	g.Step(Input{Move: pt(0, -1)})
	g.Step(Input{Move: pt(-1, 0)})
	g.Step(Input{Move: pt(-1, 0)})
	if g.Cursor() != pt(0, 0) {
		t.Fatalf("cursor left the board: at %v, want (0,0)", g.Cursor())
	}
}

// swapBoard lines up three a's on the bottom row once the a at (2,6) swaps
// down with the b at (2,7); the falling b at (1,6) and (2,6) then line up
// with the b at (3,7) as a combo.
func swapBoard() []string {
	return withRows(map[int]string{
		6: "abadefab",
		7: "aabbabcd",
	})
}

func TestASwapThatLinesUpThreeStandsAndClearsThem(t *testing.T) {
	g := newTestGame(&script{values: []int{0, 1, 2}}, swapBoard()...)
	g.Step(Input{Move: pt(2, 0)})
	g.Step(Input{Move: pt(0, 6)})
	g.Step(Input{Select: true})
	if !g.Selected() {
		t.Fatal("space did not select the token under the cursor")
	}
	g.Step(Input{Move: pt(0, 1)})
	if g.Selected() {
		t.Fatal("the token stayed selected after the swap")
	}
	if g.Cursor() != pt(2, 7) {
		t.Fatalf("cursor at %v, want it to follow the token to (2,7)", g.Cursor())
	}
	if g.Token(pt(2, 6)) != 1 || g.Token(pt(2, 7)) != 0 {
		t.Fatalf("tokens after the swap: (2,6)=%d (2,7)=%d, want 1 and 0", g.Token(pt(2, 6)), g.Token(pt(2, 7)))
	}
	for x := range 3 {
		if !g.Clearing(pt(x, 7)) {
			t.Fatalf("(%d,7) is not clearing after the swap", x)
		}
	}
	if g.Clearing(pt(3, 7)) {
		t.Fatal("(3,7) is clearing but is not in the line")
	}
	if g.Score() != 3*PointsPerToken {
		t.Fatalf("score %d, want %d for three tokens", g.Score(), 3*PointsPerToken)
	}
	if !g.Busy() {
		t.Fatal("the round is not busy while the line clears")
	}
	// The line shows for ClearTicks, then leaves holes.
	steps(g, ClearTicks-1)
	if g.Token(pt(0, 7)) != 0 {
		t.Fatal("the line went before ClearTicks")
	}
	g.Step(Input{})
	for x := range 3 {
		if g.Token(pt(x, 7)) != Empty {
			t.Fatalf("(%d,7) holds %d after the clear, want empty", x, g.Token(pt(x, 7)))
		}
	}
}

func TestASwapThatLinesUpNothingIsUndone(t *testing.T) {
	g := newTestGame(&script{values: []int{0}}, base...)
	g.Step(Input{Select: true})
	g.Step(Input{Move: pt(1, 0)})
	if g.Token(pt(0, 0)) != 0 || g.Token(pt(1, 0)) != 1 {
		t.Fatalf("tokens moved: (0,0)=%d (1,0)=%d, want 0 and 1", g.Token(pt(0, 0)), g.Token(pt(1, 0)))
	}
	if g.Selected() || g.Cursor() != pt(0, 0) || g.Busy() || g.Score() != 0 {
		t.Fatalf("after a refused swap: selected %v cursor %v busy %v score %d, want none of it",
			g.Selected(), g.Cursor(), g.Busy(), g.Score())
	}
}

func TestTokensAboveFallARowAtATimeAndNewOnesDropIn(t *testing.T) {
	// An f for the b at (3,7) keeps this test to one fall, and the a's at
	// the top right leave a swap so nothing shuffles.
	rows := swapBoard()
	rows[7] = "aabfabcd"
	rows[0], rows[1] = "abcdefaa", "cdefaacd"
	g := newTestGame(&script{values: []int{0, 1, 2}}, rows...)
	g.Step(Input{Move: pt(2, 6)})
	g.Step(Input{Select: true})
	g.Step(Input{Move: pt(0, 1)})
	steps(g, ClearTicks)
	// Each column above the holes drops a row every FallTicks.
	steps(g, FallTicks-1)
	if g.Token(pt(0, 7)) != Empty {
		t.Fatal("tokens fell before FallTicks")
	}
	g.Step(Input{})
	for x, want := range []Kind{0, 1, 1} { // what stood on row 6
		if got := g.Token(pt(x, 7)); got != want {
			t.Fatalf("(%d,7) = %d after the fall, want %d from above", x, got, want)
		}
	}
	if got := g.Token(pt(0, 1)); got != 0 {
		t.Fatalf("(0,1) = %d, want the 0 that was on top", got)
	}
	for x, want := range []Kind{0, 1, 2} { // dealt by the script
		if got := g.Token(pt(x, 0)); got != want {
			t.Fatalf("(%d,0) = %d, want %d dropped in", x, got, want)
		}
	}
	if g.Busy() {
		t.Fatal("the round stayed busy with the board full and no line")
	}
}

func TestLinesThatFormAfterTheFallClearAsAComboWithABonus(t *testing.T) {
	g := newTestGame(&script{values: []int{0, 1, 2}}, swapBoard()...)
	g.Step(Input{Move: pt(2, 6)})
	g.Step(Input{Select: true})
	g.Step(Input{Move: pt(0, 1)})
	steps(g, ClearTicks+FallTicks)
	for x := 1; x <= 3; x++ {
		if !g.Clearing(pt(x, 7)) {
			t.Fatalf("(%d,7) is not clearing in the combo", x)
		}
	}
	if g.Combo() != 2 {
		t.Fatalf("combo %d, want 2", g.Combo())
	}
	if want := 3*PointsPerToken + 2*3*PointsPerToken; g.Score() != want {
		t.Fatalf("score %d, want %d: the second line scores double", g.Score(), want)
	}
	settle(t, g)
	if g.Combo() != 0 || g.BestCombo() < 2 {
		t.Fatalf("after the cascade: combo %d best %d, want 0 and at least 2", g.Combo(), g.BestCombo())
	}
}

func TestSwapsWaitForTheCascadeToSettle(t *testing.T) {
	g := newTestGame(&script{values: []int{0, 1, 2}}, swapBoard()...)
	g.Step(Input{Move: pt(2, 6)})
	g.Step(Input{Select: true})
	g.Step(Input{Move: pt(0, 1)})
	before := g.Token(pt(5, 0))
	g.Step(Input{Move: pt(3, -7)}) // the cursor still moves, to (5,0)
	g.Step(Input{Select: true})
	g.Step(Input{Move: pt(1, 0)})
	if g.Token(pt(5, 0)) != before {
		t.Fatal("a swap went through while the line was clearing")
	}
	if !g.Selected() {
		t.Fatal("the selection was dropped while waiting for the cascade")
	}
}

func TestTheTimerCountsRealTimeAndMatchesExtendIt(t *testing.T) {
	if StartTime != 60*60 {
		t.Fatalf("StartTime = %d ticks, want a minute at 60 ticks a second", StartTime)
	}
	g := newTestGame(&script{values: []int{0, 1, 2}}, swapBoard()...)
	steps(g, 10)
	if g.TimeLeft() != StartTime-10 {
		t.Fatalf("time left %d after 10 ticks, want %d", g.TimeLeft(), StartTime-10)
	}
	g.Step(Input{Move: pt(2, 6)})
	g.Step(Input{Select: true})
	g.Step(Input{Move: pt(0, 1)})
	if want := StartTime - 13 + 3*TimePerToken; g.TimeLeft() != want {
		t.Fatalf("time left %d after a three-token line, want %d", g.TimeLeft(), want)
	}
	// The cascade does not stop the clock.
	steps(g, ClearTicks)
	if want := StartTime - 13 - ClearTicks + 3*TimePerToken; g.TimeLeft() != want {
		t.Fatalf("time left %d during the cascade, want %d", g.TimeLeft(), want)
	}
}

func TestTheRoundEndsWhenTimeRunsOut(t *testing.T) {
	g := newTestGame(&script{values: []int{0}}, base...)
	steps(g, StartTime-1)
	if g.Over() {
		t.Fatal("over a tick early")
	}
	g.Step(Input{})
	if !g.Over() || g.TimeLeft() != 0 {
		t.Fatalf("over %v with %d ticks left, want over at 0", g.Over(), g.TimeLeft())
	}
	g.Step(Input{Move: pt(1, 0)})
	if g.Cursor() != pt(0, 0) {
		t.Fatal("the cursor moved after the end")
	}
}

func TestTheBoardIsShuffledWhenNoSwapIsLeft(t *testing.T) {
	// base has no swap: once a cascade settles on it, a new deal follows.
	g := newTestGame(rand.New(rand.NewSource(3)), base...)
	g.phase, g.wait = falling, 1
	g.Step(Input{})
	if !g.Shuffled() {
		t.Fatal("no shuffle was announced")
	}
	if !g.hasSwap() || countLines(g) != 0 {
		t.Fatal("the shuffled board has no swap or already lines up tokens")
	}
	steps(g, ShuffleTicks)
	if g.Shuffled() {
		t.Fatal("the shuffle notice outlived ShuffleTicks")
	}
}

func TestATapSelectsATokenAndATapOnANeighbourSwapsIt(t *testing.T) {
	g := newTestGame(&script{values: []int{0, 1, 2}}, swapBoard()...)
	tap := func(p grid.Point) { g.Step(Input{Tap: &p}) }
	tap(pt(5, 3))
	if g.Cursor() != pt(5, 3) || !g.Selected() {
		t.Fatalf("tap: cursor %v selected %v, want (5,3) selected", g.Cursor(), g.Selected())
	}
	tap(pt(5, 3))
	if g.Selected() {
		t.Fatal("a second tap on the token did not drop the selection")
	}
	tap(pt(5, 3))
	tap(pt(2, 6)) // not a neighbour: selects this one instead
	if g.Cursor() != pt(2, 6) || !g.Selected() {
		t.Fatalf("tap away: cursor %v selected %v, want (2,6) selected", g.Cursor(), g.Selected())
	}
	tap(pt(2, 7))
	if g.Score() != 3*PointsPerToken || g.Selected() {
		t.Fatalf("tap on the neighbour: score %d selected %v, want the swap to clear a line", g.Score(), g.Selected())
	}
}
