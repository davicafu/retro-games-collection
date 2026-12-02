package burst

import (
	"context"
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/runtime"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

// round adapts Game to session.Round: left and right (and A/D) turn the
// aim, space or up (W, a swipe up) fires; a tap aims at the tapped point
// and fires. frame is where the last render put the playfield, to find the
// tapped cell.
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
			in.Turn--
		case input.ActionRight:
			in.Turn++
		case input.ActionSelect, input.ActionUp:
			in.Fire = true
		}
	}
	in.Turn = max(-1, min(in.Turn, 1))
	if n := len(frame.Taps); n > 0 {
		if col, row, ok := r.frame.At(frame.Taps[n-1].X, frame.Taps[n-1].Y); ok {
			in.Aim, in.Fire = &Cell{Col: col, Row: row}, true
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	*r.frame = render.CenterFrame(screen, Width, Rows)
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: the cluster reached the line.
func (r round) OverTitle() string { return "CLUSTER OVERFLOW" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Level: %d", r.Level()),
	)}
}

// Module wires Burst into the runtime with injected clock, screen, input and RNG.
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
			"Clear every packet to pass the level",
			fmt.Sprintf("3+ of a colour touching pop: %s %s", sprites[Red], sprites[Yellow]),
			"Packets cut loose fall for a bonus",
		),
		overlay.Text(
			fmt.Sprintf("Aim the launcher %c%s%c by the dots %c", glyphArmLeft, sprites[Green], glyphArmRight, glyphGuide),
			"and fire; shots bounce off the sides",
			fmt.Sprintf("next %s is the packet after this one", sprites[Blue]),
			fmt.Sprintf("The ceiling %c drops every few shots", glyphCeiling),
			fmt.Sprintf("A packet on the line %c%c%c ends the run", glyphLine, glyphLine, glyphLine),
		),
		overlay.Text(
			"←→/AD: aim, hold to sweep",
			"Space/↑/W: fire   Tap: aim and fire",
			"P/ESC: pause  ?/H: help  Q: quit",
		),
	}
}

// SpanishHelp is Help in Spanish, line for line.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Pasa de nivel sin dejar ni un paquete",
			fmt.Sprintf("3+ de un color juntos explotan: %s %s", sprites[Red], sprites[Yellow]),
			"Los paquetes sueltos caen y dan bonus",
		),
		overlay.Text(
			fmt.Sprintf("Apunta el cañón %c%s%c con los puntos %c", glyphArmLeft, sprites[Green], glyphArmRight, glyphGuide),
			"y dispara; rebotan en los laterales",
			fmt.Sprintf("next %s es el paquete que sigue", sprites[Blue]),
			fmt.Sprintf("El techo %c baja cada pocos disparos", glyphCeiling),
			fmt.Sprintf("Un paquete en la línea %c%c%c: fin", glyphLine, glyphLine, glyphLine),
		),
		overlay.Text(
			"←→/AD: apuntar, mantén para barrer",
			"Espacio/↑/W: disparar",
			"Toca: apuntar y disparar",
			"P/ESC: pausa  ?/H: ayuda  Q: salir",
		),
	}
}
