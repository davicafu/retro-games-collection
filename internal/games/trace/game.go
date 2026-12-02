// Package trace is a light-cycle game: daemons race in an arena, each one
// leaving a solid trail, and the last one running wins the round.
package trace

import (
	"math"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

const (
	Width, Height = 40, 18 // the arena, one cell per column
	Lives         = 3
	WinsToMatch   = 5 // round wins that take a two-player match
	MaxRivals     = 3

	readyTicks  = 45 // the pause before an arena starts, to see where you are
	endTicks    = 60 // how long the crash shows, lit yellow, before what comes next
	rivalPoints = 100

	wanderOdds = 12 // a rival takes a random safe turn one move in wanderOdds
	chaseRange = 12 // how close you must be for a rival to try to cut you off
)

// Dir is a heading, one cell per move.
type Dir = grid.Point

var (
	Up    = Dir{Y: -1}
	Down  = Dir{Y: 1}
	Left  = Dir{X: -1}
	Right = Dir{X: 1}
)

func left(d Dir) Dir    { return Dir{X: d.Y, Y: -d.X} }
func right(d Dir) Dir   { return Dir{X: -d.Y, Y: d.X} }
func reverse(d Dir) Dir { return Dir{X: -d.X, Y: -d.Y} }

func manhattan(a, b grid.Point) int { return abs(a.X-b.X) + abs(a.Y-b.Y) }

func abs(n int) int { return max(n, -n) }

// Rand makes the rivals wander now and then; *math/rand.Rand satisfies it.
type Rand interface{ Intn(n int) int }

type Config struct {
	Rand    Rand
	Players int // 1 against the rivals (the default), or 2 on one keyboard
}

// Cycle is a daemon in the arena: cycle 0 is you (P1), then P2 or the rivals.
type Cycle struct {
	Head  grid.Point
	Dir   Dir
	Alive bool
}

type cycle struct {
	Cycle
	turns []Dir // turns pressed and not yet taken, at most two
}

// cell is a piece of trail: who laid it, the heading it was entered with
// and the one it was left with, zero while it is a head.
type cell struct {
	owner   int // the cycle's index + 1; 0 is empty
	in, out Dir
}

type start struct {
	at  grid.Point
	dir Dir
}

var (
	youStart    = start{grid.Point{X: 8, Y: 9}, Right}
	p1Start     = start{grid.Point{X: 31, Y: 9}, Left} // P1 plays the arrows, on the right
	rivalStarts = []start{
		{grid.Point{X: 31, Y: 4}, Left},
		{grid.Point{X: 31, Y: 13}, Left},
		{grid.Point{X: 31, Y: 9}, Left},
	}
)

type Game struct {
	rng                 Rand
	players             int
	level, lives, score int
	wins                [2]int
	cycles              []*cycle
	cells               [Width * Height]cell
	tick                int // ticks since the last move
	wait                int // ticks left of READY or of the crash on show
	ended, cleared      bool
	over                bool
	crashes             []grid.Point
}

func NewGame(cfg Config) *Game {
	g := &Game{rng: cfg.Rand}
	g.SetPlayers(cfg.Players)
	return g
}

// SetPlayers starts a new match for 1 player against the rivals or for 2.
func (g *Game) SetPlayers(n int) {
	if n != 2 {
		n = 1
	}
	*g = Game{rng: g.rng, players: n, level: 1, lives: Lives}
	g.newArena()
}

func (g *Game) newArena() {
	g.cells = [Width * Height]cell{}
	g.crashes = nil
	g.tick, g.wait, g.ended, g.cleared = 0, readyTicks, false, false
	starts := append([]start{youStart}, rivalStarts[:min(g.level, MaxRivals)]...)
	if g.players == 2 {
		starts = []start{p1Start, youStart}
	}
	g.cycles = nil
	for i, s := range starts {
		g.cycles = append(g.cycles, &cycle{Cycle: Cycle{Head: s.at, Dir: s.dir, Alive: true}})
		g.lay(s.at, i, s.dir)
	}
}

func (g *Game) lay(p grid.Point, i int, in Dir) { g.cells[p.Y*Width+p.X] = cell{owner: i + 1, in: in} }

func inside(p grid.Point) bool { return p.X >= 0 && p.X < Width && p.Y >= 0 && p.Y < Height }

func (g *Game) free(p grid.Point) bool { return inside(p) && g.cells[p.Y*Width+p.X].owner == 0 }

// MoveTicks is how many ticks a move takes: 6 on level 1, one fewer each
// level down to 4.
func (g *Game) MoveTicks() int { return max(4, 7-g.level) }

// Turn queues a turn for a player (0 is you or P1, 1 is P2); a reverse
// turn, or one more than two ahead, is ignored.
func (g *Game) Turn(player int, d Dir) {
	if player >= g.players || g.ended || g.over {
		return
	}
	c := g.cycles[player]
	last := c.Dir
	if n := len(c.turns); n > 0 {
		last = c.turns[n-1]
	}
	if len(c.turns) == 2 || d == last || d == reverse(last) {
		return
	}
	c.turns = append(c.turns, d)
}

// Step advances one tick.
func (g *Game) Step() {
	if g.over {
		return
	}
	if g.wait > 0 {
		if g.wait--; g.wait == 0 && g.ended {
			g.next()
		}
		return
	}
	if g.tick++; g.tick < g.MoveTicks() {
		return
	}
	g.tick = 0
	g.move()
}

// move moves every cycle at once: one that runs into the wall, a trail or
// the cell another one moves into crashes.
func (g *Game) move() {
	for i, c := range g.cycles {
		switch {
		case !c.Alive:
		case i < g.players:
			if len(c.turns) > 0 {
				c.Dir, c.turns = c.turns[0], c.turns[1:]
			}
		default:
			c.Dir = g.steer(i)
		}
	}
	var crashed []int
	for i, c := range g.cycles {
		if !c.Alive {
			continue
		}
		n := c.Head.Add(c.Dir)
		hit := !g.free(n)
		for j, o := range g.cycles {
			hit = hit || (j != i && o.Alive && o.Head.Add(o.Dir) == n)
		}
		if hit {
			crashed = append(crashed, i)
			g.crashes = append(g.crashes, c.Head)
			if inside(n) {
				g.crashes = append(g.crashes, n)
			}
		}
	}
	for _, i := range crashed {
		g.cycles[i].Alive = false
	}
	for i, c := range g.cycles {
		if c.Alive {
			g.cells[c.Head.Y*Width+c.Head.X].out = c.Dir
			c.Head = c.Head.Add(c.Dir)
			g.lay(c.Head, i, c.Dir)
		}
	}
	if len(crashed) > 0 {
		g.settle(len(crashed))
	}
}

// settle scores the crashes of a move and ends the arena when it is decided.
func (g *Game) settle(crashed int) {
	alive := g.alive()
	if g.players == 2 {
		if len(alive) == 1 {
			g.wins[alive[0]]++
		}
		g.end()
		return
	}
	if !g.cycles[0].Alive {
		g.lives--
		g.end()
		return
	}
	g.score += rivalPoints * g.level * crashed
	if len(alive) == 1 {
		g.cleared = true
		g.end()
	}
}

func (g *Game) alive() []int {
	var out []int
	for i, c := range g.cycles {
		if c.Alive {
			out = append(out, i)
		}
	}
	return out
}

func (g *Game) end() { g.ended, g.wait = true, endTicks }

func (g *Game) next() {
	if g.lives == 0 || g.wins[0] == WinsToMatch || g.wins[1] == WinsToMatch {
		g.over = true
		return
	}
	if g.cleared {
		g.level++
	}
	g.newArena()
}

// steer picks a rival's heading: never back, only into the more open
// space it can see, and towards the cell ahead of you when you are close.
// It sees further at each level.
func (g *Game) steer(i int) Dir {
	c, you := g.cycles[i], g.cycles[0]
	sight := 6 + 4*g.level
	type option struct {
		dir   Dir
		space int
	}
	var opts []option
	best := 0
	for _, d := range []Dir{c.Dir, left(c.Dir), right(c.Dir)} {
		if n := c.Head.Add(d); g.free(n) {
			s := g.space(n, sight)
			opts = append(opts, option{d, s})
			best = max(best, s)
		}
	}
	if len(opts) == 0 {
		return c.Dir
	}
	var good, safe []option // within a quarter of the most open; of those, out of another head's reach
	for _, o := range opts {
		if o.space*4 >= best*3 {
			good = append(good, o)
			if !g.contested(i, c.Head.Add(o.dir)) {
				safe = append(safe, o)
			}
		}
	}
	if len(safe) > 0 {
		good = safe
	}
	if g.rng != nil && g.rng.Intn(wanderOdds) == 0 {
		return good[g.rng.Intn(len(good))].dir
	}
	if !you.Alive || manhattan(c.Head, you.Head) > chaseRange {
		return good[0].dir // straight when it can
	}
	ahead := you.Head
	for k := 0; k < 3 && inside(ahead.Add(you.Dir)); k++ {
		ahead = ahead.Add(you.Dir)
	}
	field := grid.Distances(Width, Height, ahead, func(p grid.Point) bool { return p == ahead || g.free(p) })
	pick, nearest := good[0].dir, math.MaxInt
	for _, o := range good {
		if d := field.At(c.Head.Add(o.dir)); d != grid.Unreachable && d < nearest {
			pick, nearest = o.dir, d
		}
	}
	return pick
}

// contested reports whether a cycle other than i could move into p next,
// so both would crash there.
func (g *Game) contested(i int, p grid.Point) bool {
	for j, o := range g.cycles {
		if j != i && o.Alive && manhattan(o.Head, p) == 1 {
			return true
		}
	}
	return false
}

// space counts the free cells reachable from p within sight moves.
func (g *Game) space(p grid.Point, sight int) int {
	field := grid.Distances(Width, Height, p, g.free)
	n := 0
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			if d := field.At(grid.Point{X: x, Y: y}); d != grid.Unreachable && d <= sight {
				n++
			}
		}
	}
	return n
}

// Cycles are the daemons in the arena, cycle 0 being you or P1.
func (g *Game) Cycles() []Cycle {
	out := make([]Cycle, len(g.cycles))
	for i, c := range g.cycles {
		out[i] = c.Cycle
	}
	return out
}

// Crashes are the cells where cycles crashed in this arena.
func (g *Game) Crashes() []grid.Point { return append([]grid.Point(nil), g.crashes...) }

func (g *Game) Players() int     { return g.players }
func (g *Game) Lives() int       { return g.lives }
func (g *Game) Level() int       { return g.level }
func (g *Game) Score() int       { return g.score }
func (g *Game) Wins() (int, int) { return g.wins[0], g.wins[1] }
func (g *Game) Over() bool       { return g.over }
