package root

import "github.com/davidbarreiro/cli-games-collection/internal/engine/grid"

const maxRooms = 7

type room struct{ x, y, w, h int }

func (r room) centre() grid.Point { return grid.Point{X: r.x + r.w/2, Y: r.y + r.h/2} }

func (r room) contains(p grid.Point) bool {
	return p.X >= r.x && p.X < r.x+r.w && p.Y >= r.y && p.Y < r.y+r.h
}

// apart tells whether two rooms keep at least one wall between them.
func (r room) apart(o room) bool {
	return r.x > o.x+o.w || o.x > r.x+r.w || r.y > o.y+o.h || o.y > r.y+r.h
}

// generate lays out a level: rooms that do not touch, each joined to the
// one before by an L-shaped corridor, so every floor cell is reachable. You
// start in the first room and the stairs are in the last; 2+depth monsters,
// none in the first room, get stronger kinds as depth grows.
func generate(rng Rand, depth int) level {
	var l level
	for y := range l.tiles {
		for x := range l.tiles[y] {
			l.tiles[y][x] = Wall
		}
	}
	var rooms []room
	// Two rooms always fit, so the loop goes on until there are two.
	for try := 0; len(rooms) < 2 || (try < 300 && len(rooms) < maxRooms); try++ {
		w, h := 4+rng.Intn(7), 3+rng.Intn(3)
		r := room{x: 1 + rng.Intn(Cols-w-1), y: 1 + rng.Intn(Rows-h-1), w: w, h: h}
		if !all(rooms, r.apart) {
			continue
		}
		for y := r.y; y < r.y+r.h; y++ {
			for x := r.x; x < r.x+r.w; x++ {
				l.tiles[y][x] = Floor
			}
		}
		if len(rooms) > 0 {
			l.corridor(rooms[len(rooms)-1].centre(), r.centre(), rng.Intn(2) == 0)
		}
		rooms = append(rooms, r)
	}
	l.start, l.stairs = rooms[0].centre(), rooms[len(rooms)-1].centre()
	l.tiles[l.stairs.Y][l.stairs.X] = Stairs

	free := func(p grid.Point) bool {
		return l.tiles[p.Y][p.X] == Floor && !rooms[0].contains(p) && !l.floorKits[p] && !l.occupied(p)
	}
	for range 2 + depth {
		k := &kinds[rng.Intn(min(len(kinds), depth))]
		if p, ok := randomCell(rng, free); ok {
			l.monsters = append(l.monsters, &monster{kind: k, pos: p, hp: k.hp})
		}
	}
	l.floorKits = map[grid.Point]bool{}
	for range kitsPerLvl {
		if p, ok := randomCell(rng, free); ok {
			l.floorKits[p] = true
		}
	}
	return l
}

// corridor carves floor from a to b, across then down, or down then across.
func (l *level) corridor(a, b grid.Point, acrossFirst bool) {
	corner := grid.Point{X: b.X, Y: a.Y}
	if !acrossFirst {
		corner = grid.Point{X: a.X, Y: b.Y}
	}
	l.carve(a, corner)
	l.carve(corner, b)
}

// carve opens the straight run of cells from a to b.
func (l *level) carve(a, b grid.Point) {
	step := grid.Point{X: sign(b.X - a.X), Y: sign(b.Y - a.Y)}
	for p := a; ; p = p.Add(step) {
		if l.tiles[p.Y][p.X] == Wall {
			l.tiles[p.Y][p.X] = Floor
		}
		if p == b {
			return
		}
	}
}

func (l *level) occupied(p grid.Point) bool {
	for _, m := range l.monsters {
		if m.pos == p {
			return true
		}
	}
	return false
}

// randomCell picks a cell where ok holds; on a level too cramped to find
// one soon it gives up, leaving that monster or kit out.
func randomCell(rng Rand, ok func(grid.Point) bool) (grid.Point, bool) {
	for range 10000 {
		p := grid.Point{X: rng.Intn(Cols), Y: rng.Intn(Rows)}
		if ok(p) {
			return p, true
		}
	}
	return grid.Point{}, false
}

func all(rooms []room, ok func(room) bool) bool {
	for _, r := range rooms {
		if !ok(r) {
			return false
		}
	}
	return true
}
