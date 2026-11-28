package snake

import (
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// Board size, in cells.
const (
	boardWidth  = 12
	boardHeight = 12
)

// Draw renders the HUD, the board in the common centred frame, the snake
// in green and the food in red.
const (
	glyphBody = '█'
	glyphFood = '•'
)

func Draw(screen render.Screen, score int, body []Position, food []Position) {
	f := render.CenterFrame(screen, boardWidth, boardHeight)
	f.Draw(screen, fmt.Sprintf("Score: %d", score))
	put := func(p Position, glyph rune, color render.Color) {
		x, y := f.Cell(p.X, p.Y)
		screen.SetCell(x, y, render.Cell{Rune: glyph, Color: color})
	}
	for _, segment := range body {
		put(segment, glyphBody, render.ColorGreen)
	}
	for _, item := range food {
		put(item, glyphFood, render.ColorRed)
	}
}
