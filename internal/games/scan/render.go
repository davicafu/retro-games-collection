package scan

import (
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// The playfield fits the largest disk, two columns a sector with room for
// the cursor's closing bracket; smaller disks are centred in it, so the
// frame keeps its size from disk to disk.
const (
	PlayfieldCols = 2*MaxCols + 1
	PlayfieldRows = MaxRows
)

const (
	glyphUnscanned = '░'
	glyphClean     = '·'
	glyphFlag      = '◆'
	glyphCorrupted = '●'
	glyphWrongFlag = '×'
)

// Colours follow the collection: the player's cursor cyan, the corrupted
// sectors red, the player's flags yellow.
const (
	colorPlayer = render.ColorCyan
	colorHazard = render.ColorRed
	colorFlag   = render.ColorYellow
)

// countColors tell the numbers apart, away from the colours above.
var countColors = [9]render.Color{
	render.ColorDefault, render.ColorBlue, render.ColorGreen, render.ColorMagenta,
	render.ColorWhite, render.ColorWhite, render.ColorWhite, render.ColorWhite, render.ColorWhite,
}

// Draw renders the HUD, the sectors, the cursor and the banner of a
// cleared disk.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, PlayfieldCols, PlayfieldRows)
	mode := "SCAN"
	if g.Mode() == ModeFlag {
		mode = "FLAG"
	}
	s := g.Seconds()
	f.Draw(screen, fmt.Sprintf("Disk %d  Left %d  %d:%02d  Score %d  %s",
		g.Disk(), g.Corrupted()-g.Flags(), s/60, s%60, g.Score(), mode))

	for row := range g.Rows() {
		for col := range g.Cols() {
			c := Cell{col, row}
			x, y := place(f, g, c)
			screen.SetCell(x, y, sectorCell(g.Sector(c), g.Lost()))
		}
	}

	cursor, color := g.Cursor(), colorPlayer
	if g.Lost() {
		cursor, color = g.Hit(), colorHazard
	}
	x, y := place(f, g, cursor)
	screen.SetCell(x-1, y, render.Cell{Rune: '[', Color: color})
	screen.SetCell(x+1, y, render.Cell{Rune: ']', Color: color})

	if g.Clearing() {
		banner := fmt.Sprintf(" DISK %d CLEAN ", g.Disk())
		x, y := f.Cell((PlayfieldCols-len(banner))/2, PlayfieldRows/2)
		render.WriteColoredText(screen, x, y, banner, colorFlag)
	}
}

// sectorCell is how a sector shows: a lost disk shows every corrupted
// sector and every wrong flag.
func sectorCell(s Sector, lost bool) render.Cell {
	switch {
	case lost && s.Corrupted && !s.Flagged:
		return render.Cell{Rune: glyphCorrupted, Color: colorHazard}
	case lost && s.Flagged && !s.Corrupted:
		return render.Cell{Rune: glyphWrongFlag}
	case s.Flagged:
		return render.Cell{Rune: glyphFlag, Color: colorFlag}
	case !s.Scanned:
		return render.Cell{Rune: glyphUnscanned}
	case s.Count == 0:
		return render.Cell{Rune: glyphClean}
	}
	return render.Cell{Rune: rune('0' + s.Count), Color: countColors[s.Count]}
}

// origin is where the disk starts in the playfield, centred.
func origin(g *Game) (col, row int) {
	return (PlayfieldCols - (2*g.Cols() + 1)) / 2, (PlayfieldRows - g.Rows()) / 2
}

// place is the screen cell of a sector's glyph; the cursor's brackets go
// either side of it.
func place(f render.Frame, g *Game, c Cell) (x, y int) {
	ox, oy := origin(g)
	return f.Cell(ox+2*c.Col+1, oy+c.Row)
}

// sectorAt is the sector shown at a screen cell: its glyph or the blank
// before it.
func sectorAt(f render.Frame, g *Game, x, y int) (Cell, bool) {
	col, row, ok := f.At(x, y)
	ox, oy := origin(g)
	if !ok || col < ox {
		return Cell{}, false
	}
	c := Cell{(col - ox) / 2, row - oy}
	return c, g.on(c)
}
