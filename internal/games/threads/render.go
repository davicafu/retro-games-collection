package threads

import (
	"fmt"
	"strings"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// Every cell is drawn 2 characters wide so the level looks square.
const (
	spriteSoft  = "▒▒"
	spriteMetal = "██"
	spriteFork  = "╦╦"
	spriteJoin  = "╠╣"
	spriteFault = "^^"

	spriteWalkerRight  = "-►"
	spriteWalkerLeft   = "◄-"
	spriteDigger       = "▼▼"
	spriteBlocker      = "◄►"
	spriteBuilderRight = "/►"
	spriteBuilderLeft  = "◄\\"
	spriteCursor       = "[]"

	glyphLife = '♥'
)

// Colours: faults that kill are red, the join the threads are after is
// yellow, and what the player controls, the cursor and the selected
// thread, is cyan.
const (
	colorSoft     = render.ColorBlue
	colorMetal    = render.ColorWhite
	colorFork     = render.ColorGreen
	colorJoin     = render.ColorYellow
	colorFault    = render.ColorRed
	colorThread   = render.ColorGreen
	colorSelected = render.ColorCyan
	colorCursor   = render.ColorCyan
)

// Draw renders the HUD, the level, the cursor and the threads.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, 2*g.Width(), g.Height())
	secs := (g.TimeLeft() + 59) / 60
	f.Draw(screen, fmt.Sprintf("Level %d  Saved %d/%d  Dig %d  Block %d  Build %d  %d:%02d  Score %d  %s",
		g.Level(), g.Saved(), g.Required(), g.Allowance(JobDig), g.Allowance(JobBlock), g.Allowance(JobBuild),
		secs/60, secs%60, g.Score(), strings.Repeat(string(glyphLife), g.Lives())))
	set := func(p grid.Point, sprite string, color render.Color) {
		x, y := f.Cell(2*p.X, p.Y)
		render.WriteColoredText(screen, x, y, sprite, color)
	}
	for y := 0; y < g.Height(); y++ {
		for x := 0; x < g.Width(); x++ {
			p := grid.Point{X: x, Y: y}
			switch g.Tile(p) {
			case Soft:
				set(p, spriteSoft, colorSoft)
			case Metal:
				set(p, spriteMetal, colorMetal)
			case Fork:
				set(p, spriteFork, colorFork)
			case Join:
				set(p, spriteJoin, colorJoin)
			case Fault:
				set(p, spriteFault, colorFault)
			}
		}
	}
	set(g.Cursor(), spriteCursor, colorCursor)
	sel := g.selected()
	for i, t := range g.threads {
		color := colorThread
		if i == sel {
			color = colorSelected
		}
		set(t.Pos, threadSprite(t), color)
	}
}

func threadSprite(t Thread) string {
	switch t.Job {
	case JobDig:
		return spriteDigger
	case JobBlock:
		return spriteBlocker
	case JobBuild:
		if t.Dir < 0 {
			return spriteBuilderLeft
		}
		return spriteBuilderRight
	}
	if t.Dir < 0 {
		return spriteWalkerLeft
	}
	return spriteWalkerRight
}
