package trace

import (
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// autopilot steers you as a sensible player would: away from cells a rival
// could also reach next, towards the most cells it reaches before any
// rival does, and along the walls when that is a tie, so it wastes no room.
func autopilot(g *Game) Dir {
	you := g.cycles[0]
	var rivals []grid.DistanceField
	for _, c := range g.cycles[1:] {
		if c.Alive {
			head := c.Head
			rivals = append(rivals, grid.Distances(Width, Height, head, func(p grid.Point) bool { return p == head || g.free(p) }))
		}
	}
	best, bestScore := you.Dir, -1<<30
	for _, d := range []Dir{you.Dir, left(you.Dir), right(you.Dir)} {
		n := you.Head.Add(d)
		if !g.free(n) {
			continue
		}
		field := grid.Distances(Width, Height, n, g.free)
		space := 0
		for y := 0; y < Height; y++ {
			for x := 0; x < Width; x++ {
				p := grid.Point{X: x, Y: y}
				mine := field.At(p)
				if mine == grid.Unreachable {
					continue
				}
				first := true
				for _, r := range rivals {
					// the rival is a move behind: it reaches n's cells one later than its head
					if r.At(p) != grid.Unreachable && r.At(p) <= mine {
						first = false
					}
				}
				if first {
					space++
				}
			}
		}
		score := space * 8
		for _, dn := range grid.Neighbours {
			if g.free(n.Add(dn)) {
				score-- // hug the walls
			}
		}
		for _, c := range g.cycles[1:] {
			if c.Alive && manhattan(c.Head, n) == 1 {
				score -= 1000 // a rival could take that cell too
			}
		}
		if score > bestScore {
			best, bestScore = d, score
		}
	}
	return best
}

// play runs g with the autopilot for at most limit ticks, until the round
// is cleared or a life is lost; it reports whether the round was cleared.
func play(g *Game, limit int) bool {
	level, lives := g.Level(), g.Lives()
	for i := 0; i < limit && g.Level() == level && g.Lives() == lives; i++ {
		if g.wait == 0 && g.tick == g.MoveTicks()-1 {
			g.Turn(0, autopilot(g))
		}
		g.Step()
	}
	return g.Level() > level
}

func TestASensiblePlayerOutlivesTheFirstRivals(t *testing.T) {
	const seeds = 20
	cleared := 0
	for seed := int64(1); seed <= seeds; seed++ {
		g := NewGame(Config{Rand: rand.New(rand.NewSource(seed))})
		if play(g, 60*60*3) {
			cleared++
		}
	}
	if cleared < seeds*6/10 {
		t.Fatalf("the autopilot cleared round 1 on its first life in %d of %d seeds", cleared, seeds)
	}
}

func TestTheRivalOutlivesANaivePlayer(t *testing.T) {
	const seeds = 20
	outlived := 0
	for seed := int64(1); seed <= seeds; seed++ {
		g := NewGame(Config{Rand: rand.New(rand.NewSource(seed))})
		for g.Lives() == Lives { // never turns: drives straight into whatever is ahead
			g.Step()
		}
		if g.Cycles()[1].Alive {
			outlived++
		}
	}
	if outlived < seeds*9/10 {
		t.Fatalf("the rival outlived a player who never turns in %d of %d seeds", outlived, seeds)
	}
}
