// Package root is a roguelike: descend through generated directory levels,
// fighting the rogue processes that chase you, until the stairs on the last
// level reach root.
package root

import (
	"fmt"
	"slices"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

const (
	// Cols and Rows are the size of every level, in cells.
	Cols, Rows = 40, 18
	// RootDepth is the last level: its stairs reach root and win the run.
	RootDepth = 10
	MaxHP     = 20
)

// Tile is a level cell, by the glyph it is drawn with.
type Tile byte

const (
	Wall   Tile = '#'
	Floor  Tile = '.'
	Stairs Tile = '>'
)

// Rand lays out the levels; *math/rand.Rand satisfies it.
type Rand interface {
	Intn(n int) int
}

// kind is a sort of rogue process.
type kind struct {
	name              string
	glyph             rune
	hp, attack, value int
	verb              string
}

type monster struct {
	*kind
	pos   grid.Point
	hp    int
	awake bool
}

type level struct {
	tiles         [Rows][Cols]Tile
	start, stairs grid.Point
	monsters      []*monster
	floorKits     map[grid.Point]bool // patch kits lying on the floor
}

// Game is one run: the current level, what the player has seen of it, and
// the player's health, kits and score.
type Game struct {
	level
	rng             Rand
	depth           int
	player          grid.Point
	hp, kits, kills int
	score           int
	seen, visible   [Rows][Cols]bool
	msg             string
	won             bool
}

// Tuning, pinned by the tests.
const (
	attack     = 2    // damage of every hit you land
	kitHeal    = 8    // HP a patch kit gives back
	sight      = 6    // how far you see, in cells
	kitsPerLvl = 2    // patch kits on every level
	kitScore   = 5    // points for picking up a kit
	lvlScore   = 100  // points for every level you go down
	rootScore  = 1000 // points for reaching root
)

// NewGame starts a run at the top of level 1 at full health.
func NewGame(rng Rand) *Game {
	g := &Game{rng: rng, hp: MaxHP}
	g.enter(1)
	return g
}

func (g *Game) enter(depth int) {
	g.depth = depth
	g.level = generate(g.rng, depth)
	g.player = g.start
	g.seen = [Rows][Cols]bool{}
	g.look()
}

// Move steps one cell, or attacks the monster in the way; either is a turn.
// Walking into a wall is not.
func (g *Game) Move(d grid.Point) {
	if g.Over() {
		return
	}
	to := g.player.Add(d)
	if m := g.monsterAt(to); m != nil {
		g.msg = ""
		g.hit(m)
		g.endTurn()
		return
	}
	if g.tile(to) == Wall {
		return
	}
	g.msg = ""
	g.player = to
	if g.floorKits[to] {
		delete(g.floorKits, to)
		g.kits++
		g.score += kitScore
		g.say("You pick up a patch kit")
	}
	if g.tile(to) == Stairs {
		g.descend()
		return
	}
	g.endTurn()
}

// Wait lets a turn pass.
func (g *Game) Wait() {
	if g.Over() {
		return
	}
	g.msg = ""
	g.endTurn()
}

// UseKit spends a turn and a patch kit to heal; with no kit it does nothing.
func (g *Game) UseKit() {
	if g.Over() {
		return
	}
	if g.kits == 0 {
		g.msg = "No patch kits"
		return
	}
	g.kits--
	g.hp = min(MaxHP, g.hp+kitHeal)
	g.msg = "You patch yourself"
	g.endTurn()
}

func (g *Game) descend() {
	if g.depth == RootDepth {
		g.won = true
		g.score += rootScore
		g.msg = "You reach root"
		return
	}
	g.enter(g.depth + 1)
	g.score += lvlScore
	g.msg = fmt.Sprintf("You descend to level %d", g.depth)
}

func (g *Game) hit(m *monster) {
	m.hp -= attack
	m.awake = true
	if m.hp > 0 {
		g.say("You hit the " + m.name)
		return
	}
	g.monsters = slices.DeleteFunc(g.monsters, func(o *monster) bool { return o == m })
	g.kills++
	g.score += m.value
	g.say("You kill the " + m.name)
}

// endTurn lets the monsters act: those you see wake up, and the awake ones
// hit you when next to you or step along a shortest path towards you.
func (g *Game) endTurn() {
	g.look()
	field := grid.Distances(Cols, Rows, g.player, func(p grid.Point) bool { return g.tile(p) != Wall })
	for _, m := range g.monsters {
		if g.visible[m.pos.Y][m.pos.X] {
			m.awake = true
		}
		if !m.awake {
			continue
		}
		here := field.At(m.pos)
		if here == 1 {
			g.hp = max(0, g.hp-m.attack)
			g.say(fmt.Sprintf("A %s %s you", m.name, m.verb))
			if g.hp == 0 {
				return
			}
			continue
		}
		for _, d := range grid.Neighbours {
			n := m.pos.Add(d)
			if dn := field.At(n); dn > 0 && dn < here && g.monsterAt(n) == nil {
				m.pos = n
				break
			}
		}
	}
}

func (g *Game) say(s string) {
	if g.msg != "" {
		s = g.msg + ". " + s
	}
	g.msg = s
}

// look recomputes what you see: every cell within sight that no wall hides.
func (g *Game) look() {
	g.visible = [Rows][Cols]bool{}
	for y := max(0, g.player.Y-sight); y <= min(Rows-1, g.player.Y+sight); y++ {
		for x := max(0, g.player.X-sight); x <= min(Cols-1, g.player.X+sight); x++ {
			p := grid.Point{X: x, Y: y}
			dx, dy := x-g.player.X, y-g.player.Y
			if dx*dx+dy*dy <= sight*sight && g.clear(g.player, p) {
				g.visible[y][x] = true
				g.seen[y][x] = true
			}
		}
	}
}

// clear tells whether no wall stands between a and b on the line joining
// them (Bresenham); the end cells themselves may be walls.
func (g *Game) clear(a, b grid.Point) bool {
	dx, dy := abs(b.X-a.X), -abs(b.Y-a.Y)
	sx, sy := sign(b.X-a.X), sign(b.Y-a.Y)
	err := dx + dy
	for p := a; p != b; {
		if p != a && g.tile(p) == Wall {
			return false
		}
		if e2 := 2 * err; e2 >= dy {
			err += dy
			p.X += sx
		} else {
			err += dx
			p.Y += sy
		}
	}
	return true
}

func (g *Game) tile(p grid.Point) Tile {
	if p.X < 0 || p.Y < 0 || p.X >= Cols || p.Y >= Rows {
		return Wall
	}
	return g.tiles[p.Y][p.X]
}

func (g *Game) monsterAt(p grid.Point) *monster {
	for _, m := range g.monsters {
		if m.pos == p {
			return m
		}
	}
	return nil
}

func abs(n int) int { return max(n, -n) }

func sign(n int) int { return max(-1, min(n, 1)) }

func (g *Game) Over() bool         { return g.won || g.hp <= 0 }
func (g *Game) Won() bool          { return g.won }
func (g *Game) Depth() int         { return g.depth }
func (g *Game) HP() int            { return g.hp }
func (g *Game) Kits() int          { return g.kits }
func (g *Game) Kills() int         { return g.kills }
func (g *Game) Score() int         { return g.score }
func (g *Game) Message() string    { return g.msg }
func (g *Game) Player() grid.Point { return g.player }

// kinds are the rogue processes, weakest first; deeper levels let in the
// stronger ones.
var kinds = []kind{
	{name: "worm", glyph: 'w', hp: 3, attack: 1, value: 10, verb: "bites"},
	{name: "daemon", glyph: 'd', hp: 6, attack: 2, value: 20, verb: "hits"},
	{name: "rootkit", glyph: 'k', hp: 10, attack: 3, value: 40, verb: "slashes"},
}
