package route

import (
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// Viability (S4): a scripted player that walks the cursor one cell per
// PressTicks, as fast as a person taps keys, and lays each cable where it
// extends its route without walking it into a dead end (or dumps it out of
// the way) passes the first ViableLevels levels in at least ViableSeeds of
// PlayerSeeds games. Measured: 30 of 30 pass 3 levels, 28 pass 4, 25 pass
// 5 and 13 pass all 8 tried: later levels get hard, the first are fair.
const (
	ViableLevels = 3
	PlayerSeeds  = 30
	ViableSeeds  = 27
	PressTicks   = 6
)

func TestAScriptedPlayerPassesTheFirstLevels(t *testing.T) {
	passed := 0
	for seed := 1; seed <= PlayerSeeds; seed++ {
		g := NewGame(Config{Rand: rand.New(rand.NewSource(int64(seed)))})
		var p player
		for tick := 0; tick < 60*60*20 && !g.Over() && g.Level() <= ViableLevels; tick++ {
			g.Step(p.next(g, tick))
		}
		if g.Level() > ViableLevels {
			passed++
		}
	}
	if passed < ViableSeeds {
		t.Fatalf("the player passed %d levels in %d of %d games, want at least %d", ViableLevels, passed, PlayerSeeds, ViableSeeds)
	}
	t.Logf("the player passed %d levels in %d of %d games", ViableLevels, passed, PlayerSeeds)
}

type player struct {
	level int
	head  grid.Point // the cell the route needs a cable on next
	in    grid.Point // the side the stream will enter head by
	route map[grid.Point]bool
}

// next walks towards the cell the queue's next cable goes on, and lays it
// there once the cursor arrives.
func (p *player) next(g *Game, tick int) Input {
	if p.route == nil || p.level != g.Level() {
		src, out := g.Source()
		p.level, p.head, p.in = g.Level(), add(src, out), neg(out)
		p.route = map[grid.Point]bool{src: true}
	}
	if g.Leaking() || tick%PressTicks != 0 {
		return Input{}
	}
	target, extends := p.target(g)
	c := g.Cursor()
	if c != target {
		return Input{Move: step(c, target)}
	}
	if extends {
		out, _ := g.Queue()[0].through(p.in)
		p.route[p.head] = true
		p.head, p.in = add(p.head, out), neg(out)
	}
	return Input{Lay: true}
}

// target is where the next cable goes: on the route's head when it takes
// the stream from there into a free cell that is no dead end, otherwise on
// the nearest cell off the route and away from its head.
func (p *player) target(g *Game) (grid.Point, bool) {
	if out, ok := g.Queue()[0].through(p.in); ok && p.free(p.head) && p.free(add(p.head, out)) {
		next, exits := add(p.head, out), 0
		for _, d := range []grid.Point{North, East, South, West} {
			if q := add(next, d); q != p.head && p.free(q) {
				exits++
			}
		}
		if exits > 0 {
			return p.head, true
		}
	}
	c, best, bestDist := g.Cursor(), grid.Point{}, -1
	for y := range Rows {
		for x := range Cols {
			q := grid.Point{X: x, Y: y}
			if !p.free(q) || abs(q.X-p.head.X)+abs(q.Y-p.head.Y) <= 1 {
				continue
			}
			if d := abs(q.X-c.X) + abs(q.Y-c.Y); bestDist < 0 || d < bestDist {
				best, bestDist = q, d
			}
		}
	}
	return best, false
}

// free is a cell on the grid the route does not use: empty, or holding a
// dumped cable it may lay over.
func (p *player) free(q grid.Point) bool {
	return q.X >= 0 && q.X < Cols && q.Y >= 0 && q.Y < Rows && !p.route[q]
}

func step(from, to grid.Point) grid.Point {
	switch {
	case to.X < from.X:
		return West
	case to.X > from.X:
		return East
	case to.Y < from.Y:
		return North
	default:
		return South
	}
}
