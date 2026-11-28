package patch

import (
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

const (
	// An exploit's head is a half block so it falls in half-row steps.
	glyphHeadHigh  = '▀'
	glyphHeadLow   = '▄'
	glyphTrail     = '·'
	glyphPatch     = '•'
	glyphCrosshair = '+'
	glyphBurstCore = '▓'
	glyphBurstRim  = '░'

	spriteServer = "▟█▙"
	spriteUplink = "◢▲◣"
	spriteRubble = "▂▁▂"
)

// Colours follow the collection: the player's uplinks and crosshair cyan,
// exploits red, the player's patches and bursts yellow. Servers are blue,
// like Botnet's proxies: what the player protects.
const (
	colorPlayer = render.ColorCyan
	colorHazard = render.ColorRed
	colorShot   = render.ColorYellow
	colorServer = render.ColorBlue
)

// Draw renders the HUD, the exploits and their trails, the patches, the
// bursts, the sites and the crosshair.
func Draw(screen render.Screen, g *Game) {
	cols, rows := g.Cols(), g.Rows()
	f := render.CenterFrame(screen, cols, rows)
	set := func(col, row int, r rune, color render.Color) {
		if col < 0 || col >= cols || row < 0 || row >= rows {
			return
		}
		x, y := f.Cell(col, row)
		screen.SetCell(x, y, render.Cell{Rune: r, Color: color})
	}

	var uplinks []any
	for _, s := range g.Sites() {
		if s.Uplink {
			uplinks = append(uplinks, s.Patches)
		}
	}
	hud := fmt.Sprintf("Wave %d   Score: %d   Patches %d %d %d", append([]any{g.Wave(), g.Score()}, uplinks...)...)
	if g.Spares() > 0 {
		hud += fmt.Sprintf("   Spares %d", g.Spares())
	}
	f.Draw(screen, hud)
	// The banner goes first, above the crosshair's start, so the game stays
	// visible on top of it.
	switch {
	case g.Between():
		centred(screen, f, cols, rows/3, fmt.Sprintf("WAVE %d SECURED", g.Wave()))
		centred(screen, f, cols, rows/3+1, fmt.Sprintf("BONUS %d", g.Bonus()))
	case g.Incoming() == ExploitsAtWave(g.Wave()) && len(g.Exploits()) == 0:
		centred(screen, f, cols, rows/3, fmt.Sprintf("WAVE %d", g.Wave()))
	}

	for _, e := range g.Exploits() {
		fc, fr := e.From.X/CellW, e.From.Y/CellH
		hc, hr := e.Pos.X/CellW, e.Pos.Y/CellH
		// The trail is the straight line of cells from where it entered.
		n := max(abs(hc-fc), abs(hr-fr))
		for i := range n {
			set(fc+(hc-fc)*i/n, fr+(hr-fr)*i/n, glyphTrail, colorHazard)
		}
		head := glyphHeadHigh
		if e.Pos.Y%CellH >= CellH/2 {
			head = glyphHeadLow
		}
		set(hc, hr, head, colorHazard)
	}
	for _, p := range g.Patches() {
		set(p.Pos.X/CellW, p.Pos.Y/CellH, glyphPatch, colorShot)
	}
	for _, b := range g.Bursts() {
		drawBurst(b, set)
	}
	for _, s := range g.Sites() {
		sprite, color := spriteServer, colorServer
		switch {
		case s.Uplink && s.Patches > 0:
			sprite, color = spriteUplink, colorPlayer
		case s.Uplink:
			sprite, color = spriteUplink, render.ColorDefault
		case !s.Up:
			sprite, color = spriteRubble, render.ColorDefault
		}
		for i, r := range []rune(sprite) {
			set(s.Col-1+i, rows-1, r, color)
		}
	}
	c := g.Crosshair()
	set(c.Col, c.Row, glyphCrosshair, colorPlayer)
}

// drawBurst fills the cells whose centre the burst covers, denser in its
// inner half.
func drawBurst(b Burst, set func(col, row int, r rune, color render.Color)) {
	r := b.Radius()
	if r == 0 {
		return
	}
	for row := (b.Pos.Y - r) / CellH; row <= (b.Pos.Y+r)/CellH; row++ {
		for col := (b.Pos.X - r) / CellW; col <= (b.Pos.X+r)/CellW; col++ {
			d := sub(centre(Cell{Col: col, Row: row}), b.Pos)
			switch d2 := d.X*d.X + d.Y*d.Y; {
			case d2 <= r*r/4:
				set(col, row, glyphBurstCore, colorShot)
			case d2 <= r*r:
				set(col, row, glyphBurstRim, colorShot)
			}
		}
	}
}

// centred writes text centred on a playfield row.
func centred(screen render.Screen, f render.Frame, width, row int, text string) {
	x, y := f.Cell((width-len([]rune(text)))/2, row)
	render.WriteText(screen, x, y, text)
}
