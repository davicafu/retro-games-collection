package trace

import (
	"context"
	"fmt"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/runtime"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

// TickPeriod is how often the loop reads the keys and advances the game.
const TickPeriod = time.Second / 60

var dirOf = map[input.Action]Dir{
	input.ActionUp: Up, input.ActionDown: Down, input.ActionLeft: Left, input.ActionRight: Right,
}

// round adapts Game to session.Round. Alone, the arrows and WASD steer
// you; with two players the arrow keys steer P1 and the typed WASD P2.
// Keys 1 and 2 start a match for one or two players.
type round struct {
	*Game
}

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	for _, ch := range frame.Text {
		switch ch {
		case '1':
			r.SetPlayers(1)
		case '2':
			r.SetPlayers(2)
		}
	}
	if r.Players() == 2 {
		r.steer(0, input.WithoutTyping(frame).Actions)
		for _, ch := range frame.Text {
			r.steer(1, []input.Action{input.RuneAction(ch)})
		}
	} else {
		r.steer(0, frame.Actions)
	}
	r.Step()
	return nil
}

func (r round) steer(player int, actions []input.Action) {
	for _, a := range actions {
		if d, ok := dirOf[a]; ok {
			r.Turn(player, d)
		}
	}
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end: your signal lost, or the winner of a match.
func (r round) OverTitle() string {
	if r.Players() == 2 {
		if p1, _ := r.Wins(); p1 == WinsToMatch {
			return "P1 WINS"
		}
		return "P2 WINS"
	}
	return "SIGNAL LOST"
}

// Result is the round's entry for the high score table; a two-player match
// scores nothing, so it goes on no table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

func (r round) Summary() []overlay.Section {
	if r.Players() == 2 {
		p1, p2 := r.Wins()
		return []overlay.Section{overlay.Text(fmt.Sprintf("P1 %d : %d P2", p1, p2))}
	}
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Level: %d", r.Level()),
	)}
}

var (
	_ session.Ranked        = round{}
	_ session.Helper        = round{}
	_ session.SpanishHelper = round{}
	_ session.OverTitler    = round{}
)

// Help explains the goal and the pieces, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("You %c leave a solid trail %c%c%c", glyphHead[Right], '━', '━', '┛'),
			"behind you, and so do the rivals.",
			"Hitting a trail or the wall crashes.",
		),
		overlay.Text(
			"Rivals (red) steer for open space",
			"and try to cut you off. Outlast them",
			"all to clear the round: more join.",
			fmt.Sprintf("%d lives; a crash shows as %c", Lives, glyphCrash),
		),
		overlay.Text(
			"Arrows/WASD: turn",
			"2: two players, P1 arrows, P2 WASD",
			fmt.Sprintf("   first to %d rounds; 1: back", WinsToMatch),
			"P/ESC: pause  ?/H: help  Q: quit",
		),
	}
}

// SpanishHelp is Help in Spanish, line for line.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Tú %c dejas un rastro sólido %c%c%c", glyphHead[Right], '━', '━', '┛'),
			"detrás, y los rivales también.",
			"Si tocas un rastro o la pared, chocas.",
		),
		overlay.Text(
			"Rivales (rojo) buscan espacio libre",
			"e intentan cerrarte el paso. Sobrevive",
			"a todos y pasas de ronda: vienen más.",
			fmt.Sprintf("%d vidas; un choque se ve como %c", Lives, glyphCrash),
		),
		overlay.Text(
			"Flechas/WASD: girar",
			"2: dos jugadores, P1 flechas, P2 WASD",
			fmt.Sprintf("   el primero a %d rondas; 1: volver", WinsToMatch),
			"P/ESC: pausa  ?/H: ayuda  Q: salir",
		),
	}
}

// Module wires Trace into the runtime with injected clock, screen, input
// and RNG.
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
	return rt.Run(ctx, session.New(func() session.Round {
		return round{NewGame(Config{Rand: m.rng})}
	}, session.WithBoard(m.board)))
}
