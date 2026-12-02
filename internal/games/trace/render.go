package trace

import (
	"fmt"
	"unicode/utf8"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

const glyphCrash = '╳'

var glyphHead = map[Dir]rune{Up: '▲', Down: '▼', Left: '◀', Right: '▶'}

// trailGlyph joins the side a cycle came in from with the side it left by.
func trailGlyph(in, out Dir) rune {
	from := reverse(in)
	joins := func(a, b Dir) bool { return (from == a && out == b) || (from == b && out == a) }
	switch {
	case joins(Left, Right):
		return '━'
	case joins(Up, Down):
		return '┃'
	case joins(Down, Right):
		return '┏'
	case joins(Down, Left):
		return '┓'
	case joins(Up, Right):
		return '┗'
	}
	return '┛'
}

// colorOf is a cycle's colour: you cyan, P2 green, the rivals red.
func colorOf(i, players int) render.Color {
	switch {
	case i == 0:
		return render.ColorCyan
	case players == 2:
		return render.ColorGreen
	}
	return render.ColorRed
}

// Draw renders the HUD, the trails and heads, the crashes lit yellow and,
// between arenas, a banner saying what happened.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, Width, Height)
	f.Draw(screen, hud(g))
	if text := banner(g); text != "" {
		x, y := f.Cell((Width-utf8.RuneCountInString(text))/2, Height/2)
		render.WriteColoredText(screen, x, y, text, render.ColorYellow)
	}
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			c := g.cells[y*Width+x]
			if c.owner == 0 {
				continue
			}
			glyph := glyphHead[c.in]
			if c.out != (Dir{}) {
				glyph = trailGlyph(c.in, c.out)
			}
			sx, sy := f.Cell(x, y)
			screen.SetCell(sx, sy, render.Cell{Rune: glyph, Color: colorOf(c.owner-1, g.players)})
		}
	}
	for _, p := range g.crashes {
		if inside(p) {
			drawAt(screen, f, p, render.Cell{Rune: glyphCrash, Color: render.ColorYellow})
		}
	}
}

func drawAt(screen render.Screen, f render.Frame, p grid.Point, c render.Cell) {
	x, y := f.Cell(p.X, p.Y)
	screen.SetCell(x, y, c)
}

func hud(g *Game) string {
	if g.players == 2 {
		return fmt.Sprintf("P1 arrows %d : %d WASD P2", g.wins[0], g.wins[1])
	}
	return fmt.Sprintf("Score: %d  Lives: %d  Level: %d", g.score, g.lives, g.level)
}

func banner(g *Game) string {
	switch {
	case g.over:
		return ""
	case !g.ended && g.wait > 0:
		return " READY "
	case !g.ended:
		return ""
	case g.players == 2:
		alive := g.alive()
		if len(alive) == 0 {
			return " DRAW "
		}
		return fmt.Sprintf(" P%d SCORES ", alive[0]+1)
	case g.cleared:
		return " ROUND CLEAR "
	}
	return " CRASHED "
}
