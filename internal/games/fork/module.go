package fork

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

// round adapts Game to session.Round: the arrows (and WASD) walk, when a
// frame holds several the last one wins; space drops a bomb.
type round struct {
	*Game
}

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	var in Input
	for _, a := range frame.Actions {
		switch a {
		case input.ActionUp:
			in.Dir = Up
		case input.ActionDown:
			in.Dir = Down
		case input.ActionLeft:
			in.Dir = Left
		case input.ActionRight:
			in.Dir = Right
		case input.ActionSelect:
			in.Bomb = true
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: the watchdogs killed the process.
func (r round) OverTitle() string { return "PROCESS KILLED" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Level: %d", r.Level()),
	)}
}

// Module wires Fork into the runtime with injected clock, screen, input and RNG.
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
	return rt.Run(ctx, session.New(func() session.Round { return round{newGame()} }, session.WithBoard(m.board)))
}

var _ session.Helper = round{}

// Help explains the goal and the pieces, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Kill every watchdog %s %s, then reach the exit %s", spriteDaemon[KindWanderer], spriteDaemon[KindChaser], spriteExit),
			fmt.Sprintf("%s chase you when they see you in a straight line", spriteDaemon[KindChaser]),
		),
		overlay.Text(
			fmt.Sprintf("Bombs %s blow up in a cross after 2.5 s: they break", spriteBomb),
			fmt.Sprintf("blocks %s (not %s), set off other bombs and kill you too", spriteBlock, spritePillar),
			fmt.Sprintf("%s one more bomb at a time   %s longer blasts", spriteBombUp, spriteRangeUp),
		),
		overlay.Text("Arrows/WASD: move   Space: drop a bomb", "P/ESC: pause   ?/H: this help   Q: quit"),
	}
}

var _ session.SpanishHelper = round{}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Mata a cada vigilante %s %s y luego ve a la salida %s", spriteDaemon[KindWanderer], spriteDaemon[KindChaser], spriteExit),
			fmt.Sprintf("%s te persiguen cuando te ven en línea recta", spriteDaemon[KindChaser]),
		),
		overlay.Text(
			fmt.Sprintf("Las bombas %s estallan en cruz a los 2.5 s: rompen", spriteBomb),
			fmt.Sprintf("bloques %s (no %s), detonan otras y también te matan", spriteBlock, spritePillar),
			fmt.Sprintf("%s una bomba más a la vez   %s explosiones más largas", spriteBombUp, spriteRangeUp),
		),
		overlay.Text("Flechas/WASD: mover   Espacio: soltar una bomba", "P/ESC: pausa   ?/H: esta ayuda   Q: salir"),
	}
}
