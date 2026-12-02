package burst

import (
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/motion"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

const (
	glyphGuide   = '·'
	glyphLine    = '-'
	glyphCeiling = '▒'
	// The launcher's arms either side of the loaded packet.
	glyphArmLeft  = '╱'
	glyphArmRight = '╲'
)

// sprites draw each colour's packet, two columns wide, with its own
// shape: a cell has only a foreground colour, so the shape tells the
// colours apart even without it.
var sprites = [...]string{
	Red: "()", Yellow: "[]", Green: "{}", Blue: "<>", Magenta: "/\\", White: "||",
}

var colours = [...]render.Color{
	Red: render.ColorRed, Yellow: render.ColorYellow, Green: render.ColorGreen,
	Blue: render.ColorBlue, Magenta: render.ColorMagenta, White: render.ColorWhite,
}

// The player's launcher and aim guide are cyan, as in the collection.
const colorPlayer = render.ColorCyan

// Draw renders the HUD, the lowered ceiling, the line, the cluster, the
// shot in flight, the aim guide and the launcher with the next packet.
func Draw(screen render.Screen, g *Game) {
	f := render.CenterFrame(screen, Width, Rows)
	set := func(col, row int, r rune, color render.Color) {
		if col < 0 || col >= Width || row < 0 || row >= Rows {
			return
		}
		x, y := f.Cell(col, row)
		screen.SetCell(x, y, render.Cell{Rune: r, Color: color})
	}
	packet := func(col, row int, colour Colour) {
		for i, r := range sprites[colour] {
			set(col+i, row, r, colours[colour])
		}
	}

	f.Draw(screen, fmt.Sprintf("Lv %d  Score: %d", g.Level(), g.Score()))
	for col := range Width {
		for row := range g.Drop() {
			set(col, row, glyphCeiling, render.ColorDefault)
		}
		set(col, LineRow, glyphLine, render.ColorDefault)
	}
	if g.Fresh() {
		text := fmt.Sprintf("LEVEL %d", g.Level())
		// Above the reach of the aim guide, below the deepest start.
		x, y := f.Cell((Width-len(text))/2, LineRow-GuideDots-2)
		render.WriteText(screen, x, y, text)
	}
	for r := range Rows {
		for c := range Cols {
			if colour := g.At(r, c); colour != None {
				p := g.Centre(r, c)
				packet((p.X-CellW/2)/CellW, p.Y/CellH, colour)
			}
		}
	}
	from := launcher()
	if s, flying := g.Shot(); flying {
		packet((s.Pos.X-CellW/2)/CellW, s.Pos.Y/CellH, s.Colour)
	} else {
		v := aims[g.Aim()+AimLimit]
		for k := 1; k <= GuideDots; k++ {
			p := from.Add(v.Scale(k*Diameter, motion.Unit))
			set(p.X/CellW, p.Y/CellH, glyphGuide, colorPlayer)
		}
	}
	col, row := from.X/CellW, Rows-1
	set(col-1, row, glyphArmLeft, colorPlayer)
	if _, flying := g.Shot(); !flying {
		packet(col, row, g.Loaded())
	}
	set(col+2, row, glyphArmRight, colorPlayer)
	x, y := f.Cell(Width-7, row)
	render.WriteText(screen, x, y, "next ")
	packet(Width-2, row, g.Next())
}
