// Package partition is a Qix/Xonix-inspired game: claim disk space by
// drawing lines across the open area while scanners bounce around it.
package partition

import (
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/glide"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// TickPeriod is how often the game steps; every speed below is tuned to it.
const TickPeriod = time.Second / 60

const (
	// Width and Height are the field's, the claimed border included;
	// Border is how thick that border starts.
	Width, Height = 40, 18
	Border        = 2

	// Goal is the percentage of the open area to claim to pass a level.
	Goal       = 75
	StartLives = 3

	// WalkSpeed is how fast the player moves, in cells per glide.Unit
	// ticks: 12 cells/s. WalkGlide is how long a press keeps going on the
	// claimed space: long enough to join key repeats, short enough that a
	// tap moves exactly one cell. While drawing the player never stops.
	WalkSpeed = 20
	WalkGlide = 4

	// ScannerTicks and CrawlerTicks are the ticks a scanner and a crawler
	// take per diagonal step: 10 and 7.5 steps a second.
	ScannerTicks = 6
	CrawlerTicks = 8

	// CrashTicks is how long a crash shows, with everything frozen, before
	// it costs the life: half a second.
	CrashTicks = 30

	// PointsLevel times the level is the bonus for passing it; every
	// claimed cell scores a point.
	PointsLevel = 1000
)

// The four directions the player moves in.
var (
	Up    = grid.Neighbours[0]
	Left  = grid.Neighbours[1]
	Down  = grid.Neighbours[2]
	Right = grid.Neighbours[3]
)

// Start is where the player starts a level and comes back after a crash
// on the claimed space.
var Start = grid.Point{X: Width / 2, Y: 0}

// Rand places the scanners; *math/rand.Rand satisfies it.
type Rand interface{ Intn(n int) int }

// Kind is what a cell of the field holds.
type Kind uint8

const (
	Open    Kind = iota // free space, where the scanners bounce
	Claimed             // the player's, where the crawlers walk
	Line                // the line being drawn
)

// Enemy is a scanner or a crawler: where it is and its diagonal step.
type Enemy struct{ Cell, Vel grid.Point }

// Input is one tick's key: the direction pressed, or none.
type Input struct{ Dir grid.Point }

// Config sets up a game. Scanners and Crawlers place the first level's
// enemies, for tests; nil picks them at random, an empty slice means none.
type Config struct {
	Rand               Rand
	Scanners, Crawlers []Enemy
}

type Game struct {
	rng   Rand
	cells [Height][Width]Kind

	player  grid.Point
	heading grid.Point // the direction the walk glide moves
	walk    glide.Glide
	line    []grid.Point
	from    grid.Point // the claimed cell the line left from

	scanners, crawlers []Enemy
	crawlersFrom       []Enemy // where the crawlers go back after a crash
	enemyTicks         int

	level, lives, score int
	claimed             int // open cells claimed this level
	crash               int // ticks the crash still shows, 0 if none
	over                bool
}

func NewGame(cfg Config) *Game {
	g := &Game{rng: cfg.Rand, lives: StartLives}
	g.startLevel(1)
	if cfg.Scanners != nil {
		g.scanners = append([]Enemy(nil), cfg.Scanners...)
	}
	if cfg.Crawlers != nil {
		g.crawlers = append([]Enemy(nil), cfg.Crawlers...)
		g.crawlersFrom = append([]Enemy(nil), cfg.Crawlers...)
	}
	return g
}

// area is how many cells are open when a level starts.
const area = (Width - 2*Border) * (Height - 2*Border)

// startLevel lays the claimed border, puts the player at the start and
// spreads the level's enemies: one scanner more than the level, and a
// crawler for every two levels passed.
func (g *Game) startLevel(level int) {
	g.level, g.claimed = level, 0
	for y := range g.cells {
		for x := range g.cells[y] {
			g.cells[y][x] = Open
			if x < Border || y < Border || x >= Width-Border || y >= Height-Border {
				g.cells[y][x] = Claimed
			}
		}
	}
	g.player, g.line = Start, nil
	g.walk = glide.Glide{Speed: WalkSpeed, Ticks: WalkGlide}
	g.scanners = g.scanners[:0]
	for range level + 1 {
		g.scanners = append(g.scanners, Enemy{
			Cell: grid.Point{X: Border + g.rng.Intn(Width-2*Border), Y: Border + 2 + g.rng.Intn(Height-2*Border-2)},
			Vel:  grid.Point{X: 1 - 2*g.rng.Intn(2), Y: 1 - 2*g.rng.Intn(2)},
		})
	}
	g.crawlersFrom = g.crawlersFrom[:0]
	for i := range level / 2 {
		corner := grid.Point{X: Width - 1 - i%2*(Width-1), Y: Height - 1}
		g.crawlersFrom = append(g.crawlersFrom, Enemy{Cell: corner, Vel: grid.Point{X: 1 - 2*(1-i%2), Y: -1}})
	}
	g.crawlers = append(g.crawlers[:0], g.crawlersFrom...)
	g.enemyTicks = 0
}

// Step advances one tick: the crash, if one shows, or the player and then
// the enemies.
func (g *Game) Step(in Input) {
	if g.over {
		return
	}
	if g.crash > 0 {
		if g.crash--; g.crash == 0 {
			g.loseLife()
		}
		return
	}
	g.movePlayer(in.Dir)
	if g.crash > 0 || g.hit() {
		return
	}
	g.enemyTicks++
	if g.enemyTicks%ScannerTicks == 0 {
		for i, s := range g.scanners {
			g.scanners[i] = bounce(s, func(p grid.Point) bool { return g.Kind(p) != Claimed })
		}
	}
	if g.enemyTicks%CrawlerTicks == 0 {
		for i, c := range g.crawlers {
			g.crawlers[i] = bounce(c, func(p grid.Point) bool { return inside(p) && g.Kind(p) == Claimed })
		}
	}
	g.hit()
}

// movePlayer turns to the pressed direction, unless it turns back on the
// line, and moves one cell whenever the walk glide says so. While drawing
// the glide never runs out.
func (g *Game) movePlayer(dir grid.Point) {
	drawing := g.Drawing()
	if dir != (grid.Point{}) && !(drawing && dir == (grid.Point{X: -g.heading.X, Y: -g.heading.Y})) {
		g.heading = dir
		g.walk.Press(1)
	} else if drawing {
		g.walk.Press(1)
	}
	if g.walk.Step() == 0 {
		return
	}
	next := g.player.Add(g.heading)
	switch {
	case !inside(next):
		g.walk.Stop()
	case g.Kind(next) == Line:
		g.player = next
		g.crash = CrashTicks
	case g.Kind(next) == Open:
		if !drawing {
			g.from = g.player
		}
		g.player = next
		g.cells[next.Y][next.X] = Line
		g.line = append(g.line, next)
	default:
		g.player = next
		if drawing {
			g.walk.Stop()
			g.close()
		}
	}
}

// close claims the line and every open cell no scanner can reach, and
// passes the level once the Goal is claimed.
func (g *Game) close() {
	reach := make([]grid.DistanceField, len(g.scanners))
	for i, s := range g.scanners {
		reach[i] = grid.Distances(Width, Height, s.Cell, func(p grid.Point) bool { return g.Kind(p) == Open })
	}
	gained := len(g.line)
	for _, p := range g.line {
		g.cells[p.Y][p.X] = Claimed
	}
	g.line = nil
	for y := range g.cells {
	cells:
		for x, k := range g.cells[y] {
			if k != Open {
				continue
			}
			for _, r := range reach {
				if r.At(grid.Point{X: x, Y: y}) != grid.Unreachable {
					continue cells
				}
			}
			g.cells[y][x] = Claimed
			gained++
		}
	}
	g.claimed += gained
	g.score += gained
	if g.Percent() >= Goal {
		g.score += PointsLevel * g.level
		g.startLevel(g.level + 1)
	}
}

// hit starts the crash when a scanner touches the player or the line, or
// a crawler touches the player.
func (g *Game) hit() bool {
	for _, s := range g.scanners {
		if s.Cell == g.player || g.Kind(s.Cell) == Line {
			g.crash = CrashTicks
		}
	}
	for _, c := range g.crawlers {
		if c.Cell == g.player {
			g.crash = CrashTicks
		}
	}
	return g.crash > 0
}

// loseLife takes a life once the crash has shown: the line is wiped and
// the player goes back where it started, or to the start, and the
// crawlers to their corners.
func (g *Game) loseLife() {
	if g.lives--; g.lives == 0 {
		g.over = true
		return
	}
	g.player = Start
	if g.Drawing() {
		g.player = g.from
	}
	for _, p := range g.line {
		g.cells[p.Y][p.X] = Open
	}
	g.line = nil
	g.walk.Stop()
	g.crawlers = append(g.crawlers[:0], g.crawlersFrom...)
	g.enemyTicks = 0
}

// bounce moves e one diagonal step over the cells where ok holds, turning
// off whatever blocks it; boxed in, it stays put.
func bounce(e Enemy, ok func(grid.Point) bool) Enemy {
	v := e.Vel
	if !ok(grid.Point{X: e.Cell.X + v.X, Y: e.Cell.Y}) {
		v.X = -v.X
	}
	if !ok(grid.Point{X: e.Cell.X, Y: e.Cell.Y + v.Y}) {
		v.Y = -v.Y
	}
	if !ok(e.Cell.Add(v)) {
		v = grid.Point{X: -v.X, Y: -v.Y}
	}
	if next := e.Cell.Add(v); ok(next) {
		e.Cell = next
	}
	e.Vel = v
	return e
}

func inside(p grid.Point) bool { return p.X >= 0 && p.X < Width && p.Y >= 0 && p.Y < Height }

// Kind is what the cell at p holds; outside the field it is Claimed.
func (g *Game) Kind(p grid.Point) Kind {
	if !inside(p) {
		return Claimed
	}
	return g.cells[p.Y][p.X]
}

func (g *Game) Player() grid.Point { return g.player }

// Drawing reports that the player is out in the open, drawing a line.
func (g *Game) Drawing() bool { return len(g.line) > 0 }

// Line is the line being drawn, from where it left the claimed space.
func (g *Game) Line() []grid.Point { return g.line }

func (g *Game) Scanners() []Enemy { return g.scanners }
func (g *Game) Crawlers() []Enemy { return g.crawlers }
func (g *Game) Lives() int        { return g.lives }
func (g *Game) Level() int        { return g.level }
func (g *Game) Score() int        { return g.score }

// Percent is how much of the level's open area is claimed.
func (g *Game) Percent() int { return g.claimed * 100 / area }

// Crashed reports that a crash is showing.
func (g *Game) Crashed() bool { return g.crash > 0 }

// Over reports that the last life was lost and its crash has shown.
func (g *Game) Over() bool { return g.over }
