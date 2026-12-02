package root

import (
	"math/rand"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

var (
	up    = grid.Point{X: 0, Y: -1}
	down  = grid.Point{X: 0, Y: 1}
	left  = grid.Point{X: -1, Y: 0}
	right = grid.Point{X: 1, Y: 0}
)

// gameFrom builds a level 1 game from a map drawn in the top-left corner of
// an all-wall level: '#' wall, '.' floor, '>' stairs, '@' the player, '+' a
// patch kit, and a monster's glyph for an asleep monster on floor.
func gameFrom(rows ...string) *Game {
	g := &Game{rng: rand.New(rand.NewSource(1)), depth: 1, hp: MaxHP}
	for y := range g.tiles {
		for x := range g.tiles[y] {
			g.tiles[y][x] = Wall
		}
	}
	g.floorKits = map[grid.Point]bool{}
	for y, row := range rows {
		for x, c := range row {
			p := grid.Point{X: x, Y: y}
			g.tiles[y][x] = Floor
			switch c {
			case '#':
				g.tiles[y][x] = Wall
			case '>':
				g.tiles[y][x] = Stairs
				g.stairs = p
			case '@':
				g.player = p
			case '+':
				g.floorKits[p] = true
			case '.':
			default:
				for i := range kinds {
					if kinds[i].glyph == c {
						g.monsters = append(g.monsters, &monster{kind: &kinds[i], pos: p, hp: kinds[i].hp})
					}
				}
			}
		}
	}
	g.look()
	return g
}

func TestMovingStepsOntoFloorButNotIntoWalls(t *testing.T) {
	g := gameFrom(
		"#####",
		"#.@.#",
		"#####",
	)
	g.Move(right)
	if g.Player() != (grid.Point{X: 3, Y: 1}) {
		t.Fatalf("player at %v, want (3,1)", g.Player())
	}
	g.Move(right)
	if g.Player() != (grid.Point{X: 3, Y: 1}) {
		t.Fatalf("walked into a wall: %v", g.Player())
	}
}

func TestBumpingAMonsterAttacksItForTwo(t *testing.T) {
	g := gameFrom("#@d....#")
	g.Move(right)
	if g.Player() != (grid.Point{X: 1, Y: 0}) {
		t.Fatalf("the attack must not move the player")
	}
	if hp := g.monsters[0].hp; hp != 4 {
		t.Fatalf("daemon hp %d, want 6-2 = 4", hp)
	}
	if g.Message() != "You hit the daemon. A daemon hits you" {
		t.Fatalf("message %q", g.Message())
	}
}

func TestKillingAMonsterRemovesItAndScoresItsValue(t *testing.T) {
	g := gameFrom("#@w...#")
	g.monsters[0].hp = 2
	g.Move(right)
	if len(g.monsters) != 0 || g.Kills() != 1 || g.Score() != 10 {
		t.Fatalf("monsters %d, kills %d, score %d; want 0, 1, 10", len(g.monsters), g.Kills(), g.Score())
	}
	if g.Message() != "You kill the worm" {
		t.Fatalf("message %q", g.Message())
	}
}

func TestMonstersActAfterYouAndHitWhenAdjacent(t *testing.T) {
	g := gameFrom("#.@k..#")
	g.Wait()
	if g.HP() != 17 {
		t.Fatalf("hp %d, want 20-3 = 17", g.HP())
	}
	if g.Message() != "A rootkit slashes you" {
		t.Fatalf("message %q", g.Message())
	}
}

func TestBumpingAWallTakesNoTurn(t *testing.T) {
	g := gameFrom("#@k..#")
	g.Move(left)
	if g.HP() != MaxHP {
		t.Fatalf("the rootkit acted after a bump into a wall: hp %d", g.HP())
	}
}

func TestMonstersInSightChaseAndOthersSleep(t *testing.T) {
	g := gameFrom(
		"#@.....w....#",
		"#############",
		"#.......w...#",
	)
	seen, hidden := g.monsters[0], g.monsters[1]
	g.Wait()
	if seen.pos != (grid.Point{X: 6, Y: 0}) {
		t.Fatalf("the worm in sight should step closer, is at %v", seen.pos)
	}
	if hidden.pos != (grid.Point{X: 8, Y: 2}) || hidden.awake {
		t.Fatalf("the worm behind the wall should sleep, is at %v awake %v", hidden.pos, hidden.awake)
	}
}

func TestAnAwakeMonsterKeepsChasingOutOfSight(t *testing.T) {
	g := gameFrom(
		"#@......#",
		"#######.#",
		"#.......#",
	)
	g.level.monsters = append(g.level.monsters, &monster{kind: &kinds[0], pos: grid.Point{X: 1, Y: 2}, hp: 3, awake: true})
	g.Wait()
	if p := g.monsters[0].pos; p != (grid.Point{X: 2, Y: 2}) {
		t.Fatalf("awake worm at %v, want (2,2) on the way round", p)
	}
}

func TestYouSeeInLineOfSightWithinSixCells(t *testing.T) {
	g := gameFrom(
		"#@.....w.#",
		"#..#......",
		"#........#",
	)
	for _, c := range []struct {
		p    grid.Point
		want bool
	}{
		{grid.Point{X: 7, Y: 0}, true},  // six cells away
		{grid.Point{X: 8, Y: 0}, false}, // seven
		{grid.Point{X: 3, Y: 1}, true},  // the wall itself
		{grid.Point{X: 5, Y: 2}, false}, // behind it
	} {
		if g.visible[c.p.Y][c.p.X] != c.want {
			t.Errorf("visible %v = %v, want %v", c.p, !c.want, c.want)
		}
	}
}

func TestExploredCellsStaySeenOutOfSight(t *testing.T) {
	g := gameFrom(
		"#@.......#",
		"########.#",
	)
	for i := 0; i < 7; i++ {
		g.Move(right)
	}
	g.Move(down)
	if g.visible[0][1] || !g.seen[0][1] {
		t.Fatalf("the start cell should be remembered, not visible")
	}
	if g.seen[0][9] != true {
		t.Fatalf("the wall at the end of the corridor was seen")
	}
}

func TestAPatchKitIsPickedUpAndHealsEight(t *testing.T) {
	g := gameFrom("#@+.#")
	g.Move(right)
	if g.Kits() != 1 || g.Score() != 5 || g.Message() != "You pick up a patch kit" {
		t.Fatalf("kits %d, score %d, message %q", g.Kits(), g.Score(), g.Message())
	}
	g.hp = 5
	g.UseKit()
	if g.HP() != 13 || g.Kits() != 0 {
		t.Fatalf("hp %d kits %d, want 13 and 0", g.HP(), g.Kits())
	}
	g.hp = 18
	g.kits = 1
	g.UseKit()
	if g.HP() != MaxHP {
		t.Fatalf("healing stops at %d, hp %d", MaxHP, g.HP())
	}
}

func TestUsingAKitWithoutOneTakesNoTurn(t *testing.T) {
	g := gameFrom("#@k.#")
	g.UseKit()
	if g.HP() != MaxHP || g.Message() != "No patch kits" {
		t.Fatalf("hp %d message %q", g.HP(), g.Message())
	}
}

func TestStairsGoOneLevelDeeper(t *testing.T) {
	g := gameFrom("#@>#")
	g.Move(right)
	if g.Depth() != 2 || g.Score() != 100 {
		t.Fatalf("depth %d score %d, want 2 and 100", g.Depth(), g.Score())
	}
	if g.Player() != g.start {
		t.Fatalf("the player should start the new level at its start")
	}
	if g.Message() != "You descend to level 2" {
		t.Fatalf("message %q", g.Message())
	}
}

func TestTheStairsOfTheLastLevelReachRoot(t *testing.T) {
	g := gameFrom("#@>#")
	g.depth = 10
	g.Move(right)
	if !g.Won() || !g.Over() || g.Score() != 1000 {
		t.Fatalf("won %v over %v score %d", g.Won(), g.Over(), g.Score())
	}
}

func TestDeathIsPermanent(t *testing.T) {
	g := gameFrom("#@k#")
	g.hp = 3
	g.Wait()
	if !g.Over() || g.Won() || g.HP() != 0 {
		t.Fatalf("over %v won %v hp %d", g.Over(), g.Won(), g.HP())
	}
	g.Move(left)
	g.Wait()
	if g.HP() != 0 {
		t.Fatalf("nothing happens after death")
	}
}

func TestDeeperLevelsHoldMoreAndStrongerMonsters(t *testing.T) {
	for _, c := range []struct {
		depth, count int
		strongest    rune
	}{{1, 3, 'w'}, {2, 4, 'd'}, {3, 5, 'k'}, {9, 11, 'k'}} {
		strongest := 'w'
		count := 0
		for seed := int64(1); seed <= 20; seed++ {
			l := generate(rand.New(rand.NewSource(seed)), c.depth)
			count = len(l.monsters)
			for _, m := range l.monsters {
				if m.hp > kindOf(strongest).hp {
					strongest = m.glyph
				}
			}
		}
		if count != c.count || strongest != c.strongest {
			t.Errorf("depth %d: %d monsters up to %q, want %d up to %q", c.depth, count, strongest, c.count, c.strongest)
		}
	}
}

func kindOf(glyph rune) kind {
	for _, k := range kinds {
		if k.glyph == glyph {
			return k
		}
	}
	panic("no kind " + string(glyph))
}

func TestEveryLevelConnectsTheStartToTheStairs(t *testing.T) {
	for seed := int64(1); seed <= 200; seed++ {
		rng := rand.New(rand.NewSource(seed))
		for depth := 1; depth <= RootDepth; depth++ {
			l := generate(rng, depth)
			if l.start == l.stairs || l.tiles[l.stairs.Y][l.stairs.X] != Stairs {
				t.Fatalf("seed %d depth %d: start %v stairs %v", seed, depth, l.start, l.stairs)
			}
			field := grid.Distances(Cols, Rows, l.start, func(p grid.Point) bool { return l.tiles[p.Y][p.X] != Wall })
			for y := range l.tiles {
				for x, tile := range l.tiles[y] {
					p := grid.Point{X: x, Y: y}
					if tile != Wall && field.At(p) == grid.Unreachable {
						t.Fatalf("seed %d depth %d: %v cut off from the start", seed, depth, p)
					}
					if tile != Wall && (x == 0 || y == 0 || x == Cols-1 || y == Rows-1) {
						t.Fatalf("seed %d depth %d: floor on the edge at %v", seed, depth, p)
					}
				}
			}
			for _, m := range l.monsters {
				if l.tiles[m.pos.Y][m.pos.X] != Floor || m.pos == l.start {
					t.Fatalf("seed %d depth %d: monster on %v", seed, depth, m.pos)
				}
			}
			if len(l.floorKits) != 2 {
				t.Fatalf("seed %d depth %d: %d kits, want 2", seed, depth, len(l.floorKits))
			}
		}
	}
}

func TestANewGameStartsOnLevelOneAtFullHealth(t *testing.T) {
	g := NewGame(rand.New(rand.NewSource(3)))
	if g.Depth() != 1 || g.HP() != 20 || g.Player() != g.start || !g.visible[g.start.Y][g.start.X] {
		t.Fatalf("depth %d hp %d player %v start %v", g.Depth(), g.HP(), g.Player(), g.start)
	}
}
