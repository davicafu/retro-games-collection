package fork

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// Viability (S10): over a fixed set of seeds, a simple autopilot must clear
// the first ViableLevels levels with its StartLives lives in at least
// ViableSeeds of AutopilotSeeds games, within 10 minutes of play. Measured:
// 28 of 30, about 2.5 minutes a level.
const (
	ViableLevels   = 3
	AutopilotSeeds = 30
	ViableSeeds    = 26
)

func TestAutopilotClearsTheFirstLevels(t *testing.T) {
	// Games run in parallel; each one writes only its own slot.
	won := make([]bool, AutopilotSeeds)
	t.Run("games", func(t *testing.T) {
		for i := range won {
			t.Run(fmt.Sprintf("seed %d", i+1), func(t *testing.T) {
				t.Parallel()
				g := NewGame(Config{Rand: rand.New(rand.NewSource(int64(i + 1)))})
				var levelTicks []int
				var p pilot
				tick, level := 0, 1
				for ; tick < 60*60*10 && !g.Over() && g.Level() <= ViableLevels; tick++ {
					g.Step(p.next(g))
					if g.Level() != level {
						levelTicks = append(levelTicks, tick/60)
						level = g.Level()
					}
				}
				won[i] = g.Level() > ViableLevels
				t.Logf("level %d, lives %d, score %d after %d s; levels done at %v s", g.Level(), g.Lives(), g.Score(), tick/60, levelTicks)
			})
		}
	})
	cleared := 0
	for _, w := range won {
		if w {
			cleared++
		}
	}
	if cleared < ViableSeeds {
		t.Fatalf("autopilot cleared %d levels in %d of %d games, want at least %d", ViableLevels, cleared, AutopilotSeeds, ViableSeeds)
	}
	t.Logf("autopilot cleared %d levels in %d of %d games", ViableLevels, cleared, AutopilotSeeds)
}

const (
	never = 1 << 30
	// stepTicks is how long the autopilot reckons a step takes, with a
	// little margin over the walk's 10 ticks.
	stepTicks = WalkSpeed + 2
)

// view is what the autopilot knows of the arena for one decision.
type view struct {
	g      *Game
	danger []int  // ticks before each cell burns, 0 if burning, never if safe
	threat []bool // cells a daemon can reach before the player gets away
	daemon []bool // cells a daemon stands on
}

func (v *view) idx(p grid.Point) int { return p.Y*v.g.Width() + p.X }

func newView(g *Game) *view {
	v := &view{g: g, threat: make([]bool, g.Width()*g.Height()), daemon: make([]bool, g.Width()*g.Height())}
	v.reckon()
	for _, d := range g.Daemons() {
		v.daemon[v.idx(d.Cell)] = true
		reach := 1
		if d.Kind == KindChaser {
			reach = 2
		}
		v.spreadThreat(d.Cell, reach)
	}
	return v
}

// spreadThreat marks p and the open cells within reach steps of it.
func (v *view) spreadThreat(p grid.Point, reach int) {
	v.threat[v.idx(p)] = true
	if reach == 0 {
		return
	}
	for _, d := range grid.Neighbours {
		if q := p.Add(d); v.g.walkable(q) {
			v.spreadThreat(q, reach-1)
		}
	}
}

// withBomb is the view once a bomb is dropped too.
func (v *view) withBomb(b Bomb) *view {
	w := &view{g: v.g, threat: v.threat, daemon: v.daemon}
	w.reckon(b)
	return w
}

// reckon works out when each cell burns, with extra bombs dropped too.
func (v *view) reckon(extra ...Bomb) {
	g := v.g
	v.danger = make([]int, g.Width()*g.Height())
	for i := range v.danger {
		v.danger[i] = never
	}
	bombs := append(g.Bombs(), extra...)
	covers := make([][]grid.Point, len(bombs))
	fuse := make([]int, len(bombs))
	for i, b := range bombs {
		covers[i], fuse[i] = blastOf(g, b, bombs), b.Fuse
	}
	// A bomb in another's blast goes off with it.
	for range bombs {
		for i := range bombs {
			for _, p := range covers[i] {
				for j, b := range bombs {
					if b.Cell == p {
						fuse[j] = min(fuse[j], fuse[i])
					}
				}
			}
		}
	}
	for i := range bombs {
		for _, p := range covers[i] {
			v.danger[v.idx(p)] = min(v.danger[v.idx(p)], fuse[i])
		}
	}
	for y := 0; y < g.Height(); y++ {
		for x := 0; x < g.Width(); x++ {
			if g.Fire(grid.Point{X: x, Y: y}) {
				v.danger[y*g.Width()+x] = 0
			}
		}
	}
}

// blastOf is the cells b's blast will reach, the way the game spreads it.
func blastOf(g *Game, b Bomb, bombs []Bomb) []grid.Point {
	cells := []grid.Point{b.Cell}
	for _, d := range grid.Neighbours {
		p := b.Cell
	ray:
		for r := 0; r < b.Range; r++ {
			if p = p.Add(d); g.Tile(p) == TilePillar {
				break
			}
			cells = append(cells, p)
			if g.Tile(p) == TileBlock {
				break
			}
			for _, o := range bombs {
				if o.Cell == p {
					break ray
				}
			}
		}
	}
	return cells
}

func (v *view) safe(p grid.Point) bool { return v.danger[v.idx(p)] == never && !v.threat[v.idx(p)] }

// paths runs a breadth-first search from the player over the cells it can
// reach in time, and returns them nearest first (without from) with the
// first step towards each.
func (v *view) paths(from grid.Point) (order []grid.Point, first []grid.Point) {
	g := v.g
	dist := make([]int, len(v.danger))
	first = make([]grid.Point, len(v.danger))
	for i := range dist {
		dist[i] = -1
	}
	dist[v.idx(from)] = 0
	// The queue keeps every cell it took, so it doubles as the order.
	queue := make([]grid.Point, 1, len(v.danger))
	queue[0] = from
	for head := 0; head < len(queue); head++ {
		p := queue[head]
		k := dist[v.idx(p)]
		for _, d := range grid.Neighbours {
			q := p.Add(d)
			i := v.idx(q)
			if !g.walkable(q) || dist[i] >= 0 || v.threat[i] || v.danger[i] <= (k+1)*stepTicks+stepTicks {
				continue
			}
			dist[i] = k + 1
			if first[i] = first[v.idx(p)]; p == from {
				first[i] = d
			}
			queue = append(queue, q)
		}
	}
	return queue[1:], first
}

// nearest is the first step to the nearest reached cell where want holds.
func (v *view) nearest(order, first []grid.Point, want func(grid.Point) bool) (grid.Point, bool) {
	for _, p := range order {
		if want(p) {
			return first[v.idx(p)], true
		}
	}
	return grid.Point{}, false
}

// worthBombing reports a block or a daemon in the blast a bomb on p would set off.
func (v *view) worthBombing(p grid.Point) bool {
	for _, c := range blastOf(v.g, Bomb{Cell: p, Range: v.g.Range()}, v.g.bombs) {
		if v.g.Tile(c) == TileBlock || v.daemon[v.idx(c)] {
			return true
		}
	}
	return false
}

// canEscape reports a safe cell to run to after dropping a bomb on p.
func (v *view) canEscape(p grid.Point) bool {
	g := v.g
	v = v.withBomb(Bomb{Cell: p, Fuse: FuseTicks, Range: g.Range()})
	order, first := v.paths(p)
	_, ok := v.nearest(order, first, v.safe)
	return ok
}

// pilot thinks again only when the arena changed for it: the player or a
// daemon stepped, a bomb came or went, a blast started or ended. In between
// it keeps giving the same input, which keeps the test fast.
type pilot struct {
	key string
	in  Input
}

func (p *pilot) next(g *Game) Input {
	burning := 0
	for y := 0; y < g.Height(); y++ {
		for x := 0; x < g.Width(); x++ {
			if g.Fire(grid.Point{X: x, Y: y}) {
				burning++
			}
		}
	}
	key := fmt.Sprint(g.Level(), g.Started(), g.Player(), len(g.Bombs()), burning)
	for _, d := range g.Daemons() {
		key += fmt.Sprint(d.Cell)
	}
	if key != p.key {
		p.key, p.in = key, autopilot(g)
	}
	return p.in
}

// autopilot flees danger first, then takes the open exit, a power-up, or
// walks to the nearest cell worth bombing that it can escape from, and
// bombs it.
func autopilot(g *Game) Input {
	v := newView(g)
	me := g.Player()
	order, first := v.paths(me)
	if !v.safe(me) {
		if d, ok := v.nearest(order, first, v.safe); ok {
			return Input{Dir: d}
		}
		return Input{}
	}
	if g.ExitOpen() {
		if d, ok := v.nearest(order, first, func(p grid.Point) bool { return g.Item(p) == ItemExit && v.safe(p) }); ok {
			return Input{Dir: d}
		}
	}
	if d, ok := v.nearest(order, first, func(p grid.Point) bool {
		return (g.Item(p) == ItemBomb || g.Item(p) == ItemRange) && v.safe(p)
	}); ok {
		return Input{Dir: d}
	}
	ready := len(g.Bombs()) < g.Capacity()
	if ready && v.worthBombing(me) && v.canEscape(me) {
		return Input{Bomb: true}
	}
	if !ready {
		return Input{}
	}
	checked := 0
	if d, ok := v.nearest(order, first, func(p grid.Point) bool {
		if checked >= 8 || !v.safe(p) || !v.worthBombing(p) {
			return false
		}
		checked++
		return v.canEscape(p)
	}); ok {
		return Input{Dir: d}
	}
	return Input{}
}
