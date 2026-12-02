package defrag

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

// round adapts Game to session.Round: left and right (and A/D) shift, up (W)
// rotates, down (S) drops faster, space drops at once and G turns the guides
// on and off. The guides setting is shared by every round of a session.
type round struct {
	*Game
	guides *bool
}

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	var in Input
	for _, a := range frame.Actions {
		switch a {
		case input.ActionLeft:
			in.Shift = -1
		case input.ActionRight:
			in.Shift = 1
		case input.ActionUp:
			in.Rotate = true
		case input.ActionDown:
			in.SoftDrop = true
		case input.ActionSelect:
			in.HardDrop = true
		case input.ActionGuides:
			*r.guides = !*r.guides
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	Draw(screen, r.Game, *r.guides)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: no room left for a fragment.
func (r round) OverTitle() string { return "DISK FULL" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Level: %d", r.Level()),
		fmt.Sprintf("Sectors: %d", r.Sectors()),
	)}
}

// Module wires Defrag into the runtime with injected clock, screen, input and RNG.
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
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(newRounds(m.rng), session.WithBoard(m.board)))
}

// newRounds makes a session's rounds, with the guides on and the setting
// kept from one round to the next.
func newRounds(rng Rand) func() session.Round {
	guides := true
	return func() session.Round { return round{Game: NewGame(Config{Rand: rng}), guides: &guides} }
}

var _ session.Helper = round{}

// Help explains the goal and the scoring, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Fit the falling fragments %s", spriteFragment),
			"Fill a row to free it: 1-4 rows at",
			"once give 100, 400, 900, 1600 × level",
			"It ends when a new one doesn't fit",
			fmt.Sprintf("G: guides %s show where it lands", spriteShadow),
		),
		overlay.Text("←→/AD: move  ↑/W: rotate", "↓/S: drop  Space: slam"),
		overlay.Text("P/ESC: pause  ?/H: help  Q: quit"),
	}
}

var _ session.SpanishHelper = round{}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Encaja los fragmentos que caen %s", spriteFragment),
			"Llena una fila para liberarla; 1-4",
			"a la vez: 100, 400, 900, 1600 × nivel",
			"Acaba cuando uno nuevo no cabe",
			fmt.Sprintf("G: guías %s muestran dónde cae", spriteShadow),
		),
		overlay.Text("←→/AD: mover  ↑/W: girar", "↓/S: bajar  Espacio: de golpe"),
		overlay.Text("P/ESC: pausa  ?/H: ayuda  Q: salir"),
	}
}
