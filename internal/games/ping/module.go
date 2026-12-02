package ping

import (
	"context"
	"fmt"
	"strings"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/runtime"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

// round adapts Game to session.Round. Against the rival, the arrows or A/D
// move your paddle. With two players on one keyboard, typed A/D move the top
// paddle and the real arrow keys the bottom one. Typing 2 starts a
// two-player match, 1 a match against the rival.
type round struct {
	*Game
}

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	for _, c := range frame.Text {
		switch c {
		case '1':
			r.restart(false)
		case '2':
			r.restart(true)
		}
	}
	var in Input
	actions := frame.Actions
	if r.TwoPlayer() {
		actions = input.WithoutTyping(frame).Actions
		for _, c := range frame.Text {
			switch c {
			case 'a', 'A':
				in.Top--
			case 'd', 'D':
				in.Top++
			}
		}
	}
	for _, a := range actions {
		switch a {
		case input.ActionLeft:
			in.Bottom--
		case input.ActionRight:
			in.Bottom++
		}
	}
	in.Bottom, in.Top = sign(in.Bottom), sign(in.Top)
	r.Step(in)
	return nil
}

// restart starts a new match in place, against the rival or a second player.
func (r round) restart(two bool) { *r.Game = *NewGame(Config{Rand: r.rng, TwoPlayer: two}) }

func (r round) Render(_ context.Context, screen render.Screen) error {
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end: your link went down, or who won the match.
func (r round) OverTitle() string {
	switch {
	case !r.TwoPlayer():
		return "LINK DOWN"
	case r.BottomWon():
		return "BOTTOM WINS"
	}
	return "TOP WINS"
}

// Result is the round's entry for the high score table; a two-player
// match scores nothing, so it never enters it.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

func (r round) Summary() []overlay.Section {
	bottom, top := r.Points()
	if r.TwoPlayer() {
		return []overlay.Section{overlay.Text(fmt.Sprintf("Top %d - %d Bottom", top, bottom))}
	}
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Set %d: %d-%d", r.Set(), bottom, top),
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
			"Bounce the packet back; if it gets",
			"past a link, the other side scores.",
			fmt.Sprintf("First to %d wins the set. Sets get", PointsToWin),
			"harder; losing one ends the run.",
		),
		overlay.Text(
			fmt.Sprintf("%s you  %s rival  %c packet", strings.Repeat(string(glyphBottom), PaddleWidth), strings.Repeat(string(glyphTop), PaddleWidth), glyphBall),
			"Hit it off-centre for a flatter",
			"angle; each return speeds it up.",
		),
		overlay.Text(
			"←→/AD: move (hold to glide)",
			"2: two players, top on A/D and",
			"bottom on ←→    1: back to the AI",
			"P/ESC: pause  ?/H: help  Q: quit",
		),
	}
}

// SpanishHelp is Help in Spanish, line for line.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Devuelve el paquete; si pasa de un",
			"enlace, anota el otro lado.",
			fmt.Sprintf("El primero a %d gana el set. Los sets", PointsToWin),
			"se endurecen; perder uno acaba todo.",
		),
		overlay.Text(
			fmt.Sprintf("%s tú  %s rival  %c paquete", strings.Repeat(string(glyphBottom), PaddleWidth), strings.Repeat(string(glyphTop), PaddleWidth), glyphBall),
			"Golpéalo descentrado para un ángulo",
			"más plano; cada golpe lo acelera.",
		),
		overlay.Text(
			"←→/AD: mover (mantén para deslizar)",
			"2: dos jugadores, arriba con A/D y",
			"abajo con ←→    1: volver a la IA",
			"P/ESC: pausa  ?/H: ayuda  Q: salir",
		),
	}
}

// Module wires Ping into the runtime with injected clock, screen, input and RNG.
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
	newRound := func() session.Round { return round{NewGame(Config{Rand: m.rng})} }
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(newRound, session.WithBoard(m.board)))
}
