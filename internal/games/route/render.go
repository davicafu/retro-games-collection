package route

import (
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// PlayCols is the playfield's width: the grid, each cell 3 characters wide
// so a cable reads clearly, a separator and the panel with the queue and
// the countdown.
const (
	cellW    = 3
	panelX   = Cols*cellW + 1
	PlayCols = panelX + 5
)

var spritePiece = map[Piece]string{
	None:       " · ",
	Horizontal: "═══", Vertical: " ║ ",
	NorthEast: " ╚═", NorthWest: "═╝ ",
	SouthEast: " ╔═", SouthWest: "═╗ ",
	Cross: "═╬═",
}

// spriteSource points the way the source pours.
var spriteSource = map[grid.Point]string{North: " ▲ ", East: " ►═", South: " ▼ ", West: "═◄ "}

const (
	spriteCursor = "[ ]"
	glyphLeak    = '≈'
	glyphNext    = '►'
)

// Colours follow the collection: the player's cursor and next cable cyan,
// a leak red. The data stream is green.
const (
	colorCursor = render.ColorCyan
	colorHazard = render.ColorRed
	colorStream = render.ColorGreen
)

// Draw renders the HUD, the grid with the stream through it, the cursor
// and the panel.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, PlayCols, Rows)
	f.Draw(screen, fmt.Sprintf("Level %d  Score %d  Route %d/%d", g.Level(), g.Score(), g.Crossed(), g.Required()))
	put := func(col, row int, text string, color render.Color) {
		x, y := f.Cell(col, row)
		render.WriteColoredText(screen, x, y, text, color)
	}

	src, out := g.Source()
	for y := range Rows {
		for x := range Cols {
			c := grid.Point{X: x, Y: y}
			sprite := spritePiece[g.Piece(c)]
			if c == src {
				sprite = spriteSource[out]
			}
			put(cellW*x, y, sprite, render.ColorDefault)
		}
	}
	trail := g.Trail()
	for i, fill := range trail {
		stage := cellW
		if i == len(trail)-1 && !g.Leaking() {
			done, of := g.Progress()
			stage = 1 + done*cellW/of
		}
		drawFill(fill, stage, []rune(spriteOf(g, fill.Cell)), put)
	}
	if c := g.Cursor(); g.Piece(c) == None {
		put(cellW*c.X, c.Y, spriteCursor, colorCursor)
	} else {
		put(cellW*c.X, c.Y, spriteOf(g, c), colorCursor)
	}
	if at, onGrid := g.Leak(); g.Leaking() && onGrid {
		put(cellW*at.X, at.Y, string([]rune{glyphLeak, glyphLeak, glyphLeak}), colorHazard)
	}

	for y := range Rows {
		put(panelX-1, y, "│", render.ColorDefault)
	}
	put(panelX, 0, "Next", render.ColorDefault)
	for i, p := range g.Queue() {
		if i == 0 {
			put(panelX, 1, string(glyphNext)+spritePiece[p], colorCursor)
			continue
		}
		put(panelX+1, 1+i, spritePiece[p], render.ColorDefault)
	}
	put(panelX, Rows-2, "Flow", render.ColorDefault)
	switch {
	case g.Rushed():
		put(panelX, Rows-1, "fast", colorStream)
	case g.Flowing():
		put(panelX, Rows-1, " on", colorStream)
	default:
		put(panelX, Rows-1, fmt.Sprintf("%3ds", (g.Countdown()+59)/60), render.ColorDefault)
	}

	if g.Leaking() && g.Passed() {
		banner := fmt.Sprintf("LEVEL %d ROUTED", g.Level())
		put((Cols*cellW-len(banner))/2, Rows/2-1, banner, render.ColorYellow)
	}
}

func spriteOf(g *Game, c grid.Point) string {
	if src, out := g.Source(); c == src {
		return spriteSource[out]
	}
	return spritePiece[g.Piece(c)]
}

// drawFill colours the characters of a pass the stream has reached: stage
// 1 to 3, from the side it came in by. The middle character is on every
// way through; a side character only on the ways that open to that side.
func drawFill(f Fill, stage int, sprite []rune, put func(col, row int, text string, color render.Color)) {
	for x := range cellW {
		var order int
		switch f.In {
		case West:
			order = x
		case East:
			order = cellW - 1 - x
		default: // from the north, the south or the source: the middle first
			order = 2 * abs(x-1)
		}
		onPath := x == 1 || x == 0 && (f.In == West || f.Out == West) || x == 2 && (f.In == East || f.Out == East)
		if onPath && order < stage {
			put(cellW*f.Cell.X+x, f.Cell.Y, string(sprite[x]), colorStream)
		}
	}
}

func abs(n int) int { return max(n, -n) }
