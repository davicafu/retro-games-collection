// Package scan is the Minesweeper-inspired game: the player scans a disk
// for corrupted sectors, reading how many of each clean sector's
// neighbours are corrupted, and flags them without ever scanning one.
package scan

import "time"

// TickPeriod is the real time one Step stands for: the game is turn-based,
// the clock only times the disk and the pauses.
const TickPeriod = time.Second / 60

const (
	// The largest disk, so the board fits a phone held upright.
	MaxCols = 22
	MaxRows = 16
	// MaxCorrupted caps how dense the disks get: about 28% of the largest.
	MaxCorrupted = 99

	// ClearDelay is the pause between clearing a disk and the next: 2 s.
	ClearDelay = 120
	// RevealTicks is how long every corrupted sector shows before the run
	// ends: 1.5 s.
	RevealTicks = 90

	// A cleared disk scores PointsPerCorrupted for each corrupted sector,
	// plus PointsPerSecondSaved for each second under par, which is
	// ParSecondsPerCorrupted for each corrupted sector.
	PointsPerCorrupted     = 10
	PointsPerSecondSaved   = 5
	ParSecondsPerCorrupted = 3
)

// Disk is the size of a disk and how many of its sectors are corrupted.
type Disk struct{ Cols, Rows, Corrupted int }

// disks are the first disks; after the last, each disk adds
// corruptedStep corrupted sectors, up to MaxCorrupted.
var disks = []Disk{{9, 9, 10}, {12, 10, 16}, {16, 12, 30}, {20, 14, 45}, {MaxCols, MaxRows, 60}}

const corruptedStep = 8

// DiskAt is disk n, from 1: each is larger or denser than the one before.
func DiskAt(n int) Disk {
	if n <= len(disks) {
		return disks[max(n, 1)-1]
	}
	d := disks[len(disks)-1]
	d.Corrupted = min(d.Corrupted+corruptedStep*(n-len(disks)), MaxCorrupted)
	return d
}

// Rand is the source of randomness: where the corrupted sectors are.
type Rand interface {
	Intn(n int) int
}

type Config struct {
	Rand Rand
}

// Cell is a sector's column and row on the disk.
type Cell struct{ Col, Row int }

// Mode is what space and taps do to a sector.
type Mode int

const (
	ModeScan Mode = iota
	ModeFlag
)

// Input is the player's intent for one tick: a cursor move of -1, 0 or 1
// on each axis; Scan (space) acts on the cursor's sector as the mode says;
// Flag (F) always flags or unflags it; SwitchMode swaps the mode first; a
// Tap moves the cursor to a sector and acts on it as the mode says.
type Input struct {
	MoveX, MoveY int
	Scan, Flag   bool
	SwitchMode   bool
	Tap          *Cell
}

// Sector is what a sector holds: Count is how many of its eight
// neighbours are corrupted.
type Sector struct {
	Scanned, Flagged, Corrupted bool
	Count                       int
}

// Game is a run: disk after disk until a corrupted sector is scanned.
type Game struct {
	rng  Rand
	disk int
	size Disk
	// sectors are the disk's sectors in row-major order; laid is false
	// until the first scan places the corrupted ones.
	sectors []Sector
	laid    bool
	scanned int
	flags   int
	cursor  Cell
	mode    Mode

	ticks, totalTicks int // on this disk since its first scan, and before it
	score, cleared    int
	clearing          int // ticks left of the pause after a cleared disk
	lost              bool
	hit               Cell
	shown             int // ticks the lost disk has been shown
}

func NewGame(cfg Config) *Game {
	g := &Game{rng: cfg.Rand}
	g.load(1)
	return g
}

// load starts disk n, unscanned, with the cursor in the middle.
func (g *Game) load(n int) {
	g.disk, g.size = n, DiskAt(n)
	g.sectors = make([]Sector, g.size.Cols*g.size.Rows)
	g.laid, g.scanned, g.flags, g.ticks = false, 0, 0, 0
	g.cursor = Cell{g.size.Cols / 2, g.size.Rows / 2}
}

func (g *Game) Step(in Input) {
	switch {
	case g.lost:
		g.shown++
		return
	case g.clearing > 0:
		if g.clearing--; g.clearing == 0 {
			g.load(g.disk + 1)
		}
		return
	}
	if g.laid {
		g.ticks++
	}
	if in.SwitchMode {
		g.mode = 1 - g.mode
	}
	g.cursor = g.clamp(Cell{g.cursor.Col + in.MoveX, g.cursor.Row + in.MoveY})
	if in.Tap != nil && g.on(*in.Tap) {
		g.cursor = *in.Tap
		g.act()
	}
	if in.Scan {
		g.act()
	}
	if in.Flag {
		g.flag(g.cursor)
	}
}

// act scans or flags the cursor's sector, as the mode says.
func (g *Game) act() {
	if g.mode == ModeFlag {
		g.flag(g.cursor)
	} else {
		g.scan(g.cursor)
	}
}

func (g *Game) flag(c Cell) {
	if g.lost || g.clearing > 0 {
		return
	}
	s := g.at(c)
	if s.Scanned {
		return
	}
	if s.Flagged = !s.Flagged; s.Flagged {
		g.flags++
	} else {
		g.flags--
	}
}

// scan opens a sector; a clean one with no corrupted neighbour opens its
// neighbours too, and so on.
func (g *Game) scan(c Cell) {
	if g.lost || g.clearing > 0 || g.at(c).Scanned || g.at(c).Flagged {
		return
	}
	if !g.laid {
		g.lay(c)
	}
	if g.at(c).Corrupted {
		g.lost, g.hit = true, c
		return
	}
	open := []Cell{c}
	for len(open) > 0 {
		c, open = open[len(open)-1], open[:len(open)-1]
		s := g.at(c)
		if s.Scanned || s.Flagged {
			continue
		}
		s.Scanned = true
		g.scanned++
		if s.Count == 0 {
			open = append(open, g.neighbours(c)...)
		}
	}
	if g.scanned == len(g.sectors)-g.size.Corrupted {
		g.win()
	}
}

// lay places the corrupted sectors away from the first scan and its
// neighbours, drawn from the free sectors in row-major order.
func (g *Game) lay(first Cell) {
	var free []Cell
	for row := range g.size.Rows {
		for col := range g.size.Cols {
			if abs(col-first.Col) > 1 || abs(row-first.Row) > 1 {
				free = append(free, Cell{col, row})
			}
		}
	}
	for range g.size.Corrupted {
		i := g.rng.Intn(len(free))
		g.at(free[i]).Corrupted = true
		free = append(free[:i], free[i+1:]...)
	}
	for row := range g.size.Rows {
		for col := range g.size.Cols {
			c := Cell{col, row}
			for _, n := range g.neighbours(c) {
				if g.at(n).Corrupted {
					g.at(c).Count++
				}
			}
		}
	}
	g.laid = true
}

func (g *Game) win() {
	par := ParSecondsPerCorrupted * g.size.Corrupted
	g.score += PointsPerCorrupted*g.size.Corrupted + PointsPerSecondSaved*max(0, par-g.Seconds())
	g.cleared++
	g.totalTicks += g.ticks
	g.clearing = ClearDelay
}

func (g *Game) neighbours(c Cell) []Cell {
	var out []Cell
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if n := (Cell{c.Col + dc, c.Row + dr}); (dc != 0 || dr != 0) && g.on(n) {
				out = append(out, n)
			}
		}
	}
	return out
}

func (g *Game) on(c Cell) bool {
	return c.Col >= 0 && c.Col < g.size.Cols && c.Row >= 0 && c.Row < g.size.Rows
}

func (g *Game) clamp(c Cell) Cell {
	return Cell{max(0, min(c.Col, g.size.Cols-1)), max(0, min(c.Row, g.size.Rows-1))}
}

func (g *Game) at(c Cell) *Sector { return &g.sectors[c.Row*g.size.Cols+c.Col] }

// Disk is the disk's number, from 1.
func (g *Game) Disk() int      { return g.disk }
func (g *Game) Cols() int      { return g.size.Cols }
func (g *Game) Rows() int      { return g.size.Rows }
func (g *Game) Corrupted() int { return g.size.Corrupted }
func (g *Game) Flags() int     { return g.flags }

// Sector is the sector at c; one off the disk is a zero Sector.
func (g *Game) Sector(c Cell) Sector {
	if !g.on(c) {
		return Sector{}
	}
	return *g.at(c)
}

func (g *Game) Cursor() Cell { return g.cursor }
func (g *Game) Mode() Mode   { return g.mode }
func (g *Game) Score() int   { return g.score }

// Seconds is the time on this disk since its first scan.
func (g *Game) Seconds() int { return g.ticks / 60 }

// TotalSeconds is the time on every disk cleared, and on this one unless
// it was cleared already.
func (g *Game) TotalSeconds() int {
	if g.clearing > 0 {
		return g.totalTicks / 60
	}
	return (g.totalTicks + g.ticks) / 60
}

// Cleared is how many disks were cleared.
func (g *Game) Cleared() int { return g.cleared }

// Clearing reports the pause after a cleared disk, before the next.
func (g *Game) Clearing() bool { return g.clearing > 0 }

// Lost reports that a corrupted sector was scanned, at Hit.
func (g *Game) Lost() bool { return g.lost }
func (g *Game) Hit() Cell  { return g.hit }

// Over reports the end of the run, once the corrupted sectors were shown.
func (g *Game) Over() bool { return g.lost && g.shown >= RevealTicks }

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
