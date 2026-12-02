package partition

import (
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

const (
	glyphClaimed = '▒'
	glyphLine    = '░'
	glyphPlayer  = '█'
	glyphScanner = '●'
	glyphCrawler = '■'
)

// Draw renders the HUD and the field: claimed space blue, the player and
// its line cyan, the enemies red, and a crash lit yellow.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, Width, Height)
	f.Draw(screen, fmt.Sprintf("Score %d  Level %d  Lives %d  %d%%/%d%%", g.Score(), g.Level(), g.Lives(), g.Percent(), Goal))
	put := func(p grid.Point, glyph rune, color render.Color) {
		x, y := f.Cell(p.X, p.Y)
		screen.SetCell(x, y, render.Cell{Rune: glyph, Color: color})
	}
	mine := render.ColorCyan
	if g.Crashed() {
		mine = render.ColorYellow
	}
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			switch p := (grid.Point{X: x, Y: y}); g.Kind(p) {
			case Claimed:
				put(p, glyphClaimed, render.ColorBlue)
			case Line:
				put(p, glyphLine, mine)
			}
		}
	}
	for _, c := range g.Crawlers() {
		put(c.Cell, glyphCrawler, render.ColorRed)
	}
	for _, s := range g.Scanners() {
		put(s.Cell, glyphScanner, render.ColorRed)
	}
	put(g.Player(), glyphPlayer, mine)
}
