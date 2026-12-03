package snake

import (
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// Board size, in cells. Each cell is drawn two characters wide so it looks
// square, and the snake covers as much screen going up as going sideways.
const (
	boardWidth  = 12
	boardHeight = 12
)

const (
	glyphBody = '█'
	glyphFood = '•'
)

// Draw renders the HUD, the board in the common centred frame, the snake
// in green, the food in red (in its cell's left column) and the crash, if
// any, in yellow.
func Draw(screen render.Screen, score int, body, food, crash []Position) {
	f := render.CenterFrame(screen, 2*boardWidth, boardHeight)
	f.Draw(screen, fmt.Sprintf("Score: %d", score))
	put := func(p Position, glyphs string, color render.Color) {
		x, y := f.Cell(2*p.X, p.Y)
		render.WriteColoredText(screen, x, y, glyphs, color)
	}
	segment := string([]rune{glyphBody, glyphBody})
	for _, p := range body {
		put(p, segment, render.ColorGreen)
	}
	for _, p := range food {
		put(p, string(glyphFood), render.ColorRed)
	}
	for _, p := range crash {
		put(p, segment, render.ColorYellow)
	}
}
