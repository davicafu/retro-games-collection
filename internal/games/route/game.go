// Package route is the Pipe Mania-inspired game: lay cables on a grid so
// the data stream pouring from the source, once its countdown runs out,
// keeps flowing through them for as long as possible.
package route

import (
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// TickPeriod is the real time one Step stands for; every per-tick constant
// below is tuned to it.
const TickPeriod = time.Second / 60

const (
	// Cols and Rows are the grid's, in cells.
	Cols = 10
	Rows = 8
	// QueueLen is how many next cables are shown.
	QueueLen = 5

	PointsPiece   = 50  // each cable the stream crosses
	PointsCross   = 200 // the stream's second pass through a cross
	PointsReplace = 20  // laying over a cable the stream has not reached

	// BetweenTicks shows a passed level for 2 s before the next one;
	// LeakTicks shows a fatal leak for 1 s before the end.
	BetweenTicks = 120
	LeakTicks    = 60
	// RushFlowTicks is how long a rushed stream takes to fill a cable.
	RushFlowTicks = 6
)

// CountdownTicks is how long a level waits before the stream starts: 20 s
// on the first, 2 s less on each next, never under 10 s.
func CountdownTicks(level int) int { return max(600, 1200-120*(level-1)) }

// FlowTicks is how long the stream takes to fill one cable: 2 s on the
// first level, faster after, never under 0.75 s.
func FlowTicks(level int) int { return max(45, 120-10*(level-1)) }

// RequiredPieces is how many cables the stream must cross to pass a level.
func RequiredPieces(level int) int { return min(6+2*level, 30) }

// The sides of a cell, and the directions the stream moves in.
var (
	North = grid.Point{X: 0, Y: -1}
	East  = grid.Point{X: 1, Y: 0}
	South = grid.Point{X: 0, Y: 1}
	West  = grid.Point{X: -1, Y: 0}
)

// Piece is what fills a cell.
type Piece int

const (
	None Piece = iota
	Horizontal
	Vertical
	NorthEast // a corner joining the north and east sides
	NorthWest
	SouthEast
	SouthWest
	Cross  // both straights at once: the stream may pass each way once
	Source // where the stream pours from
)

// ends are the two sides each cable joins.
var ends = map[Piece][2]grid.Point{
	Horizontal: {West, East}, Vertical: {North, South},
	NorthEast: {North, East}, NorthWest: {North, West},
	SouthEast: {South, East}, SouthWest: {South, West},
}

// through is the side the stream leaves p by when it enters by side in; ok
// is false when p has no opening there.
func (p Piece) through(in grid.Point) (out grid.Point, ok bool) {
	if p == Cross {
		return neg(in), in != grid.Point{}
	}
	e, found := ends[p]
	switch {
	case !found:
		return grid.Point{}, false
	case e[0] == in:
		return e[1], true
	case e[1] == in:
		return e[0], true
	}
	return grid.Point{}, false
}

// Fill is the stream's pass through a cell: in by side In (the zero Point
// for the source) and out by side Out.
type Fill struct {
	Cell    grid.Point
	In, Out grid.Point
}

// Rand is the randomness the levels need; *math/rand.Rand satisfies it.
type Rand interface {
	Intn(n int) int
}

type Config struct {
	Rand Rand
}

// Input is one tick of player intent.
type Input struct {
	Move   grid.Point  // moves the cursor one cell
	Cursor *grid.Point // puts the cursor on a cell, e.g. a tapped one
	Lay    bool        // lays the next cable on the cursor's cell
	Rush   bool        // starts the stream now and fills cables fast
}

type Game struct {
	rng          Rand
	level, score int

	cells             [Rows][Cols]Piece
	source, sourceOut grid.Point
	queue             []Piece
	cursor            grid.Point

	countdown int
	rushed    bool
	// trail is every pass of the stream in order; the last is filling,
	// for progress ticks out of the fill time.
	trail    []Fill
	progress int
	crossed  int

	leak   grid.Point
	ending int // ticks left showing a leak, while leaking
	over   bool
}

func NewGame(cfg Config) *Game {
	g := &Game{rng: cfg.Rand, level: 1}
	g.layOut()
	return g
}

// layOut clears the grid for the current level: a new source off the edge,
// pouring into the grid, and a new queue.
func (g *Game) layOut() {
	g.cells = [Rows][Cols]Piece{}
	g.source = grid.Point{X: 1 + g.rng.Intn(Cols-2), Y: 1 + g.rng.Intn(Rows-2)}
	g.sourceOut = []grid.Point{North, East, South, West}[g.rng.Intn(4)]
	g.cells[g.source.Y][g.source.X] = Source
	g.queue = g.queue[:0]
	for range QueueLen {
		g.queue = append(g.queue, g.roll())
	}
	g.cursor = grid.Point{X: Cols / 2, Y: Rows / 2}
	g.countdown, g.rushed = CountdownTicks(g.level), false
	g.trail, g.progress, g.crossed, g.ending = nil, 0, 0, 0
}

// roll picks a random cable: each straight and corner twice as often as a
// cross.
func (g *Game) roll() Piece {
	n := g.rng.Intn(13)
	if n == 12 {
		return Cross
	}
	return Horizontal + Piece(n/2)
}

func (g *Game) Step(in Input) {
	if g.over {
		return
	}
	if g.ending > 0 {
		if g.ending--; g.ending == 0 {
			if !g.Passed() {
				g.over = true
				return
			}
			g.level++
			g.layOut()
		}
		return
	}
	g.cursor = clamp(add(g.cursor, in.Move))
	if in.Cursor != nil && inside(*in.Cursor) {
		g.cursor = *in.Cursor
	}
	if in.Lay {
		g.lay()
	}
	if in.Rush && !g.rushed {
		g.rushed, g.countdown = true, min(g.countdown, 1)
	}
	if g.countdown > 0 {
		if g.countdown--; g.countdown == 0 {
			g.trail = []Fill{{Cell: g.source, Out: g.sourceOut}}
		}
		return
	}
	if g.progress++; g.progress >= g.flowTicks() {
		g.advance()
	}
}

// lay puts the next cable on the cursor's cell unless the stream has
// reached it; laying over a cable costs points.
func (g *Game) lay() {
	c := g.cursor
	if g.cells[c.Y][c.X] == Source || len(g.passes(c)) > 0 {
		return
	}
	if g.cells[c.Y][c.X] != None {
		g.score = max(0, g.score-PointsReplace)
	}
	g.cells[c.Y][c.X] = g.queue[0]
	g.queue = append(g.queue[1:], g.roll())
}

// advance completes the filling cable and moves the stream into the next
// one, or makes it leak there.
func (g *Game) advance() {
	done := g.trail[len(g.trail)-1]
	if done.Cell != g.source {
		g.crossed++
		g.score += PointsPiece
		if len(g.passes(done.Cell)) == 2 {
			g.score += PointsCross
		}
	}
	// The stream never meets a way through it already filled: getting back
	// into one needs its neighbour on that way re-entered first, and so on
	// back to the source, which takes nothing in.
	next, in := add(done.Cell, done.Out), neg(done.Out)
	out, ok := grid.Point{}, false
	if inside(next) {
		out, ok = g.cells[next.Y][next.X].through(in)
	}
	if !ok {
		g.leak = next
		g.ending = LeakTicks
		if g.Passed() {
			g.ending = BetweenTicks
		}
		return
	}
	g.trail = append(g.trail, Fill{Cell: next, In: in, Out: out})
	g.progress = 0
}

func (g *Game) passes(c grid.Point) []Fill {
	var fs []Fill
	for _, f := range g.trail {
		if f.Cell == c {
			fs = append(fs, f)
		}
	}
	return fs
}

func (g *Game) flowTicks() int {
	if g.rushed {
		return RushFlowTicks
	}
	return FlowTicks(g.level)
}

func (g *Game) Level() int               { return g.level }
func (g *Game) Score() int               { return g.score }
func (g *Game) Over() bool               { return g.over }
func (g *Game) Cursor() grid.Point       { return g.cursor }
func (g *Game) Piece(c grid.Point) Piece { return g.cells[c.Y][c.X] }
func (g *Game) Queue() []Piece           { return append([]Piece(nil), g.queue...) }
func (g *Game) Countdown() int           { return g.countdown }
func (g *Game) Flowing() bool            { return g.countdown == 0 }
func (g *Game) Rushed() bool             { return g.rushed }
func (g *Game) Trail() []Fill            { return append([]Fill(nil), g.trail...) }
func (g *Game) Crossed() int             { return g.crossed }
func (g *Game) Required() int            { return RequiredPieces(g.level) }
func (g *Game) Passed() bool             { return g.crossed >= g.Required() }
func (g *Game) Leaking() bool            { return g.ending > 0 }

// Source is the source's cell and the side it pours out by.
func (g *Game) Source() (cell, out grid.Point) { return g.source, g.sourceOut }

// Leak is the cell the stream leaked into while leaking, and whether it is
// on the grid rather than off its edge.
func (g *Game) Leak() (grid.Point, bool) { return g.leak, inside(g.leak) }

// Progress is how far the filling cable is: ticks done out of its fill time.
func (g *Game) Progress() (done, of int) { return g.progress, g.flowTicks() }

func add(a, b grid.Point) grid.Point { return grid.Point{X: a.X + b.X, Y: a.Y + b.Y} }
func neg(a grid.Point) grid.Point    { return grid.Point{X: -a.X, Y: -a.Y} }

func inside(c grid.Point) bool { return c.X >= 0 && c.X < Cols && c.Y >= 0 && c.Y < Rows }

func clamp(c grid.Point) grid.Point {
	return grid.Point{X: max(0, min(c.X, Cols-1)), Y: max(0, min(c.Y, Rows-1))}
}
