// Package patch is the Missile Command-inspired game: exploits rain down on
// a row of servers, and the player fires patches from three uplinks that
// burst where they are aimed, neutralising every exploit they catch.
package patch

import (
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/glide"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/motion"
)

// TickPeriod is the real time one Step stands for; every per-tick constant
// below is tuned to it.
const TickPeriod = time.Second / 60

// Physics runs in integer units where a cell is CellW wide and CellH tall:
// terminal cells are about twice as tall as wide, so bursts are round on
// screen and speeds look the same in every direction.
const (
	CellW = 1000
	CellH = 2000
)

const (
	Servers          = 6
	Uplinks          = 3
	PatchesPerUplink = 10

	// A tap moves the crosshair one cell. A held key glides it like
	// Breach's injector: 40 cells/s across, and 20 rows/s up and down,
	// which is the same speed on screen, for 100 ms after each repeat, so
	// the repeats join into continuous motion.
	AimSpeedX = 67
	AimSpeedY = 33
	AimGlide  = 6
	// AimRepeatTicks is how soon after a press the same press counts as the
	// held key repeating rather than a new tap: 100 ms, slower than any
	// usual key repeat.
	AimRepeatTicks = 6

	// PatchSpeed is 72 cells/s across, 36 rows/s up: a patch crosses the
	// sky in about half a second, quick but still seen flying.
	PatchSpeed   = 1200
	FireCooldown = 6

	// A burst grows to BurstRadius (3.5 cells across, 1.75 rows up and
	// down) in 0.4 s and shrinks back in 0.6 s.
	BurstRadius      = 3500
	BurstGrowTicks   = 24
	BurstShrinkTicks = 36

	// WaveDelay is the pause between clearing a wave and the next: 2 s.
	WaveDelay = 120
	// From SplitFromWave, one exploit in SplitOneIn splits mid-flight into
	// two or three.
	SplitFromWave = 3
	SplitOneIn    = 4

	PointsExploit = 25
	// A cleared wave scores each server still up and each patch unused.
	PointsServer = 100
	PointsPatch  = 5
	// BonusServerEvery points bank a spare server, which rebuilds a lost
	// one at the start of the next wave.
	BonusServerEvery = 10000
)

// Multiplier is wave n's score multiplier: ×1 for waves 1–2, ×2 for 3–4
// and so on, up to ×6.
func Multiplier(n int) int { return min((n+1)/2, 6) }

// ExploitsAtWave is how many exploits wave n sends, before any split.
func ExploitsAtWave(n int) int { return min(8+2*(n-1), 20) }

// SpawnTicks is how often wave n sends an exploit: every 1.33 s at first,
// down to every 0.5 s.
func SpawnTicks(n int) int { return max(80-6*(n-1), 30) }

// ExploitSpeed is wave n's exploit speed in units per tick: wave 1 falls
// through the sky in about 6 s, each wave 12% faster, up to 2.5 times.
func ExploitSpeed(n int) int { return 100 * (100 + min(12*(n-1), 150)) / 100 }

// Rand is the randomness the waves need; *math/rand.Rand satisfies it.
type Rand interface {
	Intn(n int) int
}

// Site is a server or an uplink on the bottom row, centred on Col. A server
// is Up until an exploit hits it; an uplink fires its Patches, and a hit
// empties it for the rest of the wave.
type Site struct {
	Col     int
	Uplink  bool
	Up      bool
	Patches int
}

// Exploit falls in a straight line from From towards the site Target.
type Exploit struct {
	motion.Body
	From   motion.Vec
	Target int // index into Sites
	// SplitY is the height at which it splits into several exploits; 0
	// when it does not split.
	SplitY int
}

// Patch flies from an uplink straight to Aim, where it bursts.
type Patch struct {
	motion.Body
	Aim motion.Vec
}

// Burst is a growing then shrinking circle at Pos, Age ticks old.
type Burst struct {
	Pos motion.Vec
	Age int
}

// Radius is how far from Pos the burst reaches at its age.
func (b Burst) Radius() int {
	if b.Age <= BurstGrowTicks {
		return BurstRadius * b.Age / BurstGrowTicks
	}
	return max(0, BurstRadius*(BurstGrowTicks+BurstShrinkTicks-b.Age)/BurstShrinkTicks)
}

// Config builds a Game. Exploits, when set, replace the first wave.
type Config struct {
	Cols, Rows int
	Rand       Rand
	Exploits   []Exploit
}

// Game is the headless Patch simulation, advanced one tick at a time.
type Game struct {
	cols, rows int
	rng        Rand

	sites    []Site
	exploits []Exploit

	aim        Cell
	aimX, aimY axis
	cooldown   int
	patches    []Patch
	bursts     []Burst

	wave       int
	toSpawn    int // exploits the wave has still to send
	spawnTimer int
	waiting    int // ticks left of the pause between waves

	score, bonus int // bonus is the last cleared wave's
	nextSpare    int // the score that banks the next spare server
	spares       int
	over         bool
}

func NewGame(cfg Config) *Game {
	g := &Game{
		cols: cfg.Cols, rows: cfg.Rows, rng: cfg.Rand,
		aim:       Cell{Col: cfg.Cols / 2, Row: cfg.Rows / 2},
		aimX:      axis{glide: glide.Glide{Speed: AimSpeedX, Ticks: AimGlide}},
		aimY:      axis{glide: glide.Glide{Speed: AimSpeedY, Ticks: AimGlide}},
		nextSpare: BonusServerEvery,
	}
	// Nine sites spread evenly, an uplink at both ends and in the middle.
	n := Servers + Uplinks
	for i := range n {
		g.sites = append(g.sites, Site{Col: (2*i + 1) * cfg.Cols / (2 * n), Uplink: i%(n/2) == 0, Up: true})
	}
	g.startWave(1)
	if cfg.Exploits != nil {
		g.exploits = append([]Exploit(nil), cfg.Exploits...)
		g.toSpawn = 0
	}
	return g
}

// startWave refills every uplink, rebuilds lost servers with the banked
// spares and lines up wave n's exploits.
func (g *Game) startWave(n int) {
	g.wave = n
	g.toSpawn, g.spawnTimer = ExploitsAtWave(n), SpawnTicks(n)
	for i, s := range g.sites {
		switch {
		case s.Uplink:
			g.sites[i].Patches = PatchesPerUplink
		case !s.Up && g.spares > 0:
			g.sites[i].Up = true
			g.spares--
		}
	}
}

// endWave scores the surviving servers and unused patches, then pauses.
func (g *Game) endWave() {
	g.bonus = 0
	for _, s := range g.sites {
		if s.Up && !s.Uplink {
			g.bonus += PointsServer
		}
		g.bonus += s.Patches * PointsPatch
	}
	g.bonus *= Multiplier(g.wave)
	g.addScore(g.bonus)
	g.waiting = WaveDelay
}

func (g *Game) addScore(points int) {
	g.score += points
	for g.score >= g.nextSpare {
		g.spares++
		g.nextSpare += BonusServerEvery
	}
}

// axis moves the crosshair along one direction: a tap steps exactly one
// cell, and a held key's repeats glide.
type axis struct {
	glide  glide.Glide
	dir    int // the last press, -1 or 1
	repeat int // ticks left in which the same press is a repeat
}

// step takes this tick's press, -1, 0 or 1, and returns the move.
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

// Cell is a playfield column and row.
type Cell struct{ Col, Row int }

// Input is the player's intent for one tick. MoveX and MoveY are key
// presses, -1, 0 or 1, that glide the crosshair; Aim, when set, puts it
// straight on a cell instead, as a mouse or a touch would.
type Input struct {
	MoveX, MoveY int
	Aim          *Cell
	Fire         bool
}

// Step advances the simulation by one tick.
// A finished game does not advance.
func (g *Game) Step(in Input) {
	if g.over {
		return
	}
	g.steer(in)
	if g.cooldown > 0 {
		g.cooldown--
	}
	if in.Fire && g.cooldown == 0 && g.waiting == 0 {
		g.fire()
	}
	g.ageBursts()
	g.movePatches()
	g.moveExploits()
	g.detonate()
	switch {
	case g.waiting > 0:
		if g.waiting--; g.waiting == 0 {
			g.startWave(g.wave + 1)
		}
	case g.toSpawn > 0:
		if g.spawnTimer--; g.spawnTimer <= 0 {
			g.spawnTimer = SpawnTicks(g.wave)
			g.toSpawn--
			g.exploits = append(g.exploits, g.newExploit(motion.Vec{X: g.rng.Intn(g.cols * CellW)}))
			if g.wave >= SplitFromWave && g.rng.Intn(SplitOneIn) == 0 {
				// Somewhere between a quarter and half way down.
				g.exploits[len(g.exploits)-1].SplitY = g.ground()/4 + g.rng.Intn(g.ground()/4)
			}
		}
	case len(g.exploits) == 0 && len(g.patches) == 0 && len(g.bursts) == 0:
		g.endWave()
	}
}

// newExploit starts an exploit at from towards a site still worth hitting:
// a server that is up, or any uplink.
func (g *Game) newExploit(from motion.Vec) Exploit {
	var targets []int
	for i, s := range g.sites {
		if s.Uplink || s.Up {
			targets = append(targets, i)
		}
	}
	t := targets[g.rng.Intn(len(targets))]
	d := sub(motion.Vec{X: g.sites[t].Col*CellW + CellW/2, Y: g.ground()}, from)
	vel := d.Scale(ExploitSpeed(g.wave), max(d.Len(), 1))
	return Exploit{Body: motion.Body{Pos: from, Vel: vel}, From: from, Target: t}
}

// moveExploits moves each exploit on. One passing its split height splits;
// one reaching the ground hits its site: a server goes down, an uplink
// loses its patches for the wave.
func (g *Game) moveExploits() {
	var kept []Exploit
	for _, e := range g.exploits {
		e.Pos = e.Pos.Add(e.Vel)
		if e.SplitY > 0 && e.Pos.Y >= e.SplitY {
			for range 2 + g.rng.Intn(2) {
				kept = append(kept, g.newExploit(e.Pos))
			}
			continue
		}
		if e.Pos.Y < g.ground() {
			kept = append(kept, e)
			continue
		}
		s := &g.sites[e.Target]
		if s.Uplink {
			s.Patches = 0
		} else {
			s.Up = false
		}
	}
	g.exploits = kept
	// With every server down, only a banked spare keeps the game going.
	g.over = g.spares == 0 && !g.anyServerUp()
}

func (g *Game) anyServerUp() bool {
	for _, s := range g.sites {
		if s.Up && !s.Uplink {
			return true
		}
	}
	return false
}

// detonate neutralises every exploit inside a burst; each one bursts in
// turn and can catch others as its burst grows.
func (g *Game) detonate() {
	kept := g.exploits[:0]
	for _, e := range g.exploits {
		if g.inBurst(e.Pos) {
			g.bursts = append(g.bursts, Burst{Pos: e.Pos})
			g.addScore(PointsExploit * Multiplier(g.wave))
			continue
		}
		kept = append(kept, e)
	}
	g.exploits = kept
}

func (g *Game) inBurst(p motion.Vec) bool {
	for _, b := range g.bursts {
		d, r := sub(p, b.Pos), b.Radius()
		if d.X*d.X+d.Y*d.Y <= r*r && r > 0 {
			return true
		}
	}
	return false
}

// fire launches a patch at the crosshair from the nearest uplink that has
// patches left.
func (g *Game) fire() {
	from := -1
	for i, s := range g.sites {
		if s.Uplink && s.Patches > 0 && (from < 0 || abs(s.Col-g.aim.Col) < abs(g.sites[from].Col-g.aim.Col)) {
			from = i
		}
	}
	if from < 0 {
		return
	}
	g.sites[from].Patches--
	g.cooldown = FireCooldown
	start := motion.Vec{X: g.sites[from].Col*CellW + CellW/2, Y: g.ground()}
	aim := centre(g.aim)
	d := sub(aim, start)
	vel := d.Scale(PatchSpeed, max(d.Len(), 1))
	g.patches = append(g.patches, Patch{Body: motion.Body{Pos: start, Vel: vel}, Aim: aim})
}

// movePatches moves each patch on, and bursts the ones that reach their aim.
func (g *Game) movePatches() {
	kept := g.patches[:0]
	for _, p := range g.patches {
		if sub(p.Aim, p.Pos).Len() <= PatchSpeed {
			g.bursts = append(g.bursts, Burst{Pos: p.Aim})
			continue
		}
		p.Pos = p.Pos.Add(p.Vel)
		kept = append(kept, p)
	}
	g.patches = kept
}

// ageBursts ages each burst and drops the ones that shrank back to nothing.
func (g *Game) ageBursts() {
	kept := g.bursts[:0]
	for _, b := range g.bursts {
		if b.Age++; b.Age < BurstGrowTicks+BurstShrinkTicks {
			kept = append(kept, b)
		}
	}
	g.bursts = kept
}

// ground is the height of the top of the sites' row, in units.
func (g *Game) ground() int { return (g.rows - 1) * CellH }

// centre is the centre of a cell, in units.
func centre(c Cell) motion.Vec { return motion.Vec{X: c.Col*CellW + CellW/2, Y: c.Row*CellH + CellH/2} }

// sub is the displacement from b to a.
func sub(a, b motion.Vec) motion.Vec { return motion.Vec{X: a.X - b.X, Y: a.Y - b.Y} }

func abs(n int) int { return max(n, -n) }

func (g *Game) steer(in Input) {
	g.aim.Col += g.aimX.step(in.MoveX)
	g.aim.Row += g.aimY.step(in.MoveY)
	if in.Aim != nil {
		g.aim = *in.Aim
		g.aimX.glide.Stop()
		g.aimY.glide.Stop()
	}
	// The sky ends above the sites' row.
	g.aim.Col = min(max(g.aim.Col, 0), g.cols-1)
	g.aim.Row = min(max(g.aim.Row, 0), g.rows-2)
}

func (g *Game) Cols() int     { return g.cols }
func (g *Game) Rows() int     { return g.rows }
func (g *Game) Incoming() int { return g.toSpawn }
func (g *Game) Wave() int     { return g.wave }
func (g *Game) Score() int    { return g.score }
func (g *Game) Spares() int   { return g.spares }
func (g *Game) Over() bool    { return g.over }

// Bonus is what the last cleared wave scored for its servers and patches.
func (g *Game) Bonus() int { return g.bonus }

// Between reports the pause after a cleared wave.
func (g *Game) Between() bool       { return g.waiting > 0 }
func (g *Game) Crosshair() Cell     { return g.aim }
func (g *Game) Exploits() []Exploit { return append([]Exploit(nil), g.exploits...) }
func (g *Game) Patches() []Patch    { return append([]Patch(nil), g.patches...) }
func (g *Game) Bursts() []Burst     { return append([]Burst(nil), g.bursts...) }
func (g *Game) Sites() []Site       { return append([]Site(nil), g.sites...) }
