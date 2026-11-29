// Package merge is a sliding puzzle of memory blocks: equal blocks that
// meet merge into their sum, and the grid must never fill up.
package merge

// Size is the grid's side, in blocks.
const Size = 4

// Goal is the block whose making is announced; play may go on after it.
const Goal = 2048

// Board holds the blocks by row, then column; 0 is an empty cell.
type Board [Size][Size]int

// Dir is the way a move slides every block.
type Dir int

const (
	Up Dir = iota
	Down
	Left
	Right
)

// Rand picks where a new block appears and whether it is a 4;
// *math/rand.Rand satisfies it.
type Rand interface {
	Intn(n int) int
}

// Config starts a game. A zero Board starts a fresh grid with two blocks.
type Config struct {
	Rand  Rand
	Board Board
}

// state is what a move changes, kept whole so a move can be undone.
type state struct {
	board   Board
	score   int
	reached bool
}

// Game is one run: the grid, the score and the move that can be undone.
type Game struct {
	state
	rng  Rand
	prev *state // before the last move, until it is undone
	just bool   // the last move made the first Goal block
}

func NewGame(cfg Config) *Game {
	g := &Game{rng: cfg.Rand, state: state{board: cfg.Board}}
	if g.board == (Board{}) {
		g.spawn()
		g.spawn()
	}
	g.reached = g.Largest() >= Goal
	return g
}

func (g *Game) Board() Board { return g.board }
func (g *Game) Score() int   { return g.score }

// Reached reports that a Goal block has been made.
func (g *Game) Reached() bool { return g.reached }

// JustReached reports that the last move made the first Goal block, to
// announce it.
func (g *Game) JustReached() bool { return g.just }

// CanUndo reports that the last move can still be taken back.
func (g *Game) CanUndo() bool { return g.prev != nil }

// Largest is the biggest block on the grid.
func (g *Game) Largest() int {
	m := 0
	for _, row := range g.board {
		for _, v := range row {
			m = max(m, v)
		}
	}
	return m
}

// Slide moves every block towards d; equal blocks that meet merge into
// their sum, each block at most once a move, and the sum is scored. A move
// that changed the grid adds a new block and reports true.
func (g *Game) Slide(d Dir) bool {
	before := g.state
	for i := 0; i < Size; i++ {
		var line [Size]*int
		for j := range line {
			r, c := cellOf(d, i, j)
			line[j] = &g.board[r][c]
		}
		g.score += squash(line)
	}
	if g.board == before.board {
		return false
	}
	g.prev = &before
	g.spawn()
	g.just = !g.reached && g.Largest() >= Goal
	g.reached = g.reached || g.just
	return true
}

// cellOf is the j-th cell of line i, counted from the side d slides to.
func cellOf(d Dir, i, j int) (row, col int) {
	switch d {
	case Up:
		return j, i
	case Down:
		return Size - 1 - j, i
	case Left:
		return i, j
	default:
		return i, Size - 1 - j
	}
}

// squash packs a line towards its start, merging equal neighbours once,
// and returns the merged values' sum.
func squash(line [Size]*int) int {
	var out [Size]int
	n, score := 0, 0
	merged := false // out[n-1] is already a merge
	for _, p := range line {
		v := *p
		if v == 0 {
			continue
		}
		if n > 0 && out[n-1] == v && !merged {
			out[n-1] *= 2
			score += out[n-1]
			merged = true
			continue
		}
		out[n] = v
		n++
		merged = false
	}
	for j, p := range line {
		*p = out[j]
	}
	return score
}

// Undo takes back the last move, once.
func (g *Game) Undo() bool {
	if g.prev == nil {
		return false
	}
	g.state, g.prev, g.just = *g.prev, nil, false
	return true
}

// Over reports that no move is left: the grid is full and no two
// neighbours are equal.
func (g *Game) Over() bool {
	for r := 0; r < Size; r++ {
		for c := 0; c < Size; c++ {
			v := g.board[r][c]
			if v == 0 || (c+1 < Size && g.board[r][c+1] == v) || (r+1 < Size && g.board[r+1][c] == v) {
				return false
			}
		}
	}
	return true
}

// spawn puts a new block on a random empty cell: a 2, or one time in ten a 4.
func (g *Game) spawn() {
	var empty [][2]int
	for r := range g.board {
		for c, v := range g.board[r] {
			if v == 0 {
				empty = append(empty, [2]int{r, c})
			}
		}
	}
	if len(empty) == 0 {
		return
	}
	at := empty[g.rng.Intn(len(empty))]
	v := 2
	if g.rng.Intn(10) == 0 {
		v = 4
	}
	g.board[at[0]][at[1]] = v
}
