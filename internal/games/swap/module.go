package swap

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
// cursor, or swap the selected token, the last one winning when a frame
// holds several; space selects. A tap acts on the tapped cell. frame is
// where the last render put the board, to find that cell.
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
			in.Move = grid.Point{X: -1}
		case input.ActionRight:
			in.Move = grid.Point{X: 1}
		case input.ActionUp:
			in.Move = grid.Point{Y: -1}
		case input.ActionDown:
			in.Move = grid.Point{Y: 1}
		case input.ActionSelect:
			in.Select = true
		}
	}
	if n := len(frame.Taps); n > 0 {
		if col, row, ok := r.frame.At(frame.Taps[n-1].X, frame.Taps[n-1].Y); ok {
			in.Tap = &grid.Point{X: col / cellWidth, Y: row / cellHeight}
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	*r.frame = render.CenterFrame(screen, Cols*cellWidth, Rows*cellHeight)
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: the clock ran out.
func (r round) OverTitle() string { return "TIMED OUT" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Best combo: x%d", r.BestCombo()),
	)}
}

// Module wires Swap into the runtime with injected clock, screen, input and RNG.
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

// Help explains the goal, then the swap step by step: players found the
// select-then-arrow swap unclear.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Goal: line up 3 or more equal tokens",
			"in a row or a column: "+strings.Join(glyphToken[:], " "),
			"The line clears and scores points",
		),
		overlay.Text(
			"To swap two tokens side by side:",
			"1. Move the [ ] onto one of them",
			"2. Press Space: it turns ► ◄",
			"3. Press the arrow towards the other",
			"On a phone: tap one, then the other",
			"No line made? The tokens stay put",
		),
		overlay.Text(
			"Tokens above fall into the gap; lines",
			"they make score double, triple...",
			"Cleared tokens add time; the game",
			"ends when the clock runs out",
		),
		overlay.Text("Arrows/WASD: move   Space: pick", "P/ESC: pause  ?/H: help  Q: quit"),
	}
}

var _ session.SpanishHelper = round{}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Objetivo: junta 3 o más fichas iguales",
			"en fila o columna: "+strings.Join(glyphToken[:], " "),
			"La línea desaparece y suma puntos",
		),
		overlay.Text(
			"Para cambiar dos fichas vecinas:",
			"1. Lleva el [ ] a una de ellas",
			"2. Pulsa Espacio: se vuelve ► ◄",
			"3. Pulsa la flecha hacia la otra",
			"En el móvil: toca una y luego la otra",
			"¿No forma línea? Vuelven a su sitio",
		),
		overlay.Text(
			"Las de arriba caen al hueco; si forman",
			"líneas, puntúan doble, triple...",
			"Cada ficha eliminada suma tiempo; la",
			"partida acaba cuando se agota el reloj",
		),
		overlay.Text("Flechas/WASD: mover  Espacio: elegir", "P/ESC: pausa  ?/H: ayuda  Q: salir"),
	}
}
