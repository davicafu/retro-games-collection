// Package firewall is the tower-defense game: malicious packets walk a
// fixed path from an edge of the map to the server, and the player builds
// defences beside the path to stop them before they get through.
package firewall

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
	StartIntegrity = 20
	StartCredits   = 30

	// FirstBreak is the time to build before the first wave: 10 s.
	// Break is the time between a wave's last packet and the next wave.
	FirstBreak = 600
	Break      = 600
	// SpawnGap is the time between two packets of a wave: 2/3 s.
	SpawnGap = 40
	// WaveBonus+wave credits are paid as each wave starts, and WavePoints
	// scored.
	WaveBonus  = 5
	WavePoints = 25

	// PathUnit is how far a packet goes to cross one cell; speeds are in
	// PathUnit per tick.
	PathUnit = 1000

	// HPGrowth is how much more health, in percent, packets have every
	// wave.
	HPGrowth = 30

	// HitFlash is how long a hit packet and a firing defence stay lit.
	HitFlash = 8

	// CursorSpeed is how fast the cursor moves while a key is held, in
	// cells per glide.Unit ticks: 12 cells/s. CursorGlide is how long it
	// keeps going after a press: a tap moves exactly one cell.
	CursorSpeed = 20
	CursorGlide = 5
)

// Kind is a kind of malicious packet.
type Kind int

const (
	Probe Kind = iota // the common one
	Fast              // fragile but quick, from wave 3
	Tough             // slow and hard to stop, from wave 5
)

// kinds holds each Kind's wave-1 stats, what stopping it pays and what
// letting it through costs.
var kinds = [...]struct {
	base           Stats
	reward, points int
	integrity      int
}{
	Probe: {Stats{HP: 4, Speed: 30}, 2, 10, 1}, // 1.8 cells/s
	Fast:  {Stats{HP: 2, Speed: 50}, 3, 15, 1}, // 3 cells/s
	Tough: {Stats{HP: 14, Speed: 18}, 6, 40, 3},
}

// Stats are a packet's health and speed as it enters.
type Stats struct{ HP, Speed int }

// PacketStats is what a packet of kind k has on wave: HPGrowth% more
// health every wave after the first, compounded so the waves outgrow any
// defence in the end, and 2.5% more speed.
func PacketStats(k Kind, wave int) Stats {
	b := kinds[k].base
	hp := b.HP * 100
	for range wave - 1 {
		hp = hp * (100 + HPGrowth) / 100
	}
	return Stats{
		HP:    (hp + 99) / 100,
		Speed: b.Speed * (40 + wave - 1) / 40,
	}
}

// Defence is what the player can build on a free cell.
type Defence int

const (
	NoDefence Defence = iota
	Filter            // cheap, fast single shots at the leading packet
	Scanner           // slow, hits every packet in range
	Throttle          // slows the packets beside it to half speed
)

// defences holds each Defence's cost, reach (squared distance, in cells),
// damage and reload time in ticks.
var defences = [...]struct {
	cost, rangeSq, damage, reload int
}{
	Filter:   {10, 5, 1, 15}, // 4 shots/s, two cells across and one down
	Scanner:  {30, 8, 3, 60}, // once a second
	Throttle: {20, 2, 0, 0},  // the 8 cells around it
}

// Cost is what building d takes; selling it pays half back.
func Cost(d Defence) int { return defences[d].cost }

// Tower is a defence built on the map; Firing is true just after it fired.
type Tower struct {
	Defence Defence
	Firing  bool
	reload  int
	flash   int
}

// Packet is one malicious packet on the path; Hit is true just after a
// defence hit it.
type Packet struct {
	Kind     Kind
	HP       int
	Cell     grid.Point
	Hit      bool
	speed    int
	progress int // along the path, in PathUnit
	flash    int
}

// Tile is what a cell of the map is.
type Tile int

const (
	Free   Tile = iota // where defences go
	Path               // where packets walk
	Entry              // where they come in
	Server             // what they are after
)

// Rand picks the map and which packets a wave sends; *math/rand.Rand
// satisfies it.
type Rand interface {
	Intn(n int) int
}

// Config builds a Game. Map is played if set, otherwise one of Maps at
// random.
type Config struct {
	Rand Rand
	Map  []string
}

// Input is the player's intent for one tick: Move holds an arrow press on
// each axis (-1, 0 or 1) and Cursor, when set, puts the cursor straight on
// a cell, as a tap does. Build builds a defence on the cursor's cell, Sell
// sells the one there, and Call sends the next wave now.
type Input struct {
	Move   grid.Point
	Cursor *grid.Point
	Build  Defence
	Sell   bool
	Call   bool
}

// Game is the headless Firewall simulation, advanced one tick at a time.
type Game struct {
	rng    Rand
	tiles  [][]Tile
	path   []grid.Point
	towers map[grid.Point]*Tower

	packets   []Packet
	wave      int
	queue     []Kind // packets of this wave still to send
	spawnIn   int
	countdown int // ticks to the next wave while none is being sent

	integrity, credits, score int
	over                      bool

	cursor         grid.Point
	glideX, glideY glide.Glide
}

func NewGame(cfg Config) *Game {
	m := cfg.Map
	if m == nil {
		m = Maps[cfg.Rand.Intn(len(Maps))]
	}
	g := &Game{
		rng: cfg.Rand, towers: map[grid.Point]*Tower{},
		countdown: FirstBreak, integrity: StartIntegrity, credits: StartCredits,
		glideX: glide.Glide{Speed: CursorSpeed, Ticks: CursorGlide},
		glideY: glide.Glide{Speed: CursorSpeed, Ticks: CursorGlide},
	}
	g.load(m)
	g.cursor = grid.Point{X: g.Width() / 2, Y: g.Height() / 2}
	return g
}

// load reads a map: '.' free, '#' path, 'E' the entry and 'S' the server.
// The path is walked from the entry, one neighbouring path cell at a time.
func (g *Game) load(m []string) {
	var entry grid.Point
	for y, row := range m {
		line := make([]Tile, len(row))
		for x, r := range row {
			switch r {
			case '#':
				line[x] = Path
			case 'E':
				line[x] = Entry
				entry = grid.Point{X: x, Y: y}
			case 'S':
				line[x] = Server
			}
		}
		g.tiles = append(g.tiles, line)
	}
	g.path = []grid.Point{entry}
	for p := entry; g.Tile(p) != Server; {
		for _, d := range []grid.Point{{X: 1}, {Y: 1}, {X: -1}, {Y: -1}} {
			n := p.Add(d)
			if t := g.Tile(n); (t == Path || t == Server) && !slices.Contains(g.path, n) {
				p = n
				break
			}
		}
		if p == g.path[len(g.path)-1] {
			panic("firewall: the path does not reach the server")
		}
		g.path = append(g.path, p)
	}
}

func (g *Game) Width() int  { return len(g.tiles[0]) }
func (g *Game) Height() int { return len(g.tiles) }

// Tile is the map at p; outside it everything is free.
func (g *Game) Tile(p grid.Point) Tile {
	if p.Y < 0 || p.Y >= g.Height() || p.X < 0 || p.X >= g.Width() {
		return Free
	}
	return g.tiles[p.Y][p.X]
}

// Path is the cells the packets walk, from the entry to the server.
func (g *Game) Path() []grid.Point { return slices.Clone(g.path) }

// Tower is the defence built at p, if any.
func (g *Game) Tower(p grid.Point) (Tower, bool) {
	t, ok := g.towers[p]
	if !ok {
		return Tower{}, false
	}
	return *t, true
}

// Packets are the packets on the path, the first sent first.
func (g *Game) Packets() []Packet { return slices.Clone(g.packets) }

func (g *Game) Wave() int          { return g.wave }
func (g *Game) Integrity() int     { return g.integrity }
func (g *Game) Credits() int       { return g.credits }
func (g *Game) Score() int         { return g.score }
func (g *Game) Over() bool         { return g.over }
func (g *Game) Cursor() grid.Point { return g.cursor }

// Left is how many packets of this wave are still to be sent.
func (g *Game) Left() int { return len(g.queue) }

// NextWaveIn is the ticks until the next wave, or 0 while one is being
// sent.
func (g *Game) NextWaveIn() int {
	if len(g.queue) > 0 {
		return 0
	}
	return g.countdown
}

// Step advances the simulation by one tick. A finished run does not
// advance.
func (g *Game) Step(in Input) {
	if g.over {
		return
	}
	g.moveCursor(in)
	switch {
	case in.Sell:
		g.sell()
	case in.Build != NoDefence:
		g.build(in.Build)
	}
	g.movePackets()
	g.send(in.Call)
	g.fire()
	if g.integrity <= 0 {
		g.integrity, g.over = 0, true
	}
}

func (g *Game) moveCursor(in Input) {
	if in.Move.X != 0 {
		g.glideX.Press(in.Move.X)
	}
	if in.Move.Y != 0 {
		g.glideY.Press(in.Move.Y)
	}
	g.cursor.X += g.glideX.Step()
	g.cursor.Y += g.glideY.Step()
	if in.Cursor != nil {
		g.cursor = *in.Cursor
		g.glideX.Stop()
		g.glideY.Stop()
	}
	g.cursor.X = min(max(g.cursor.X, 0), g.Width()-1)
	g.cursor.Y = min(max(g.cursor.Y, 0), g.Height()-1)
}

// build puts d on the cursor's cell if it is free, empty and affordable.
func (g *Game) build(d Defence) {
	c := g.cursor
	if _, taken := g.towers[c]; taken || g.Tile(c) != Free || g.credits < Cost(d) {
		return
	}
	g.credits -= Cost(d)
	g.towers[c] = &Tower{Defence: d}
}

// sell removes the defence on the cursor's cell for half its cost.
func (g *Game) sell() {
	if t, ok := g.towers[g.cursor]; ok {
		g.credits += Cost(t.Defence) / 2
		delete(g.towers, g.cursor)
	}
}

// movePackets walks every packet on, at half speed beside a throttle; one
// that reaches the server costs integrity and is gone.
func (g *Game) movePackets() {
	server := len(g.path) - 1
	kept := g.packets[:0]
	for _, p := range g.packets {
		speed := p.speed
		if g.throttled(p.Cell) {
			speed /= 2
		}
		p.progress += speed
		p.Cell = g.path[min(p.progress/PathUnit, server)]
		if p.flash > 0 {
			p.flash--
		}
		p.Hit = p.flash > 0
		if p.progress/PathUnit >= server {
			g.integrity -= kinds[p.Kind].integrity
			continue
		}
		kept = append(kept, p)
	}
	g.packets = kept
}

func (g *Game) throttled(c grid.Point) bool {
	for at, t := range g.towers {
		if t.Defence == Throttle && inRange(at, c, Throttle) {
			return true
		}
	}
	return false
}

func inRange(at, c grid.Point, d Defence) bool {
	dx, dy := c.X-at.X, c.Y-at.Y
	return dx*dx+dy*dy <= defences[d].rangeSq
}

// send starts the next wave when its countdown runs out, or now on a call,
// paying the seconds left; during a wave it sends a packet every SpawnGap.
func (g *Game) send(call bool) {
	if len(g.queue) == 0 {
		if call {
			g.credits += (g.countdown + 59) / 60
			g.countdown = 0
		} else {
			g.countdown--
		}
		if g.countdown > 0 {
			return
		}
		g.startWave()
	}
	if g.spawnIn == 0 {
		k := g.queue[0]
		g.queue = g.queue[1:]
		s := PacketStats(k, g.wave)
		g.packets = append(g.packets, Packet{Kind: k, HP: s.HP, Cell: g.path[0], speed: s.Speed})
		g.spawnIn = SpawnGap
		if len(g.queue) == 0 {
			g.countdown = Break
		}
	}
	g.spawnIn--
}

// startWave queues the next wave: 4+2×wave packets, some fast from wave 3
// and some tough from wave 5.
func (g *Game) startWave() {
	g.wave++
	g.credits += WaveBonus + g.wave
	g.score += WavePoints
	g.spawnIn = 0
	g.queue = make([]Kind, 4+2*g.wave)
	for i := range g.queue {
		switch {
		case g.wave >= 5 && g.rng.Intn(5) == 0:
			g.queue[i] = Tough
		case g.wave >= 3 && g.rng.Intn(3) == 0:
			g.queue[i] = Fast
		}
	}
}

// fire lets every loaded defence shoot at the packets in its range: a
// filter at the one furthest along, a scanner at all of them. Stopped
// packets pay their reward.
func (g *Game) fire() {
	for at, t := range g.towers {
		if t.flash > 0 {
			t.flash--
		}
		t.Firing = t.flash > 0
		if t.reload > 0 {
			t.reload--
		}
		if t.Defence == Throttle || t.reload > 0 {
			continue
		}
		var hits []int
		for i, p := range g.packets {
			if inRange(at, p.Cell, t.Defence) {
				hits = append(hits, i)
			}
		}
		if len(hits) == 0 {
			continue
		}
		if t.Defence == Filter {
			// Throttles let packets overtake: aim at the one furthest along.
			lead := hits[0]
			for _, i := range hits {
				if g.packets[i].progress > g.packets[lead].progress {
					lead = i
				}
			}
			hits = []int{lead}
		}
		for _, i := range hits {
			g.packets[i].HP -= defences[t.Defence].damage
			g.packets[i].flash, g.packets[i].Hit = HitFlash, true
		}
		t.reload, t.flash, t.Firing = defences[t.Defence].reload, HitFlash, true
	}
	g.packets = slices.DeleteFunc(g.packets, func(p Packet) bool {
		if p.HP > 0 {
			return false
		}
		g.credits += kinds[p.Kind].reward
		g.score += kinds[p.Kind].points
		return true
	})
}
