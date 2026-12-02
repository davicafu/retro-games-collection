package hack

import "github.com/davidbarreiro/cli-games-collection/internal/engine/grid"

// Sweep: uncover every clean cell of the node without touching a trap.
// Each uncovered cell counts the traps around it, diagonals included.
// The traps are laid at the first uncover, away from it, so it always
// opens a patch.
const (
	SweepWidth  = 12
	SweepHeight = 6
)

type sweep struct {
	timer
	rng     Rand
	traps   int
	trap    map[grid.Point]bool // nil until the first uncover
	open    map[grid.Point]bool
	cursor  grid.Point
	tripped grid.Point
}

func newSweep(rng Rand, d Difficulty) *sweep {
	return &sweep{
		timer:  timer{left: d.SweepTicks},
		rng:    rng,
		traps:  d.SweepTraps,
		open:   map[grid.Point]bool{},
		cursor: grid.Point{X: SweepWidth / 2, Y: SweepHeight / 2},
	}
}

func inSweep(p grid.Point) bool {
	return p.X >= 0 && p.X < SweepWidth && p.Y >= 0 && p.Y < SweepHeight
}

// around calls f with the up to 8 cells around p.
func around(p grid.Point, f func(grid.Point)) {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if n := (grid.Point{X: p.X + dx, Y: p.Y + dy}); n != p && inSweep(n) {
				f(n)
			}
		}
	}
}

// lay places the traps anywhere but at first and around it.
func (b *sweep) lay(first grid.Point) {
	b.trap = map[grid.Point]bool{}
	for len(b.trap) < b.traps {
		p := grid.Point{X: b.rng.Intn(SweepWidth), Y: b.rng.Intn(SweepHeight)}
		if abs(p.X-first.X) > 1 || abs(p.Y-first.Y) > 1 {
			b.trap[p] = true
		}
	}
}

func (b *sweep) Step(in Input) {
	if b.outcome != Running {
		return
	}
	if n := b.cursor.Add(in.Move); inSweep(n) {
		b.cursor = n
	}
	if in.Act {
		b.uncover(b.cursor)
		if b.outcome != Running {
			return
		}
	}
	b.tick()
}

// uncover opens p, and around it while it counts no traps.
func (b *sweep) uncover(p grid.Point) {
	if b.trap == nil {
		b.lay(p)
	}
	if b.open[p] {
		return
	}
	if b.trap[p] {
		b.tripped, b.outcome = p, Lost
		return
	}
	todo := []grid.Point{p}
	for len(todo) > 0 {
		c := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if b.open[c] {
			continue
		}
		b.open[c] = true
		if b.Count(c) == 0 {
			around(c, func(n grid.Point) { todo = append(todo, n) })
		}
	}
	if len(b.open) == SweepWidth*SweepHeight-b.traps {
		b.outcome = Won
	}
}

func (b *sweep) Kind() BreachKind       { return BreachSweep }
func (b *sweep) Cursor() grid.Point     { return b.cursor }
func (b *sweep) Open(p grid.Point) bool { return b.open[p] }
func (b *sweep) Trap(p grid.Point) bool { return b.trap[p] }
func (b *sweep) Tripped() (grid.Point, bool) {
	return b.tripped, b.outcome == Lost && b.trap[b.tripped]
}

// Count is how many traps touch p.
func (b *sweep) Count(p grid.Point) int {
	n := 0
	around(p, func(c grid.Point) {
		if b.trap[c] {
			n++
		}
	})
	return n
}
