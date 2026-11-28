package patch

import (
	"math/rand"
	"testing"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/motion"
)

const (
	testCols = 63
	testRows = 18
)

// quietGame is a game whose first wave is only the given exploits; with
// none, one hangs harmlessly in the top-left corner to keep the wave going.
func quietGame(exploits ...Exploit) *Game {
	if len(exploits) == 0 {
		exploits = []Exploit{still(0, 0)}
	}
	return NewGame(Config{Cols: testCols, Rows: testRows, Rand: rand.New(rand.NewSource(1)), Exploits: exploits})
}

// at is the centre of a playfield cell in physics units.
func at(col, row int) motion.Vec { return motion.Vec{X: col*CellW + CellW/2, Y: row*CellH + CellH/2} }

func steps(g *Game, n int, in Input) {
	for range n {
		g.Step(in)
	}
}

func TestTickPeriodIsSixtyTicksASecond(t *testing.T) {
	if TickPeriod != time.Second/60 {
		t.Fatalf("TickPeriod = %v, want 1/60 s", TickPeriod)
	}
}

func TestFieldHasSixServersAndThreeFullUplinksOnTheBottomRow(t *testing.T) {
	g := quietGame()
	servers, uplinks, last := 0, 0, -1
	for _, s := range g.Sites() {
		if s.Col <= last+2 || s.Col < 1 || s.Col > testCols-2 {
			t.Fatalf("site at column %d overlaps its neighbour or the walls", s.Col)
		}
		last = s.Col
		switch {
		case s.Uplink && s.Patches == PatchesPerUplink:
			uplinks++
		case !s.Uplink && s.Up:
			servers++
		default:
			t.Fatalf("site %+v does not start ready", s)
		}
	}
	if servers != 6 || uplinks != 3 {
		t.Fatalf("got %d servers and %d uplinks, want 6 and 3", servers, uplinks)
	}
	sites := g.Sites()
	if !sites[0].Uplink || !sites[len(sites)/2].Uplink || !sites[len(sites)-1].Uplink {
		t.Fatalf("uplinks must stand at both ends and the middle: %+v", sites)
	}
}

// hold presses a move every RepeatTicks for n ticks, as a held key repeats.
func hold(g *Game, n int, in Input) {
	for tick := range n {
		if tick%repeatTicks == 0 {
			g.Step(in)
		} else {
			g.Step(Input{})
		}
	}
}

// repeatTicks is how often a held key repeats: the web's 33 ms.
const repeatTicks = 2

func TestCrosshairStartsInTheMiddleOfTheSky(t *testing.T) {
	if got, want := quietGame().Crosshair(), (Cell{Col: testCols / 2, Row: testRows / 2}); got != want {
		t.Fatalf("crosshair = %+v, want %+v", got, want)
	}
}

func TestCrosshairMovesOnThePressTickThenGlidesWhileHeld(t *testing.T) {
	g := quietGame()
	start := g.Crosshair()
	g.Step(Input{MoveX: 1, MoveY: -1})
	if got := g.Crosshair(); got != (Cell{Col: start.Col + 1, Row: start.Row - 1}) {
		t.Fatalf("after one press crosshair = %+v, want one cell right and up of %+v", got, start)
	}
	// Held: 40 cells/s across, 20 rows/s up, the same speed on screen.
	g = quietGame()
	hold(g, 30, Input{MoveX: -1})
	if got := start.Col - g.Crosshair().Col; got < 19 || got > 21 {
		t.Fatalf("held left for 0.5 s moved %d cells, want about 20", got)
	}
	g = quietGame()
	hold(g, 24, Input{MoveY: -1})
	if got := start.Row - g.Crosshair().Row; got < 7 || got > 9 {
		t.Fatalf("held up for 0.4 s moved %d rows, want about 8", got)
	}
	// Let go, it stops after a short glide.
	steps(g, AimGlide, Input{})
	rest := g.Crosshair()
	steps(g, 30, Input{})
	if g.Crosshair() != rest {
		t.Fatalf("crosshair kept moving after the key was let go")
	}
}

// TestATapMovesTheCrosshairExactlyOneCell: fine aim needs single steps, so
// only a held key's repeats glide.
func TestATapMovesTheCrosshairExactlyOneCell(t *testing.T) {
	g := quietGame()
	start := g.Crosshair()
	g.Step(Input{MoveX: 1})
	steps(g, AimRepeatTicks+AimGlide, Input{})
	g.Step(Input{MoveY: 1})
	steps(g, AimRepeatTicks+AimGlide, Input{})
	if got := g.Crosshair(); got != (Cell{Col: start.Col + 1, Row: start.Row + 1}) {
		t.Fatalf("two taps moved the crosshair %+v → %+v, want one cell each", start, got)
	}
}

func TestCrosshairStaysInTheSkyAboveTheSites(t *testing.T) {
	g := quietGame()
	hold(g, 300, Input{MoveX: 1, MoveY: 1})
	if got, want := g.Crosshair(), (Cell{Col: testCols - 1, Row: testRows - 2}); got != want {
		t.Fatalf("crosshair = %+v, want clamped to %+v", got, want)
	}
	hold(g, 300, Input{MoveX: -1, MoveY: -1})
	if got := g.Crosshair(); got != (Cell{}) {
		t.Fatalf("crosshair = %+v, want clamped to the top-left cell", got)
	}
}

// TestAbsoluteAimPutsTheCrosshairOnTheCell is the pointer's path: a mouse
// or touch names a cell, clamped to the sky, and stops any glide.
func TestAbsoluteAimPutsTheCrosshairOnTheCell(t *testing.T) {
	g := quietGame()
	g.Step(Input{MoveX: 1})
	g.Step(Input{Aim: &Cell{Col: 5, Row: 3}})
	if got := g.Crosshair(); got != (Cell{Col: 5, Row: 3}) {
		t.Fatalf("crosshair = %+v, want {5 3}", got)
	}
	steps(g, AimGlide, Input{})
	if got := g.Crosshair(); got != (Cell{Col: 5, Row: 3}) {
		t.Fatalf("aiming must stop the glide, crosshair = %+v", got)
	}
	g.Step(Input{Aim: &Cell{Col: 99, Row: 99}})
	if got, want := g.Crosshair(), (Cell{Col: testCols - 1, Row: testRows - 2}); got != want {
		t.Fatalf("crosshair = %+v, want clamped to %+v", got, want)
	}
}

// fireAt aims at a cell and fires, then waits out the cooldown.
func fireAt(g *Game, c Cell) {
	g.Step(Input{Aim: &c, Fire: true})
	steps(g, FireCooldown, Input{})
}

func patchesLeft(g *Game) []int {
	var left []int
	for _, s := range g.Sites() {
		if s.Uplink {
			left = append(left, s.Patches)
		}
	}
	return left
}

func TestFireLaunchesFromTheNearestUplinkWithPatchesLeft(t *testing.T) {
	g := quietGame()
	fireAt(g, Cell{Col: 40, Row: 3})
	if got := patchesLeft(g); got[1] != PatchesPerUplink-1 || got[0] != PatchesPerUplink || got[2] != PatchesPerUplink {
		t.Fatalf("patches = %v, want one fired from the middle uplink", got)
	}
	for range PatchesPerUplink {
		fireAt(g, Cell{Col: 2, Row: 3})
	}
	fireAt(g, Cell{Col: 2, Row: 3})
	if got := patchesLeft(g); got[0] != 0 || got[1] != PatchesPerUplink-2 {
		t.Fatalf("patches = %v, want the left uplink empty and the middle one firing for it", got)
	}
}

func TestFireWaitsForTheCooldownAndForPatches(t *testing.T) {
	g := quietGame()
	g.Step(Input{Fire: true})
	g.Step(Input{Fire: true})
	if got := len(g.Patches()); got != 1 {
		t.Fatalf("two presses in a row launched %d patches, want 1", got)
	}
	for range Uplinks*PatchesPerUplink + 5 {
		fireAt(g, Cell{Col: 31, Row: 0})
	}
	if got := patchesLeft(g); got[0]+got[1]+got[2] != 0 {
		t.Fatalf("patches = %v, want all fired", got)
	}
	before := len(g.Patches()) + len(g.Bursts())
	g.Step(Input{Fire: true})
	if after := len(g.Patches()) + len(g.Bursts()); after > before {
		t.Fatalf("fired with no patches left")
	}
}

// TestPatchFliesFastAndBurstsAtTheAimedPoint pins the patch's speed: 36
// rows a second, 15 rows from the middle uplink in about 0.4 s.
func TestPatchFliesFastAndBurstsAtTheAimedPoint(t *testing.T) {
	g := quietGame()
	aim := Cell{Col: g.Sites()[4].Col, Row: testRows - 1 - 15}
	g.Step(Input{Aim: &aim, Fire: true})
	steps(g, 22, Input{})
	if len(g.Bursts()) != 0 || len(g.Patches()) != 1 {
		t.Fatalf("patch burst after 0.38 s, too soon")
	}
	steps(g, 3, Input{})
	bursts := g.Bursts()
	if len(bursts) != 1 || len(g.Patches()) != 0 {
		t.Fatalf("after 0.42 s: %d bursts and %d patches, want the patch burst", len(bursts), len(g.Patches()))
	}
	if bursts[0].Pos != at(aim.Col, aim.Row) {
		t.Fatalf("burst at %v, want the aimed cell's centre %v", bursts[0].Pos, at(aim.Col, aim.Row))
	}
}

func TestBurstGrowsToItsRadiusAndShrinksBackInAboutASecond(t *testing.T) {
	cases := []struct{ age, radius int }{
		{0, 0}, {BurstGrowTicks / 2, BurstRadius / 2}, {BurstGrowTicks, BurstRadius},
		{BurstGrowTicks + BurstShrinkTicks/2, BurstRadius / 2}, {BurstGrowTicks + BurstShrinkTicks, 0},
	}
	for _, c := range cases {
		if got := (Burst{Age: c.age}).Radius(); got != c.radius {
			t.Fatalf("radius at age %d = %d, want %d", c.age, got, c.radius)
		}
	}
	if total := time.Duration(BurstGrowTicks+BurstShrinkTicks) * TickPeriod; total < 900*time.Millisecond || total > 1200*time.Millisecond {
		t.Fatalf("a burst lasts %v, want about a second", total)
	}
	g := quietGame()
	fireAt(g, Cell{Col: 31, Row: 15})
	steps(g, BurstGrowTicks+BurstShrinkTicks, Input{})
	if len(g.Bursts()) != 0 {
		t.Fatalf("burst still there after it shrank back")
	}
}

// still is an exploit hanging at a cell, to be caught by a burst.
func still(col, row int) Exploit {
	p := at(col, row)
	return Exploit{Body: motion.Body{Pos: p}, From: motion.Vec{X: p.X}}
}

// falling is an exploit about to land on site i.
func falling(g *Game, i int) Exploit {
	p := motion.Vec{X: g.Sites()[i].Col*CellW + CellW/2, Y: (testRows-1)*CellH - 50}
	return Exploit{Body: motion.Body{Pos: p, Vel: motion.Vec{Y: 100}}, From: motion.Vec{X: p.X}, Target: i}
}

func TestAnExploitLandingDestroysItsServer(t *testing.T) {
	g := quietGame()
	g = quietGame(falling(g, 1), still(10, 2))
	g.Step(Input{})
	if s := g.Sites()[1]; s.Up {
		t.Fatalf("server %+v survived the hit", s)
	}
	if len(g.Exploits()) != 1 {
		t.Fatalf("the landed exploit must be gone, got %d exploits", len(g.Exploits()))
	}
	for i, s := range g.Sites() {
		if i != 1 && !s.Uplink && !s.Up {
			t.Fatalf("server %d went down too", i)
		}
	}
}

func TestAnExploitLandingOnAnUplinkEmptiesIt(t *testing.T) {
	g := quietGame()
	g = quietGame(falling(g, 0), still(10, 2))
	g.Step(Input{})
	if got := patchesLeft(g); got[0] != 0 || got[1] != PatchesPerUplink {
		t.Fatalf("patches = %v, want the left uplink emptied", got)
	}
}

// TestBurstsChainAndAreRoundOnScreen: an exploit caught in a burst bursts
// itself; bursts reach 3 cells across but not 3 rows down, the same
// distance on screen.
func TestBurstsChainAndAreRoundOnScreen(t *testing.T) {
	g := quietGame(still(20, 5), still(23, 5), still(26, 5), still(20, 8))
	fireAt(g, Cell{Col: 20, Row: 5})
	steps(g, 3*(BurstGrowTicks+BurstShrinkTicks), Input{})
	left := g.Exploits()
	if len(left) != 1 || left[0].Pos != at(20, 8) {
		t.Fatalf("exploits left = %+v, want only the one 3 rows below", left)
	}
}

func TestExploitsKeepTheirTrailsOrigin(t *testing.T) {
	e := Exploit{Body: motion.Body{Pos: at(10, 0), Vel: motion.Vec{X: 50, Y: 100}}, From: at(10, 0)}
	g := quietGame(e)
	steps(g, 10, Input{})
	got := g.Exploits()[0]
	if got.From != e.From || got.Pos != e.Pos.Add(motion.Vec{X: 500, Y: 1000}) {
		t.Fatalf("exploit = %+v, want moved 10 ticks along its velocity from the same origin", got)
	}
}

// zeroRand always returns 0: every exploit enters at the left edge and
// heads for the first site, the left uplink, so no server is ever hit.
type zeroRand struct{}

func (zeroRand) Intn(int) int { return 0 }

// cross is the cross product of a and b, zero when they are parallel.
func cross(a, b motion.Vec) int { return a.X*b.Y - a.Y*b.X }

func TestWaveExploitsEnterAtTheTopAndFallStraightAtASite(t *testing.T) {
	g := NewGame(Config{Cols: testCols, Rows: testRows, Rand: rand.New(rand.NewSource(7))})
	for tick := 0; len(g.Exploits()) == 0; tick++ {
		if tick > SpawnTicks(1) {
			t.Fatalf("no exploit entered within %d ticks", tick)
		}
		g.Step(Input{})
	}
	e := g.Exploits()[0]
	site := g.Sites()[e.Target]
	target := motion.Vec{X: site.Col*CellW + CellW/2, Y: (testRows - 1) * CellH}
	if e.From.Y != 0 || e.From.X < 0 || e.From.X >= testCols*CellW {
		t.Fatalf("exploit entered at %v, want on the top edge", e.From)
	}
	steps(g, 120, Input{})
	e = g.Exploits()[0]
	path, gone := sub(target, e.From), sub(e.Pos, e.From)
	if gone.Y <= 0 || abs(cross(path, gone)) > path.Len()*CellW/2 {
		t.Fatalf("exploit at %v strayed from the line %v→%v", e.Pos, e.From, target)
	}
}

// TestExploitsFallFasterEachWave pins the speeds: the first wave takes about
// six seconds to fall through the sky, later waves less, down to a floor.
func TestExploitsFallFasterEachWave(t *testing.T) {
	fall := time.Duration((testRows-1)*CellH/ExploitSpeed(1)) * TickPeriod
	if fall < 5*time.Second || fall > 7*time.Second {
		t.Fatalf("wave 1 falls in %v, want about 6 s", fall)
	}
	for w := 2; w <= 10; w++ {
		if ExploitSpeed(w) <= ExploitSpeed(w-1) {
			t.Fatalf("wave %d is not faster than wave %d", w, w-1)
		}
	}
	if fall := time.Duration((testRows-1)*CellH/ExploitSpeed(100)) * TickPeriod; fall < 2*time.Second {
		t.Fatalf("late waves fall in %v, want at least 2 s to react", fall)
	}
}

func TestAWaveSendsItsExploitsThenTheNextOneRefillsTheUplinks(t *testing.T) {
	g := NewGame(Config{Cols: testCols, Rows: testRows, Rand: zeroRand{}})
	fireAt(g, Cell{Col: 40, Row: 0})
	sent, before := 0, 0
	for tick := 0; g.Wave() == 1; tick++ {
		if tick > 60*60 {
			t.Fatalf("wave 1 never ended")
		}
		g.Step(Input{})
		if n := len(g.Exploits()); n > before {
			sent += n - before
		}
		before = len(g.Exploits())
	}
	if sent != ExploitsAtWave(1) {
		t.Fatalf("wave 1 sent %d exploits, want %d", sent, ExploitsAtWave(1))
	}
	if got := patchesLeft(g); got[0] != PatchesPerUplink || got[1] != PatchesPerUplink {
		t.Fatalf("patches at wave 2 = %v, want every uplink refilled", got)
	}
	if ExploitsAtWave(2) <= ExploitsAtWave(1) {
		t.Fatalf("wave 2 must send more exploits than wave 1")
	}
}

func TestWavesPauseBetweenThemWithNoFire(t *testing.T) {
	g := NewGame(Config{Cols: testCols, Rows: testRows, Rand: zeroRand{}, Exploits: []Exploit{}})
	g.Step(Input{})
	if !g.Between() {
		t.Fatalf("an empty wave must end")
	}
	g.Step(Input{Fire: true})
	if len(g.Patches()) != 0 {
		t.Fatalf("fired between waves")
	}
	steps(g, WaveDelay, Input{})
	if g.Between() || g.Wave() != 2 {
		t.Fatalf("wave %d between=%v after the pause, want wave 2 under way", g.Wave(), g.Between())
	}
}

func TestExploitsSplitOnlyFromTheThirdWave(t *testing.T) {
	for wave, splits := range map[int]bool{1: false, 2: false, SplitFromWave: true} {
		g := NewGame(Config{Cols: testCols, Rows: testRows, Rand: zeroRand{}})
		g.startWave(wave)
		steps(g, SpawnTicks(wave)+1, Input{})
		if e := g.Exploits(); len(e) == 0 || (e[0].SplitY > 0) != splits {
			t.Fatalf("wave %d: exploits %+v, want splitting %v", wave, e, splits)
		}
	}
}

func TestASplittingExploitBecomesSeveralFromThatPoint(t *testing.T) {
	e := Exploit{Body: motion.Body{Pos: at(30, 4), Vel: motion.Vec{Y: 200}}, From: at(30, 0), Target: 2, SplitY: at(30, 4).Y + 100}
	g := quietGame(e)
	g.Step(Input{})
	got := g.Exploits()
	if len(got) < 2 || len(got) > 3 {
		t.Fatalf("split into %d exploits, want 2 or 3", len(got))
	}
	for _, c := range got {
		if c.From != e.Pos.Add(e.Vel) || c.SplitY != 0 || c.Vel.Y <= 0 {
			t.Fatalf("child %+v must fall from the split point and not split again", c)
		}
	}
}

func TestNeutralisingAnExploitScoresWithTheWaveMultiplier(t *testing.T) {
	for wave, want := range map[int]int{1: 25, 2: 25, 3: 50, 5: 75, 11: 150, 30: 150} {
		g := quietGame(still(20, 5), still(0, 0))
		g.wave = wave
		fireAt(g, Cell{Col: 20, Row: 5})
		steps(g, BurstGrowTicks, Input{})
		if g.Score() != want {
			t.Fatalf("wave %d: score = %d, want %d", wave, g.Score(), want)
		}
	}
}

func TestClearingAWaveScoresItsSurvivingServersAndUnusedPatches(t *testing.T) {
	g := quietGame()
	g = quietGame(still(20, 5), falling(g, 1))
	fireAt(g, Cell{Col: 20, Row: 5})
	for !g.Between() {
		g.Step(Input{})
	}
	// 25 for the exploit, then 5 servers × 100 and 29 patches × 5.
	if want := 25 + 5*PointsServer + 29*PointsPatch; g.Score() != want || g.Bonus() != want-25 {
		t.Fatalf("score = %d, bonus = %d, want %d and %d", g.Score(), g.Bonus(), want, want-25)
	}
}

func TestEveryTenThousandPointsBanksAServerThatRebuildsNextWave(t *testing.T) {
	g := quietGame()
	g = quietGame(still(20, 5), falling(g, 1))
	g.score = BonusServerEvery - PointsExploit
	fireAt(g, Cell{Col: 20, Row: 5})
	steps(g, BurstGrowTicks, Input{})
	if g.Spares() != 1 || g.Sites()[1].Up {
		t.Fatalf("spares = %d, server 1 up = %v, want a spare banked for the lost server", g.Spares(), g.Sites()[1].Up)
	}
	for g.Wave() == 1 {
		g.Step(Input{})
	}
	if g.Spares() != 0 || !g.Sites()[1].Up {
		t.Fatalf("spares = %d, server 1 up = %v, want it rebuilt at the next wave", g.Spares(), g.Sites()[1].Up)
	}
}

// lastServerStanding is a game where every server but site 1 is down and
// an exploit is about to hit it.
func lastServerStanding() *Game {
	g := quietGame()
	g = quietGame(falling(g, 1), still(0, 0))
	for i := range g.sites {
		if !g.sites[i].Uplink && i != 1 {
			g.sites[i].Up = false
		}
	}
	return g
}

func TestTheGameEndsWhenEveryServerIsGone(t *testing.T) {
	g := lastServerStanding()
	g.Step(Input{})
	if !g.Over() {
		t.Fatalf("game not over with every server down")
	}
	before := g.Crosshair()
	g.Step(Input{MoveX: 1})
	if g.Crosshair() != before {
		t.Fatalf("a finished game must not advance")
	}
}

func TestABankedServerKeepsTheGameGoing(t *testing.T) {
	g := lastServerStanding()
	g.spares = 1
	g.Step(Input{})
	if g.Over() {
		t.Fatalf("game over with a spare server banked")
	}
}
