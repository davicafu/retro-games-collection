package threads

import (
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
)

func pt(x, y int) grid.Point { return grid.Point{X: x, Y: y} }

// level is a one-level test map with one thread to save.
func level(rows ...string) Level {
	return Level{Map: rows, Threads: 1, Required: 1, Seconds: 60}
}

// twoThreads keeps the level going after its first thread is lost: the
// second one leaves the fork a second later.
func twoThreads(l Level) Level {
	l.Threads = 2
	return l
}

func newTestGame(l Level) *Game { return NewGame(Config{Levels: []Level{l}}) }

func run(g *Game, ticks int) {
	for range ticks {
		g.Step(Input{})
	}
}

// only is the single thread on the map.
func only(t *testing.T, g *Game) Thread {
	t.Helper()
	ts := g.Threads()
	if len(ts) != 1 {
		t.Fatalf("threads = %v, want exactly one", ts)
	}
	return ts[0]
}

func TestThreadsLeaveTheForkOnePerSecondUpToTheLevelCount(t *testing.T) {
	l := level(
		"F         ",
		"==========",
	)
	l.Threads = 3
	g := newTestGame(l)
	g.Step(Input{})
	if n := len(g.Threads()); n != 1 {
		t.Fatalf("after the first tick: %d threads, want 1", n)
	}
	if th := g.Threads()[0]; th.Pos != pt(0, 0) || th.Dir != 1 {
		t.Fatalf("spawned %+v, want at the fork walking right", th)
	}
	run(g, SpawnTicks-1)
	if n := len(g.Threads()); n != 1 {
		t.Fatalf("before a second: %d threads, want 1", n)
	}
	g.Step(Input{})
	if n := len(g.Threads()); n != 2 {
		t.Fatalf("after a second: %d threads, want 2", n)
	}
	run(g, 3*SpawnTicks)
	if n := len(g.Threads()); n != 3 {
		t.Fatalf("after the count: %d threads, want 3", n)
	}
}

func TestAThreadWalksFiveCellsPerSecond(t *testing.T) {
	g := newTestGame(level(
		"F         ",
		"==========",
	))
	run(g, 60)
	if th := only(t, g); th.Pos != pt(5, 0) {
		t.Fatalf("after 1 s at %v, want (5,0)", th.Pos)
	}
}

func TestAThreadTurnsAtAWallAndAtTheEdgeOfTheMap(t *testing.T) {
	g := newTestGame(level(
		"F  =",
		"====",
	))
	run(g, 3*WalkTicks)
	if th := only(t, g); th.Pos != pt(2, 0) || th.Dir != -1 {
		t.Fatalf("at the wall: %+v, want at (2,0) turned left", th)
	}
	run(g, 3*WalkTicks)
	if th := only(t, g); th.Pos != pt(0, 0) || th.Dir != 1 {
		t.Fatalf("at the map's edge: %+v, want at (0,0) turned right", th)
	}
}

func TestAThreadStepsUpASingleCellRiseButNotTwo(t *testing.T) {
	g := newTestGame(level(
		"     =",
		"F  = =",
		"======",
	))
	run(g, 3*WalkTicks)
	if th := only(t, g); th.Pos != pt(3, 0) {
		t.Fatalf("on the rise at %v, want (3,0)", th.Pos)
	}
	run(g, WalkTicks)
	if th := only(t, g); th.Pos != pt(4, 0) {
		t.Fatalf("past the rise at %v, want (4,0) where it falls back down", th.Pos)
	}
	g = newTestGame(level(
		"  =",
		"F =",
		"===",
	))
	run(g, 2*WalkTicks)
	if th := only(t, g); th.Pos != pt(1, 1) || th.Dir != -1 {
		t.Fatalf("at a two-cell wall: %+v, want turned at (1,1)", th)
	}
}

func TestAThreadFallsFifteenCellsPerSecondAndSurvivesShortFalls(t *testing.T) {
	g := newTestGame(level(
		"F",
		" ",
		" ",
		" ",
		" ",
		"=",
	))
	run(g, 1+2*FallTicks)
	if th := only(t, g); th.Pos != pt(0, 2) {
		t.Fatalf("falling at %v, want (0,2) after 2 cells", th.Pos)
	}
	run(g, 2*FallTicks+WalkTicks)
	if th := only(t, g); th.Pos != pt(0, 4) || g.Lost() != 0 {
		t.Fatalf("after a %d-cell fall: %+v lost %d, want alive at (0,4)", MaxFall, th, g.Lost())
	}
}

func TestAThreadDiesFallingMoreThanMaxFallOrOffTheBottom(t *testing.T) {
	g := newTestGame(twoThreads(level(
		"F",
		" ",
		" ",
		" ",
		" ",
		" ",
		"=",
	)))
	run(g, 1+(MaxFall+1)*FallTicks)
	if n := len(g.Threads()); n != 0 || g.Lost() != 1 {
		t.Fatalf("after a %d-cell fall: %d threads, %d lost, want it dead", MaxFall+1, n, g.Lost())
	}
	g = newTestGame(twoThreads(level(
		"F ",
		"= ",
	)))
	run(g, WalkTicks+2*FallTicks)
	if n := len(g.Threads()); n != 0 || g.Lost() != 1 {
		t.Fatalf("off the bottom: %d threads, %d lost, want it dead", n, g.Lost())
	}
}

func TestAThreadReachingTheJoinIsSavedAndOneTouchingAFaultDies(t *testing.T) {
	g := newTestGame(level(
		"F J",
		"===",
	))
	run(g, 2*WalkTicks)
	if n := len(g.Threads()); n != 0 || g.Saved() != 1 {
		t.Fatalf("at the join: %d threads, %d saved, want it saved", n, g.Saved())
	}
	g = newTestGame(twoThreads(level(
		"F ^",
		"===",
	)))
	run(g, 2*WalkTicks)
	if n := len(g.Threads()); n != 0 || g.Lost() != 1 {
		t.Fatalf("on a fault: %d threads, %d lost, want it dead", n, g.Lost())
	}
}

// jobs is level l with job allowances.
func jobs(l Level, dig, block, build int) Level {
	l.Dig, l.Block, l.Build = dig, block, build
	return l
}

func TestADiggerDigsDownThroughSoftTerrainUntilItBreaksThrough(t *testing.T) {
	g := newTestGame(jobs(level(
		"F  ",
		"###",
		"###",
		"   ",
		"===",
	), 1, 0, 0))
	g.Step(Input{Job: JobDig})
	if g.Allowance(JobDig) != 0 {
		t.Fatalf("dig allowance = %d after assigning, want 0", g.Allowance(JobDig))
	}
	run(g, DigTicks-1)
	if th := only(t, g); th.Pos != pt(0, 1) || g.Tile(pt(0, 1)) != Empty || th.Job != JobDig {
		t.Fatalf("after one dig: %+v, tile %v, want digging at (0,1) in a dug cell", th, g.Tile(pt(0, 1)))
	}
	run(g, DigTicks)
	if th := only(t, g); th.Pos != pt(0, 2) || g.Tile(pt(0, 2)) != Empty {
		t.Fatalf("after two digs: %+v, want at (0,2)", th)
	}
	run(g, FallTicks)
	if th := only(t, g); th.Pos != pt(0, 3) || th.Job != JobNone {
		t.Fatalf("after breaking through: %+v, want walking at (0,3)", th)
	}
	if g.Tile(pt(1, 1)) != Soft || g.Tile(pt(0, 4)) != Metal {
		t.Fatalf("a digger must only dig its own column")
	}
}

func TestADiggerStopsAtMetal(t *testing.T) {
	g := newTestGame(jobs(level(
		"F  ",
		"###",
		"===",
	), 1, 0, 0))
	g.Step(Input{Job: JobDig})
	run(g, 2*DigTicks-1)
	if th := only(t, g); th.Pos != pt(0, 1) || th.Job != JobNone || g.Tile(pt(0, 2)) != Metal {
		t.Fatalf("on metal: %+v, want back to walking at (0,1) with the metal intact", th)
	}
}

func TestABlockerStandsStillAndTurnsOthersAround(t *testing.T) {
	l := jobs(level(
		"F    J",
		"======",
	), 0, 1, 0)
	l.Threads = 2
	g := newTestGame(l)
	run(g, 2*WalkTicks)
	g.Step(Input{Job: JobBlock})
	run(g, 5*WalkTicks-1)
	ts := g.Threads()
	if len(ts) != 2 || ts[0].Pos != pt(2, 0) || ts[0].Job != JobBlock {
		t.Fatalf("threads %+v, want the blocker still at (2,0)", ts)
	}
	if ts[1].Pos != pt(1, 0) || ts[1].Dir != -1 {
		t.Fatalf("walker %+v, want turned back at (1,0) by the blocker", ts[1])
	}
	run(g, 600)
	if g.Saved() != 0 || len(g.Threads()) != 2 {
		t.Fatalf("nobody gets past a blocker: %d saved", g.Saved())
	}
}

func TestABuilderLaysARisingStepOfBuildStepsCellsAndWalksOn(t *testing.T) {
	g := newTestGame(jobs(level(
		"         ",
		"         ",
		"         ",
		"         ",
		"         ",
		"F        ",
		"=========",
	), 0, 0, 1))
	g.Step(Input{Job: JobBuild})
	run(g, BuildSteps*BuildTicks-1)
	th := only(t, g)
	if th.Pos != pt(BuildSteps, 5-BuildSteps) || th.Job != JobNone {
		t.Fatalf("after building: %+v, want walking at the top of the step", th)
	}
	for i := 1; i <= BuildSteps; i++ {
		if g.Tile(pt(i, 6-i)) != Soft {
			t.Fatalf("step %d at (%d,%d) is %v, want soft", i, i, 6-i, g.Tile(pt(i, 6-i)))
		}
	}
	run(g, 2*BuildTicks)
	if g.Tile(pt(BuildSteps+1, 5-BuildSteps)) != Empty || g.Lost() != 0 {
		t.Fatalf("the builder must stop after %d steps and survive walking off", BuildSteps)
	}
}

func TestABuilderStopsAtAWall(t *testing.T) {
	g := newTestGame(jobs(level(
		"    ",
		"  = ",
		"F   ",
		"====",
	), 0, 0, 1))
	g.Step(Input{Job: JobBuild})
	run(g, 2*BuildTicks-1)
	if th := only(t, g); th.Pos != pt(1, 1) || th.Job != JobNone || g.Tile(pt(1, 2)) != Soft {
		t.Fatalf("at a wall: %+v, want walking on its one step at (1,1)", th)
	}
}

func TestJobsNeedAnAllowanceAndALandedWalker(t *testing.T) {
	g := newTestGame(jobs(level(
		"F",
		" ",
		"=",
	), 1, 0, 0))
	g.Step(Input{Job: JobBlock})
	if th := only(t, g); th.Job != JobNone {
		t.Fatalf("no block allowance: %+v, want no job", th)
	}
	g.Step(Input{Job: JobDig})
	if th := only(t, g); th.Job != JobNone || g.Allowance(JobDig) != 1 {
		t.Fatalf("a falling thread took a job: %+v", th)
	}
	run(g, FallTicks)
	g.Step(Input{Job: JobDig})
	if th := only(t, g); th.Job != JobDig || g.Allowance(JobDig) != 0 {
		t.Fatalf("landed thread: %+v, want digging", th)
	}

	l := jobs(level(
		"F    ",
		"=====",
	), 1, 0, 0)
	l.Threads = 2
	g = newTestGame(l)
	g.Step(Input{Job: JobDig}) // spent on metal: it digs nothing
	run(g, SpawnTicks)
	g.Step(Input{Job: JobDig})
	if ts := g.Threads(); len(ts) != 2 || ts[1].Job != JobNone {
		t.Fatalf("threads %+v: the allowance was spent", ts)
	}
}

func TestTheCursorMovesWithArrowsInsideTheLevel(t *testing.T) {
	g := newTestGame(level(
		" F  ",
		"    ",
		"====",
	))
	if g.Cursor() != pt(1, 0) {
		t.Fatalf("cursor starts at %v, want the fork", g.Cursor())
	}
	g.Step(Input{Move: pt(1, 1)})
	if g.Cursor() != pt(2, 1) {
		t.Fatalf("a tap moved the cursor to %v, want (2,1)", g.Cursor())
	}
	run(g, CursorGlide)
	if g.Cursor() != pt(2, 1) {
		t.Fatalf("a tap must move one cell, cursor at %v", g.Cursor())
	}
	for range 60 {
		g.Step(Input{Move: pt(-1, 1)})
	}
	if g.Cursor() != pt(0, 2) {
		t.Fatalf("held into the corner: cursor at %v, want (0,2)", g.Cursor())
	}
}

func TestTheCursorHeldMovesTwelveCellsPerSecond(t *testing.T) {
	g := newTestGame(level(
		"F                        ",
		"=========================",
	))
	for range 60 {
		g.Step(Input{Move: pt(1, 0)})
	}
	if g.Cursor() != pt(12, 0) {
		t.Fatalf("held for 1 s: cursor at %v, want (12,0)", g.Cursor())
	}
}

func TestTheSelectedThreadIsTheWalkerUnderOrNearestTheCursor(t *testing.T) {
	l := level(
		"          ",
		"          ",
		"==========",
	)
	l.Threads = 0
	g := newTestGame(l)
	g.threads = []Thread{{Pos: pt(5, 1), Dir: 1}, {Pos: pt(1, 1), Dir: 1}, {Pos: pt(8, 1), Job: JobBlock}}
	for _, c := range []struct {
		cursor grid.Point
		want   grid.Point
		ok     bool
	}{
		{pt(1, 1), pt(1, 1), true},
		{pt(4, 0), pt(5, 1), true},
		{pt(3, 1), pt(5, 1), true}, // a tie goes to the first thread out
		{pt(8, 1), grid.Point{}, false},
	} {
		g.cursor = c.cursor
		if s, ok := g.Selected(); ok != c.ok || ok && s.Pos != c.want {
			t.Fatalf("cursor at %v: selected %+v %v, want %v %v", c.cursor, s, ok, c.want, c.ok)
		}
	}
}

// twoThreadsToTheJoin is a level both its threads clear on their own, the
// second one 84 ticks in.
func twoThreadsToTheJoin() Level {
	l := level(
		"F J",
		"===",
	)
	l.Threads, l.Required = 2, 2
	return l
}

// lostOnAFault is a level whose only thread dies 24 ticks in, or falls out
// of the machine if told to dig.
func lostOnAFault() Level {
	return jobs(level(
		"F ^",
		"###",
	), 1, 0, 0)
}

func TestSavingTheRequiredThreadsScoresThemAndGoesToTheNextLevel(t *testing.T) {
	g := NewGame(Config{Levels: []Level{twoThreadsToTheJoin(), lostOnAFault()}})
	run(g, SpawnTicks+2*WalkTicks-1)
	if g.Level() != 1 || g.Saved() != 1 {
		t.Fatalf("one thread still out: level %d, saved %d", g.Level(), g.Saved())
	}
	g.Step(Input{})
	if g.Level() != 2 || g.Score() != 2*PointsSaved+PointsLevel || g.Lives() != StartLives {
		t.Fatalf("level %d score %d lives %d, want level 2 with %d points", g.Level(), g.Score(), g.Lives(), 2*PointsSaved+PointsLevel)
	}
	if g.Saved() != 0 || g.Allowance(JobDig) != 1 || g.Cursor() != pt(0, 0) {
		t.Fatalf("level 2 must start afresh: saved %d, dig %d, cursor %v", g.Saved(), g.Allowance(JobDig), g.Cursor())
	}
}

func TestMissingTheRequiredThreadsCostsALifeAndReplaysTheLevel(t *testing.T) {
	g := newTestGame(lostOnAFault())
	g.Step(Input{Job: JobDig}) // digs through and falls out of the machine
	run(g, DigTicks+1)
	if g.Level() != 1 || g.Lives() != StartLives-1 || g.Score() != 0 {
		t.Fatalf("level %d lives %d score %d, want level 1 again with a life less", g.Level(), g.Lives(), g.Score())
	}
	if g.Tile(pt(0, 1)) != Soft || g.Allowance(JobDig) != 1 || g.Lost() != 0 {
		t.Fatalf("the replay must restore the terrain, the jobs and the counts")
	}
	run(g, 2*(2*WalkTicks+1))
	if !g.Over() || g.Won() || g.Lives() != 0 {
		t.Fatalf("over %v won %v lives %d, want the round lost", g.Over(), g.Won(), g.Lives())
	}
	threads, tick := len(g.Threads()), g.TimeLeft()
	run(g, 100)
	if len(g.Threads()) != threads || g.TimeLeft() != tick {
		t.Fatalf("a finished round must not advance")
	}
}

func TestTheLevelEndsWhenTimeRunsOut(t *testing.T) {
	l := level(
		"F  ",
		"===",
	)
	l.Seconds = 2
	g := newTestGame(l)
	if g.TimeLeft() != 2*60 {
		t.Fatalf("time left %d ticks, want 120", g.TimeLeft())
	}
	run(g, 2*60-1)
	if g.Lives() != StartLives || g.TimeLeft() != 1 {
		t.Fatalf("before the time limit: lives %d, time left %d", g.Lives(), g.TimeLeft())
	}
	g.Step(Input{})
	if g.Lives() != StartLives-1 {
		t.Fatalf("at the time limit: lives %d, want a life lost", g.Lives())
	}
}

func TestTheLevelEndsWhenOnlyBlockersAreLeft(t *testing.T) {
	l := jobs(level(
		"F  ",
		"===",
	), 0, 1, 0)
	l.Required = 0
	g := NewGame(Config{Levels: []Level{l, l}})
	g.Step(Input{Job: JobBlock})
	if g.Level() != 2 || g.Score() != PointsLevel {
		t.Fatalf("level %d score %d, want level 2 once only a blocker is left", g.Level(), g.Score())
	}
}

func TestRestartCostsALifeAndReplaysTheLevel(t *testing.T) {
	g := newTestGame(twoThreadsToTheJoin())
	run(g, 3*WalkTicks)
	g.Step(Input{Restart: true})
	if g.Lives() != StartLives-1 || g.Saved() != 0 || len(g.Threads()) != 0 || g.TimeLeft() != 60*60 {
		t.Fatalf("after restart: lives %d saved %d threads %d time %d, want the level afresh", g.Lives(), g.Saved(), len(g.Threads()), g.TimeLeft())
	}
}

func TestClearingTheLastLevelWinsTheRound(t *testing.T) {
	g := newTestGame(twoThreadsToTheJoin())
	run(g, SpawnTicks+2*WalkTicks)
	if !g.Over() || !g.Won() || g.Score() != 2*PointsSaved+PointsLevel {
		t.Fatalf("over %v won %v score %d, want the round won", g.Over(), g.Won(), g.Score())
	}
}
