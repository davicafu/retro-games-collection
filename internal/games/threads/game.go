// Package threads is the Lemmings-inspired puzzle: threads fork from a
// spawn point and walk on their own through a side view of a machine; the
// player gives some of them jobs so enough reach the join point.
package threads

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
	// SpawnTicks is how often the fork lets a thread out: 1 per second.
	SpawnTicks = 60
	// WalkTicks is how many ticks a thread takes per cell: 5 cells/s.
	WalkTicks = 12
	// FallTicks is how many ticks a fall takes per cell: 15 cells/s.
	FallTicks = 4
	// MaxFall is the longest fall a thread survives, in cells.
	MaxFall = 4

	// DigTicks is how long a digger takes per cell: 2 cells/s.
	DigTicks = 30
	// A builder lays a step every BuildTicks ticks (2.5 steps/s), each a
	// cell ahead of and above the last, BuildSteps in all: a fall off the
	// top of a step built on flat ground is survivable.
	BuildTicks = 24
	BuildSteps = 4

	// SelectRadius is how far from the cursor a thread can be selected,
	// in cells either way.
	SelectRadius = 2
	StartLives   = 3
	PointsSaved  = 100
	PointsLevel  = 500 // for clearing a level

	// CursorSpeed is how fast the cursor moves while a key is held, in
	// cells per glide.Unit ticks: 12 cells/s. CursorGlide is how long it
	// keeps going after a press: a tap moves exactly one cell.
	CursorSpeed = 20
	CursorGlide = 5
)

// Job is what a thread was told to do; JobNone walks.
type Job int

const (
	JobNone  Job = iota
	JobDig       // digs straight down through soft terrain
	JobBlock     // stands still and turns the others around
	JobBuild     // lays a rising step ahead, then walks on
)

var (
	up   = grid.Point{Y: -1}
	down = grid.Point{Y: 1}
)

// Tile is what a cell of a level is made of.
type Tile int

const (
	Empty Tile = iota
	Soft       // can be dug; built steps are soft too
	Metal      // cannot be dug
	Fork       // where threads spawn
	Join       // the exit: a thread reaching it is saved
	Fault      // a hazard: a thread touching it dies
)

// Thread is one walking thread; Dir is -1 or 1.
type Thread struct {
	Pos   grid.Point
	Dir   int
	Job   Job
	fall  int  // cells fallen so far
	built int  // steps laid on this build
	gone  bool // saved or dead this tick
}

// Level is one hand-made puzzle. Map legend: '#' soft terrain, '=' metal,
// 'F' the fork, 'J' the join and '^' a fault. Threads leave the fork
// walking right.
type Level struct {
	Map      []string
	Threads  int // how many leave the fork
	Required int // how many must be saved to clear the level
	Seconds  int // time limit
	// Dig, Block and Build are how many of each job can be given.
	Dig, Block, Build int
}

// Config builds a Game: Levels are played in turn.
type Config struct {
	Levels []Level
}

// Input is the player's intent for one tick: Move holds an arrow press on each axis (-1, 0 or 1), Job is a job to
// give the selected thread, or JobNone, and Restart gives up on the level. Cursor, when set, puts the cursor
// straight on a cell, as a touch would.
type Input struct {
	Move    grid.Point
	Cursor  *grid.Point
	Job     Job
	Restart bool
}

// Game is the headless Threads simulation, advanced one tick at a time.
type Game struct {
	levels []Level
	lvl    Level
	level  int // from 1
	score  int
	lives  int
	over   bool
	won    bool

	tiles  [][]Tile
	width  int
	height int
	fork   grid.Point

	threads []Thread
	tick    int
	spawned int
	saved   int
	lost    int
	allowed [JobBuild + 1]int // jobs left to give, by Job

	cursor grid.Point
	glideX glide.Glide
	glideY glide.Glide
}

func NewGame(cfg Config) *Game {
	g := &Game{
		levels: cfg.Levels, level: 1, lives: StartLives,
		glideX: glide.Glide{Speed: CursorSpeed, Ticks: CursorGlide},
		glideY: glide.Glide{Speed: CursorSpeed, Ticks: CursorGlide},
	}
	g.load()
	return g
}

// load starts the current level afresh.
func (g *Game) load() {
	l := g.levels[g.level-1]
	g.lvl = l
	g.tiles, g.width, g.height = nil, 0, len(l.Map)
	for y, row := range l.Map {
		line := make([]Tile, 0, len(row))
		for x, r := range []rune(row) {
			t := Empty
			switch r {
			case '#':
				t = Soft
			case '=':
				t = Metal
			case 'F':
				t = Fork
				g.fork = grid.Point{X: x, Y: y}
			case 'J':
				t = Join
			case '^':
				t = Fault
			}
			line = append(line, t)
		}
		g.width = max(g.width, len(line))
		g.tiles = append(g.tiles, line)
	}
	// Short rows end in empty cells, so digging and building stay in range.
	for y := range g.tiles {
		g.tiles[y] = append(g.tiles[y], make([]Tile, g.width-len(g.tiles[y]))...)
	}
	g.threads, g.tick, g.spawned, g.saved, g.lost = nil, 0, 0, 0, 0
	g.allowed = [...]int{JobDig: l.Dig, JobBlock: l.Block, JobBuild: l.Build}
	g.cursor = g.fork
	g.glideX.Stop()
	g.glideY.Stop()
}

// Tile is the level at p. Beside and above the level is metal; below it is
// open, so what falls there leaves the machine.
func (g *Game) Tile(p grid.Point) Tile {
	switch {
	case p.Y >= g.height:
		return Empty
	case p.Y < 0 || p.X < 0 || p.X >= g.width:
		return Metal
	}
	return g.tiles[p.Y][p.X]
}

func (g *Game) solid(p grid.Point) bool {
	t := g.Tile(p)
	return t == Soft || t == Metal
}

// Step advances the simulation by one tick. A finished round does not
// advance.
func (g *Game) Step(in Input) {
	if g.over {
		return
	}
	if in.Restart {
		g.fail()
		return
	}
	g.tick++
	if (g.tick-1)%SpawnTicks == 0 && g.spawned < g.lvl.Threads {
		g.spawned++
		g.threads = append(g.threads, Thread{Pos: g.fork, Dir: 1})
	}
	g.moveCursor(in.Move)
	if in.Cursor != nil {
		g.cursor.X = min(max(in.Cursor.X, 0), g.width-1)
		g.cursor.Y = min(max(in.Cursor.Y, 0), g.height-1)
		g.glideX.Stop()
		g.glideY.Stop()
	}
	g.assign(in.Job)
	// Threads move in place, so blockers stay visible to the others.
	for i := range g.threads {
		g.threads[i].gone = !g.move(&g.threads[i])
	}
	g.threads = slices.DeleteFunc(g.threads, func(t Thread) bool { return t.gone })
	if g.TimeLeft() == 0 || g.spawned == g.lvl.Threads && !slices.ContainsFunc(g.threads, walking) {
		g.finish()
	}
}

// walking reports a thread that may still reach the join: any but a blocker.
func walking(t Thread) bool { return t.Job != JobBlock }

// finish ends the level: with enough threads saved it scores them and goes
// on to the next level, or wins after the last one; otherwise it fails.
func (g *Game) finish() {
	if g.saved < g.lvl.Required {
		g.fail()
		return
	}
	g.score += g.saved*PointsSaved + PointsLevel
	if g.level == len(g.levels) {
		g.over, g.won = true, true
		return
	}
	g.level++
	g.load()
}

// fail costs a life and replays the level, or ends the round on the last.
func (g *Game) fail() {
	if g.lives--; g.lives == 0 {
		g.over = true
		return
	}
	g.load()
}

// move advances one thread and reports whether it is still in the level:
// it is not once saved or dead.
func (g *Game) move(t *Thread) bool {
	if !g.solid(t.Pos.Add(down)) {
		// Whatever it was doing, a falling thread is a walker again.
		t.Job = JobNone
		if g.tick%FallTicks != 0 {
			return true
		}
		t.Pos = t.Pos.Add(down)
		t.fall++
		if t.Pos.Y >= g.height {
			return g.die()
		}
		if g.solid(t.Pos.Add(down)) {
			if t.fall > MaxFall {
				return g.die()
			}
			t.fall = 0
		}
		return g.arrive(t)
	}
	switch t.Job {
	case JobDig:
		if g.tick%DigTicks == 0 {
			g.dig(t)
		}
		return true
	case JobBlock:
		return true
	case JobBuild:
		if g.tick%BuildTicks == 0 {
			g.build(t)
		}
		return true
	}
	if g.tick%WalkTicks != 0 {
		return true
	}
	next := t.Pos.Add(grid.Point{X: t.Dir})
	switch {
	case !g.solid(next) && !g.blocked(next):
		t.Pos = next
	case g.solid(next) && !g.solid(next.Add(up)) && !g.solid(t.Pos.Add(up)) && !g.blocked(next.Add(up)):
		t.Pos = next.Add(up)
	default:
		t.Dir = -t.Dir
	}
	return g.arrive(t)
}

// dig clears the soft cell below and steps into it; metal ends the job.
func (g *Game) dig(t *Thread) {
	below := t.Pos.Add(down)
	if g.Tile(below) != Soft {
		t.Job = JobNone
		return
	}
	g.tiles[below.Y][below.X] = Empty
	t.Pos = below
}

// build lays a soft step ahead and climbs onto it; a wall, or no room to
// climb, ends the job, and so does the last step.
func (g *Game) build(t *Thread) {
	step := t.Pos.Add(grid.Point{X: t.Dir})
	if g.Tile(step) != Empty || g.solid(step.Add(up)) || g.solid(t.Pos.Add(up)) {
		t.Job = JobNone
		return
	}
	g.tiles[step.Y][step.X] = Soft
	t.Pos = step.Add(up)
	if t.built++; t.built == BuildSteps {
		t.Job = JobNone
	}
}

// blocked reports a blocker standing at p.
func (g *Game) blocked(p grid.Point) bool {
	for _, t := range g.threads {
		if t.Job == JobBlock && t.Pos == p {
			return true
		}
	}
	return false
}

func (g *Game) moveCursor(m grid.Point) {
	if m.X != 0 {
		g.glideX.Press(m.X)
	}
	if m.Y != 0 {
		g.glideY.Press(m.Y)
	}
	g.cursor.X = min(max(g.cursor.X+g.glideX.Step(), 0), g.width-1)
	g.cursor.Y = min(max(g.cursor.Y+g.glideY.Step(), 0), g.height-1)
}

// selected is the index of the thread a job would go to: the walker
// standing nearest the cursor, within SelectRadius; ties go to the first
// out of the fork. It is -1 when there is none.
func (g *Game) selected() int {
	best, bestDist := -1, SelectRadius+1
	for i, t := range g.threads {
		if t.Job != JobNone || !g.solid(t.Pos.Add(down)) {
			continue
		}
		d := max(abs(t.Pos.X-g.cursor.X), abs(t.Pos.Y-g.cursor.Y))
		if d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

// assign gives job j to the selected thread, if any is left to give.
func (g *Game) assign(j Job) {
	i := g.selected()
	if j == JobNone || i < 0 || g.allowed[j] == 0 {
		return
	}
	g.allowed[j]--
	g.threads[i].Job, g.threads[i].built = j, 0
}

func abs(n int) int { return max(n, -n) }

// arrive saves a thread on the join and kills one on a fault.
func (g *Game) arrive(t *Thread) bool {
	switch g.Tile(t.Pos) {
	case Join:
		g.saved++
		return false
	case Fault:
		return g.die()
	}
	return true
}

func (g *Game) die() bool {
	g.lost++
	return false
}

func (g *Game) Threads() []Thread { return append([]Thread(nil), g.threads...) }
func (g *Game) Saved() int        { return g.saved }
func (g *Game) Lost() int         { return g.lost }
func (g *Game) Width() int        { return g.width }
func (g *Game) Height() int       { return g.height }

// Allowance is how many more of job j can be given on this level.
func (g *Game) Allowance(j Job) int { return g.allowed[j] }
func (g *Game) Cursor() grid.Point  { return g.cursor }

// Selected is the thread a job would go to now, if any.
func (g *Game) Selected() (Thread, bool) {
	if i := g.selected(); i >= 0 {
		return g.threads[i], true
	}
	return Thread{}, false
}

func (g *Game) Level() int { return g.level }
func (g *Game) Score() int { return g.score }
func (g *Game) Lives() int { return g.lives }
func (g *Game) Over() bool { return g.over }
func (g *Game) Won() bool  { return g.won }

// Required is how many threads the level needs saved.
func (g *Game) Required() int { return g.lvl.Required }

// TimeLeft is how many ticks remain before the level's time limit.
func (g *Game) TimeLeft() int { return g.lvl.Seconds*60 - g.tick }
