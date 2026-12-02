package partition

import (
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

func pt(x, y int) grid.Point { return grid.Point{X: x, Y: y} }

// hold presses dir for n ticks; a zero dir steps with no key.
func hold(g *Game, dir grid.Point, n int) {
	for i := 0; i < n; i++ {
		g.Step(Input{Dir: dir})
	}
}

// far is a scanner tucked in the bottom left corner, moving away.
var far = Enemy{Cell: pt(2, 15), Vel: pt(-1, 1)}

func gameWith(scanners []Enemy, crawlers ...Enemy) *Game {
	return NewGame(Config{Rand: rand.New(rand.NewSource(1)), Scanners: scanners, Crawlers: crawlers})
}

func TestANewGameStartsWithAClaimedBorderAndThePlayerOnIt(t *testing.T) {
	g := NewGame(Config{Rand: rand.New(rand.NewSource(1))})
	if g.Player() != Start || g.Lives() != StartLives || g.Level() != 1 || g.Score() != 0 || g.Percent() != 0 {
		t.Fatalf("player %v, lives %d, level %d, score %d, percent %d", g.Player(), g.Lives(), g.Level(), g.Score(), g.Percent())
	}
	for _, c := range []struct {
		p    grid.Point
		want Kind
	}{{pt(0, 0), Claimed}, {pt(1, 1), Claimed}, {pt(39, 17), Claimed}, {pt(2, 2), Open}, {pt(37, 15), Open}, {pt(38, 9), Claimed}} {
		if got := g.Kind(c.p); got != c.want {
			t.Errorf("cell %v is %d, want %d", c.p, got, c.want)
		}
	}
	if n := len(g.Scanners()); n != 2 {
		t.Fatalf("level 1 has %d scanners, want 2", n)
	}
	for _, s := range g.Scanners() {
		if g.Kind(s.Cell) != Open || abs(s.Vel.X) != 1 || abs(s.Vel.Y) != 1 {
			t.Fatalf("scanner %+v must start in the open, moving diagonally", s)
		}
	}
	if len(g.Crawlers()) != 0 {
		t.Fatalf("level 1 has no crawler")
	}
}

func TestHoldingADirectionWalksTwelveCellsASecondAndATapWalksOne(t *testing.T) {
	g := gameWith([]Enemy{far})
	hold(g, Right, 60)
	if got := g.Player(); got != pt(Start.X+12, 0) {
		t.Fatalf("after a second held right the player is at %v, want %v", got, pt(Start.X+12, 0))
	}
	g = gameWith([]Enemy{far})
	hold(g, Left, 1)
	hold(g, grid.Point{}, 30)
	if got := g.Player(); got != pt(Start.X-1, 0) {
		t.Fatalf("a tap left took the player to %v, want one cell", got)
	}
}

func TestWalkingStopsAtTheEdgeOfTheField(t *testing.T) {
	g := gameWith([]Enemy{far})
	hold(g, Up, 30)
	if got := g.Player(); got != Start {
		t.Fatalf("walking up off the top took the player to %v", got)
	}
}

func TestSteppingIntoTheOpenDrawsALineThatKeepsGoing(t *testing.T) {
	g := gameWith([]Enemy{far})
	hold(g, Down, 6) // (20,1) at tick 1, the open (20,2) at tick 6
	if !g.Drawing() || g.Player() != pt(20, 2) || g.Kind(pt(20, 2)) != Line {
		t.Fatalf("drawing %v at %v, cell %d", g.Drawing(), g.Player(), g.Kind(pt(20, 2)))
	}
	hold(g, grid.Point{}, 10)
	if g.Player() != pt(20, 4) || g.Kind(pt(20, 3)) != Line || g.Kind(pt(20, 4)) != Line {
		t.Fatalf("with no key the line should go on to (20,4), player at %v", g.Player())
	}
}

func TestTurningBackWhileDrawingIsIgnored(t *testing.T) {
	g := gameWith([]Enemy{far})
	hold(g, Down, 6)
	hold(g, Up, 5)
	if g.Player() != pt(20, 3) || g.Crashed() {
		t.Fatalf("up while drawing down: player at %v, crashed %v; want (20,3)", g.Player(), g.Crashed())
	}
}

func TestClosingTheLineClaimsTheSideWithoutAScanner(t *testing.T) {
	far := Enemy{Cell: pt(4, 4), Vel: pt(-1, -1)}
	g := gameWith([]Enemy{far})
	hold(g, Down, 6)
	hold(g, grid.Point{}, 70) // 14 more cells: down to the claimed (20,16)
	if g.Drawing() || g.Player() != pt(20, 16) {
		t.Fatalf("the line should close on (20,16): drawing %v at %v", g.Drawing(), g.Player())
	}
	hold(g, grid.Point{}, 20)
	if g.Player() != pt(20, 16) {
		t.Fatalf("after closing the player should stop, is at %v", g.Player())
	}
	// The line (14 cells) and the right side (17x14) are claimed: 252 of 504.
	for _, p := range []grid.Point{pt(20, 2), pt(20, 15), pt(21, 2), pt(37, 15)} {
		if g.Kind(p) != Claimed {
			t.Errorf("cell %v should be claimed", p)
		}
	}
	if g.Kind(pt(19, 8)) != Open || g.Kind(pt(2, 2)) != Open {
		t.Errorf("the scanner's side should stay open")
	}
	if g.Percent() != 50 || g.Score() != 252 || g.Level() != 1 {
		t.Fatalf("percent %d, score %d, level %d; want 50, 252, 1", g.Percent(), g.Score(), g.Level())
	}
}

func TestClosingWithScannersOnBothSidesClaimsOnlyTheLine(t *testing.T) {
	g := gameWith([]Enemy{{Cell: pt(4, 4), Vel: pt(-1, -1)}, {Cell: pt(35, 4), Vel: pt(1, -1)}})
	hold(g, Down, 6)
	hold(g, grid.Point{}, 70)
	if g.Kind(pt(20, 8)) != Claimed || g.Kind(pt(21, 8)) != Open || g.Kind(pt(19, 8)) != Open {
		t.Fatalf("only the line should be claimed")
	}
	if g.Score() != 14 {
		t.Fatalf("score %d, want 14 for the line", g.Score())
	}
}

func TestScannersBounceOffClaimedSpaceOneStepEverySixTicks(t *testing.T) {
	g := gameWith([]Enemy{{Cell: pt(2, 2), Vel: pt(-1, -1)}})
	hold(g, grid.Point{}, ScannerTicks-1)
	if s := g.Scanners()[0]; s.Cell != pt(2, 2) {
		t.Fatalf("the scanner moved early, to %v", s.Cell)
	}
	hold(g, grid.Point{}, 1)
	if s := g.Scanners()[0]; s.Cell != pt(3, 3) || s.Vel != pt(1, 1) {
		t.Fatalf("in the corner the scanner should bounce to (3,3) moving (1,1), got %+v", s)
	}
	for i := 0; i < 600; i++ {
		g.Step(Input{})
		if s := g.Scanners()[0]; g.Kind(s.Cell) == Claimed {
			t.Fatalf("tick %d: scanner on claimed cell %v", i, s.Cell)
		}
	}
}

func TestAScannerTouchingTheLineCostsALifeAfterTheCrashShows(t *testing.T) {
	// The scanner reaches the line's first cell (20,2) on its third step, tick 18.
	g := gameWith([]Enemy{{Cell: pt(23, 5), Vel: pt(-1, -1)}})
	hold(g, Down, 6)
	hold(g, grid.Point{}, 11)
	if g.Crashed() {
		t.Fatalf("crashed too early")
	}
	hold(g, grid.Point{}, 1)
	if !g.Crashed() || g.Lives() != StartLives {
		t.Fatalf("tick 18: crashed %v, lives %d", g.Crashed(), g.Lives())
	}
	hold(g, Right, CrashTicks-1)
	if !g.Crashed() || g.Player() != pt(20, 4) {
		t.Fatalf("the crash should still show with everything frozen, player %v", g.Player())
	}
	hold(g, grid.Point{}, 1)
	if g.Crashed() || g.Lives() != StartLives-1 || g.Drawing() || g.Player() != pt(20, 1) {
		t.Fatalf("after the crash: crashed %v, lives %d, drawing %v, player %v", g.Crashed(), g.Lives(), g.Drawing(), g.Player())
	}
	for y := 2; y <= 4; y++ {
		if g.Kind(pt(20, y)) != Open {
			t.Fatalf("the line should be gone at (20,%d)", y)
		}
	}
}

func TestRunningIntoYourOwnLineCrashes(t *testing.T) {
	g := gameWith([]Enemy{far})
	hold(g, Down, 6)
	hold(g, grid.Point{}, 10) // (20,4)
	hold(g, Right, 5)         // (21,4)
	hold(g, Up, 5)            // (21,3)
	hold(g, Left, 5)          // (20,3): the line
	if !g.Crashed() {
		t.Fatalf("running into the line should crash, player at %v", g.Player())
	}
}

func TestClaimingSeventyFivePercentPassesTheLevel(t *testing.T) {
	g := gameWith([]Enemy{}) // no scanner: closing claims all the open area
	hold(g, Down, 6)
	hold(g, grid.Point{}, 70)
	if g.Level() != 2 || g.Score() != 504+PointsLevel {
		t.Fatalf("level %d, score %d; want 2, %d", g.Level(), g.Score(), 504+PointsLevel)
	}
	if g.Percent() != 0 || g.Kind(pt(20, 8)) != Open || g.Player() != Start || g.Drawing() {
		t.Fatalf("the next level should start afresh: percent %d, player %v", g.Percent(), g.Player())
	}
	if len(g.Scanners()) != 3 || len(g.Crawlers()) != 1 {
		t.Fatalf("level 2 has %d scanners and %d crawlers, want 3 and 1", len(g.Scanners()), len(g.Crawlers()))
	}
}

func TestACrawlerWalksOnlyTheClaimedSpaceOneStepEveryEightTicks(t *testing.T) {
	g := gameWith([]Enemy{far}, Enemy{Cell: pt(5, 17), Vel: pt(1, -1)})
	hold(g, grid.Point{}, CrawlerTicks-1)
	if c := g.Crawlers()[0]; c.Cell != pt(5, 17) {
		t.Fatalf("the crawler moved early, to %v", c.Cell)
	}
	hold(g, grid.Point{}, 1)
	if c := g.Crawlers()[0]; c.Cell != pt(6, 16) {
		t.Fatalf("the crawler should step to (6,16), is at %v", c.Cell)
	}
	for i := 0; i < 600; i++ {
		g.Step(Input{})
		if c := g.Crawlers()[0]; g.Kind(c.Cell) != Claimed {
			t.Fatalf("tick %d: crawler off the claimed space at %v", i, c.Cell)
		}
	}
}

func TestACrawlerTouchingThePlayerCrashesAndLosingTheLastLifeEndsTheRun(t *testing.T) {
	// The crawler steps onto the player 8 ticks after every start, as it
	// goes back to its corner and the player to the start after a crash.
	g := gameWith([]Enemy{far}, Enemy{Cell: pt(21, 1), Vel: pt(-1, -1)})
	for life := StartLives; life > 0; life-- {
		hold(g, grid.Point{}, CrawlerTicks)
		if !g.Crashed() || g.Lives() != life {
			t.Fatalf("life %d: crashed %v, lives %d", life, g.Crashed(), g.Lives())
		}
		if g.Over() {
			t.Fatalf("over before the crash showed")
		}
		hold(g, grid.Point{}, CrashTicks)
	}
	if !g.Over() || g.Lives() != 0 {
		t.Fatalf("after the third crash: over %v, lives %d", g.Over(), g.Lives())
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
