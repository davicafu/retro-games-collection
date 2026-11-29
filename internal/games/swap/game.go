package swap

import (
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// TickPeriod is the real time one Step stands for; every per-tick constant
// below is tuned to it.
const TickPeriod = time.Second / 60

// Kind is a token's symbol; Empty is a hole left by a clear.
type Kind int

const Empty Kind = -1

const (
	Cols, Rows = 8, 8
	Kinds      = 6

	PointsPerToken = 10
	ClearTicks     = 15      // a line shows a quarter second before it goes
	FallTicks      = 4       // tokens fall a row every FallTicks
	StartTime      = 60 * 60 // a minute
	TimePerToken   = 20      // each cleared token adds a third of a second
	ShuffleTicks   = 90      // how long the HUD announces a shuffle
	dealAttempts   = 100     // deals tried for one with a swap
)

// Rand is what every game's module takes; *math/rand.Rand satisfies it.
type Rand interface {
	Intn(n int) int
}

type Config struct {
	Rand Rand
}

// Input is one tick's play. Move moves the cursor or, with a token
// selected, swaps it with the neighbour that way. Select picks up or drops
// the token under the cursor. Tap is a tapped cell: it selects that token,
// or swaps the selected one with it when they are neighbours.
type Input struct {
	Move   grid.Point
	Select bool
	Tap    *grid.Point
}

type phase int

const (
	idle     phase = iota
	clearing       // lines are shown before they go
	falling        // tokens fall into the holes and new ones drop in
)

// Game is a round of Swap: line up three or more tokens of a kind by
// swapping neighbours, against a clock that matches wind back.
type Game struct {
	board    [Rows][Cols]Kind
	marked   [Rows][Cols]bool
	rng      Rand
	cursor   grid.Point
	selected bool

	phase phase
	wait  int // ticks left in the phase

	score, combo, bestCombo int
	timeLeft                int
	shuffle                 int // ticks left of the shuffle notice
	over                    bool
}

func NewGame(cfg Config) *Game {
	g := &Game{rng: cfg.Rand, timeLeft: StartTime}
	g.deal()
	return g
}

func (g *Game) Token(p grid.Point) Kind { return g.board[p.Y][p.X] }
func (g *Game) Clearing(p grid.Point) bool {
	return g.phase == clearing && g.marked[p.Y][p.X]
}
func (g *Game) Cursor() grid.Point { return g.cursor }
func (g *Game) Selected() bool     { return g.selected }

// Busy reports a cascade running: swaps wait until it settles.
func (g *Game) Busy() bool     { return g.phase != idle }
func (g *Game) Score() int     { return g.score }
func (g *Game) Combo() int     { return g.combo }
func (g *Game) BestCombo() int { return g.bestCombo }
func (g *Game) TimeLeft() int  { return g.timeLeft }
func (g *Game) Over() bool     { return g.over }
func (g *Game) Shuffled() bool { return g.shuffle > 0 }

// Step advances the clock and the cascade a tick, then plays in.
func (g *Game) Step(in Input) {
	if g.over {
		return
	}
	if g.timeLeft--; g.timeLeft <= 0 {
		g.timeLeft, g.over = 0, true
		return
	}
	if g.shuffle > 0 {
		g.shuffle--
	}
	g.advance()
	g.play(in)
}

func (g *Game) advance() {
	if g.phase == idle {
		return
	}
	if g.wait--; g.wait > 0 {
		return
	}
	switch g.phase {
	case clearing:
		for y := range Rows {
			for x := range Cols {
				if g.marked[y][x] {
					g.board[y][x] = Empty
				}
			}
		}
		g.phase, g.wait = falling, FallTicks
	case falling:
		if g.fall() {
			g.wait = FallTicks
			return
		}
		g.settle()
	}
}

// fall drops every column a row into its lowest hole, a new token into its
// top, and reports holes left.
func (g *Game) fall() (holes bool) {
	for x := range Cols {
		low := -1
		for y := Rows - 1; y >= 0 && low < 0; y-- {
			if g.board[y][x] == Empty {
				low = y
			}
		}
		if low < 0 {
			continue
		}
		for y := low; y > 0; y-- {
			g.board[y][x] = g.board[y-1][x]
		}
		g.board[0][x] = Kind(g.rng.Intn(Kinds))
	}
	for y := range Rows {
		for x := range Cols {
			if g.board[y][x] == Empty {
				return true
			}
		}
	}
	return false
}

// settle clears the lines the fall made as the next combo, or ends the
// cascade, shuffling when no swap is left.
func (g *Game) settle() {
	if marked, n := g.lines(); n > 0 {
		g.clear(marked, n)
		return
	}
	g.phase, g.combo = idle, 0
	if !g.hasSwap() {
		g.deal()
		g.shuffle = ShuffleTicks
	}
}

// clear starts showing the marked tokens: each scores PointsPerToken times
// the combo and winds the clock back TimePerToken.
func (g *Game) clear(marked [Rows][Cols]bool, n int) {
	g.combo++
	g.bestCombo = max(g.bestCombo, g.combo)
	g.score += n * PointsPerToken * g.combo
	g.timeLeft += n * TimePerToken
	g.marked = marked
	g.phase, g.wait = clearing, ClearTicks
}

func (g *Game) play(in Input) {
	if in.Tap != nil {
		g.tap(*in.Tap)
	}
	if in.Select {
		g.selected = !g.selected
	}
	if in.Move == (grid.Point{}) {
		return
	}
	to := g.cursor.Add(in.Move)
	switch {
	case !inside(to):
	case g.selected:
		if neighbours(g.cursor, to) {
			g.swap(to)
		}
	default:
		g.cursor = to
	}
}

func (g *Game) tap(p grid.Point) {
	switch {
	case !inside(p):
	case g.selected && p == g.cursor:
		g.selected = false
	case g.selected && neighbours(g.cursor, p):
		g.swap(p)
	default:
		g.cursor, g.selected = p, true
	}
}

// swap trades the selected token with its neighbour at to. It stands only
// when it lines tokens up; otherwise it is undone. While a cascade runs
// nothing happens and the token stays selected.
func (g *Game) swap(to grid.Point) {
	if g.Busy() {
		return
	}
	from := g.cursor
	g.exchange(from, to)
	g.selected = false
	marked, n := g.lines()
	if n == 0 {
		g.exchange(from, to)
		return
	}
	g.cursor = to
	g.clear(marked, n)
}

func (g *Game) exchange(a, b grid.Point) {
	g.board[a.Y][a.X], g.board[b.Y][b.X] = g.board[b.Y][b.X], g.board[a.Y][a.X]
}

// lines marks every token in a row or column of three or more alike.
func (g *Game) lines() (marked [Rows][Cols]bool, n int) {
	mark := func(p grid.Point) {
		if !marked[p.Y][p.X] {
			marked[p.Y][p.X] = true
			n++
		}
	}
	for _, d := range []grid.Point{{X: 1}, {Y: 1}} {
		for y := range Rows {
			for x := range Cols {
				p := grid.Point{X: x, Y: y}
				k := g.board[y][x]
				run := 0
				for q := p; inside(q) && k != Empty && g.board[q.Y][q.X] == k; q = q.Add(d) {
					run++
				}
				for i := 0; run >= 3 && i < run; i++ {
					mark(grid.Point{X: x + i*d.X, Y: y + i*d.Y})
				}
			}
		}
	}
	return marked, n
}

// hasSwap reports a swap of neighbours that would line tokens up.
func (g *Game) hasSwap() bool {
	for y := range Rows {
		for x := range Cols {
			p := grid.Point{X: x, Y: y}
			for _, q := range []grid.Point{{X: x + 1, Y: y}, {X: x, Y: y + 1}} {
				if !inside(q) {
					continue
				}
				g.exchange(p, q)
				_, n := g.lines()
				g.exchange(p, q)
				if n > 0 {
					return true
				}
			}
		}
	}
	return false
}

// deal fills the board with no line in it and, if it can, a swap left.
func (g *Game) deal() {
	for range dealAttempts {
		for y := range Rows {
			for x := range Cols {
				k := Kind(g.rng.Intn(Kinds))
				for g.linesUp(x, y, k) {
					k = (k + 1) % Kinds
				}
				g.board[y][x] = k
			}
		}
		if g.hasSwap() {
			return
		}
	}
}

// linesUp reports that k at (x,y) would finish a line with the two tokens
// to its left or above, the ones a deal has already placed.
func (g *Game) linesUp(x, y int, k Kind) bool {
	return x >= 2 && g.board[y][x-1] == k && g.board[y][x-2] == k ||
		y >= 2 && g.board[y-1][x] == k && g.board[y-2][x] == k
}

func inside(p grid.Point) bool { return p.X >= 0 && p.X < Cols && p.Y >= 0 && p.Y < Rows }

func neighbours(a, b grid.Point) bool {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx+dy*dy == 1
}
