package firewall

import (
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// Viability (S4): an autopilot that builds a fixed order of defences, each
// on the free cell that reaches the most path, never calls a wave early
// and survives the first ViableWaves waves in at least ViableSeeds of
// AutopilotSeeds runs. Measured: 30 of 30 for 12 waves; its runs end on
// waves 19 to 21, as packet health outgrows the map. Doing nothing loses
// on wave 3.
const (
	ViableWaves    = 10
	AutopilotSeeds = 30
	ViableSeeds    = 27
)

// buildOrder is the autopilot's plan: three filters, then a scanner and a
// throttle, then more of each.
var buildOrder = []Defence{Filter, Filter, Filter, Scanner, Throttle, Filter, Scanner, Filter, Throttle}

// survives plays seed with pilot until the run ends or passes wave n, and
// reports whether it passed.
func survives(seed int64, n int, pilot func(*Game) Input) bool {
	g := NewGame(Config{Rand: rand.New(rand.NewSource(seed))})
	for !g.Over() && g.Wave() <= n {
		g.Step(pilot(g))
	}
	return !g.Over()
}

func autopilot() func(*Game) Input {
	built := 0
	return func(g *Game) Input {
		d := buildOrder[built%len(buildOrder)]
		if g.Credits() < Cost(d) {
			return Input{}
		}
		p, ok := bestCell(g, d)
		if !ok {
			return Input{}
		}
		built++
		return Input{Cursor: &p, Build: d}
	}
}

// bestCell is the free, empty cell from which d reaches the most path.
func bestCell(g *Game, d Defence) (grid.Point, bool) {
	best, reach := grid.Point{}, 0
	for y := range g.Height() {
		for x := range g.Width() {
			p := grid.Point{X: x, Y: y}
			if _, taken := g.Tower(p); taken || g.Tile(p) != Free {
				continue
			}
			n := 0
			for _, c := range g.Path() {
				if dx, dy := c.X-x, c.Y-y; dx*dx+dy*dy <= defences[d].rangeSq {
					n++
				}
			}
			if n > reach {
				best, reach = p, n
			}
		}
	}
	return best, reach > 0
}

func TestAnAutopilotSurvivesTheFirstWaves(t *testing.T) {
	passed := 0
	for seed := range int64(AutopilotSeeds) {
		if survives(seed+1, ViableWaves, autopilot()) {
			passed++
		}
	}
	if passed < ViableSeeds {
		t.Fatalf("autopilot survived %d waves in %d of %d runs, want at least %d", ViableWaves, passed, AutopilotSeeds, ViableSeeds)
	}
	t.Logf("autopilot survived %d waves in %d of %d runs", ViableWaves, passed, AutopilotSeeds)
}

func TestDoingNothingLosesTheServer(t *testing.T) {
	for seed := range int64(AutopilotSeeds) {
		if survives(seed+1, ViableWaves, func(*Game) Input { return Input{} }) {
			t.Fatalf("seed %d: doing nothing survived %d waves", seed+1, ViableWaves)
		}
	}
}
