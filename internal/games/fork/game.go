// Package fork is the Bomberman-inspired game: a rogue process loose in a
// server's memory grid drops fork bombs that blow up in a cross, break
// cache blocks and wipe out the watchdog daemons hunting it.
package fork

import (
	"slices"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/glide"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// TickPeriod is the real time one Step stands for; every per-tick constant
// below is tuned to it.
const TickPeriod = time.Second / 60

const (
	// Width and Height are the arena's, its solid border included; both
	// odd so pillars sit on every even column and row.
	Width  = 31
	Height = 13

	// WalkSpeed is how fast the player walks while a key is held, in cells
	// per glide.Unit ticks: 6 cells/s. WalkGlide is how long a press keeps
	// going: long enough to join key repeats, short enough that a tap moves
	// exactly one cell.
	WalkSpeed = 10
	WalkGlide = 4

	// FuseTicks is how long a bomb waits before it explodes: 2.5 s.
	// BlastTicks is how long its blast burns: 0.5 s.
	FuseTicks  = 150
	BlastTicks = 30

	StartBombs = 1
	StartRange = 2

	StartLives   = 3
	PointsBlock  = 10
	PointsDaemon = 100 // the first daemon in a chain; each further one doubles it
	LevelBonus   = 500 // times the level cleared

	// BlockPercent is the chance a free cell starts as a cache block.
	BlockPercent = 30
	// PowerUpsPerLevel is how many blocks hide a power-up.
	PowerUpsPerLevel = 3
	// DaemonMinDistance keeps daemons this many steps away from the start.
	DaemonMinDistance = 8
)

// Directions a piece can move in; the zero Point means standing still.
var (
	Up    = grid.Point{X: 0, Y: -1}
	Down  = grid.Point{X: 0, Y: 1}
	Left  = grid.Point{X: -1, Y: 0}
	Right = grid.Point{X: 1, Y: 0}
)

// startCorner is where the player starts; it and its two neighbours never
// hold a block.
var startCorner = grid.Point{X: 1, Y: 1}

// Tile is what fills an arena cell.
type Tile int

const (
	TileFloor  Tile = iota
	TilePillar      // solid: stops players, daemons and blasts
	TileBlock       // a cache block: solid until a blast breaks it
)

// Item is what lies on a floor cell, or hides under a block until it breaks.
type Item int

const (
	ItemNone  Item = iota
	ItemBomb       // +1 bomb at a time
	ItemRange      // +1 blast range
	ItemExit       // the exit port to the next level
)

// Kind is a daemon's behaviour.
type Kind int

const (
	KindWanderer Kind = iota // roams the open cells at random
	KindChaser               // runs at the player when it sees it in a line
)

// Daemon is a watchdog hunting the player, one cell at a time.
type Daemon struct {
	Kind Kind
	Cell grid.Point
	Dir  grid.Point

	home grid.Point // where it starts, and goes back to when a life is lost
	wait int        // ticks since its last step
}

// Rand is the randomness the arena and the daemons need; *math/rand.Rand
// satisfies it.
type Rand interface {
	Intn(n int) int
}

// Input is the player's intent for one tick: Dir is a direction or zero,
// Bomb drops a bomb.
type Input struct {
	Dir  grid.Point
	Bomb bool
}

// Config builds a Game.
type Config struct {
	Rand Rand
}

// Bomb is a fork bomb ticking on a cell.
type Bomb struct {
	Cell  grid.Point
	Fuse  int // ticks left before it explodes
	Range int // cells its blast reaches each way
}

type cell struct {
	tile  Tile
	item  Item // under a block it stays hidden until the block breaks
	fire  int  // ticks the blast on it keeps burning
	chain int  // the chain of explosions the blast belongs to
}

// Game is the headless Fork simulation, advanced one tick at a time.
type Game struct {
	rng     Rand
	cells   [][]cell
	start   grid.Point
	player  grid.Point
	walk    glide.Glide
	facing  grid.Point // the direction the walk glide moves
	daemons []Daemon
	// daemonTicks is how many ticks a daemon takes per cell on this level.
	daemonTicks int
	bombs       []Bomb
	capacity    int         // bombs the player can have ticking at once
	power       int         // the range of the player's next bomb
	chains      int         // chains of explosions so far
	chainKills  map[int]int // daemons each chain has killed
	level       int
	score       int
	lives       int
	started     bool
	lost        bool
}

func NewGame(cfg Config) *Game {
	g := &Game{rng: cfg.Rand, level: 1, lives: StartLives, capacity: StartBombs, power: StartRange, walk: glide.Glide{Speed: WalkSpeed, Ticks: WalkGlide}}
	g.loadLevel()
	return g
}

// loadLevel builds a fresh arena for the level: pillars, random blocks with
// the exit and the power-ups under some of them, and its daemons.
func (g *Game) loadLevel() {
	g.cells = make([][]cell, Height)
	var blocks, floors []grid.Point
	for y := range g.cells {
		g.cells[y] = make([]cell, Width)
		for x := range g.cells[y] {
			p := grid.Point{X: x, Y: y}
			switch {
			case x == 0 || y == 0 || x == Width-1 || y == Height-1 || x%2 == 0 && y%2 == 0:
				g.cells[y][x].tile = TilePillar
			case manhattan(p, startCorner) <= 1:
			case g.rng.Intn(100) < BlockPercent:
				g.cells[y][x].tile = TileBlock
				blocks = append(blocks, p)
			case manhattan(p, startCorner) >= DaemonMinDistance:
				floors = append(floors, p)
			}
		}
	}
	// The exit takes one block; with none, it waits in the far corner.
	if len(blocks) == 0 {
		g.cells[Height-2][Width-2].item = ItemExit
	} else {
		p := take(g.rng, &blocks)
		g.cells[p.Y][p.X].item = ItemExit
	}
	for i := 0; i < PowerUpsPerLevel && len(blocks) > 0; i++ {
		p := take(g.rng, &blocks)
		g.cells[p.Y][p.X].item = ItemBomb + Item(g.rng.Intn(2))
	}

	g.daemons = g.daemons[:0]
	lv := levelOf(g.level)
	for i := 0; i < lv.Wanderers+lv.Chasers && len(floors) > 0; i++ {
		kind := KindWanderer
		if i >= lv.Wanderers {
			kind = KindChaser
		}
		p := take(g.rng, &floors)
		// A random head start keeps them from all stepping on the same tick.
		g.daemons = append(g.daemons, Daemon{Kind: kind, Cell: p, home: p, wait: g.rng.Intn(lv.DaemonTicks)})
	}
	g.daemonTicks = lv.DaemonTicks
	g.start = startCorner
	g.chainKills = map[int]int{}
	g.resetPositions()
}

// resetPositions puts the player and the daemons back at their starts with
// no bomb or blast left, and waits for the player's next input.
func (g *Game) resetPositions() {
	g.started = false
	g.player = g.start
	g.walk.Stop()
	g.facing = grid.Point{}
	g.bombs = nil
	for y := range g.cells {
		for x := range g.cells[y] {
			g.cells[y][x].fire = 0
		}
	}
	for i := range g.daemons {
		d := &g.daemons[i]
		d.Cell, d.Dir = d.home, grid.Point{}
	}
}

// take removes a random point from ps and returns it.
func take(rng Rand, ps *[]grid.Point) grid.Point {
	i := rng.Intn(len(*ps))
	p := (*ps)[i]
	(*ps)[i] = (*ps)[len(*ps)-1]
	*ps = (*ps)[:len(*ps)-1]
	return p
}

// Level is what a level throws at the player.
type Level struct {
	Wanderers, Chasers int
	DaemonTicks        int // ticks a daemon takes to walk one cell
}

// levelOf grows the daemons with the level.
func levelOf(n int) Level {
	return Level{Wanderers: min(2+n, 6), Chasers: min(n-1, 4), DaemonTicks: max(15, 30-3*(n-1))}
}

// Step advances the simulation by one tick.
// A finished round does not advance, and nothing moves before the player's
// first input of a life.
func (g *Game) Step(in Input) {
	if g.lost {
		return
	}
	if in.Dir != (grid.Point{}) || in.Bomb {
		g.started = true
	}
	if !g.started {
		return
	}
	g.coolFire()
	g.burnFuses()
	if in.Bomb {
		g.dropBomb()
	}
	playerBefore := g.player
	g.movePlayer(in.Dir)
	if g.collect() {
		return
	}
	before := make([]grid.Point, len(g.daemons))
	for i, d := range g.daemons {
		before[i] = d.Cell
	}
	g.moveDaemons()
	g.resolveHazards(playerBefore, before)
}

// resolveHazards burns the daemons and the player standing in a blast, and
// catches the player on a daemon's cell or crossing one this tick.
func (g *Game) resolveHazards(playerBefore grid.Point, before []grid.Point) {
	caught := g.Fire(g.player)
	alive := g.daemons[:0]
	for i, d := range g.daemons {
		if g.Fire(d.Cell) {
			chain := g.cells[d.Cell.Y][d.Cell.X].chain
			g.score += PointsDaemon << g.chainKills[chain]
			g.chainKills[chain]++
			continue
		}
		if d.Cell == g.player || d.Cell == playerBefore && before[i] == g.player {
			caught = true
		}
		alive = append(alive, d)
	}
	g.daemons = alive
	if caught {
		g.loseLife()
	}
}

func (g *Game) loseLife() {
	g.lives--
	if g.lives == 0 {
		g.lost = true
		return
	}
	g.resetPositions()
}

func (g *Game) nextLevel() {
	g.score += LevelBonus * g.level
	g.level++
	g.loadLevel()
}

func (g *Game) moveDaemons() {
	for i := range g.daemons {
		d := &g.daemons[i]
		if d.wait++; d.wait < g.daemonTicks {
			continue
		}
		d.wait = 0
		if d.Dir = g.daemonChoice(*d); d.Dir != (grid.Point{}) {
			d.Cell = d.Cell.Add(d.Dir)
		}
	}
}

// daemonChoice is where d steps next: at the player when a chaser sees it,
// else straight on along a corridor, else a random way that does not turn
// back unless it must; zero when boxed in.
func (g *Game) daemonChoice(d Daemon) grid.Point {
	var open, ahead []grid.Point
	for _, dir := range grid.Neighbours {
		if g.walkable(d.Cell.Add(dir)) {
			open = append(open, dir)
			if dir != neg(d.Dir) {
				ahead = append(ahead, dir)
			}
		}
	}
	if len(open) == 0 {
		return grid.Point{}
	}
	if d.Kind == KindChaser {
		if dir, ok := g.sight(d.Cell); ok {
			return dir
		}
	}
	corridor := len(open) == 2 && open[0] == neg(open[1])
	if corridor && slices.Contains(open, d.Dir) {
		return d.Dir
	}
	if len(ahead) == 0 {
		return open[0]
	}
	return ahead[g.rng.Intn(len(ahead))]
}

// sight is the way from p to the player along a clear straight line.
func (g *Game) sight(p grid.Point) (grid.Point, bool) {
	for _, dir := range grid.Neighbours {
		for q := p.Add(dir); g.walkable(q); q = q.Add(dir) {
			if q == g.player {
				return dir, true
			}
		}
	}
	return grid.Point{}, false
}

func (g *Game) dropBomb() {
	if len(g.bombs) < g.capacity && g.bombAt(g.player) < 0 {
		g.bombs = append(g.bombs, Bomb{Cell: g.player, Fuse: FuseTicks, Range: g.power})
	}
}

// bombAt is the index of the bomb on p, or -1.
func (g *Game) bombAt(p grid.Point) int {
	for i, b := range g.bombs {
		if b.Cell == p {
			return i
		}
	}
	return -1
}

func (g *Game) coolFire() {
	for y := range g.cells {
		for x := range g.cells[y] {
			if c := &g.cells[y][x]; c.fire > 0 {
				c.fire--
			}
		}
	}
}

// burnFuses explodes the bombs whose fuse ran out, and every bomb their
// blasts reach in the same tick. Blocks break once the whole chain is done,
// so each blast stops at them and the items they hide survive it.
func (g *Game) burnFuses() {
	for i := range g.bombs {
		g.bombs[i].Fuse--
	}
	var breaking []grid.Point
	exploded := false
	for {
		i := slices.IndexFunc(g.bombs, func(b Bomb) bool { return b.Fuse <= 0 })
		if i < 0 {
			break
		}
		if !exploded {
			exploded = true
			g.chains++
		}
		b := g.bombs[i]
		g.bombs = slices.Delete(g.bombs, i, i+1)
		g.ignite(b.Cell)
		for _, d := range grid.Neighbours {
			p := b.Cell
			for r := 0; r < b.Range; r++ {
				if p = p.Add(d); g.Tile(p) == TilePillar {
					break
				}
				g.ignite(p)
				if c := &g.cells[p.Y][p.X]; c.tile == TileFloor && c.item != ItemExit {
					c.item = ItemNone
				}
				if g.Tile(p) == TileBlock {
					breaking = append(breaking, p)
					break
				}
				if j := g.bombAt(p); j >= 0 {
					g.bombs[j].Fuse = 0
					break
				}
			}
		}
	}
	for _, p := range breaking {
		if c := &g.cells[p.Y][p.X]; c.tile == TileBlock {
			c.tile = TileFloor
			g.score += PointsBlock
		}
	}
}

func (g *Game) ignite(p grid.Point) {
	c := &g.cells[p.Y][p.X]
	c.fire, c.chain = BlastTicks, g.chains
}

// movePlayer walks one cell whenever the walk glide says so; a new direction
// turns at once.
func (g *Game) movePlayer(dir grid.Point) {
	if dir != (grid.Point{}) {
		if dir != g.facing {
			g.walk.Stop()
			g.facing = dir
		}
		g.walk.Press(1)
	}
	if g.walk.Step() == 0 {
		return
	}
	if next := g.player.Add(g.facing); g.walkable(next) {
		g.player = next
	}
}

// collect picks up the power-up the player stands on, or takes the open
// exit and reports it.
func (g *Game) collect() bool {
	c := &g.cells[g.player.Y][g.player.X]
	switch c.item {
	case ItemBomb:
		g.capacity++
	case ItemRange:
		g.power++
	case ItemExit:
		if g.ExitOpen() {
			g.nextLevel()
			return true
		}
		return false
	default:
		return false
	}
	c.item = ItemNone
	return false
}

// walkable is a cell the player or a daemon can step into.
func (g *Game) walkable(p grid.Point) bool {
	return g.Tile(p) == TileFloor && g.bombAt(p) < 0
}

// Tile returns the arena's tile at p; outside the arena is a pillar.
func (g *Game) Tile(p grid.Point) Tile {
	if p.Y < 0 || p.Y >= len(g.cells) || p.X < 0 || p.X >= len(g.cells[p.Y]) {
		return TilePillar
	}
	return g.cells[p.Y][p.X].tile
}

// Item returns what lies on the floor at p; a block hides what it holds.
func (g *Game) Item(p grid.Point) Item {
	if g.Tile(p) != TileFloor {
		return ItemNone
	}
	return g.cells[p.Y][p.X].item
}

// Player returns the player's cell.
func (g *Game) Player() grid.Point { return g.player }

// Bombs returns a copy of the bombs ticking.
func (g *Game) Bombs() []Bomb { return append([]Bomb(nil), g.bombs...) }

// Fire reports a blast burning on p.
func (g *Game) Fire(p grid.Point) bool {
	return g.Tile(p) != TilePillar && g.cells[p.Y][p.X].fire > 0
}

// Capacity is how many bombs the player can have ticking at once.
func (g *Game) Capacity() int { return g.capacity }

// Range is how far the player's next bomb reaches.
func (g *Game) Range() int { return g.power }

// Daemons returns a copy of the daemons alive.
func (g *Game) Daemons() []Daemon { return append([]Daemon(nil), g.daemons...) }

// ExitOpen reports that every daemon is gone, so the exit leads on.
func (g *Game) ExitOpen() bool { return len(g.daemons) == 0 }

func (g *Game) Started() bool { return g.started }
func (g *Game) Score() int    { return g.score }
func (g *Game) Lives() int    { return g.lives }
func (g *Game) Over() bool    { return g.lost }
func (g *Game) Width() int    { return len(g.cells[0]) }
func (g *Game) Height() int   { return len(g.cells) }
func (g *Game) Level() int    { return g.level }

func manhattan(a, b grid.Point) int {
	return max(a.X-b.X, b.X-a.X) + max(a.Y-b.Y, b.Y-a.Y)
}

func neg(p grid.Point) grid.Point { return grid.Point{X: -p.X, Y: -p.Y} }
