package merge

import "testing"

// script is a Rand that answers its numbers in order, then 0.
type script struct {
	ns []int
	i  int
}

func (s *script) Intn(n int) int {
	if s.i >= len(s.ns) {
		return 0
	}
	v := s.ns[s.i] % n
	s.i++
	return v
}

func rnd(ns ...int) *script { return &script{ns: ns} }

// gameWith starts a game on board b, its new blocks drawn from ns: the
// first number picks the empty cell (row by row), the second makes a 4 when
// it is 0.
func gameWith(b Board, ns ...int) *Game { return NewGame(Config{Rand: rnd(ns...), Board: b}) }

func TestANewGameStartsWithTwoBlocks(t *testing.T) {
	g := NewGame(Config{Rand: rnd(0, 1, 0, 0)})
	n := 0
	for _, row := range g.Board() {
		for _, v := range row {
			if v != 0 {
				n++
				if v != 2 && v != 4 {
					t.Fatalf("a new block is 2 or 4, got %d", v)
				}
			}
		}
	}
	if n != 2 || g.Score() != 0 {
		t.Fatalf("want 2 blocks and score 0, got %d blocks, score %d:\n%v", n, g.Score(), g.Board())
	}
}

func TestSlidingMergesEqualBlocksOncePerMove(t *testing.T) {
	for _, c := range []struct {
		name      string
		row, want [Size]int
		score     int
	}{
		{"pair merges", [Size]int{2, 2, 0, 0}, [Size]int{4, 0, 0, 0}, 4},
		{"gap closes before merging", [Size]int{4, 0, 0, 4}, [Size]int{8, 0, 0, 0}, 8},
		{"four equal make two merges", [Size]int{2, 2, 2, 2}, [Size]int{4, 4, 0, 0}, 8},
		{"a merged block does not merge again", [Size]int{2, 2, 4, 0}, [Size]int{4, 4, 0, 0}, 4},
		{"the leading pair merges first", [Size]int{8, 8, 8, 0}, [Size]int{16, 8, 0, 0}, 16},
		{"different blocks only slide", [Size]int{0, 2, 0, 4}, [Size]int{2, 4, 0, 0}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			// The tested row is the bottom one, so the new block lands on
			// the first empty cell, above it.
			g := gameWith(Board{{}, {}, {}, c.row}, 0, 1)
			if !g.Slide(Left) {
				t.Fatalf("the move should change the grid")
			}
			got := g.Board()[3]
			if got != c.want || g.Score() != c.score {
				t.Fatalf("row %v -> %v score %d, want %v score %d", c.row, got, g.Score(), c.want, c.score)
			}
		})
	}
}

func TestEveryDirectionSlidesTowardsItsSide(t *testing.T) {
	b := Board{
		{0, 0, 0, 0},
		{0, 2, 0, 0},
		{0, 2, 0, 0},
		{0, 0, 0, 0},
	}
	for _, c := range []struct {
		dir      Dir
		row, col int
	}{
		{Up, 0, 1}, {Down, 3, 1},
	} {
		g := gameWith(b, 0)
		g.Slide(c.dir)
		if got := g.Board()[c.row][c.col]; got != 4 {
			t.Fatalf("%v: cell (%d,%d) = %d, want the merged 4:\n%v", c.dir, c.row, c.col, got, g.Board())
		}
	}
	row := Board{{0, 2, 2, 0}}
	g := gameWith(row, 0)
	g.Slide(Right)
	if got := g.Board()[0][3]; got != 4 {
		t.Fatalf("right: want the 4 at the right edge:\n%v", g.Board())
	}
}

func TestAMoveThatChangesTheGridAddsOneBlockAndOneThatDoesNotAddsNone(t *testing.T) {
	b := Board{{2, 4, 0, 0}}
	g := gameWith(b, 0, 0) // first empty cell; Intn(10)==0 -> a 4
	if g.Slide(Left) {
		t.Fatalf("a move that changes nothing reports no change")
	}
	if g.Board() != b {
		t.Fatalf("a move that changes nothing adds no block:\n%v", g.Board())
	}
	if !g.Slide(Right) {
		t.Fatalf("sliding right moves the blocks")
	}
	want := Board{{4, 0, 2, 4}}
	if g.Board() != want {
		t.Fatalf("got\n%v\nwant\n%v (a 4 on the first empty cell)", g.Board(), want)
	}
}

func TestANewBlockIsUsuallyATwo(t *testing.T) {
	g := gameWith(Board{{2}}, 0, 5)
	g.Slide(Right)
	if got := g.Board()[0]; got != [Size]int{2, 0, 0, 2} {
		t.Fatalf("row %v, want the old 2 slid right and a new 2 on the left", got)
	}
}

func TestUndoTakesBackTheLastMoveOnce(t *testing.T) {
	b := Board{{2, 2, 0, 0}, {4, 0, 0, 0}}
	g := gameWith(b, 0, 1, 0, 1)
	if g.Undo() {
		t.Fatalf("there is nothing to undo before the first move")
	}
	g.Slide(Right)
	g.Slide(Down)
	before := g.Board()
	score := g.Score()
	g.Slide(Left)
	if !g.Undo() {
		t.Fatalf("the last move can be undone")
	}
	if g.Board() != before || g.Score() != score {
		t.Fatalf("undo restores the board and score:\n%v score %d\nwant\n%v score %d", g.Board(), g.Score(), before, score)
	}
	if g.Undo() || g.Board() != before {
		t.Fatalf("only the last move can be undone, once")
	}
}

func TestNoMoveLeftEndsTheGame(t *testing.T) {
	full := Board{
		{2, 4, 2, 4},
		{4, 2, 4, 2},
		{2, 4, 2, 4},
		{4, 2, 4, 8},
	}
	if g := gameWith(full); !g.Over() {
		t.Fatalf("a full grid with no equal neighbours is over")
	}
	mergeable := full
	mergeable[3][3] = 4
	if g := gameWith(mergeable); g.Over() {
		t.Fatalf("a full grid with equal neighbours can still move")
	}
	// The last move fills the grid with no merge left.
	almost := Board{
		{2, 4, 2, 4},
		{4, 2, 4, 2},
		{2, 4, 2, 4},
		{0, 8, 16, 8},
	}
	g := gameWith(almost, 0, 1) // the new 2 lands on (3,3) after sliding left
	g.Slide(Left)
	if !g.Over() {
		t.Fatalf("filling the grid without a merge ends the game:\n%v", g.Board())
	}
}

func TestReaching2048IsAnnouncedAndPlayGoesOn(t *testing.T) {
	g := gameWith(Board{{1024, 1024}}, 0, 1)
	if g.Reached() {
		t.Fatalf("not reached yet")
	}
	g.Slide(Left)
	if !g.Reached() || !g.JustReached() || g.Largest() != Goal || g.Over() {
		t.Fatalf("reached %v just %v largest %d over %v", g.Reached(), g.JustReached(), g.Largest(), g.Over())
	}
	if !g.Slide(Down) {
		t.Fatalf("play goes on after 2048")
	}
	if !g.Reached() || g.JustReached() {
		t.Fatalf("the announcement lasts one move; the goal stays reached")
	}
}
