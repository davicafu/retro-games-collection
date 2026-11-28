package fork

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

func pt(x, y int) grid.Point { return grid.Point{X: x, Y: y} }

func TestArenaHasABorderPillarsAndAClearStartCorner(t *testing.T) {
	for seed := int64(1); seed <= 20; seed++ {
		t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
			g := NewGame(Config{Rand: rand.New(rand.NewSource(seed))})
			if g.Width()%2 == 0 || g.Height()%2 == 0 {
				t.Fatalf("arena is %dx%d, want odd sides", g.Width(), g.Height())
			}
			blocks, exits := 0, 0
			for y := 0; y < g.Height(); y++ {
				for x := 0; x < g.Width(); x++ {
					p := pt(x, y)
					border := x == 0 || y == 0 || x == g.Width()-1 || y == g.Height()-1
					switch tile := g.Tile(p); {
					case border || x%2 == 0 && y%2 == 0:
						if tile != TilePillar {
							t.Fatalf("%v = %v, want a pillar", p, tile)
						}
					case tile == TilePillar:
						t.Fatalf("%v is a pillar off the pillar grid", p)
					case tile == TileBlock:
						blocks++
					}
				}
			}
			for _, p := range []grid.Point{pt(1, 1), pt(2, 1), pt(1, 2)} {
				if g.Tile(p) != TileFloor {
					t.Fatalf("start cell %v is not clear", p)
				}
			}
			if g.Player() != pt(1, 1) {
				t.Fatalf("player at %v, want the start corner", g.Player())
			}
			if blocks < 50 {
				t.Fatalf("%d blocks, want the arena filled with them", blocks)
			}
			// The exit hides under a block, never on the open floor.
			for y := 0; y < g.Height(); y++ {
				for x := 0; x < g.Width(); x++ {
					if g.cells[y][x].item == ItemExit {
						exits++
						if g.Tile(pt(x, y)) != TileBlock || g.Item(pt(x, y)) != ItemNone {
							t.Fatalf("exit at %v is not hidden under a block", pt(x, y))
						}
					}
				}
			}
			if exits != 1 {
				t.Fatalf("%d exits, want 1", exits)
			}
			for _, d := range g.Daemons() {
				if g.Tile(d.Cell) != TileFloor || manhattan(d.Cell, g.Player()) < DaemonMinDistance {
					t.Fatalf("daemon at %v is not on free floor far from the start", d.Cell)
				}
			}
		})
	}
}

// newTestGame builds a game on a hand-drawn arena: '#' pillar, '=' block,
// 'b'/'r'/'x' a block hiding +bomb/+range/the exit, 'B'/'R'/'E' the same
// lying on the floor, 'P' the player, 'w' a wanderer, 'c' a chaser.
func newTestGame(rows ...string) *Game {
	g := NewGame(Config{Rand: &scriptedRand{}})
	g.cells = make([][]cell, len(rows))
	g.daemons = nil
	for y, row := range rows {
		g.cells[y] = make([]cell, len(row))
		for x, r := range row {
			c := &g.cells[y][x]
			switch r {
			case '#':
				c.tile = TilePillar
			case '=', 'b', 'r', 'x':
				c.tile = TileBlock
			case 'P':
				g.start = pt(x, y)
			case 'w', 'c':
				kind := KindWanderer
				if r == 'c' {
					kind = KindChaser
				}
				g.daemons = append(g.daemons, Daemon{Kind: kind, Cell: pt(x, y), home: pt(x, y)})
			}
			switch r {
			case 'b', 'B':
				c.item = ItemBomb
			case 'r', 'R':
				c.item = ItemRange
			case 'x', 'E':
				c.item = ItemExit
			}
		}
	}
	g.player = g.start
	g.started = true // already playing, unless a test says otherwise
	return g
}

// scriptedRand returns its values in turn (0 when empty).
type scriptedRand struct{ values []int }

func (r *scriptedRand) Intn(n int) int {
	if len(r.values) == 0 {
		return 0
	}
	v := r.values[0]
	r.values = r.values[1:]
	return v % n
}

func steps(g *Game, in Input, n int) {
	for i := 0; i < n; i++ {
		g.Step(in)
	}
}

var corridor = []string{
	"###########",
	"#P........#",
	"#.#.#.#.#.#",
	"###########",
}

func TestATapMovesOneCell(t *testing.T) {
	g := newTestGame(corridor...)
	g.Step(Input{Dir: Right})
	steps(g, Input{}, 60)
	if got := g.Player(); got != pt(2, 1) {
		t.Fatalf("player at %v after a tap, want one cell right (2,1)", got)
	}
}

func TestHoldingADirectionWalksSixCellsASecond(t *testing.T) {
	g := newTestGame(corridor...)
	steps(g, Input{Dir: Right}, 60)
	if got := g.Player(); got != pt(7, 1) {
		t.Fatalf("player at %v after 1 s held, want 6 cells right (7,1)", got)
	}
}

func TestPlayerCannotWalkThroughPillarsOrBlocks(t *testing.T) {
	g := newTestGame(
		"#####",
		"#P=.#",
		"#.#.#",
		"#####",
	)
	steps(g, Input{Dir: Right}, 30)
	steps(g, Input{Dir: Up}, 30)
	if got := g.Player(); got != pt(1, 1) {
		t.Fatalf("player at %v, want it stopped by the block and the border", got)
	}
	steps(g, Input{Dir: Down}, 30)
	steps(g, Input{Dir: Right}, 30)
	if got := g.Player(); got != pt(1, 2) {
		t.Fatalf("player at %v, want it stopped by the pillar at (2,2)", got)
	}
}

// walk holds dir until the player has moved n cells, releasing on the tick
// it arrives so the glide stops there, and returns the ticks it took.
func walk(t *testing.T, g *Game, dir grid.Point, n int) (ticks int) {
	t.Helper()
	want := g.Player()
	for i := 0; i < n; i++ {
		want = want.Add(dir)
	}
	for ; g.Player() != want; ticks++ {
		if ticks > 60*n {
			t.Fatalf("player stuck at %v on its way to %v", g.Player(), want)
		}
		g.Step(Input{Dir: dir})
	}
	return ticks
}

// fireRow returns which cells of row y burn, as a string of '*' and '.'.
func fireRow(g *Game, y int) string {
	var s []byte
	for x := 0; x < g.Width(); x++ {
		if g.Fire(pt(x, y)) {
			s = append(s, '*')
		} else {
			s = append(s, '.')
		}
	}
	return string(s)
}

func fireColumn(g *Game, x int) string {
	var s []byte
	for y := 0; y < g.Height(); y++ {
		if g.Fire(pt(x, y)) {
			s = append(s, '*')
		} else {
			s = append(s, '.')
		}
	}
	return string(s)
}

var open = []string{
	"###########",
	"#.........#",
	"#.#.#.#.#.#",
	"#.........#",
	"#.#.#.#.#.#",
	"#....P....#",
	"#.#.#.#.#.#",
	"#.........#",
	"#.#.#.#.#.#",
	"#.........#",
	"###########",
}

func TestABombExplodesAfterItsFuseInACrossOfItsRange(t *testing.T) {
	g := newTestGame(open...)
	g.Step(Input{Bomb: true})
	if bombs := g.Bombs(); len(bombs) != 1 || bombs[0].Cell != pt(5, 5) {
		t.Fatalf("bombs = %v, want one on the player's cell (5,5)", bombs)
	}
	// Out of the cross: two cells right, one down.
	ticks := 1 + walk(t, g, Right, 2) + walk(t, g, Down, 1)
	for ; !g.Fire(pt(5, 5)) && ticks < 1000; ticks++ {
		g.Step(Input{})
	}
	if ticks != FuseTicks+1 {
		t.Fatalf("exploded on tick %d after the drop, want the fuse's %d (2.5 s)", ticks-1, FuseTicks)
	}
	if got := fireRow(g, 5); got != "...*****..." {
		t.Fatalf("row 5 burns %q, want 2 cells each side", got)
	}
	if got := fireColumn(g, 5); got != "...*****..." {
		t.Fatalf("column 5 burns %q, want 2 cells each side", got)
	}
	steps(g, Input{}, BlastTicks-1)
	if !g.Fire(pt(5, 5)) {
		t.Fatalf("blast gone before %d ticks", BlastTicks)
	}
	g.Step(Input{})
	if g.Fire(pt(5, 5)) {
		t.Fatalf("blast still burning after %d ticks (0.5 s)", BlastTicks)
	}
}

func TestABlastStopsAtPillarsAndBreaksOnlyTheFirstBlock(t *testing.T) {
	g := newTestGame(
		"#########",
		"#.......#",
		"#.#.#.#.#",
		"#P==....#",
		"#########",
	)
	g.bombs = []Bomb{{Cell: pt(1, 3), Fuse: 1, Range: 2}}
	g.player = pt(5, 1)
	g.Step(Input{})
	if g.Tile(pt(2, 3)) != TileFloor || g.Tile(pt(3, 3)) != TileBlock {
		t.Fatalf("tiles = %v %v, want the first block broken and the second kept", g.Tile(pt(2, 3)), g.Tile(pt(3, 3)))
	}
	if got := fireRow(g, 3); got != ".**......" {
		t.Fatalf("row 3 burns %q, want the blast stopped at the broken block", got)
	}
	// Up: (1,2) is open, (1,1) too; the border stops it.
	if got := fireColumn(g, 1); got != ".***." {
		t.Fatalf("column 1 burns %q", got)
	}
}

func TestABlastSetsOffTheBombsItReaches(t *testing.T) {
	g := newTestGame(open...)
	g.player = pt(1, 1)
	g.bombs = []Bomb{{Cell: pt(5, 5), Fuse: 1, Range: 2}, {Cell: pt(7, 5), Fuse: FuseTicks, Range: 2}}
	g.Step(Input{})
	if len(g.Bombs()) != 0 {
		t.Fatalf("bombs left: %v, want the second set off by the first", g.Bombs())
	}
	if got := fireRow(g, 5); got != "...*******." {
		t.Fatalf("row 5 burns %q, want both crosses", got)
	}
}

func TestABlastKillsTheDaemonsItTouches(t *testing.T) {
	g := newTestGame(open...)
	g.player = pt(1, 1)
	g.daemons = []Daemon{{Cell: pt(5, 3)}, {Cell: pt(9, 9)}}
	g.bombs = []Bomb{{Cell: pt(5, 5), Fuse: 1, Range: 2}}
	g.Step(Input{})
	if ds := g.Daemons(); len(ds) != 1 || ds[0].Cell != pt(9, 9) {
		t.Fatalf("daemons = %v, want only the one out of the blast", ds)
	}
}

func TestThePlayerStartsWithOneBombAndCannotWalkBackOntoIt(t *testing.T) {
	g := newTestGame(corridor...)
	g.Step(Input{Bomb: true})
	walk(t, g, Right, 1)
	g.Step(Input{Bomb: true})
	if len(g.Bombs()) != 1 {
		t.Fatalf("%d bombs, want only 1 at a time", len(g.Bombs()))
	}
	steps(g, Input{Dir: Left}, 30)
	if got := g.Player(); got != pt(2, 1) {
		t.Fatalf("player at %v, want it stopped by its bomb at (1,1)", got)
	}
}

func TestAWandererWalksTwoCellsASecondAndTurnsBackWhenBlocked(t *testing.T) {
	g := newTestGame(
		"#######",
		"#P#w..#",
		"#######",
	)
	g.daemons[0].Dir = Right
	g.Step(Input{Bomb: true}) // the first input starts the round
	steps(g, Input{}, levelOf(1).DaemonTicks*2-1)
	if got := g.Daemons()[0].Cell; got != pt(5, 1) {
		t.Fatalf("wanderer at %v after 1 s, want 2 cells right (5,1)", got)
	}
	steps(g, Input{}, levelOf(1).DaemonTicks)
	if d := g.Daemons()[0]; d.Cell != pt(4, 1) || d.Dir != Left {
		t.Fatalf("wanderer = %+v, want it turned back from the wall", d)
	}
}

func TestAWandererPicksAtRandomAtAJunction(t *testing.T) {
	g := newTestGame(
		"#######",
		"#P#.###",
		"###w..#",
		"###.###",
		"#######",
	)
	g.daemons[0].Dir = Down // arriving from above: down and right are open
	// The choices are, in order, down and right (back up is left out).
	g.rng = &scriptedRand{values: []int{1}}
	g.Step(Input{Bomb: true})
	steps(g, Input{}, levelOf(1).DaemonTicks-1)
	if d := g.Daemons()[0]; d.Cell != pt(4, 2) || d.Dir != Right {
		t.Fatalf("wanderer = %+v, want the second choice: right", d)
	}
}

func TestABombBlocksDaemons(t *testing.T) {
	g := newTestGame(
		"#######",
		"#P..w.#",
		"#######",
	)
	g.daemons[0].Dir = Left
	g.bombs = []Bomb{{Cell: pt(3, 1), Fuse: FuseTicks, Range: 1}}
	g.Step(Input{Dir: Left})
	steps(g, Input{}, levelOf(1).DaemonTicks-1)
	if d := g.Daemons()[0]; d.Cell != pt(5, 1) {
		t.Fatalf("wanderer at %v, want it turned away from the bomb to (5,1)", d.Cell)
	}
}

func TestAChaserRunsAtThePlayerItSeesInALine(t *testing.T) {
	g := newTestGame(
		"#######",
		"#.....#",
		"#.###.#",
		"#c...P#",
		"#######",
	)
	g.daemons[0].Dir = Up     // a wanderer would keep going up
	g.Step(Input{Dir: Right}) // starts the round; the player stays against the wall
	steps(g, Input{}, levelOf(1).DaemonTicks-1)
	if d := g.Daemons()[0]; d.Cell != pt(2, 3) {
		t.Fatalf("chaser at %v, want it running right at the player", d.Cell)
	}
}

func TestAChaserDoesNotSeeThroughBlocks(t *testing.T) {
	g := newTestGame(
		"#######",
		"#.....#",
		"#.###.#",
		"#c.=.P#",
		"#######",
	)
	g.daemons[0].Dir = Up
	g.Step(Input{Dir: Right}) // starts the round; the player stays against the wall
	steps(g, Input{}, levelOf(1).DaemonTicks-1)
	if d := g.Daemons()[0]; d.Cell != pt(1, 2) {
		t.Fatalf("chaser at %v, want it wandering on up to (1,2)", d.Cell)
	}
}

func TestLaterLevelsBringMoreFasterDaemonsAndChasers(t *testing.T) {
	kinds := func(level int) (wanderers, chasers int) {
		g := NewGame(Config{Rand: rand.New(rand.NewSource(1))})
		g.level = level
		g.loadLevel()
		for _, d := range g.Daemons() {
			if d.Kind == KindChaser {
				chasers++
			} else {
				wanderers++
			}
		}
		return
	}
	w1, c1 := kinds(1)
	w3, c3 := kinds(3)
	if c1 != 0 || c3 == 0 || w3+c3 <= w1+c1 {
		t.Fatalf("level 1: %d+%d daemons, level 3: %d+%d; want more on 3, chasers only there", w1, c1, w3, c3)
	}
	if levelOf(3).DaemonTicks >= levelOf(1).DaemonTicks {
		t.Fatalf("daemons take %d ticks a cell on level 3, %d on 1; want them faster", levelOf(3).DaemonTicks, levelOf(1).DaemonTicks)
	}
}

func TestEachArenaHidesItsPowerUpsUnderBlocks(t *testing.T) {
	g := NewGame(Config{Rand: rand.New(rand.NewSource(7))})
	hidden := 0
	for y := range g.cells {
		for x, c := range g.cells[y] {
			if c.item == ItemBomb || c.item == ItemRange {
				hidden++
				if c.tile != TileBlock {
					t.Fatalf("power-up at %v is not under a block", pt(x, y))
				}
			}
		}
	}
	if hidden != PowerUpsPerLevel {
		t.Fatalf("%d power-ups, want %d", hidden, PowerUpsPerLevel)
	}
}

func TestABrokenBlockShowsItsPowerUpAndThePlayerCollectsIt(t *testing.T) {
	g := newTestGame(
		"#######",
		"#Pb.r.#",
		"#######",
	)
	g.bombs = []Bomb{{Cell: pt(1, 1), Fuse: 1, Range: 1}}
	g.player = pt(3, 1)
	g.Step(Input{})
	if g.Item(pt(2, 1)) != ItemBomb {
		t.Fatalf("item at (2,1) = %v, want the +bomb the block hid", g.Item(pt(2, 1)))
	}
	if g.Item(pt(4, 1)) != ItemNone {
		t.Fatalf("the +range under the unbroken block shows")
	}
	steps(g, Input{}, BlastTicks)
	walk(t, g, Left, 1)
	if g.Item(pt(2, 1)) != ItemNone || g.Capacity() != StartBombs+1 {
		t.Fatalf("item %v, capacity %d: want the +bomb collected", g.Item(pt(2, 1)), g.Capacity())
	}
	g.Step(Input{Bomb: true})
	walk(t, g, Left, 1)
	g.Step(Input{Bomb: true})
	if len(g.Bombs()) != 2 {
		t.Fatalf("%d bombs ticking, want 2 with the +bomb", len(g.Bombs()))
	}
}

func TestARangePowerUpLengthensTheNextBlast(t *testing.T) {
	g := newTestGame(
		"#######",
		"#P.R..#",
		"#######",
	)
	walk(t, g, Right, 2)
	if g.Range() != StartRange+1 {
		t.Fatalf("range %d, want %d", g.Range(), StartRange+1)
	}
	g.Step(Input{Bomb: true})
	if b := g.Bombs()[0]; b.Range != StartRange+1 {
		t.Fatalf("bomb range %d, want %d", b.Range, StartRange+1)
	}
}

func TestABlastDestroysAPowerUpOnTheFloor(t *testing.T) {
	g := newTestGame(
		"#######",
		"#P.R..#",
		"#######",
	)
	g.bombs = []Bomb{{Cell: pt(2, 1), Fuse: 1, Range: 2}}
	g.player = pt(1, 1)
	g.Step(Input{})
	if g.Item(pt(3, 1)) != ItemNone {
		t.Fatalf("power-up survived the blast")
	}
}

func TestNothingMovesBeforeThePlayersFirstInput(t *testing.T) {
	g := newTestGame(
		"#######",
		"#P..w.#",
		"#######",
	)
	g.started = false // a fresh life
	steps(g, Input{}, 120)
	if g.Started() || g.Daemons()[0].Cell != pt(4, 1) {
		t.Fatalf("started %v, daemon at %v: want everyone waiting", g.Started(), g.Daemons()[0].Cell)
	}
	g.Step(Input{Bomb: true})
	if !g.Started() {
		t.Fatalf("a bomb press must start the round")
	}
}

func TestTouchingADaemonCostsALifeAndRestartsThePositionsKeepingBrokenBlocks(t *testing.T) {
	g := newTestGame(
		"#########",
		"#P...w..#",
		"#.#.#.#.#",
		"#=......#",
		"#########",
	)
	g.cells[3][1].tile = TileFloor // a block broken earlier
	g.daemons[0].Dir = Left
	g.bombs = []Bomb{{Cell: pt(7, 3), Fuse: FuseTicks, Range: 1}}
	walk(t, g, Right, 2)
	for i := 0; i < 200 && g.Lives() == StartLives; i++ {
		g.Step(Input{})
	}
	if g.Lives() != StartLives-1 {
		t.Fatalf("lives %d, want one lost to the daemon", g.Lives())
	}
	if g.Player() != pt(1, 1) || g.Daemons()[0].Cell != pt(5, 1) || len(g.Bombs()) != 0 || g.Started() {
		t.Fatalf("player %v, daemon %v, bombs %v, started %v: want everyone back home, waiting",
			g.Player(), g.Daemons()[0].Cell, g.Bombs(), g.Started())
	}
	if g.Tile(pt(1, 3)) != TileFloor {
		t.Fatalf("broken block came back")
	}
}

func TestPassingThroughADaemonCostsALife(t *testing.T) {
	g := newTestGame(
		"######",
		"#P.w.#",
		"######",
	)
	g.daemons[0].Dir = Left
	g.daemons[0].wait = levelOf(1).DaemonTicks - 1 // steps left on the next tick
	g.player = pt(2, 1)
	g.Step(Input{Dir: Right}) // both swap cells on the same tick
	if g.Lives() != StartLives-1 {
		t.Fatalf("lives %d, want one lost as they cross", g.Lives())
	}
}

func TestABlastKillsThePlayerAndTheLastLifeEndsTheRound(t *testing.T) {
	g := newTestGame(corridor...)
	g.lives = 1
	g.Step(Input{Bomb: true})
	steps(g, Input{}, FuseTicks)
	if !g.Over() || g.Lives() != 0 {
		t.Fatalf("over %v, lives %d: want the round lost", g.Over(), g.Lives())
	}
}

func TestTheExitOpensOnlyOnceEveryDaemonIsGone(t *testing.T) {
	g := newTestGame(
		"#########",
		"#P.E....#",
		"#.#.#.#.#",
		"#......w#",
		"#########",
	)
	walk(t, g, Right, 2)
	if g.Level() != 1 || g.ExitOpen() {
		t.Fatalf("level %d, exit open %v: want it shut while a daemon lives", g.Level(), g.ExitOpen())
	}
	walk(t, g, Left, 1)
	g.daemons = nil
	if !g.ExitOpen() {
		t.Fatalf("exit shut with no daemons left")
	}
	steps(g, Input{Dir: Right}, 1) // onto the exit: the next level starts at once
	if g.Level() != 2 || g.Score() != LevelBonus {
		t.Fatalf("level %d, score %d: want level 2 and the %d bonus", g.Level(), g.Score(), LevelBonus)
	}
	if g.Width() != Width || g.Player() != pt(1, 1) {
		t.Fatalf("want a fresh arena with the player at the start")
	}
}

func TestBlocksScoreTenAndDaemonsInOneChainDoubleTheirPoints(t *testing.T) {
	g := newTestGame(
		"#########",
		"#.......#",
		"#.#.#.#.#",
		"#ww...w=#",
		"#########",
	)
	g.player = pt(1, 1)
	g.bombs = []Bomb{{Cell: pt(3, 3), Fuse: 1, Range: 2}, {Cell: pt(5, 3), Fuse: FuseTicks, Range: 2}}
	g.Step(Input{Dir: Right})
	// One chain: the second bomb's blast reaches the third daemon and the block.
	if want := PointsDaemon + 2*PointsDaemon + 4*PointsDaemon + PointsBlock; g.Score() != want {
		t.Fatalf("score %d, want %d", g.Score(), want)
	}
}
