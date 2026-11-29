package merge

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// Each block is drawn blockCols wide and blockRows tall, with a blank
// column and row around every block.
const (
	blockCols, blockRows = 8, 3
	boardCols            = 1 + Size*(blockCols+1)
	boardRows            = 1 + Size*(blockRows+1)

	glyphEmpty = "·"
	bannerGoal = " 2048 REACHED! "
)

// style is how a block is drawn: the rune it is filled with and its colour.
type style struct {
	fill  rune
	color render.Color
}

// styles gives every block up to the Goal its own look, from 2 upwards:
// light fills for the small blocks, dense ones for the big, and the Goal
// and beyond solid yellow, the collection's prize colour.
var styles = []style{
	{'░', render.ColorWhite}, {'░', render.ColorCyan}, {'░', render.ColorGreen},
	{'░', render.ColorBlue}, {'░', render.ColorMagenta}, {'░', render.ColorRed},
	{'▓', render.ColorCyan}, {'▓', render.ColorGreen}, {'▓', render.ColorBlue},
	{'▓', render.ColorMagenta}, {'█', render.ColorYellow},
}

func styleOf(v int) style {
	k := bits.Len(uint(v)) - 2 // 2 -> 0, 4 -> 1, ...
	return styles[min(k, len(styles)-1)]
}

// Draw renders the HUD and the grid, and announces the Goal on the move
// that makes it.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, boardCols, boardRows)
	hud := fmt.Sprintf("Score: %d  Top: %d", g.Score(), g.Largest())
	if g.CanUndo() {
		hud += "  Undo"
	}
	f.Draw(screen, hud)
	b := g.Board()
	for r := range b {
		for c, v := range b[r] {
			drawBlock(screen, f, r, c, v)
		}
	}
	if g.JustReached() {
		x, y := f.Cell((boardCols-len(bannerGoal))/2, boardRows/2)
		render.WriteColoredText(screen, x, y, bannerGoal, render.ColorYellow)
	}
}

func drawBlock(screen render.Screen, f render.Frame, r, c, v int) {
	x, y := f.Cell(1+c*(blockCols+1), 1+r*(blockRows+1))
	if v == 0 {
		render.WriteText(screen, x+blockCols/2-1, y+blockRows/2, glyphEmpty)
		return
	}
	s := styleOf(v)
	fill := strings.Repeat(string(s.fill), blockCols)
	for i := 0; i < blockRows; i++ {
		render.WriteColoredText(screen, x, y+i, fill, s.color)
	}
	label := " " + strconv.Itoa(v) + " "
	render.WriteColoredText(screen, x+(blockCols-len(label))/2, y+blockRows/2, label, s.color)
}
