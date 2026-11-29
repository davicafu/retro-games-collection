package swap

import (
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// thinkTicks is how long the autopilot looks at a settled board before it
// swaps: a second, a calm human's pace.
const thinkTicks = 60

// firstSwap finds the first pair of neighbours whose swap lines tokens up,
// trying them on a copy of the board.
func firstSwap(g *Game) (grid.Point, grid.Point, bool) {
	for y := range Rows {
		for x := range Cols {
			p := pt(x, y)
			for _, q := range []grid.Point{pt(x+1, y), pt(x, y+1)} {
				if !inside(q) {
					continue
				}
				try := *g
				try.exchange(p, q)
				if _, n := try.lines(); n > 0 {
					return p, q, true
				}
			}
		}
	}
	return grid.Point{}, grid.Point{}, false
}

// autopilot plays g to the end with taps and returns the ticks it lasted.
func autopilot(t *testing.T, g *Game) int {
	t.Helper()
	ticks, idle := 0, 0
	for !g.Over() {
		if ticks++; ticks > 60*60*60 {
			t.Fatal("the round outlived an hour")
		}
		if g.Busy() {
			idle = 0
			g.Step(Input{})
			continue
		}
		if idle++; idle < thinkTicks {
			g.Step(Input{})
			continue
		}
		p, q, ok := firstSwap(g)
		if !ok {
			t.Fatal("a settled board has no swap: it should have been shuffled")
		}
		g.Step(Input{Tap: &p})
		g.Step(Input{Tap: &q})
		ticks++
		idle = 0
	}
	return ticks
}

// A player who finds a swap every second keeps winning time back: the
// round lasts well past its first minute and the score climbs.
func TestACalmPlayerOutlastsTheFirstMinute(t *testing.T) {
	for seed := range int64(5) {
		g := NewGame(Config{Rand: rand.New(rand.NewSource(seed))})
		ticks := autopilot(t, g)
		t.Logf("seed %d: lasted %ds, score %d, best combo x%d", seed, ticks/60, g.Score(), g.BestCombo())
		if ticks < StartTime*3/2 {
			t.Errorf("seed %d: lasted %d ticks, want at least %d", seed, ticks, StartTime*3/2)
		}
		if g.Score() < 1000 {
			t.Errorf("seed %d: scored %d, want at least 1000", seed, g.Score())
		}
	}
}
