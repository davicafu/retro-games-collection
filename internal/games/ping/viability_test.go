package ping

import (
	"math/rand"
	"testing"
)

// autopilot plays your paddle like a sensible player: it waits in the
// middle, and when the ball comes down it moves so the ball lands off
// centre, sending it away from the rival. It lets go early, as the paddle
// glides on after a key.
func autopilot(g *Game) Input {
	x, top := g.Paddles()
	target := (CourtWidth - PaddleWidth) / 2
	if _, vy := g.Velocity(); vy > 0 && !g.Serving() {
		col := g.crossing(bottomRow)
		if top+PaddleWidth/2 > CourtWidth/2 {
			target = col - 1 // lands left of centre: goes left
		} else {
			target = col - (PaddleWidth - 2)
		}
	}
	switch d := target - x; {
	case d > PaddleLetGo:
		return Input{Bottom: 1}
	case d < -PaddleLetGo:
		return Input{Bottom: -1}
	}
	return Input{}
}

// PaddleLetGo is how far from its target the autopilot stops pressing.
const PaddleLetGo = 2

func TestASensiblePlayerCanWinTheFirstSet(t *testing.T) {
	const seeds, need = 20, 16
	wins := 0
	for seed := int64(1); seed <= seeds; seed++ {
		g := NewGame(Config{Rand: rand.New(rand.NewSource(seed))})
		for i := 0; i < 60*60*20 && !g.Over() && g.Set() == 1; i++ {
			g.Step(autopilot(g))
		}
		if g.Set() > 1 {
			wins++
		}
	}
	t.Logf("first set won in %d of %d seeds", wins, seeds)
	if wins < need {
		t.Fatalf("the autopilot won the first set in %d of %d seeds, want at least %d", wins, seeds, need)
	}
}

func TestTheFirstRivalReturnsMostEasyBalls(t *testing.T) {
	const trials = 200
	rng := rand.New(rand.NewSource(7))
	returned := 0
	for i := 0; i < trials; i++ {
		g := NewGame(Config{Rand: rng})
		vx := Steep.X
		if rng.Intn(2) == 0 {
			vx = -vx
		}
		place(g, rng.Intn(CourtWidth), CourtHeight/2, vx, -Steep.Y)
		stepUntil(g, 2000, func() bool { _, vy := g.Velocity(); b, t := g.Points(); return vy > 0 || b+t > 0 })
		if _, vy := g.Velocity(); vy > 0 {
			returned++
		}
	}
	if returned < trials*9/10 {
		t.Fatalf("the rival returned %d of %d easy balls, want at least 90%%", returned, trials)
	}
}
