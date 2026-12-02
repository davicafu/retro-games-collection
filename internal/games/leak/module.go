package leak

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

// round adapts Game to session.Round: the arrows (and WASD) steer the leak;
// when a frame holds several, the last one wins.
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

// OverTitle names the end of the round: the garbage collectors freed the leak.
func (r round) OverTitle() string { return "COLLECTED" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Level: %d", r.Level()),
	)}
}

// Module wires Leak into the runtime with injected clock, screen, input and RNG.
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
	newGame := func() *Game { return NewGame(Config{Maps: Maps, Rand: m.rng}) }
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(func() session.Round { return round{newGame()} }, session.WithBoard(m.board)))
}

var _ session.Helper = round{}
var _ session.SpanishHelper = round{}

// Help explains the goal, the collectors and the malloc, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("You are %s: eat every byte %c", spriteLeak, glyphByte),
			fmt.Sprintf("Bytes %c 10, mallocs %c 50 points", glyphByte, glyphMalloc),
			fmt.Sprintf("Collectors %s %s %s cost a life %c", spriteCollector[KindTracer], spriteCollector[KindInterceptor], spriteCollector[KindWanderer], glyphLife),
		),
		overlay.Text(
			fmt.Sprintf("A malloc makes them flee %s: eat", spriteFleeing),
			"them for 100, 200, 400 points",
			fmt.Sprintf("They blink %s as it wears off", spriteWearing),
		),
		overlay.Text("Arrows/WASD: move"),
		overlay.Text("P/ESC: pause  ?/H: help  Q: quit"),
	}
}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Eres %s: cómete cada byte %c", spriteLeak, glyphByte),
			fmt.Sprintf("Bytes %c 10, mallocs %c 50 puntos", glyphByte, glyphMalloc),
			fmt.Sprintf("Los colectores %s %s %s", spriteCollector[KindTracer], spriteCollector[KindInterceptor], spriteCollector[KindWanderer]),
			fmt.Sprintf("cuestan una vida %c", glyphLife),
		),
		overlay.Text(
			fmt.Sprintf("Con un malloc huyen %s: cómelos", spriteFleeing),
			"por 100, 200, 400 puntos",
			fmt.Sprintf("Parpadean %s al pasarse el efecto", spriteWearing),
		),
		overlay.Text("Flechas/WASD: mover"),
		overlay.Text("P/ESC: pausa ?/H: ayuda Q: salir"),
	}
}
