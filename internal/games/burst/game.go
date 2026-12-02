// Package burst is the Puzzle Bobble-inspired game: a cluster of packets
// hangs from the ceiling, and the player fires packets from a launcher at
// the bottom; three or more of a colour touching pop, and whatever no
// longer hangs from the ceiling falls.
package burst

import (
	"math"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/glide"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/motion"
)

// TickPeriod is the real time one Step stands for; every per-tick constant
// below is tuned to it.
const TickPeriod = time.Second / 60

// Physics runs in integer units where a column is CellW wide and a row
// CellH tall: terminal cells are about twice as tall as wide, so a packet,
// two columns by one row, is round on screen.
const (
	CellW    = 1000
	CellH    = 2000
	Diameter = 2 * CellW
)

const (
	// Cols packets to a row. Rows are a hex grid: odd rows sit half a
	// packet to the right, so the playfield is one column wider than a row.
	Cols  = 10
	Width = 2*Cols + 1
	// Rows is the playfield's height; the launcher sits on its last row,
	// and a packet that reaches LineRow, just above, ends the run.
	Rows    = 18
	LineRow = Rows - 2

	// The aim is in degrees from straight up, negative to the left. A tap
	// turns it one degree; a held key sweeps it at 45 degrees a second,
	// gliding for 100 ms after each repeat so the repeats join up.
	AimLimit       = 70
	AimSpeed       = 75
	AimGlide       = 6
	AimRepeatTicks = 6

	// ShotSpeed is 900 units a tick, 27 rows a second: a shot crosses the
	// playfield in about two thirds of a second. It moves in shotSubsteps
	// so it never skips past a packet.
	ShotSpeed    = 900
	shotSubsteps = 3
	// StickDist is how near a packet's centre a shot sticks: a little less
	// than a packet across, so a shot can slip through a narrow gap.
	StickDist = 1600

	// GuideDots is how many dots, a packet apart, show the aim.
	GuideDots = 4

	PointsPop  = 10
	PointsDrop = 20
	// PointsClear times the level is the bonus for clearing the board.
	PointsClear = 500
)

// Colours is how many colours level n uses: 4 at first, up to all 6.
func Colours(n int) int { return min(3+n, int(White)) }

// StartRows is how many full rows hang from the ceiling at level n.
func StartRows(n int) int { return min(4+n, 8) }

// ShotsPerDrop is how many shots level n allows between ceiling drops: 8
// at first, down to 4.
func ShotsPerDrop(n int) int { return max(9-n, 4) }

// Colour is a packet's colour; None is an empty cell.
type Colour int8

const (
	None Colour = iota
	Red
	Yellow
	Green
	Blue
	Magenta
	White
)

// Rand is the randomness the levels and colours need; *math/rand.Rand
// satisfies it.
type Rand interface {
	Intn(n int) int
}

// Shot is the packet in flight.
type Shot struct {
	motion.Body
	Colour Colour
}

// Cell is a playfield column and row, as a tap reports it.
type Cell struct{ Col, Row int }

// Input is the player's intent for one tick. Turn is a key press, -1, 0
// or 1, that turns the aim; Aim, when set, points it at a cell instead, as
// a touch would.
type Input struct {
	Turn int
	Aim  *Cell
	Fire bool
}

// Config builds a Game. Layout, when set, replaces level 1's cluster: a
// string per row, a letter per packet (R Y G B M W, anything else empty).
// Loaded and Next, when set, are the first two packets to fire.
type Config struct {
	Rand         Rand
	Layout       []string
	Loaded, Next Colour
}

// Game is the headless Burst simulation, advanced one tick at a time.
type Game struct {
	rng Rand
	// grid is the cluster by row and column, row 0 against the ceiling; an
	// array, so a copy of the Game is a separate game.
	grid [Rows][Cols]Colour
	drop int // rows the ceiling has come down

	aim          int
	turn         axis
	shot         Shot
	flying       bool
	loaded, next Colour

	level, score int
	shotsLeft    int // before the ceiling comes down
	fired        int // shots fired this level
	over         bool
}

func NewGame(cfg Config) *Game {
	g := &Game{rng: cfg.Rand, turn: axis{glide: glide.Glide{Speed: AimSpeed, Ticks: AimGlide}}}
	g.startLevel(1)
	if cfg.Layout != nil {
		g.grid = [Rows][Cols]Colour{}
		for r, line := range cfg.Layout {
			for c, ch := range line {
				for k, l := range "RYGBMW" {
					if ch == l {
						g.grid[r][c] = Colour(k + 1)
					}
				}
			}
		}
		g.loaded, g.next = g.pick(), g.pick()
	}
	if cfg.Loaded != None {
		g.loaded = cfg.Loaded
	}
	if cfg.Next != None {
		g.next = cfg.Next
	}
	return g
}

// startLevel hangs level n's cluster and raises the ceiling.
func (g *Game) startLevel(n int) {
	g.level, g.drop, g.fired = n, 0, 0
	g.shotsLeft = ShotsPerDrop(n)
	g.grid = [Rows][Cols]Colour{}
	for r := range StartRows(n) {
		for c := range Cols {
			g.grid[r][c] = Colour(1 + g.rng.Intn(Colours(n)))
		}
	}
	g.loaded, g.next = g.pick(), g.pick()
}

// pick is a random colour among those still on the board.
func (g *Game) pick() Colour {
	var on []Colour
	for colour := Red; colour <= White; colour++ {
		if g.has(colour) {
			on = append(on, colour)
		}
	}
	if len(on) == 0 {
		return None
	}
	return on[g.rng.Intn(len(on))]
}

func (g *Game) has(colour Colour) bool {
	for r := range Rows {
		for c := range Cols {
			if g.grid[r][c] == colour {
				return true
			}
		}
	}
	return false
}

// Step advances the simulation by one tick.
// A finished game does not advance.
func (g *Game) Step(in Input) {
	if g.over {
		return
	}
	g.aim += g.turn.step(in.Turn)
	if in.Aim != nil {
		g.aim = aimAt(*in.Aim)
		g.turn.glide.Stop()
	}
	g.aim = min(max(g.aim, -AimLimit), AimLimit)
	if in.Fire && !g.flying {
		g.flying = true
		g.shot = Shot{Body: motion.Body{Pos: launcher(), Vel: aims[g.aim+AimLimit].Scale(ShotSpeed, motion.Unit)}, Colour: g.loaded}
	}
	if g.flying {
		g.moveShot()
	}
}

// moveShot moves the shot on, bouncing it off the side walls, until it
// touches the ceiling or a packet and sticks.
func (g *Game) moveShot() {
	lo, hi := Diameter/2, Width*CellW-Diameter/2
	for range shotSubsteps {
		p := &g.shot.Pos
		*p = p.Add(g.shot.Vel.Scale(1, shotSubsteps))
		if p.X < lo {
			p.X, g.shot.Vel.X = 2*lo-p.X, -g.shot.Vel.X
		}
		if p.X > hi {
			p.X, g.shot.Vel.X = 2*hi-p.X, -g.shot.Vel.X
		}
		if p.Y-Diameter/2 <= g.drop*CellH || g.touches(*p) {
			g.stick()
			return
		}
	}
}

func (g *Game) touches(p motion.Vec) bool {
	for r := range Rows {
		for c := range Cols {
			if g.grid[r][c] != None && near(g.centre(r, c), p, StickDist) {
				return true
			}
		}
	}
	return false
}

// stick puts the shot in the nearest free cell that hangs from the ceiling
// or a packet, pops its colour group, drops what no longer hangs, then
// passes the level, lowers the ceiling or ends the run.
func (g *Game) stick() {
	g.flying = false
	g.fired++
	best := [2]int{-1, -1}
	for r := range Rows - g.drop {
		for c := range Cols {
			if g.grid[r][c] != None || (r > 0 && !g.anyNeighbour(r, c)) {
				continue
			}
			if best[0] < 0 || dist2(g.centre(r, c), g.shot.Pos) < dist2(g.centre(best[0], best[1]), g.shot.Pos) {
				best = [2]int{r, c}
			}
		}
	}
	if best[0] < 0 {
		g.over = true
		return
	}
	r, c := best[0], best[1]
	g.grid[r][c] = g.shot.Colour
	if group := g.connected(r, c, true); len(group) >= 3 {
		for _, p := range group {
			g.grid[p[0]][p[1]] = None
		}
		g.score += len(group) * PointsPop
		g.dropLoose()
	}
	if g.empty() {
		g.score += PointsClear * g.level
		g.startLevel(g.level + 1)
		return
	}
	if g.shotsLeft--; g.shotsLeft == 0 {
		g.drop++
		g.shotsLeft = ShotsPerDrop(g.level)
	}
	for r := range Rows {
		for c := range Cols {
			if g.grid[r][c] != None && r+g.drop >= LineRow {
				g.over = true
			}
		}
	}
	if !g.has(g.next) {
		g.next = g.pick()
	}
	g.loaded, g.next = g.next, g.pick()
}

// dropLoose removes, for a bonus each, the packets that no longer connect
// to the ceiling.
func (g *Game) dropLoose() {
	hanging := map[[2]int]bool{}
	for c := range Cols {
		if g.grid[0][c] != None && !hanging[[2]int{0, c}] {
			for _, p := range g.connected(0, c, false) {
				hanging[p] = true
			}
		}
	}
	for r := range Rows {
		for c := range Cols {
			if g.grid[r][c] != None && !hanging[[2]int{r, c}] {
				g.grid[r][c] = None
				g.score += PointsDrop
			}
		}
	}
}

// connected is the group of packets reachable from r, c: of its colour
// only when sameColour.
func (g *Game) connected(r, c int, sameColour bool) [][2]int {
	colour := g.grid[r][c]
	seen := map[[2]int]bool{{r, c}: true}
	group := [][2]int{{r, c}}
	for i := 0; i < len(group); i++ {
		for _, n := range neighbours(group[i][0], group[i][1]) {
			if k := g.grid[n[0]][n[1]]; !seen[n] && k != None && (!sameColour || k == colour) {
				seen[n] = true
				group = append(group, n)
			}
		}
	}
	return group
}

func (g *Game) anyNeighbour(r, c int) bool {
	for _, n := range neighbours(r, c) {
		if g.grid[n[0]][n[1]] != None {
			return true
		}
	}
	return false
}

func (g *Game) empty() bool {
	for r := range Rows {
		for c := range Cols {
			if g.grid[r][c] != None {
				return false
			}
		}
	}
	return true
}

// neighbours are the up to six cells touching r, c on the grid; odd rows
// sit half a packet right of even ones.
func neighbours(r, c int) [][2]int {
	left := c - 1 + r%2 // the left one of the two touching cells above and below
	var out [][2]int
	for _, n := range [][2]int{{r, c - 1}, {r, c + 1}, {r - 1, left}, {r - 1, left + 1}, {r + 1, left}, {r + 1, left + 1}} {
		if n[0] >= 0 && n[0] < Rows && n[1] >= 0 && n[1] < Cols {
			out = append(out, n)
		}
	}
	return out
}

// centre is where the packet in row r, column c sits, in units.
func (g *Game) centre(r, c int) motion.Vec {
	return motion.Vec{X: (2*c + 1 + r%2) * CellW, Y: (r+g.drop)*CellH + CellH/2}
}

// launcher is where shots start: the middle of the bottom row.
func launcher() motion.Vec { return motion.Vec{X: Width * CellW / 2, Y: (Rows-1)*CellH + CellH/2} }

// aims are the unit vectors, scaled by motion.Unit, of every aim from
// -AimLimit to AimLimit degrees. Rounded once to integers, so the
// simulation itself never touches floating point.
var aims = func() (v [2*AimLimit + 1]motion.Vec) {
	for i := range v {
		rad := float64(i-AimLimit) * math.Pi / 180
		v[i] = motion.Vec{X: int(math.Round(math.Sin(rad) * motion.Unit)), Y: -int(math.Round(math.Cos(rad) * motion.Unit))}
	}
	return v
}()

// aimAt is the aim that points closest to the centre of a cell.
func aimAt(cell Cell) int {
	d := sub(motion.Vec{X: cell.Col*CellW + CellW/2, Y: cell.Row*CellH + CellH/2}, launcher())
	best := 0
	for i, v := range aims {
		if v.X*d.X+v.Y*d.Y > aims[best].X*d.X+aims[best].Y*d.Y {
			best = i
		}
	}
	return best - AimLimit
}

// axis turns the aim: a tap steps exactly one degree, and a held key's
// repeats glide.
type axis struct {
	glide  glide.Glide
	dir    int // the last press, -1 or 1
	repeat int // ticks left in which the same press is a repeat
}

// step takes this tick's press, -1, 0 or 1, and returns the turn.
func (a *axis) step(press int) int {
	move := 0
	switch {
	case press != 0 && (a.repeat == 0 || press != a.dir):
		a.glide.Stop()
		move = press
	case press != 0:
		a.glide.Press(press)
		move = a.glide.Step()
	default:
		move = a.glide.Step()
	}
	if press != 0 {
		a.dir, a.repeat = press, AimRepeatTicks
	} else if a.repeat > 0 {
		a.repeat--
	}
	return move
}

func sub(a, b motion.Vec) motion.Vec { return motion.Vec{X: a.X - b.X, Y: a.Y - b.Y} }

func dist2(a, b motion.Vec) int { d := sub(a, b); return d.X*d.X + d.Y*d.Y }

func near(a, b motion.Vec, r int) bool { return dist2(a, b) < r*r }

// At is the packet in row r, column c of the cluster, None if empty; row 0
// hangs from the ceiling, which is Drop rows down.
func (g *Game) At(r, c int) Colour { return g.grid[r][c] }

// Centre is where the packet in row r, column c is drawn, in units.
func (g *Game) Centre(r, c int) motion.Vec { return g.centre(r, c) }

// Shot is the packet in flight, if any.
func (g *Game) Shot() (Shot, bool) { return g.shot, g.flying }

func (g *Game) Aim() int       { return g.aim }
func (g *Game) Loaded() Colour { return g.loaded }
func (g *Game) Next() Colour   { return g.next }
func (g *Game) Drop() int      { return g.drop }
func (g *Game) Level() int     { return g.level }
func (g *Game) Score() int     { return g.score }
func (g *Game) Over() bool     { return g.over }

// Fresh reports a level nobody has fired at yet.
func (g *Game) Fresh() bool { return g.fired == 0 }
