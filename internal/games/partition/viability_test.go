package partition

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// Viability (S4): over a fixed set of seeds, a careful autopilot that only
// draws a line when it sees no scanner bouncing near it in time claims 75% and passes
// level 1 in at least ViableSeeds of AutopilotSeeds games, within 5 minutes
// of play.
const (
	AutopilotSeeds = 20
	ViableSeeds    = 15
)

func TestACarefulAutopilotPassesTheFirstLevel(t *testing.T) {
	passed := make([]bool, AutopilotSeeds)
	t.Run("games", func(t *testing.T) {
		for i := range passed {
			t.Run(fmt.Sprintf("seed %d", i+1), func(t *testing.T) {
				t.Parallel()
				g := NewGame(Config{Rand: rand.New(rand.NewSource(int64(i + 1)))})
				var p pilot
				tick := 0
				for ; tick < 60*60*5 && !g.Over() && g.Level() == 1; tick++ {
					g.Step(p.next(g))
				}
				passed[i] = g.Level() > 1
				t.Logf("level %d, lives %d, %d%%, score %d after %d s", g.Level(), g.Lives(), g.Percent(), g.Score(), tick/60)
			})
		}
	})
	n := 0
	for _, ok := range passed {
		if ok {
			n++
		}
	}
	if n < ViableSeeds {
		t.Fatalf("autopilot passed level 1 in %d of %d games, want at least %d", n, AutopilotSeeds, ViableSeeds)
	}
	t.Logf("autopilot passed level 1 in %d of %d games", n, AutopilotSeeds)
}

// stepTicks is how long the player takes per cell: glide.Unit/WalkSpeed.
const stepTicks = 5

// pilot walks the claimed space to the start of a planned line and draws
// it, cell by cell; it plans again when it has none or the line became
// unsafe, at most every few ticks.
type pilot struct {
	start grid.Point   // the claimed cell the line leaves from
	path  []grid.Point // the line's cells, then the claimed cell it closes on
	wait  int
}

func (p *pilot) next(g *Game) Input {
	me := g.Player()
	if g.Crashed() {
		p.path = nil
		return Input{}
	}
	if g.Drawing() {
		for i, c := range p.path {
			if c == me && i+1 < len(p.path) {
				return Input{Dir: grid.Point{X: p.path[i+1].X - me.X, Y: p.path[i+1].Y - me.Y}}
			}
		}
		// Off the plan (the glide carried it one cell on): head home.
		if p.path = escape(g); p.path == nil {
			return Input{}
		}
		return p.next(g)
	}
	if p.path != nil && g.Kind(p.path[0]) != Open {
		p.path = nil // drawn and closed, or claimed meanwhile
	}
	if p.path != nil && me == p.start {
		if dangerOf(g).safe(p.path) {
			return Input{Dir: grid.Point{X: p.path[0].X - me.X, Y: p.path[0].Y - me.Y}}
		}
		p.path = nil
	}
	if p.path == nil {
		if p.wait > 0 {
			p.wait--
			return Input{}
		}
		if !p.plan(g) {
			p.wait = 20
			return Input{}
		}
	}
	d := grid.Distances(Width, Height, p.start, func(q grid.Point) bool { return g.Kind(q) == Claimed })
	for _, n := range grid.Neighbours {
		if q := me.Add(n); d.At(q) != grid.Unreachable && d.At(q) < d.At(me) {
			return Input{Dir: n}
		}
	}
	p.path = nil
	return Input{}
}

// horizon is how many scanner steps ahead the autopilot looks; never
// marks a cell no scanner comes near within it.
const (
	horizon = 40
	never   = 1 << 30
)

// danger is, for every cell, the first scanner step from now that lands
// on it. Scanners bounce off the claimed space only, so the
// autopilot can follow them exactly, line or no line.
type danger [Height][Width]int

func dangerOf(g *Game) *danger {
	var d danger
	for y := range d {
		for x := range d[y] {
			d[y][x] = never
		}
	}
	scanners := append([]Enemy(nil), g.Scanners()...)
	open := func(q grid.Point) bool { return g.Kind(q) != Claimed }
	for step := 0; step <= horizon; step++ {
		for i := range scanners {
			if step > 0 {
				scanners[i] = bounce(scanners[i], open)
			}
			c := scanners[i].Cell
			d[c.Y][c.X] = min(d[c.Y][c.X], step)
		}
	}
	return &d
}

// safe reports that no scanner lands on the line before it is drawn and
// closed, with a step to spare.
func (d *danger) safe(path []grid.Point) bool {
	steps := (len(path)+2)*stepTicks/ScannerTicks + 1
	for _, c := range path {
		if d[c.Y][c.X] <= steps {
			return false
		}
	}
	return true
}

// plan picks, among the safe lines out of the claimed space the player can
// walk to, the one that claims most per tick spent; a line goes out, may
// turn once to the side, and comes back to the claimed space. Only the
// lines that look best by the cells they wrap are filled exactly, which
// keeps the test fast.
func (p *pilot) plan(g *Game) bool {
	return p.planWithin(g, 16) || p.planWithin(g, Width*Height)
}

// planWithin plans from the claimed cells up to reach steps away.
func (p *pilot) planWithin(g *Game, reach int) bool {
	me := g.Player()
	land := grid.Distances(Width, Height, me, func(q grid.Point) bool { return g.Kind(q) == Claimed })
	d := dangerOf(g)
	type candidate struct {
		from     grid.Point
		path     []grid.Point
		estimate float64
	}
	var safeLines []candidate
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			from := grid.Point{X: x, Y: y}
			if land.At(from) == grid.Unreachable || land.At(from) > reach {
				continue
			}
			for _, out := range grid.Neighbours {
				for _, path := range lines(g, from, out) {
					if d.safe(path) {
						wrapped := len(path) * len(path) / 4 // about the box the line wraps
						safeLines = append(safeLines, candidate{from, path, float64(wrapped) / float64(land.At(from)+len(path)+4)})
					}
				}
			}
		}
	}
	sort.Slice(safeLines, func(i, j int) bool { return safeLines[i].estimate > safeLines[j].estimate })
	best := 0.0
	for i, c := range safeLines {
		if i == 24 {
			break
		}
		if v := float64(gain(g, c.path)) / float64(land.At(c.from)+len(c.path)+4); v > best {
			best, p.start, p.path = v, c.from, c.path
		}
	}
	return best > 0
}

// lines are the lines from the claimed cell from going out: straight on
// to the claimed space, or out 1-4 cells, along to the side, and back.
func lines(g *Game, from, out grid.Point) [][]grid.Point {
	open := func(q grid.Point) bool { return g.Kind(q) == Open }
	back := grid.Point{X: -out.X, Y: -out.Y}
	var all [][]grid.Point
	var stem []grid.Point
	for c := from.Add(out); ; c = c.Add(out) {
		if !open(c) {
			if len(stem) > 0 && g.Kind(c) == Claimed {
				all = append(all, append(append([]grid.Point(nil), stem...), c))
			}
			break
		}
		stem = append(stem, c)
		if len(stem) > 4 {
			continue
		}
		for _, side := range []grid.Point{{X: out.Y, Y: out.X}, {X: -out.Y, Y: -out.X}} {
			path := append([]grid.Point(nil), stem...)
			for s, m := c.Add(side), 0; open(s) && m < 12; s, m = s.Add(side), m+1 {
				path = append(path, s)
				b, n := s.Add(back), 0
				for ; open(b); b = b.Add(back) {
					n++
				}
				if g.Kind(b) != Claimed {
					continue
				}
				line := append(make([]grid.Point, 0, len(path)+n+1), path...)
				for q := s.Add(back); ; q = q.Add(back) {
					if line = append(line, q); q == b {
						break
					}
				}
				all = append(all, line)
			}
		}
	}
	return all
}

// gain is how many cells closing path would claim.
func gain(g *Game, path []grid.Point) int {
	var line [Height][Width]bool
	for _, c := range path {
		line[c.Y][c.X] = true
	}
	open := func(q grid.Point) bool { return g.Kind(q) == Open && !line[q.Y][q.X] }
	var reach []grid.DistanceField
	for _, s := range g.Scanners() {
		reach = append(reach, grid.Distances(Width, Height, s.Cell, open))
	}
	n := len(path) - 1
	for y := 0; y < Height; y++ {
	cells:
		for x := 0; x < Width; x++ {
			q := grid.Point{X: x, Y: y}
			if !open(q) {
				continue
			}
			for _, r := range reach {
				if r.At(q) != grid.Unreachable {
					continue cells
				}
			}
			n++
		}
	}
	return n
}

// escape is the shortest way from the player, off its plan, back to the
// claimed space over open cells, not turning straight back.
func escape(g *Game) []grid.Point {
	me := g.Player()
	prev := map[grid.Point]grid.Point{me: me}
	queue := []grid.Point{me}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, n := range grid.Neighbours {
			q := c.Add(n)
			if _, seen := prev[q]; seen || !inside(q) || g.Kind(q) == Line {
				continue
			}
			prev[q] = c
			if g.Kind(q) == Claimed {
				path := []grid.Point{q}
				for c := c; c != me; c = prev[c] {
					path = append([]grid.Point{c}, path...)
				}
				return append([]grid.Point{me}, path...)
			}
			queue = append(queue, q)
		}
	}
	return nil
}
