package root

import (
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

const (
	glyphPlayer = '@'
	glyphKit    = '+'
)

// tileColors are the tiles in sight; remembered ones are all drawn blue.
var tileColors = map[Tile]render.Color{
	Wall:   render.ColorWhite,
	Floor:  render.ColorDefault,
	Stairs: render.ColorGreen,
}

// Draw renders the HUD, the last message under it and the level as you know
// it: what you see in colour, what you remember in blue, the rest blank.
// Monsters and kits show only in sight. It returns the frame it drew in.
func Draw(screen render.Screen, g *Game) render.Frame {
	f := render.CenterFrame(screen, Cols, Rows)
	f.Draw(screen, fmt.Sprintf("Lvl %d  HP %d/%d  Kits %d  Score %d", g.depth, g.hp, MaxHP, g.kits, g.score))
	render.WriteText(screen, f.X+1, f.Y+1, render.PadRight(g.msg, Cols))
	put := func(p grid.Point, r rune, c render.Color) {
		x, y := f.Cell(p.X, p.Y)
		screen.SetCell(x, y, render.Cell{Rune: r, Color: c})
	}
	for y := range g.tiles {
		for x, tile := range g.tiles[y] {
			switch {
			case g.visible[y][x]:
				put(grid.Point{X: x, Y: y}, rune(tile), tileColors[tile])
			case g.seen[y][x]:
				put(grid.Point{X: x, Y: y}, rune(tile), render.ColorBlue)
			}
		}
	}
	for p := range g.floorKits {
		if g.visible[p.Y][p.X] {
			put(p, glyphKit, render.ColorYellow)
		}
	}
	for _, m := range g.monsters {
		if g.visible[m.pos.Y][m.pos.X] {
			put(m.pos, m.glyph, render.ColorRed)
		}
	}
	put(g.player, glyphPlayer, render.ColorCyan)
	return f
}
