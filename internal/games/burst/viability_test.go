package burst

import (
	"fmt"
	"math/rand"
	"testing"
)

// Viability (S4): an autopilot that tries each aim, keeps the one that
// lands the packet best (a pop, else beside its own colour, high up) and
// turns to it with the keys clears level 1 in at least ViableSeeds of
// AutopilotSeeds games. Measured: 30 of 30 clear level 1 and 2, 28 reach
// level 4, 16 level 5 and 5 level 6 (20 minutes each): the levels get
// harder, but the first is clearly winnable.
const (
	AutopilotSeeds = 30
	ViableSeeds    = 24
)

func TestAutopilotClearsTheFirstLevel(t *testing.T) {
	won := make([]bool, AutopilotSeeds)
	t.Run("games", func(t *testing.T) {
		for i := range won {
			t.Run(fmt.Sprintf("seed %d", i+1), func(t *testing.T) {
				t.Parallel()
				g := NewGame(Config{Rand: rand.New(rand.NewSource(int64(i + 1)))})
				var p pilot
				for tick := 0; tick < 60*60*5 && !g.Over() && g.Level() == 1; tick++ {
					g.Step(p.next(g, tick))
				}
				won[i] = g.Level() > 1
			})
		}
	})
	cleared := 0
	for _, w := range won {
		if w {
			cleared++
		}
	}
	if cleared < ViableSeeds {
		t.Fatalf("autopilot cleared level 1 in %d of %d games, want at least %d", cleared, AutopilotSeeds, ViableSeeds)
	}
	t.Logf("autopilot cleared level 1 in %d of %d games", cleared, AutopilotSeeds)
}

// pilot remembers its chosen aim until the shot is fired, and when it last
// pressed a key: a press sooner than AimRepeatTicks after the last is a
// held key, later it is a tap.
type pilot struct {
	target, last int
	chosen       bool
}

func (p *pilot) next(g *Game, tick int) Input {
	if _, flying := g.Shot(); flying {
		p.chosen = false
		return Input{}
	}
	if !p.chosen {
		p.target, p.chosen = bestAim(g), true
	}
	d := p.target - g.Aim()
	dir := max(-1, min(d, 1))
	switch {
	case d == 0:
		return Input{Fire: true}
	case abs(d) > 3 || tick-p.last > AimRepeatTicks:
		p.last = tick
		return Input{Turn: dir}
	}
	return Input{}
}

// bestAim plays every other aim on a copy of the game and scores where the
// packet ends up.
func bestAim(g *Game) int {
	best, bestValue := 0, -1<<30
	for aim := -AimLimit; aim <= AimLimit; aim += 2 {
		sim := *g
		sim.rng = rand.New(rand.NewSource(0))
		sim.turn.glide.Stop()
		sim.aim = aim
		for sim.Step(Input{Fire: true}); sim.flying; {
			sim.Step(Input{})
		}
		if v := value(g, &sim); v > bestValue {
			best, bestValue = aim, v
		}
	}
	return best
}

func value(before, after *Game) int {
	if after.Over() {
		return -1 << 20
	}
	if after.Score() > before.Score() {
		return 1000 * (after.Score() - before.Score())
	}
	for r := range Rows {
		for c := range Cols {
			if before.At(r, c) == None && after.At(r, c) != None {
				same := 0
				for _, n := range neighbours(r, c) {
					if after.At(n[0], n[1]) == after.At(r, c) {
						same++
					}
				}
				return 100*same - r
			}
		}
	}
	return 0
}

func abs(n int) int { return max(n, -n) }
