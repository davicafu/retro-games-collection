package sokoban

import (
	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// Every map cell is two columns wide, so it looks square, as in the other
// grid games. Walls are shaded and boxes solid, so they tell apart without
// colour too.
const (
	spriteWall   = "▓▓"
	spriteTarget = "▗▖"
	spriteBox    = "██"
	spritePlayer = "▟▙"

	colorWall   = render.ColorBlue
	colorTarget = render.ColorYellow
	colorBox    = render.ColorYellow
	colorPlaced = render.ColorGreen // a box on its target
	colorPlayer = render.ColorCyan
)

// BoardCols and BoardRows size the playfield: the same for every level, as
// in the other games, with room for the largest map (12×8 cells, two
// columns each) and the HUD above it.
const (
	BoardCols = 36
	BoardRows = 10
)

// DrawIn draws the map centred in the playfield of f.
func DrawIn(screen render.Screen, f render.Frame, g *Game) {
	left, top := (f.Width-2*g.Width)/2, (f.Height-g.Height)/2
	boxes := make(map[grid.Point]bool, len(g.Boxes))
	for _, b := range g.Boxes {
		boxes[b] = true
	}
	targets := make(map[grid.Point]bool, len(g.Targets))
	for _, t := range g.Targets {
		targets[t] = true
	}
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			p := grid.Point{X: x, Y: y}
			sprite, color := "", render.ColorDefault
			switch {
			case g.Player == p:
				sprite, color = spritePlayer, colorPlayer
			case boxes[p] && targets[p]:
				sprite, color = spriteBox, colorPlaced
			case boxes[p]:
				sprite, color = spriteBox, colorBox
			case targets[p]:
				sprite, color = spriteTarget, colorTarget
			case g.isWall(p):
				sprite, color = spriteWall, colorWall
			default:
				continue
			}
			sx, sy := f.Cell(left+2*x, top+y)
			render.WriteColoredText(screen, sx, sy, sprite, color)
		}
	}
}
