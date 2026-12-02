package ping

import (
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/glide"
)

const (
	topRow    = 0
	bottomRow = CourtHeight - 1
)

// middleRand always picks the middle of the range: no aiming error, and a
// serve to the right.
type middleRand struct{}

func (middleRand) Intn(n int) int { return n / 2 }

func newTestGame(two bool) *Game { return NewGame(Config{Rand: middleRand{}, TwoPlayer: two}) }

// place puts the ball at a cell centre with the given velocity, in play.
func place(g *Game, col, row, vx, vy int) {
	g.serve = 0
	g.bx, g.by = col*SubCells+SubCells/2, row*SubCells+SubCells/2
	g.vx, g.vy = vx, vy
}

// stepUntil steps with no input until done or the tick limit.
func stepUntil(g *Game, limit int, done func() bool) {
	for i := 0; i < limit && !done(); i++ {
		g.Step(Input{})
	}
}

func TestYourPaddleMovesOnTheFirstTickThenGlidesAndStops(t *testing.T) {
	g := newTestGame(false)
	start, _ := g.Paddles()
	g.Step(Input{Bottom: 1})
	x, _ := g.Paddles()
	if x-start != 1 {
		t.Fatalf("offset after the press tick = %d, want 1", x-start)
	}
	for i := 0; i < PaddleGlide+3; i++ {
		g.Step(Input{})
	}
	x, _ = g.Paddles()
	want := (glide.Unit - PaddleSpeed + PaddleGlide*PaddleSpeed) / glide.Unit
	if x-start != want {
		t.Fatalf("a tap glides %d cells, want %d", x-start, want)
	}
}

func TestTheBallBouncesOffTheSideWalls(t *testing.T) {
	g := newTestGame(false)
	place(g, CourtWidth-1, 8, 60, 0) // a cell centre: the wall is two ticks away
	g.Step(Input{})
	g.Step(Input{})
	if vx, _ := g.Velocity(); vx != -60 {
		t.Fatalf("vx = %d after the right wall, want -60", vx)
	}
	place(g, 0, 8, -60, 0)
	g.Step(Input{})
	g.Step(Input{})
	if vx, _ := g.Velocity(); vx != 60 {
		t.Fatalf("vx = %d after the left wall, want 60", vx)
	}
}

// returnOff drops the ball onto your paddle at the given column offset
// from its left end and returns the velocity it leaves with.
func returnOff(offset int) (int, int) {
	g := newTestGame(false)
	x, _ := g.Paddles()
	place(g, x+offset, bottomRow-1, 0, 150)
	g.Step(Input{})
	return g.Velocity()
}

func TestTheAngleDependsOnWhereTheBallHitsThePaddle(t *testing.T) {
	cx, cy := returnOff(PaddleWidth / 2)
	lx, ly := returnOff(0)
	rx, _ := returnOff(PaddleWidth - 1)
	if cy >= 0 || ly >= 0 {
		t.Fatalf("the ball must go back up, vy %d and %d", cy, ly)
	}
	if abs(lx)*abs(cy) <= abs(cx)*abs(ly) {
		t.Fatalf("an edge hit (%d,%d) must leave flatter than a centre hit (%d,%d)", lx, ly, cx, cy)
	}
	if lx >= 0 || rx <= 0 {
		t.Fatalf("the left end sends it left (%d), the right end right (%d)", lx, rx)
	}
}

func TestEachReturnSpeedsTheBallUp(t *testing.T) {
	g := newTestGame(false)
	x, _ := g.Paddles()
	before := g.Speed()
	place(g, x, bottomRow-1, 0, 150)
	g.Step(Input{})
	first := g.Speed()
	tx := g.topX
	place(g, tx+PaddleWidth/2, topRow+1, 0, -150)
	g.Step(Input{})
	if first <= before || g.Speed() <= first {
		t.Fatalf("speed %d, then %d, then %d: each return must speed the ball up", before, first, g.Speed())
	}
}

func TestMissingTheBallScoresForTheOtherSideAndServesAgain(t *testing.T) {
	g := newTestGame(false)
	x, _ := g.Paddles()
	place(g, (x+PaddleWidth+3)%CourtWidth, bottomRow-1, 0, 150)
	stepUntil(g, 10, func() bool { b, t := g.Points(); return b+t > 0 })
	if b, top := g.Points(); b != 0 || top != 1 {
		t.Fatalf("points %d-%d, the rival should score", b, top)
	}
	if !g.Serving() {
		t.Fatal("after a point the ball waits to be served")
	}
	stepUntil(g, ServeDelay+1, func() bool { return !g.Serving() })
	if _, vy := g.Velocity(); g.Serving() || vy == 0 {
		t.Fatal("the ball is served after the delay")
	}

	g = newTestGame(false)
	_, tx := g.Paddles()
	place(g, (tx+PaddleWidth+3)%CourtWidth, topRow+1, 0, -150)
	stepUntil(g, 10, func() bool { b, t := g.Points(); return b+t > 0 })
	if b, top := g.Points(); b != 1 || top != 0 || g.Score() != PointScore {
		t.Fatalf("points %d-%d score %d, you should score", b, top, g.Score())
	}
}

// winPoint makes you win the next point.
func winPoint(g *Game) {
	_, tx := g.Paddles()
	place(g, (tx+PaddleWidth+3)%CourtWidth, topRow, 0, -150)
	g.Step(Input{})
}

// losePoint makes the rival win the next point.
func losePoint(g *Game) {
	x, _ := g.Paddles()
	place(g, (x+PaddleWidth+3)%CourtWidth, bottomRow, 0, 150)
	g.Step(Input{})
}

func TestFirstToSevenWinsTheSetAndTheNextSetIsHarder(t *testing.T) {
	g := newTestGame(false)
	delay, errs := g.reactDelay(), g.errorFactor()
	for i := 0; i < PointsToWin; i++ {
		winPoint(g)
	}
	if b, top := g.Points(); g.Set() != 2 || b != 0 || top != 0 {
		t.Fatalf("set %d, points %d-%d: seven points win the set", g.Set(), b, top)
	}
	if want := PointsToWin*PointScore + SetBonus; g.Score() != want {
		t.Fatalf("score %d, want %d", g.Score(), want)
	}
	if g.reactDelay() >= delay || g.errorFactor() >= errs {
		t.Fatalf("set 2 rival reacts in %d ticks with error %d, set 1 in %d with %d", g.reactDelay(), g.errorFactor(), delay, errs)
	}
	if g.Over() {
		t.Fatal("winning a set goes on")
	}
}

func TestTheRivalSharpensAsTheSetGoesOn(t *testing.T) {
	g := newTestGame(false)
	delay, errs := g.reactDelay(), g.errorFactor()
	for i := 0; i < 4; i++ {
		winPoint(g)
		losePoint(g)
	}
	if g.reactDelay() >= delay || g.errorFactor() >= errs {
		t.Fatalf("after 8 points the rival reacts in %d ticks with error %d, at first %d with %d", g.reactDelay(), g.errorFactor(), delay, errs)
	}
}

func TestLosingASetEndsTheRun(t *testing.T) {
	g := newTestGame(false)
	for i := 0; i < PointsToWin; i++ {
		losePoint(g)
	}
	if !g.Over() {
		t.Fatal("losing a set ends the run")
	}
}

func TestTheRivalPredictsWhereTheBallCrossesItsLine(t *testing.T) {
	g := newTestGame(false)
	// Heading up and left, the ball bounces off the left wall first.
	place(g, 4, bottomRow-1, -40, -20)
	want := g.crossing(topRow)
	stepUntil(g, 2000, func() bool { _, vy := g.Velocity(); return vy > 0 || g.by < SubCells })
	if _, vy := g.Velocity(); vy <= 0 {
		t.Fatalf("the rival missed the ball, aimed at column %d, paddle at %d", want, g.topX)
	}
	if want < 0 || want >= CourtWidth {
		t.Fatalf("predicted column %d is off the court", want)
	}
}

func TestTwoPlayersMoveTheTopPaddleThemselves(t *testing.T) {
	g := newTestGame(true)
	_, start := g.Paddles()
	g.Step(Input{Top: -1})
	if _, x := g.Paddles(); x != start-1 {
		t.Fatalf("top paddle at %d, want %d", x, start-1)
	}
	g = newTestGame(true)
	place(g, 2, 9, 0, -40) // a ball heading up does not move it either
	for i := 0; i < 30; i++ {
		g.Step(Input{})
	}
	if _, x := g.Paddles(); x != start {
		t.Fatalf("with two players nobody else moves the top paddle, now at %d", x)
	}
}

func TestWithTwoPlayersTheFirstToSevenWinsTheMatch(t *testing.T) {
	g := newTestGame(true)
	for i := 0; i < PointsToWin; i++ {
		losePoint(g)
	}
	if !g.Over() || g.BottomWon() {
		t.Fatal("the top player wins at seven")
	}
	if g.Score() != 0 {
		t.Fatalf("two-player matches score nothing for the table, got %d", g.Score())
	}
}
