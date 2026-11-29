package scan

import (
	"math/rand"
	"testing"
)

// scripted is a Rand that returns its indices in order, then zeros.
type scripted []int

func (s *scripted) Intn(n int) int {
	if len(*s) == 0 {
		return 0
	}
	i := (*s)[0]
	*s = (*s)[1:]
	return i % n
}

// layout is a Rand that lays exactly the corrupted sectors given on disk 1
// when the first scan is at first: sectors are drawn from the free ones in
// row-major order, the first scan's neighbourhood left out.
func layout(first Cell, corrupted ...Cell) Rand {
	d := DiskAt(1)
	var free []Cell
	for row := range d.Rows {
		for col := range d.Cols {
			if abs(col-first.Col) > 1 || abs(row-first.Row) > 1 {
				free = append(free, Cell{col, row})
			}
		}
	}
	var picks scripted
	for _, c := range corrupted {
		for i, f := range free {
			if f == c {
				picks = append(picks, i)
				free = append(free[:i], free[i+1:]...)
				break
			}
		}
	}
	return &picks
}

// The disk every rule test plays: first scan bottom right; two clean
// pockets at the top corners walled in by corrupted sectors.
var (
	firstScan = Cell{8, 8}
	corrupted = []Cell{
		{1, 0}, {0, 1}, {1, 1}, // walls in (0,0)
		{7, 0}, {7, 1}, {8, 1}, // walls in (8,0)
		{4, 4}, {2, 6}, {5, 2}, {0, 5},
	}
)

func isCorrupted(c Cell) bool {
	for _, k := range corrupted {
		if k == c {
			return true
		}
	}
	return false
}

func newDisk() *Game { return NewGame(Config{Rand: layout(firstScan, corrupted...)}) }

func tap(g *Game, c Cell) { g.Step(Input{Tap: &c}) }

// clearAll scans every clean sector of the test disk.
func clearAll(g *Game) {
	tap(g, firstScan)
	for row := range g.Rows() {
		for col := range g.Cols() {
			if c := (Cell{col, row}); !isCorrupted(c) {
				tap(g, c)
			}
		}
	}
}

func TestTheFirstScanIsNeverCorruptedAndOpensItsNeighbours(t *testing.T) {
	for seed := int64(1); seed <= 40; seed++ {
		rng := rand.New(rand.NewSource(seed))
		g := NewGame(Config{Rand: rng})
		c := Cell{rng.Intn(g.Cols()), rng.Intn(g.Rows())}
		tap(g, c)
		if g.Lost() {
			t.Fatalf("seed %d: the first scan at %v was corrupted", seed, c)
		}
		if s := g.Sector(c); !s.Scanned || s.Count != 0 {
			t.Fatalf("seed %d: first scan at %v = %+v, want scanned with no corrupted neighbour", seed, c, s)
		}
	}
}

func TestACleanSectorShowsHowManyOfItsEightNeighboursAreCorrupted(t *testing.T) {
	g := newDisk()
	tap(g, firstScan)
	for _, c := range []struct {
		cell Cell
		want int
	}{{Cell{0, 0}, 3}, {Cell{4, 3}, 2}, {Cell{8, 0}, 3}, {Cell{2, 2}, 1}, {Cell{8, 8}, 0}} {
		tap(g, c.cell)
		if s := g.Sector(c.cell); !s.Scanned || s.Count != c.want {
			t.Errorf("sector %v = %+v, want scanned with count %d", c.cell, s, c.want)
		}
	}
}

func TestAZeroOpensItsNeighboursInACascade(t *testing.T) {
	g := newDisk()
	tap(g, firstScan)
	for _, c := range []Cell{{0, 8}, {4, 8}, {5, 7}, {6, 4}, {8, 3}} {
		if !g.Sector(c).Scanned {
			t.Errorf("sector %v not opened by the cascade", c)
		}
	}
	for _, c := range []Cell{{0, 0}, {8, 0}} {
		if g.Sector(c).Scanned {
			t.Errorf("walled-in sector %v opened by the cascade", c)
		}
	}
	if g.Clearing() {
		t.Error("disk cleared with walled-in sectors left")
	}
}

func TestFIsAFlagThatAScanCannotGoThrough(t *testing.T) {
	g := newDisk()
	tap(g, firstScan)
	g.Step(Input{Tap: &Cell{0, 0}, SwitchMode: true}) // flag mode: the tap flags
	if !g.Sector(Cell{0, 0}).Flagged || g.Flags() != 1 {
		t.Fatalf("tap in flag mode: sector = %+v, flags = %d", g.Sector(Cell{0, 0}), g.Flags())
	}
	g.Step(Input{SwitchMode: true})
	tap(g, Cell{0, 0})
	if g.Sector(Cell{0, 0}).Scanned {
		t.Fatal("a flagged sector was scanned")
	}
	g.Step(Input{Flag: true}) // the cursor is still on (0,0)
	if g.Sector(Cell{0, 0}).Flagged || g.Flags() != 0 {
		t.Fatal("F on a flag did not take it off")
	}
	tap(g, Cell{4, 8})
	g.Step(Input{Flag: true})
	if g.Sector(Cell{4, 8}).Flagged {
		t.Fatal("a scanned sector took a flag")
	}
}

func TestTheModeDecidesWhatSpaceAndTapsDo(t *testing.T) {
	g := newDisk()
	tap(g, firstScan)
	if g.Mode() != ModeScan {
		t.Fatalf("mode = %v, want scan at the start", g.Mode())
	}
	g.Step(Input{SwitchMode: true})
	if g.Mode() != ModeFlag {
		t.Fatalf("mode = %v, want flag after switching", g.Mode())
	}
	for range 7 { // from the first scan (8,8) to (1,1)
		g.Step(Input{MoveX: -1, MoveY: -1})
	}
	g.Step(Input{Scan: true})
	if !g.Sector(Cell{1, 1}).Flagged {
		t.Fatalf("space in flag mode did not flag the cursor's sector %v", g.Cursor())
	}
}

func TestTheCursorStartsInTheMiddleAndStaysOnTheDisk(t *testing.T) {
	g := newDisk()
	if g.Cursor() != (Cell{4, 4}) {
		t.Fatalf("cursor starts at %v, want (4,4)", g.Cursor())
	}
	for range 12 {
		g.Step(Input{MoveX: -1, MoveY: 1})
	}
	if g.Cursor() != (Cell{0, 8}) {
		t.Fatalf("cursor at %v, want (0,8)", g.Cursor())
	}
}

func TestScanningACorruptedSectorEndsTheRunShowingThemAll(t *testing.T) {
	g := newDisk()
	tap(g, firstScan)
	tap(g, Cell{4, 4})
	if !g.Lost() || g.Hit() != (Cell{4, 4}) {
		t.Fatalf("lost = %v, hit = %v; want lost at (4,4)", g.Lost(), g.Hit())
	}
	for i := range RevealTicks - 1 {
		if g.Over() {
			t.Fatalf("over after %d ticks, before the corrupted sectors were shown", i)
		}
		tap(g, Cell{0, 0}) // ignored once lost
	}
	if g.Sector(Cell{0, 0}).Scanned {
		t.Fatal("a scan went through after the run was lost")
	}
	g.Step(Input{})
	if !g.Over() {
		t.Fatalf("not over after %d ticks", RevealTicks)
	}
}

func TestClearingEveryCleanSectorWinsTheDiskAndTheNextIsLarger(t *testing.T) {
	g := newDisk()
	clearAll(g)
	if !g.Clearing() || g.Cleared() != 1 {
		t.Fatalf("clearing = %v, cleared = %d; want the disk won", g.Clearing(), g.Cleared())
	}
	for range ClearDelay {
		g.Step(Input{})
	}
	if g.Clearing() || g.Disk() != 2 {
		t.Fatalf("clearing = %v, disk = %d; want disk 2 after the pause", g.Clearing(), g.Disk())
	}
	d := DiskAt(2)
	if g.Cols() != d.Cols || g.Rows() != d.Rows || g.Corrupted() != d.Corrupted {
		t.Fatalf("disk 2 is %dx%d with %d corrupted, want %+v", g.Cols(), g.Rows(), g.Corrupted(), d)
	}
	if g.Sector(Cell{0, 0}).Scanned || g.Flags() != 0 {
		t.Fatal("disk 2 does not start unscanned")
	}
}

func TestEachDiskIsLargerOrDenserAndFitsTheScreen(t *testing.T) {
	prev := DiskAt(1)
	for n := 2; n <= 15; n++ {
		d := DiskAt(n)
		if d.Cols > MaxCols || d.Rows > MaxRows {
			t.Fatalf("disk %d is %dx%d, larger than %dx%d", n, d.Cols, d.Rows, MaxCols, MaxRows)
		}
		if d.Cols*d.Rows < prev.Cols*prev.Rows || d.Corrupted < prev.Corrupted {
			t.Fatalf("disk %d %+v is smaller than disk %d %+v", n, d, n-1, prev)
		}
		if d == prev && d.Corrupted < MaxCorrupted {
			t.Fatalf("disk %d is the same as disk %d", n, n-1)
		}
		if d.Corrupted+9 > d.Cols*d.Rows {
			t.Fatalf("disk %d has no room for a clean first scan", n)
		}
		prev = d
	}
}

func TestAClearedDiskScoresItsCorruptedSectorsAndATimeBonus(t *testing.T) {
	quick := newDisk()
	clearAll(quick)
	par := ParSecondsPerCorrupted * 10
	if want := 10*PointsPerCorrupted + par*PointsPerSecondSaved; quick.Score() != want {
		t.Errorf("instant clear scores %d, want %d", quick.Score(), want)
	}

	slow := newDisk()
	tap(slow, firstScan)
	for range (par + 10) * 60 {
		slow.Step(Input{})
	}
	if slow.Seconds() != par+10 {
		t.Fatalf("disk time = %d s, want %d", slow.Seconds(), par+10)
	}
	clearAll(slow)
	if want := 10 * PointsPerCorrupted; slow.Score() != want {
		t.Errorf("clear after par scores %d, want %d", slow.Score(), want)
	}
	if slow.TotalSeconds() != par+10 {
		t.Errorf("total time = %d s, want %d", slow.TotalSeconds(), par+10)
	}
}

func TestTheClockStartsAtTheFirstScan(t *testing.T) {
	g := newDisk()
	for range 600 {
		g.Step(Input{})
	}
	if g.Seconds() != 0 {
		t.Fatalf("disk time = %d s before any scan, want 0", g.Seconds())
	}
}
