package fork

import (
	"fmt"
	"strings"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// Every arena cell is drawn 2 characters wide so the arena looks square.
// The arena's solid border is not drawn: the box around the playfield
// stands for it.
const (
	spritePlayer  = "▐▌"
	spritePillar  = "██"
	spriteBlock   = "░░"
	spriteBomb    = "◖◗"
	spriteFire    = "▓▓"
	spriteBombUp  = "B+"
	spriteRangeUp = "R+"
	spriteExit    = "[]"

	glyphLife   = '♥'
	bannerReady = " READY "
)

var spriteDaemon = [...]string{KindWanderer: "▚▞", KindChaser: "▛▜"}

// Colours follow the collection: the player cyan, hazards red, pickups and
// the player's bombs yellow. The exit turns green once it leads on.
const (
	colorPlayer   = render.ColorCyan
	colorHazard   = render.ColorRed
	colorPickup   = render.ColorYellow
	colorExitOpen = render.ColorGreen
)

// Draw renders the HUD, the arena, the READY banner and the pieces.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, 2*(g.Width()-2), g.Height()-2)
	f.Draw(screen, fmt.Sprintf("Level %d   Score: %d   %s   Bombs %d   Range %d",
		g.Level(), g.Score(), strings.Repeat(string(glyphLife), g.Lives()), g.Capacity(), g.Range()))

	for y := 1; y < g.Height()-1; y++ {
		for x := 1; x < g.Width()-1; x++ {
			drawCell(screen, f, g, grid.Point{X: x, Y: y})
		}
	}
	// The banner goes first so the pieces stay visible on top of it.
	if !g.Started() {
		x, y := f.Cell((f.Width-len(bannerReady))/2, f.Height/2)
		render.WriteText(screen, x, y, bannerReady)
	}
	for _, b := range g.Bombs() {
		drawSprite(screen, f, b.Cell, spriteBomb, colorPickup)
	}
	for _, d := range g.Daemons() {
		drawSprite(screen, f, d.Cell, spriteDaemon[d.Kind], colorHazard)
	}
	drawSprite(screen, f, g.Player(), spritePlayer, colorPlayer)
}

func drawCell(screen render.Screen, f render.Frame, g *Game, p grid.Point) {
	switch {
	case g.Fire(p):
		drawSprite(screen, f, p, spriteFire, colorHazard)
	case g.Tile(p) == TilePillar:
		drawSprite(screen, f, p, spritePillar, render.ColorDefault)
	case g.Tile(p) == TileBlock:
		drawSprite(screen, f, p, spriteBlock, render.ColorDefault)
	case g.Item(p) == ItemBomb:
		drawSprite(screen, f, p, spriteBombUp, colorPickup)
	case g.Item(p) == ItemRange:
		drawSprite(screen, f, p, spriteRangeUp, colorPickup)
	case g.Item(p) == ItemExit:
		color := render.ColorDefault
		if g.ExitOpen() {
			color = colorExitOpen
		}
		drawSprite(screen, f, p, spriteExit, color)
	}
}

func drawSprite(screen render.Screen, f render.Frame, p grid.Point, sprite string, color render.Color) {
	x, y := f.Cell(2*(p.X-1), p.Y-1)
	render.WriteColoredText(screen, x, y, sprite, color)
}
