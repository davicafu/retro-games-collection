package swap

import (
	"fmt"
	"strings"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// Every cell is drawn 4 characters wide and 2 rows tall: a bracket on each
// side for the cursor and a 2×2 token between them, big enough to tap.
const (
	cellWidth  = 4
	cellHeight = 2
)

var (
	glyphToken = [Kinds]string{"◆", "●", "▲", "▼", "■", "♥"}
	tokenColor = [Kinds]render.Color{
		render.ColorRed, render.ColorGreen, render.ColorYellow,
		render.ColorBlue, render.ColorMagenta, render.ColorWhite,
	}
)

// The cursor is the player's, so cyan; a clearing line is a pickup, so
// yellow.
const (
	spriteClearing = "××"
	colorCursor    = render.ColorCyan
	colorClearing  = render.ColorYellow
)

// Draw renders the HUD, the tokens and the cursor.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, Cols*cellWidth, Rows*cellHeight)
	secs := (g.TimeLeft() + 59) / 60
	hud := fmt.Sprintf("Score %d  %d:%02d", g.Score(), secs/60, secs%60)
	if g.Combo() > 1 {
		hud += fmt.Sprintf("  Combo x%d", g.Combo())
	}
	if g.Shuffled() {
		hud += "  Shuffle"
	}
	f.Draw(screen, hud)
	for y := range Rows {
		for x := range Cols {
			p := grid.Point{X: x, Y: y}
			sprite, color := "  ", render.ColorDefault
			switch k := g.Token(p); {
			case g.Clearing(p):
				sprite, color = spriteClearing, colorClearing
			case k != Empty:
				sprite, color = tokenSprite(k), tokenColor[k]
			}
			left, right := " ", " "
			if p == g.Cursor() {
				left, right = "[", "]"
				if g.Selected() {
					left, right = "►", "◄"
				}
			}
			for row := range cellHeight {
				sx, sy := f.Cell(x*cellWidth, y*cellHeight+row)
				render.WriteColoredText(screen, sx, sy, left, colorCursor)
				render.WriteColoredText(screen, sx+1, sy, sprite, color)
				render.WriteColoredText(screen, sx+3, sy, right, colorCursor)
			}
		}
	}
}

func tokenSprite(k Kind) string { return strings.Repeat(glyphToken[k], 2) }
