package burst

import (
	"math/rand"
	"testing"
)

// cycle is a Rand that hands out 1, 2, 3, ... modulo n, so colours picked
// from the board rotate and never line up by chance.
type cycle struct{ n int }

func (c *cycle) Intn(n int) int { c.n++; return c.n % n }

func layoutGame(loaded, next Colour, layout ...string) *Game {
	return NewGame(Config{Rand: &cycle{}, Layout: layout, Loaded: loaded, Next: next})
}

// land fires the loaded packet at the current aim and steps until it sticks.
func land(t *testing.T, g *Game) {
	t.Helper()
	g.Step(Input{Fire: true})
	for i := 0; ; i++ {
		if _, flying := g.Shot(); !flying {
			return
		}
		if i > 600 {
			t.Fatal("shot never landed")
		}
		g.Step(Input{})
	}
}

func TestANewGameHangsLevelOnesClusterFromTheCeiling(t *testing.T) {
	g := NewGame(Config{Rand: rand.New(rand.NewSource(1))})
	for r := range Rows {
		for c := range Cols {
			p := g.At(r, c)
			switch {
			case r < StartRows(1) && (p < Red || p > Colour(Colours(1))):
				t.Fatalf("packet %d,%d = %d, want one of the first %d colours", r, c, p, Colours(1))
			case r >= StartRows(1) && p != None:
				t.Fatalf("packet %d,%d = %d below the starting cluster", r, c, p)
			}
		}
	}
	// Level 1: five full rows in four colours.
	if StartRows(1) != 5 || Colours(1) != 4 {
		t.Fatalf("level 1 hangs %d rows in %d colours, want 5 in 4", StartRows(1), Colours(1))
	}
	if g.Level() != 1 || g.Score() != 0 || g.Over() {
		t.Fatalf("level %d score %d over %v", g.Level(), g.Score(), g.Over())
	}
}

func TestATapTurnsTheAimOneDegreeAndAHeldKeySweepsAtAimSpeed(t *testing.T) {
	g := layoutGame(Red, Red, "R")
	g.Step(Input{Turn: -1})
	if g.Aim() != -1 {
		t.Fatalf("aim after a tap = %d, want -1", g.Aim())
	}
	g = layoutGame(Red, Red, "R")
	// A held key repeats every tick or two; one second of it.
	for tick := range 60 {
		if tick%2 == 0 {
			g.Step(Input{Turn: 1})
		} else {
			g.Step(Input{})
		}
	}
	// 45 degrees a second, give or take the first tap's degree.
	if g.Aim() < 44 || g.Aim() > 46 {
		t.Fatalf("aim after holding right 1 s = %d, want 45", g.Aim())
	}
}

func TestTheAimStopsAtItsLimits(t *testing.T) {
	g := layoutGame(Red, Red, "R")
	for range 300 {
		g.Step(Input{Turn: -1})
	}
	if g.Aim() != -AimLimit || AimLimit != 70 {
		t.Fatalf("aim held left = %d, want -70", g.Aim())
	}
}

func TestAShotFliesAtShotSpeed(t *testing.T) {
	g := layoutGame(Red, Red, "R")
	g.Step(Input{Fire: true})
	s, flying := g.Shot()
	if !flying || s.Colour != Red {
		t.Fatalf("fired shot %+v flying %v", s, flying)
	}
	start := s.Pos
	g.Step(Input{})
	s, _ = g.Shot()
	// 900 units a tick is 27 rows a second straight up.
	if s.Pos.X != start.X || start.Y-s.Pos.Y != ShotSpeed || ShotSpeed != 900 {
		t.Fatalf("shot moved from %+v to %+v, want %d straight up", start, s.Pos, ShotSpeed)
	}
	g.Step(Input{Fire: true})
	if s2, _ := g.Shot(); s2.Pos.Y >= s.Pos.Y || s2.Pos.X != s.Pos.X {
		t.Fatalf("firing again with a shot in flight must not start another")
	}
}

func TestAShotBouncesOffTheSideWalls(t *testing.T) {
	g := layoutGame(Red, Red, "R")
	g.Step(Input{Aim: &Cell{Col: 0, Row: Rows - 2}, Fire: true})
	bounced := false
	for range 200 {
		s, flying := g.Shot()
		if !flying {
			break
		}
		if s.Pos.X < Diameter/2 || s.Pos.X > Width*CellW-Diameter/2 {
			t.Fatalf("shot left the playfield at %+v", s.Pos)
		}
		bounced = bounced || s.Vel.X > 0
		g.Step(Input{})
	}
	if !bounced {
		t.Fatal("a shot aimed at the left wall never bounced right")
	}
}

func TestAShotSticksToTheCeilingOnTheNearestCell(t *testing.T) {
	g := layoutGame(Blue, Blue, "R")
	land(t, g)
	// Straight up from the middle: cell 5 of the top row is nearest.
	if g.At(0, 5) != Blue {
		t.Fatalf("top row after the shot: %v", row(g, 0))
	}
}

func TestThreeOrMoreOfAColourTouchingPop(t *testing.T) {
	g := layoutGame(Red, Red, "...RR....B")
	land(t, g)
	if g.At(0, 3) != None || g.At(0, 4) != None || g.At(0, 5) != None {
		t.Fatalf("three reds must pop, top row %v", row(g, 0))
	}
	if g.At(0, 9) != Blue || g.Score() != 3*PointsPop {
		t.Fatalf("blue %d, score %d, want blue kept and %d", g.At(0, 9), g.Score(), 3*PointsPop)
	}
}

func TestTwoOfAColourStay(t *testing.T) {
	g := layoutGame(Red, Red, "....R....B")
	land(t, g)
	if g.At(0, 4) != Red || g.At(0, 5) != Red || g.Score() != 0 {
		t.Fatalf("two reds must stay, top row %v, score %d", row(g, 0), g.Score())
	}
}

func TestPacketsNoLongerHangingFallForABonus(t *testing.T) {
	// The green on the shifted second row hangs from the two reds only.
	g := layoutGame(Red, Red, "...RR....B", "...G")
	land(t, g)
	if g.At(1, 3) != None {
		t.Fatalf("the green must fall once the reds pop")
	}
	if g.Score() != 3*PointsPop+PointsDrop {
		t.Fatalf("score %d, want %d", g.Score(), 3*PointsPop+PointsDrop)
	}
}

func TestTheNextColourIsAlwaysOneStillOnTheBoard(t *testing.T) {
	g := layoutGame(Red, Red, "...RR....B")
	land(t, g)
	if g.Loaded() != Blue || g.Next() != Blue {
		t.Fatalf("with only blue left, loaded %d next %d, want blue", g.Loaded(), g.Next())
	}
	g = NewGame(Config{Rand: rand.New(rand.NewSource(3))})
	for range 40 {
		if g.Over() || g.Level() > 1 {
			break
		}
		on := map[Colour]bool{}
		for r := range Rows {
			for c := range Cols {
				on[g.At(r, c)] = true
			}
		}
		if !on[g.Loaded()] || !on[g.Next()] {
			t.Fatalf("loaded %d / next %d not on the board", g.Loaded(), g.Next())
		}
		land(t, g)
	}
}

func TestTheCeilingComesDownEveryFewShots(t *testing.T) {
	g := layoutGame(None, None, "RY......GB")
	for shot := 1; shot <= ShotsPerDrop(1); shot++ {
		land(t, g)
		if want := shot / ShotsPerDrop(1); g.Drop() != want {
			t.Fatalf("after %d shots the ceiling is %d rows down, want %d", shot, g.Drop(), want)
		}
	}
	if ShotsPerDrop(1) != 8 || g.Score() != 0 {
		t.Fatalf("level 1 drops every %d shots (want 8); score %d", ShotsPerDrop(1), g.Score())
	}
}

func TestAPacketReachingTheLineEndsTheRun(t *testing.T) {
	// A chain down the middle to the row just above the line; the shot
	// sticks under it, on the line.
	var layout []string
	for r := range LineRow {
		colour := "RB"[r%2 : r%2+1]
		if r%2 == 0 {
			layout = append(layout, "....."+colour)
		} else {
			layout = append(layout, "...."+colour)
		}
	}
	g := layoutGame(Yellow, Yellow, layout...)
	land(t, g)
	if !g.Over() {
		t.Fatal("a packet on the line must end the run")
	}
	g.Step(Input{Fire: true})
	if _, flying := g.Shot(); flying {
		t.Fatal("a finished game does not fire")
	}
}

func TestClearingTheBoardPassesTheLevel(t *testing.T) {
	g := layoutGame(Red, Red, "...RR")
	land(t, g)
	if g.Level() != 2 || g.Drop() != 0 {
		t.Fatalf("level %d drop %d, want level 2 with the ceiling up", g.Level(), g.Drop())
	}
	if g.Score() != 3*PointsPop+PointsClear {
		t.Fatalf("score %d, want %d", g.Score(), 3*PointsPop+PointsClear)
	}
	if g.At(StartRows(2)-1, 0) == None || g.At(StartRows(2), 0) != None {
		t.Fatalf("level 2 must hang %d full rows", StartRows(2))
	}
}

func row(g *Game, r int) []Colour {
	var out []Colour
	for c := range Cols {
		out = append(out, g.At(r, c))
	}
	return out
}
