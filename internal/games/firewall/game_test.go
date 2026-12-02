package firewall

import (
	"math/rand"
	"slices"
	"testing"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

func pt(x, y int) grid.Point { return grid.Point{X: x, Y: y} }

// corridor is a straight path of 10 cells: the entry at (0,1), the server
// at (9,1), free rows above and below.
var corridor = []string{
	"..........",
	"E########S",
	"..........",
}

func newTestGame(m []string) *Game {
	return NewGame(Config{Map: m, Rand: rand.New(rand.NewSource(1))})
}

func steps(g *Game, n int, in Input) {
	for range n {
		g.Step(in)
	}
}

// build puts the cursor on p and builds d there, as a tap and a key would.
func build(g *Game, p grid.Point, d Defence) {
	g.Step(Input{Cursor: &p, Build: d})
}

func TestTheGameTicksSixtyTimesASecond(t *testing.T) {
	if TickPeriod != time.Second/60 {
		t.Fatalf("TickPeriod = %v, want 1/60 s", TickPeriod)
	}
}

func TestEveryMapHasOnePathFromAnEdgeEntryToTheServer(t *testing.T) {
	for i, m := range Maps {
		g := newTestGame(m)
		if g.Width() != 20 || g.Height() != 12 {
			t.Fatalf("map %d is %dx%d, want 20x12", i, g.Width(), g.Height())
		}
		path := g.Path()
		entry, server := path[0], path[len(path)-1]
		if g.Tile(entry) != Entry || g.Tile(server) != Server {
			t.Fatalf("map %d: path runs from %v to %v", i, entry, server)
		}
		if entry.X != 0 && entry.Y != 0 && entry.X != g.Width()-1 && entry.Y != g.Height()-1 {
			t.Fatalf("map %d: entry %v is not on an edge", i, entry)
		}
		cells := 0
		for y := range g.Height() {
			for x := range g.Width() {
				if g.Tile(pt(x, y)) != Free {
					cells++
				}
			}
		}
		if cells != len(path) {
			t.Fatalf("map %d: path has %d cells, the map %d", i, len(path), cells)
		}
		for j := 1; j < len(path); j++ {
			if d := abs(path[j].X-path[j-1].X) + abs(path[j].Y-path[j-1].Y); d != 1 {
				t.Fatalf("map %d: step %d jumps from %v to %v", i, j, path[j-1], path[j])
			}
		}
	}
}

func TestEachMapHasItsOwnPath(t *testing.T) {
	if len(Maps) < 3 {
		t.Fatalf("%d maps, want at least 3", len(Maps))
	}
	for i := range Maps {
		for j := range i {
			if slices.Equal(newTestGame(Maps[i]).Path(), newTestGame(Maps[j]).Path()) {
				t.Fatalf("maps %d and %d share a path", j, i)
			}
		}
	}
}

func TestTheRunStartsWithFullIntegrityThirtyCreditsAndTenSecondsToBuild(t *testing.T) {
	g := newTestGame(corridor)
	if g.Integrity() != 20 || g.Credits() != 30 || g.Wave() != 0 || g.NextWaveIn() != 600 {
		t.Fatalf("start: integrity %d credits %d wave %d next %d", g.Integrity(), g.Credits(), g.Wave(), g.NextWaveIn())
	}
	steps(g, 599, Input{})
	if g.Wave() != 0 || len(g.Packets()) != 0 {
		t.Fatalf("after 599 ticks wave %d with %d packets, want none yet", g.Wave(), len(g.Packets()))
	}
	g.Step(Input{})
	if g.Wave() != 1 || len(g.Packets()) != 1 || g.Packets()[0].Cell != pt(0, 1) {
		t.Fatalf("after 600 ticks wave %d packets %+v, want wave 1 with one at the entry", g.Wave(), g.Packets())
	}
}

func TestAWaveSendsItsPacketsTwoThirdsOfASecondApartThenTheNextComesTenSecondsLater(t *testing.T) {
	g := newTestGame(corridor)
	g.Step(Input{Call: true})
	if g.Left() != 5 {
		t.Fatalf("wave 1: %d left to send after the first, want 5 (6 in all)", g.Left())
	}
	steps(g, 39, Input{})
	if g.Left() != 5 {
		t.Fatalf("second packet sent after %d ticks, want 40", 39)
	}
	g.Step(Input{})
	if g.Left() != 4 {
		t.Fatalf("after 40 ticks %d left, want 4", g.Left())
	}
	steps(g, 4*40, Input{})
	if g.Left() != 0 || g.NextWaveIn() != 600 {
		t.Fatalf("all sent: %d left, next in %d, want 0 and 600", g.Left(), g.NextWaveIn())
	}
}

func TestEachWaveStartPaysABonusAndCallingItEarlyPaysTheSecondsLeft(t *testing.T) {
	g := newTestGame(corridor)
	steps(g, 60, Input{}) // 540 ticks left: 9 seconds
	g.Step(Input{Call: true})
	if g.Wave() != 1 || g.Credits() != 30+6+9 {
		t.Fatalf("called with 9 s left: wave %d credits %d, want 1 and 30+6+9", g.Wave(), g.Credits())
	}
	g.Step(Input{Call: true}) // still sending: ignored
	if g.Wave() != 1 {
		t.Fatalf("a call while sending started wave %d", g.Wave())
	}
}

func TestPacketStatsGrowWithTheWave(t *testing.T) {
	for _, c := range []struct {
		kind      Kind
		wave      int
		hp, speed int
	}{
		{Probe, 1, 4, 30}, {Fast, 1, 2, 50}, {Tough, 1, 14, 18},
		{Probe, 2, 6, 30}, {Probe, 6, 15, 33}, {Tough, 11, 193, 22},
	} {
		if s := PacketStats(c.kind, c.wave); s.HP != c.hp || s.Speed != c.speed {
			t.Errorf("%v on wave %d = %+v, want hp %d speed %d", c.kind, c.wave, s, c.hp, c.speed)
		}
	}
}

func TestWavesGrowAndAddFastThenToughPackets(t *testing.T) {
	// kinds counts what wave sends, calling every wave as soon as it can.
	kinds := func(wave int) map[Kind]int {
		g := newTestGame(corridor)
		g.integrity = 1 << 20 // let every packet through
		count := map[Kind]int{}
		for g.Wave() <= wave {
			before := [2]int{g.Wave(), g.Left()}
			g.Step(Input{Call: true})
			if g.Wave() == wave && [2]int{g.Wave(), g.Left()} != before {
				ps := g.Packets()
				count[ps[len(ps)-1].Kind]++ // the newest is last
			}
		}
		return count
	}
	for _, c := range []struct {
		wave        int
		fast, tough bool
	}{{1, false, false}, {2, false, false}, {3, true, false}, {5, true, true}} {
		k := kinds(c.wave)
		if n := k[Probe] + k[Fast] + k[Tough]; n != 4+2*c.wave {
			t.Fatalf("wave %d sends %d packets, want %d", c.wave, n, 4+2*c.wave)
		}
		if (k[Fast] > 0) != c.fast || (k[Tough] > 0) != c.tough {
			t.Fatalf("wave %d kinds %v, want fast %v tough %v", c.wave, k, c.fast, c.tough)
		}
	}
}

func TestAProbeWalksOneAndAHalfCellsInFiftyTicks(t *testing.T) {
	g := newTestGame(corridor)
	g.Step(Input{Call: true})
	steps(g, 99, Input{}) // 100 ticks of 30: 3000, three cells
	if c := g.Packets()[0].Cell; c != pt(2, 1) {
		t.Fatalf("after 99 more ticks the probe is at %v, want (2,1)", c)
	}
	g.Step(Input{})
	if c := g.Packets()[0].Cell; c != pt(3, 1) {
		t.Fatalf("after 100 ticks the probe is at %v, want (3,1)", c)
	}
}

func TestALeakedPacketCostsIntegrityAndZeroEndsTheRun(t *testing.T) {
	g := newTestGame(corridor)
	g.Step(Input{Call: true})
	steps(g, 299, Input{}) // 9 cells at 30/tick: 300 ticks
	if g.Integrity() != 20 {
		t.Fatalf("integrity %d before the probe reached the server", g.Integrity())
	}
	g.Step(Input{})
	if g.Integrity() != 19 {
		t.Fatalf("integrity %d, want 19 once the probe reached the server", g.Integrity())
	}
	g.integrity = 1
	for i := 0; i < 600 && !g.Over(); i++ {
		g.Step(Input{})
	}
	if !g.Over() || g.Integrity() != 0 {
		t.Fatalf("over %v integrity %d, want the run over at 0", g.Over(), g.Integrity())
	}
}

func TestDefencesAreBuiltOnFreeCellsForTheirCost(t *testing.T) {
	g := newTestGame(corridor)
	build(g, pt(2, 0), Filter)
	if tw, ok := g.Tower(pt(2, 0)); !ok || tw.Defence != Filter || g.Credits() != 20 {
		t.Fatalf("filter: %+v %v credits %d, want built for 10", tw, ok, g.Credits())
	}
	build(g, pt(2, 0), Throttle) // taken
	build(g, pt(3, 1), Throttle) // on the path
	if _, ok := g.Tower(pt(3, 1)); ok || g.Credits() != 20 {
		t.Fatalf("built on a taken cell or the path: credits %d", g.Credits())
	}
	build(g, pt(3, 0), Throttle)
	if g.Credits() != 0 {
		t.Fatalf("throttle: credits %d, want 20 spent", g.Credits())
	}
	build(g, pt(4, 0), Filter) // cannot afford it
	if _, ok := g.Tower(pt(4, 0)); ok {
		t.Fatal("built without the credits")
	}
	g.credits = 30
	build(g, pt(4, 2), Scanner)
	if g.Credits() != 0 {
		t.Fatalf("scanner: credits %d, want 30 spent", g.Credits())
	}
}

func TestSellingRefundsHalfTheCost(t *testing.T) {
	g := newTestGame(corridor)
	g.credits = 100
	build(g, pt(2, 0), Scanner)
	g.Step(Input{Sell: true})
	if _, ok := g.Tower(pt(2, 0)); ok || g.Credits() != 100-30+15 {
		t.Fatalf("sold: credits %d, want 85", g.Credits())
	}
	g.Step(Input{Sell: true}) // nothing left to sell
	if g.Credits() != 85 {
		t.Fatalf("selling an empty cell paid: credits %d", g.Credits())
	}
}

func TestAFilterHitsTheLeadingPacketInRangeOnceEveryQuarterSecond(t *testing.T) {
	g := newTestGame(corridor)
	g.Step(Input{Call: true})
	steps(g, 40, Input{}) // a second probe is out
	build(g, pt(1, 0), Filter)
	ps := g.Packets()
	if len(ps) != 2 || ps[0].HP != 3 || ps[1].HP != 4 {
		t.Fatalf("first shot: %+v, want the leading probe hit for 1", ps)
	}
	steps(g, 14, Input{})
	if ps = g.Packets(); ps[0].HP != 3 {
		t.Fatalf("shot again after %d ticks", 14)
	}
	g.Step(Input{})
	if ps = g.Packets(); ps[0].HP != 2 || ps[1].HP != 4 {
		t.Fatalf("after 15 ticks: %+v, want the leader hit again", ps)
	}
}

func TestAFilterAimsAtAPacketThatOvertookTheOthers(t *testing.T) {
	g := newTestGame(corridor)
	g.Step(Input{Call: true})
	steps(g, 40, Input{})
	g.packets[1].speed = 300 // the second, as quick as a fast one, overtakes
	steps(g, 5, Input{})
	build(g, pt(2, 0), Filter)
	if ps := g.Packets(); ps[0].HP != 4 || ps[1].HP != 3 {
		t.Fatalf("%+v, want the packet furthest along hit", ps)
	}
}

func TestAFilterReachesTwoCellsAcrossAndOneDiagonal(t *testing.T) {
	g := newTestGame(corridor)
	g.credits = 100
	g.Step(Input{Call: true})
	build(g, pt(3, 0), Filter) // (0,1) is 3 across and 1 down: out of range
	if g.Packets()[0].HP != 4 {
		t.Fatal("hit a packet out of range")
	}
	g.Step(Input{Sell: true})
	build(g, pt(2, 0), Filter) // 2 across, 1 down: in range
	if g.Packets()[0].HP != 3 {
		t.Fatal("missed a packet in range")
	}
}

func TestAScannerHitsEveryPacketInRangeForThreeOnceASecond(t *testing.T) {
	g := newTestGame(corridor)
	g.credits = 100
	g.Step(Input{Call: true})
	steps(g, 40, Input{})
	build(g, pt(1, 2), Scanner)
	ps := g.Packets()
	if len(ps) != 2 || ps[0].HP != 1 || ps[1].HP != 1 {
		t.Fatalf("scan: %+v, want both probes hit for 3", ps)
	}
	steps(g, 59, Input{})
	if ps = g.Packets(); len(ps) != 3 || ps[0].HP != 1 {
		t.Fatalf("scanned again within a second: %+v", ps)
	}
	g.Step(Input{})
	if ps = g.Packets(); len(ps) != 1 || ps[0].HP != 1 {
		t.Fatalf("after 60 ticks: %+v, want the two stopped and the third hit", ps)
	}
}

func TestAThrottleHalvesTheSpeedOfPacketsBesideIt(t *testing.T) {
	g := newTestGame(corridor)
	build(g, pt(1, 0), Throttle)
	g.Step(Input{Call: true})
	// (0,1), (1,1) and (2,1) are beside the throttle at (1,0): 15 a tick.
	steps(g, 133, Input{})
	if c := g.Packets()[0].Cell; c != pt(1, 1) {
		t.Fatalf("throttled probe at %v after 134 ticks, want (1,1)", c)
	}
	g.Step(Input{})
	if c := g.Packets()[0].Cell; c != pt(2, 1) {
		t.Fatalf("throttled probe at %v after 135 ticks, want (2,1)", c)
	}
}

func TestAStoppedPacketPaysCreditsAndScore(t *testing.T) {
	g := newTestGame(corridor)
	g.credits = 100
	g.Step(Input{Call: true})
	credits, score := g.Credits(), g.Score()
	build(g, pt(1, 2), Scanner)
	steps(g, 60, Input{})
	if len(g.Packets()) != 1 {
		t.Fatalf("packets %+v, want the first stopped", g.Packets())
	}
	if g.Credits() != credits-30+2 || g.Score() != score+10 {
		t.Fatalf("credits %d score %d, want %d and %d", g.Credits(), g.Score(), credits-30+2, score+10)
	}
}

func TestTheCursorMovesWithTheArrowsAndJumpsToATap(t *testing.T) {
	g := newTestGame(corridor)
	if g.Cursor() != pt(5, 1) {
		t.Fatalf("cursor starts at %v, want the middle (5,1)", g.Cursor())
	}
	g.Step(Input{Move: pt(1, 0)})
	if g.Cursor() != pt(6, 1) {
		t.Fatalf("right: cursor %v, want (6,1)", g.Cursor())
	}
	p := pt(0, 2)
	g.Step(Input{Cursor: &p})
	g.Step(Input{Move: pt(-1, 1)})
	if g.Cursor() != pt(0, 2) {
		t.Fatalf("cursor %v left the map", g.Cursor())
	}
}

func TestAFinishedRunDoesNotAdvance(t *testing.T) {
	g := newTestGame(corridor)
	g.integrity, g.over = 0, true
	g.Step(Input{Call: true})
	if g.Wave() != 0 {
		t.Fatal("a finished run started a wave")
	}
}

func abs(n int) int { return max(n, -n) }
