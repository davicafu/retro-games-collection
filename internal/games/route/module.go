package route

import (
	"context"
	"fmt"
	"strings"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/runtime"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

// round adapts Game to session.Round: the arrows (and WASD) move the
// cursor, space lays the next cable and F rushes the stream. A tap on a
// cell puts the cursor there and lays; frame is where the last render put
// the playfield, to find that cell.
type round struct {
	*Game
	frame *render.Frame
}

func newRound(g *Game) round { return round{Game: g, frame: new(render.Frame)} }

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	var in Input
	for _, a := range frame.Actions {
		switch a {
		case input.ActionLeft:
			in.Move.X--
		case input.ActionRight:
			in.Move.X++
		case input.ActionUp:
			in.Move.Y--
		case input.ActionDown:
			in.Move.Y++
		case input.ActionSelect:
			in.Lay = true
		case input.ActionFire:
			in.Rush = true
		}
	}
	in.Move.X, in.Move.Y = max(-1, min(in.Move.X, 1)), max(-1, min(in.Move.Y, 1))
	if n := len(frame.Taps); n > 0 {
		if col, row, ok := r.frame.At(frame.Taps[n-1].X, frame.Taps[n-1].Y); ok && col < Cols*cellW {
			in.Cursor, in.Lay = &grid.Point{X: col / cellW, Y: row}, true
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	*r.frame = render.CenterFrame(screen, PlayCols, Rows)
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: the stream leaked out short of
// its route.
func (r round) OverTitle() string { return "STREAM LOST" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Level: %d", r.Level()),
	)}
}

// Module wires Route into the runtime with injected clock, screen, input and RNG.
type Module struct {
	clock    clock.Clock
	screen   render.Screen
	provider input.Provider
	rng      Rand
	board    session.Board
}

func NewModule(clk clock.Clock, screen render.Screen, provider input.Provider, rng Rand) Module {
	return Module{clock: clk, screen: screen, provider: provider, rng: rng}
}

// WithBoard gives the module its game's high score table.
func (m Module) WithBoard(b session.Board) Module {
	m.board = b
	return m
}

func (m Module) Run(ctx context.Context) error {
	newGame := func() *Game { return NewGame(Config{Rand: m.rng}) }
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(func() session.Round { return newRound(newGame()) }, session.WithBoard(m.board)))
}

var _ session.Helper = round{}
var _ session.SpanishHelper = round{}

// Help explains the goal and the pieces, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Lay cables from the source %s", strings.TrimSpace(spriteSource[East])),
			"for the data stream: it pours out",
			"when Flow counts down to 0s",
		),
		overlay.Text(
			fmt.Sprintf("Cross Route 0/%d cables to pass;", RequiredPieces(1)),
			fmt.Sprintf("the level ends where it leaks %c", glyphLeak),
			"A leak short of Route ends it all",
		),
		overlay.Text(
			fmt.Sprintf("Next %c is the cable you lay:", glyphNext),
			"Cables: "+trimmed(Horizontal, Vertical, NorthEast, NorthWest, SouthEast, SouthWest),
			fmt.Sprintf("Through a cross %s twice: +%d", spritePiece[Cross], PointsCross),
			fmt.Sprintf("Laying over a cable costs %d", PointsReplace),
		),
		overlay.Text("Arrows/WASD: move  Space: lay", "F: flow now, fast", "P/ESC: pause  ?/H: help  Q: quit"),
	}
}

// SpanishHelp is Help in Spanish, line for line.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Tiende cables desde la fuente %s", strings.TrimSpace(spriteSource[East])),
			"para el flujo de datos: sale",
			"cuando Flow baja hasta 0s",
		),
		overlay.Text(
			fmt.Sprintf("Cruza Route 0/%d cables para pasar;", RequiredPieces(1)),
			fmt.Sprintf("el nivel acaba donde se fuga %c", glyphLeak),
			"Una fuga antes de Route acaba todo",
		),
		overlay.Text(
			fmt.Sprintf("Next %c es el cable que tiendes:", glyphNext),
			"Cables: "+trimmed(Horizontal, Vertical, NorthEast, NorthWest, SouthEast, SouthWest),
			fmt.Sprintf("Por un cruce %s dos veces: +%d", spritePiece[Cross], PointsCross),
			fmt.Sprintf("Tender sobre un cable cuesta %d", PointsReplace),
		),
		overlay.Text("Flechas/WASD: mover", "Espacio: tender", "F: flujo ya, rápido", "P/ESC: pausa  ?/H: ayuda  Q: salir"),
	}
}

// trimmed lists the pieces' sprites without their padding.
func trimmed(ps ...Piece) string {
	var out []string
	for _, p := range ps {
		out = append(out, strings.TrimSpace(spritePiece[p]))
	}
	return strings.Join(out, " ")
}
