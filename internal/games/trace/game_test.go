package trace

import (
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

// steady never wanders: the rivals always take their best move.
type steady struct{}

func (steady) Intn(n int) int { return n - 1 }

func newTestGame(players int) *Game { return NewGame(Config{Rand: steady{}, Players: players}) }

// atLevel restarts g's arena at level l.
func atLevel(g *Game, l int) {
	g.level = l
	g.newArena()
}

func ready(g *Game) {
	for i := 0; i < readyTicks; i++ {
		g.Step()
	}
}

// moves steps g through n moves at its current speed.
func moves(g *Game, n int) {
	for i := 0; i < n*g.MoveTicks(); i++ {
		g.Step()
	}
}

func steps(g *Game, n int) {
	for i := 0; i < n; i++ {
		g.Step()
	}
}

// place puts cycle i at p heading d, as if it had just arrived there.
func place(g *Game, i int, p grid.Point, d Dir) {
	c := g.cycles[i]
	c.Head, c.Dir = p, d
	g.lay(p, i, d)
}

// wall lays a trail of cycle owner over the cells from a to b, a straight line.
func wall(g *Game, owner int, a, b grid.Point) {
	for x := a.X; x <= b.X; x++ {
		for y := a.Y; y <= b.Y; y++ {
			g.lay(grid.Point{X: x, Y: y}, owner, Right)
		}
	}
}

func contains(ps []grid.Point, p grid.Point) bool {
	for _, q := range ps {
		if q == p {
			return true
		}
	}
	return false
}

func TestNothingMovesWhileTheArenaIsReady(t *testing.T) {
	g := newTestGame(1)
	before := g.Cycles()
	steps(g, readyTicks)
	for i, c := range g.Cycles() {
		if c.Head != before[i].Head {
			t.Fatalf("cycle %d moved during READY: %v -> %v", i, before[i].Head, c.Head)
		}
	}
}

func TestCyclesMoveOneCellEverySixTicksAndFasterByLevel(t *testing.T) {
	for _, c := range []struct{ level, ticks int }{{1, 6}, {2, 5}, {3, 4}, {7, 4}} {
		g := newTestGame(1)
		atLevel(g, c.level)
		ready(g)
		start := g.Cycles()[0].Head
		steps(g, c.ticks-1)
		if got := g.Cycles()[0].Head; got != start {
			t.Fatalf("level %d: moved after %d ticks", c.level, c.ticks-1)
		}
		g.Step()
		if got := g.Cycles()[0].Head; got != start.Add(Right) {
			t.Fatalf("level %d: head %v after %d ticks, want %v", c.level, got, c.ticks, start.Add(Right))
		}
	}
}

func TestMoreRivalsJoinByLevelUpToThree(t *testing.T) {
	for _, c := range []struct{ level, rivals int }{{1, 1}, {2, 2}, {3, 3}, {6, 3}} {
		g := newTestGame(1)
		atLevel(g, c.level)
		if got := len(g.Cycles()) - 1; got != c.rivals {
			t.Fatalf("level %d: %d rivals, want %d", c.level, got, c.rivals)
		}
	}
}

func TestAReverseTurnIsIgnored(t *testing.T) {
	g := newTestGame(1)
	start := g.Cycles()[0].Head
	g.Turn(0, Left) // heading right
	ready(g)
	moves(g, 1)
	if got := g.Cycles()[0]; got.Head != start.Add(Right) || got.Dir != Right {
		t.Fatalf("a reverse turn must be ignored: %+v", got)
	}
	g.Turn(0, Up)
	g.Turn(0, Down) // the reverse of the turn already queued
	moves(g, 2)
	if got := g.Cycles()[0].Head; got != start.Add(Right).Add(Up).Add(Up) {
		t.Fatalf("head %v, want two cells up", got)
	}
}

func TestTwoQuickTurnsTakeEffectOnTheNextTwoMoves(t *testing.T) {
	g := newTestGame(1)
	start := g.Cycles()[0].Head
	g.Turn(0, Up)
	g.Turn(0, Left)
	ready(g)
	moves(g, 1)
	if got := g.Cycles()[0].Head; got != start.Add(Up) {
		t.Fatalf("first move: %v, want %v", got, start.Add(Up))
	}
	moves(g, 1)
	if got := g.Cycles()[0].Head; got != start.Add(Up).Add(Left) {
		t.Fatalf("second move: %v, want %v", got, start.Add(Up).Add(Left))
	}
}

func TestHittingTheWallCrashesAndCostsALife(t *testing.T) {
	g := newTestGame(1)
	start := g.Cycles()[0].Head
	g.Turn(0, Up)
	ready(g)
	moves(g, start.Y) // up to the top row
	if !g.Cycles()[0].Alive {
		t.Fatalf("still inside the arena")
	}
	moves(g, 1)
	top := grid.Point{X: start.X, Y: 0}
	if g.Cycles()[0].Alive || g.Lives() != Lives-1 || !contains(g.Crashes(), top) {
		t.Fatalf("crash into the wall: alive %v lives %d crashes %v", g.Cycles()[0].Alive, g.Lives(), g.Crashes())
	}
}

func TestHittingATrailCrashes(t *testing.T) {
	g := newTestGame(1)
	start := g.Cycles()[0].Head
	ready(g)
	for _, d := range []Dir{Up, Left, Down, Right} { // a tight loop back into its own trail
		g.Turn(0, d)
		moves(g, 1)
	}
	if g.Cycles()[0].Alive || !contains(g.Crashes(), start) || g.Lives() != Lives-1 {
		t.Fatalf("running into the trail must crash: %+v crashes %v", g.Cycles()[0], g.Crashes())
	}
}

func TestTheCrashStaysOnScreenAMomentThenTheArenaRestarts(t *testing.T) {
	g := newTestGame(1)
	start := g.Cycles()[0].Head
	g.Turn(0, Up)
	ready(g)
	moves(g, start.Y+1)
	steps(g, endTicks-1)
	if len(g.Crashes()) == 0 || g.Cycles()[0].Alive {
		t.Fatalf("the crash is still shown")
	}
	g.Step()
	you := g.Cycles()[0]
	if !you.Alive || you.Head != start || len(g.Crashes()) != 0 || g.Lives() != Lives-1 || g.Level() != 1 {
		t.Fatalf("a fresh arena on the same level: %+v crashes %v lives %d", you, g.Crashes(), g.Lives())
	}
}

func TestTheLastLifeEndsTheGameAfterTheCrashIsShown(t *testing.T) {
	g := newTestGame(1)
	for life := 0; life < Lives; life++ {
		g.Turn(0, Up)
		ready(g)
		moves(g, g.Cycles()[0].Head.Y+1)
		steps(g, endTicks-1)
		if g.Over() {
			t.Fatalf("over before the crash was shown, life %d", life)
		}
		g.Step()
	}
	if !g.Over() || g.Lives() != 0 {
		t.Fatalf("three crashes end it: over %v lives %d", g.Over(), g.Lives())
	}
}

func TestOutlivingEveryRivalScoresAndClearsTheRound(t *testing.T) {
	g := newTestGame(1)
	ready(g)
	// Box the rival into the top-left corner, heading up: it has nowhere to go.
	place(g, 1, grid.Point{X: 0, Y: 0}, Up)
	wall(g, 1, grid.Point{X: 1, Y: 0}, grid.Point{X: 1, Y: 0})
	wall(g, 1, grid.Point{X: 0, Y: 1}, grid.Point{X: 0, Y: 1})
	moves(g, 1)
	if g.Cycles()[1].Alive || g.Score() != rivalPoints || !g.Cycles()[0].Alive {
		t.Fatalf("the rival crashes and you score: %+v score %d", g.Cycles()[1], g.Score())
	}
	steps(g, endTicks)
	if g.Level() != 2 || len(g.Cycles()) != 3 || g.Lives() != Lives || g.Score() != rivalPoints {
		t.Fatalf("next round: level %d cycles %d lives %d score %d", g.Level(), len(g.Cycles()), g.Lives(), g.Score())
	}
}

func TestARivalTurnsTowardsTheMoreOpenSpace(t *testing.T) {
	g := newTestGame(1)
	ready(g)
	// A column of trail splits the arena: a narrow strip on the left, the
	// rest on the right. The rival sits at the top of the column, heading up
	// into the wall.
	wall(g, 1, grid.Point{X: 4, Y: 1}, grid.Point{X: 4, Y: Height - 1})
	place(g, 1, grid.Point{X: 4, Y: 0}, Up)
	moves(g, 1)
	if got := g.Cycles()[1]; !got.Alive || got.Dir != Right {
		t.Fatalf("the rival must turn right into the open: %+v", got)
	}
}

func TestARivalCloseByCutsYouOff(t *testing.T) {
	g := newTestGame(1)
	ready(g)
	// You head right from (8,9); the rival, heading right too, is close
	// above you: going down puts it in your way.
	place(g, 1, grid.Point{X: 14, Y: 5}, Right)
	moves(g, 1)
	if got := g.Cycles()[1]; got.Dir != Down {
		t.Fatalf("the rival must turn down to cut you off: %+v", got)
	}
}

func TestARivalDoesNotRamTheCellYouAreAboutToTake(t *testing.T) {
	g := newTestGame(1)
	ready(g)
	// You head right from (8,9); the rival sits right above your next cell,
	// heading down: going on would meet you there and crash you both.
	place(g, 1, grid.Point{X: 9, Y: 8}, Down)
	moves(g, 1)
	if got := g.Cycles()[1]; !got.Alive || got.Dir == Down || !g.Cycles()[0].Alive {
		t.Fatalf("the rival must turn aside: rival %+v, you %+v", got, g.Cycles()[0])
	}
}

func TestTwoCyclesMeetingHeadOnBothCrash(t *testing.T) {
	g := newTestGame(2)
	p1, p2 := g.Cycles()[0].Head, g.Cycles()[1].Head
	ready(g)
	moves(g, (p1.X-p2.X)/2+1)
	if g.Cycles()[0].Alive || g.Cycles()[1].Alive {
		t.Fatalf("both crash head on: %+v", g.Cycles())
	}
	steps(g, endTicks)
	if p1w, p2w := g.Wins(); p1w != 0 || p2w != 0 || !g.Cycles()[0].Alive {
		t.Fatalf("a draw scores nobody: %d-%d", p1w, p2w)
	}
}

func TestInTwoPlayersTheSurvivorWinsTheRoundAndFiveWinTheMatch(t *testing.T) {
	g := newTestGame(2)
	for round := 1; round <= WinsToMatch; round++ {
		g.Turn(1, Up) // P2 drives into the top wall
		ready(g)
		moves(g, g.Cycles()[1].Head.Y+1)
		if p1w, _ := g.Wins(); p1w != round {
			t.Fatalf("round %d: P1 has %d wins", round, p1w)
		}
		if g.Over() {
			t.Fatalf("over before the crash was shown")
		}
		steps(g, endTicks)
	}
	if !g.Over() {
		t.Fatalf("five wins end the match")
	}
}

func TestSwitchingPlayersRestartsTheMatch(t *testing.T) {
	g := newTestGame(1)
	g.score, g.lives = 500, 1
	g.SetPlayers(2)
	if g.Players() != 2 || len(g.Cycles()) != 2 || g.Score() != 0 {
		t.Fatalf("two players: %d players, %d cycles", g.Players(), len(g.Cycles()))
	}
	g.wins = [2]int{3, 1}
	g.SetPlayers(1)
	if p1w, p2w := g.Wins(); g.Players() != 1 || len(g.Cycles()) != 2 || g.Lives() != Lives || p1w+p2w != 0 {
		t.Fatalf("back to one player: %d players, lives %d", g.Players(), g.Lives())
	}
}
