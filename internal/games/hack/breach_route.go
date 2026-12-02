package hack

import "github.com/davidbarreiro/cli-games-collection/internal/engine/grid"

// Route: lay cables from the source, west of the middle row, to the port,
// east of it, before the data reaches their end. The data leaves after
// RouteDelay ticks and fills a cell every RouteFlow; it is lost when it
// meets an empty cell, a cable that does not take it, or the edge.
// Cables come in a queue: the first ones are a way through, in order, with
// RouteDecoys strays among them; random ones follow. A dry cell can be
// laid over.
const (
	RouteWidth  = 10
	RouteHeight = 5
	// RouteNext is how many cables after the current one are shown.
	RouteNext = 2
)

// The sides of a cell.
var (
	north = grid.Point{Y: -1}
	east  = grid.Point{X: 1}
	south = grid.Point{Y: 1}
	west  = grid.Point{X: -1}
)

// Cable is what fills a route cell.
type Cable int

const (
	NoCable Cable = iota
	CableH
	CableV
	CableNE
	CableNW
	CableSE
	CableSW
	cableKinds
)

var cableEnds = [...][2]grid.Point{
	CableH: {west, east}, CableV: {north, south},
	CableNE: {north, east}, CableNW: {north, west},
	CableSE: {south, east}, CableSW: {south, west},
}

// exit is the side data entering c by side in leaves by.
func (c Cable) exit(in grid.Point) (grid.Point, bool) {
	switch e := cableEnds[c]; in {
	case e[0]:
		return e[1], true
	case e[1]:
		return e[0], true
	}
	return grid.Point{}, false
}

// cableFor is the cable joining sides a and b.
func cableFor(a, b grid.Point) Cable {
	for c := CableH; c < cableKinds; c++ {
		if out, ok := c.exit(a); ok && out == b {
			return c
		}
	}
	return NoCable
}

type route struct {
	timer
	rng    Rand
	cells  [RouteHeight][RouteWidth]Cable
	wet    map[grid.Point]bool
	way    []grid.Point // a way through, the one the queue was dealt for
	queue  []Cable
	cursor grid.Point
	// The data: ticks until it leaves, the cell it is filling, the side
	// it came in by and the ticks it has spent there.
	wait   int
	front  grid.Point
	in     grid.Point
	filled int
	flow   int
}

var routeIn = grid.Point{X: 0, Y: RouteHeight / 2}

func newRoute(rng Rand, d Difficulty) *route {
	b := &route{
		timer:  timer{left: d.RouteDelay + d.RouteFlow*RouteWidth*RouteHeight},
		rng:    rng,
		wet:    map[grid.Point]bool{},
		cursor: routeIn,
		wait:   d.RouteDelay,
		front:  routeIn,
		in:     west,
		flow:   d.RouteFlow,
	}
	// A way that drifts at most a row per column and ends on the port's.
	p, in := routeIn, west
	for x := 0; x < RouteWidth; x++ {
		to := min(max(p.Y+b.rng.Intn(3)-1, 0), RouteHeight-1)
		if x == RouteWidth-1 {
			to = routeIn.Y
		}
		for p.Y != to {
			dir := south
			if to < p.Y {
				dir = north
			}
			b.way, b.queue = append(b.way, p), append(b.queue, cableFor(in, dir))
			p, in = p.Add(dir), grid.Point{Y: -dir.Y}
		}
		b.way, b.queue = append(b.way, p), append(b.queue, cableFor(in, east))
		p, in = p.Add(east), west
	}
	for i := 0; i < d.RouteDecoys; i++ {
		at := 1 + b.rng.Intn(len(b.queue))
		b.queue = append(b.queue[:at], append([]Cable{b.randomCable()}, b.queue[at:]...)...)
	}
	b.refill()
	return b
}

func (b *route) randomCable() Cable { return CableH + Cable(b.rng.Intn(int(cableKinds-CableH))) }

// refill keeps the current cable and the next ones dealt.
func (b *route) refill() {
	for len(b.queue) <= RouteNext {
		b.queue = append(b.queue, b.randomCable())
	}
}

func inRoute(p grid.Point) bool {
	return p.X >= 0 && p.X < RouteWidth && p.Y >= 0 && p.Y < RouteHeight
}

func (b *route) Step(in Input) {
	if b.outcome != Running {
		return
	}
	if n := b.cursor.Add(in.Move); inRoute(n) {
		b.cursor = n
	}
	if in.Act && !b.wet[b.cursor] {
		b.cells[b.cursor.Y][b.cursor.X] = b.queue[0]
		b.queue = b.queue[1:]
		b.refill()
	}
	if b.wait > 0 {
		b.wait--
	} else if b.flowOn(); b.outcome != Running {
		return
	}
	b.tick()
}

// flowOn moves the data a tick along: into the first cell as it leaves,
// then on to the next cell each time one fills.
func (b *route) flowOn() {
	if !b.wet[b.front] {
		b.enter(b.front, b.in)
		return
	}
	if b.filled++; b.filled < b.flow {
		return
	}
	out, _ := b.At(b.front).exit(b.in)
	if b.front.X == RouteWidth-1 && b.front.Y == routeIn.Y && out == east {
		b.outcome = Won
		return
	}
	b.enter(b.front.Add(out), grid.Point{X: -out.X, Y: -out.Y})
}

// enter starts filling p from side in, or loses the data.
func (b *route) enter(p, in grid.Point) {
	if !inRoute(p) {
		b.outcome = Lost
		return
	}
	if _, ok := b.At(p).exit(in); !ok {
		b.outcome = Lost
		return
	}
	b.front, b.in, b.filled, b.wet[p] = p, in, 0, true
}

func (b *route) Kind() BreachKind          { return BreachRoute }
func (b *route) Cursor() grid.Point        { return b.cursor }
func (b *route) At(p grid.Point) Cable     { return b.cells[p.Y][p.X] }
func (b *route) Wet(p grid.Point) bool     { return b.wet[p] }
func (b *route) Next() []Cable             { return append([]Cable(nil), b.queue[:RouteNext+1]...) }
func (b *route) Waiting() int              { return b.wait }
func (b *route) Front() (grid.Point, bool) { return b.front, b.wait == 0 }
