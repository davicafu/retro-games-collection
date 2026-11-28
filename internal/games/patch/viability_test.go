package patch

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/motion"
)

// Viability (S9): an autopilot that aims with the keys alone, holding them
// to cross the sky and tapping to settle, clears the first ViableWaves
// waves in at least ViableSeeds of AutopilotSeeds games. Measured: 30 of
// 30 for 3 waves, 29 for 5, 20 for 6, 15 for 7 and none for 8: the waves
// get hard, but the first ones are clearly winnable.
const (
	ViableWaves    = 3
	AutopilotSeeds = 30
	ViableSeeds    = 27
)

func TestAutopilotClearsTheFirstWaves(t *testing.T) {
	won := make([]bool, AutopilotSeeds)
	t.Run("games", func(t *testing.T) {
		for i := range won {
			t.Run(fmt.Sprintf("seed %d", i+1), func(t *testing.T) {
				t.Parallel()
				g := NewGame(Config{Cols: playfieldCols, Rows: playfieldRows, Rand: rand.New(rand.NewSource(int64(i + 1)))})
				var p pilot
				for tick := 0; tick < 60*60*10 && !g.Over() && g.Wave() <= ViableWaves; tick++ {
					g.Step(p.next(g, tick))
				}
				won[i] = g.Wave() > ViableWaves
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
		t.Fatalf("autopilot cleared %d waves in %d of %d games, want at least %d", ViableWaves, cleared, AutopilotSeeds, ViableSeeds)
	}
	t.Logf("autopilot cleared %d waves in %d of %d games", ViableWaves, cleared, AutopilotSeeds)
}

// pilot remembers when it last pressed each axis: a press sooner than
// AimRepeatTicks after the last is a held key, later it is a tap.
type pilot struct{ lastX, lastY int }

// Autopilot tuning: beyond holdX cells or holdY rows it holds the key;
// closer, it taps.
const (
	holdX = 4
	holdY = 2
)

func (p *pilot) next(g *Game, tick int) Input {
	target, ok := mostUrgent(g)
	if !ok {
		return Input{}
	}
	c := g.Crosshair()
	dx, dy := target.Col-c.Col, target.Row-c.Row
	in := Input{Fire: abs(dx) <= 1 && dy == 0}
	in.MoveX, p.lastX = keyFor(dx, holdX, tick, p.lastX)
	in.MoveY, p.lastY = keyFor(dy, holdY, tick, p.lastY)
	return in
}

// keyFor is the key press, if any, that brings an axis d cells nearer: held
// (repeating every repeatTicks) while far, tapped while near.
func keyFor(d, hold, tick, last int) (int, int) {
	dir := max(-1, min(d, 1))
	switch {
	case d == 0:
		return 0, last
	case abs(d) > hold && tick-last >= repeatTicks:
		return dir, tick
	case abs(d) <= hold && tick-last > AimRepeatTicks:
		return dir, tick
	}
	return 0, last
}

// mostUrgent is the cell to aim at for the exploit nearest to landing that
// no burst or patch in flight will catch, led by the patch's flight.
func mostUrgent(g *Game) (Cell, bool) {
	var best Exploit
	soonest := -1
	for _, e := range g.Exploits() {
		if covered(g, e.Pos) || e.Vel.Y <= 0 {
			continue
		}
		if land := ((g.Rows()-1)*CellH - e.Pos.Y) / e.Vel.Y; soonest < 0 || land < soonest {
			best, soonest = e, land
		}
	}
	if soonest < 0 {
		return Cell{}, false
	}
	start := motion.Vec{X: best.Pos.X, Y: (g.Rows() - 1) * CellH}
	flight := sub(best.Pos, start).Len()/PatchSpeed + BurstGrowTicks/3
	lead := best.Pos.Add(best.Vel.Scale(flight, 1))
	return Cell{Col: lead.X / CellW, Row: min(lead.Y/CellH, g.Rows()-2)}, true
}

// covered reports that a burst, or a patch about to burst, will reach p.
func covered(g *Game, p motion.Vec) bool {
	near := func(a motion.Vec) bool { d := sub(p, a); return d.X*d.X+d.Y*d.Y <= BurstRadius*BurstRadius }
	for _, b := range g.Bursts() {
		if near(b.Pos) {
			return true
		}
	}
	for _, pt := range g.Patches() {
		if near(pt.Aim) {
			return true
		}
	}
	return false
}
