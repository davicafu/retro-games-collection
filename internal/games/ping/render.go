package ping

import (
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

const (
	glyphBall   = '●'
	glyphBottom = '▀' // your paddle, hugging the bottom border
	glyphTop    = '▄' // the rival's, hugging the top border
	glyphNet    = '╌'
)

// Colours follow the collection: the player cyan, the rival red.
const (
	colorBottom = render.ColorCyan
	colorTop    = render.ColorRed
	colorBall   = render.ColorWhite
	colorNet    = render.ColorBlue
)

// Draw renders the HUD, the net, both paddles and the ball.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, CourtWidth, CourtHeight)
	bottom, top := g.Points()
	hud := fmt.Sprintf("Set %d  You %d-%d AI  Score: %d", g.Set(), bottom, top, g.Score())
	if g.TwoPlayer() {
		hud = fmt.Sprintf("2P   Top %d - %d Bottom", top, bottom)
	}
	f.Draw(screen, hud)

	for col := 0; col < CourtWidth; col += 2 {
		set(screen, f, col, CourtHeight/2, glyphNet, colorNet)
	}
	if g.Serving() {
		title := fmt.Sprintf("SET %d", g.Set())
		if g.TwoPlayer() {
			title = "2 PLAYERS"
		}
		centred(screen, f, CourtHeight/2-3, title)
		centred(screen, f, CourtHeight/2+3, fmt.Sprintf("first to %d", PointsToWin))
	}

	bx, tx := g.Paddles()
	for i := 0; i < PaddleWidth; i++ {
		set(screen, f, bx+i, CourtHeight-1, glyphBottom, colorBottom)
		set(screen, f, tx+i, 0, glyphTop, colorTop)
	}
	if col, row := g.BallCell(); row >= 0 && row < CourtHeight {
		set(screen, f, col, row, glyphBall, colorBall)
	}
}

func set(screen render.Screen, f render.Frame, col, row int, glyph rune, color render.Color) {
	x, y := f.Cell(col, row)
	screen.SetCell(x, y, render.Cell{Rune: glyph, Color: color})
}

// centred writes text centred on a court row.
func centred(screen render.Screen, f render.Frame, row int, text string) {
	x, y := f.Cell((CourtWidth-len([]rune(text)))/2, row)
	render.WriteText(screen, x, y, text)
}
