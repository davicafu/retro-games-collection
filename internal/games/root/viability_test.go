package root

import (
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// autopilot plays one turn the simple way: hit a monster next to it, patch
// itself when low, and otherwise walk the shortest path to the stairs,
// hitting whatever stands in the way.
func autopilot(g *Game) {
	for _, d := range grid.Neighbours {
		if g.monsterAt(g.player.Add(d)) != nil {
			if g.hp <= 8 && g.kits > 0 {
				g.UseKit()
				return
			}
			g.Move(d)
			return
		}
	}
	if g.hp <= 8 && g.kits > 0 {
		g.UseKit()
		return
	}
	field := grid.Distances(Cols, Rows, g.stairs, func(p grid.Point) bool { return g.tile(p) != Wall })
	for _, d := range grid.Neighbours {
		if n := g.player.Add(d); field.At(n) >= 0 && field.At(n) < field.At(g.player) {
			g.Move(d)
			return
		}
	}
	g.Wait()
}

// Root is turn-based, so no reflexes are needed; this shows the levels are
// fair: a player who just fights what blocks the way and heads for the
// stairs gets to level 3 in most runs.
func TestASimplePlayerReachesLevelThree(t *testing.T) {
	reached := 0
	for seed := int64(1); seed <= 30; seed++ {
		g := NewGame(rand.New(rand.NewSource(seed)))
		for turns := 0; !g.Over() && g.Depth() < 3 && turns < 2000; turns++ {
			autopilot(g)
		}
		if g.Depth() >= 3 {
			reached++
		}
	}
	if reached < 24 {
		t.Fatalf("the autopilot reached level 3 in %d of 30 runs, want at least 24", reached)
	}
	t.Logf("level 3 reached in %d/30 runs", reached)
}
