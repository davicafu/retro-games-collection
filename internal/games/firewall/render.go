package firewall

import (
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// Every cell is drawn 2 characters wide so the map looks square.
const (
	spritePath   = "░░"
	spriteEntry  = "▒▒"
	spriteServer = "▐▌"
	spriteCursor = "[]"

	spriteFilter   = "▲▲"
	spriteScanner  = "◆◆"
	spriteThrottle = "≈≈"

	spriteProbe = "oo"
	spriteFast  = ">>"
	spriteTough = "OO"
)

// Colours: the packets are hazards, red, lit white when hit; the cursor
// is the player's, cyan; the server the packets are after is yellow.
// Defences have their own colours and light up white as they fire.
const (
	colorPath     = render.ColorWhite
	colorEntry    = render.ColorRed
	colorServer   = render.ColorYellow
	colorCursor   = render.ColorCyan
	colorFilter   = render.ColorGreen
	colorScanner  = render.ColorMagenta
	colorThrottle = render.ColorBlue
	colorFiring   = render.ColorWhite
	colorPacket   = render.ColorRed
	colorHit      = render.ColorWhite
)

var (
	towerSprites  = [...]string{Filter: spriteFilter, Scanner: spriteScanner, Throttle: spriteThrottle}
	towerColors   = [...]render.Color{Filter: colorFilter, Scanner: colorScanner, Throttle: colorThrottle}
	packetSprites = [...]string{Probe: spriteProbe, Fast: spriteFast, Tough: spriteTough}
)

// Draw renders the HUD, the map, the defences, the cursor, the packets and
// a legend of what each key builds under the map.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, 2*g.Width(), g.Height()+1)
	next := "Sending"
	if n := g.NextWaveIn(); n > 0 {
		next = fmt.Sprintf("Next %ds", (n+59)/60)
	}
	f.Draw(screen, fmt.Sprintf("Wave %d  ♥%d  $%d  %s  Score %d", g.Wave(), g.Integrity(), g.Credits(), next, g.Score()))
	set := func(p grid.Point, sprite string, color render.Color) {
		x, y := f.Cell(2*p.X, p.Y)
		render.WriteColoredText(screen, x, y, sprite, color)
	}
	for y := range g.Height() {
		for x := range g.Width() {
			p := grid.Point{X: x, Y: y}
			switch g.Tile(p) {
			case Path:
				set(p, spritePath, colorPath)
			case Entry:
				set(p, spriteEntry, colorEntry)
			case Server:
				set(p, spriteServer, colorServer)
			}
			if t, ok := g.Tower(p); ok {
				color := towerColors[t.Defence]
				switch {
				case p == g.Cursor():
					color = colorCursor
				case t.Firing:
					color = colorFiring
				}
				set(p, towerSprites[t.Defence], color)
			} else if p == g.Cursor() {
				set(p, spriteCursor, colorCursor)
			}
		}
	}
	for _, p := range g.Packets() {
		color := colorPacket
		if p.Hit {
			color = colorHit
		}
		set(p.Cell, packetSprites[p.Kind], color)
	}
	drawLegend(screen, f, g.Height())
}

// drawLegend writes, centred on the row under the map, the key, sprite
// and cost of each defence, and the sell key.
func drawLegend(screen render.Screen, f render.Frame, row int) {
	type part struct {
		text  string
		color render.Color
	}
	var parts []part
	for d := Filter; d <= Throttle; d++ {
		parts = append(parts,
			part{fmt.Sprintf("%d ", d), render.ColorDefault},
			part{towerSprites[d], towerColors[d]},
			part{fmt.Sprintf(" $%d   ", Cost(d)), render.ColorDefault})
	}
	parts = append(parts, part{"x sell", render.ColorDefault})
	width := 0
	for _, p := range parts {
		width += len([]rune(p.text))
	}
	x, y := f.Cell((f.Width-width)/2, row)
	for _, p := range parts {
		render.WriteColoredText(screen, x, y, p.text, p.color)
		x += len([]rune(p.text))
	}
}
