package snake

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

// crashTicks is how many ticks (120 ms each) the crash shows, lit yellow,
// before the round is over and the end overlay covers the board.
const crashTicks = 8

// round adapts Game to session.Round: arrow keys steer, every tick moves.
// shown counts the ticks the crash has been on screen.
type round struct {
	*Game
	shown *int
}

func newRound(g *Game) round { return round{Game: g, shown: new(int)} }

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	if r.Dead() {
		*r.shown++
		return nil
	}
	for _, action := range frame.Actions {
		switch action {
		case input.ActionUp:
			r.direction = DirectionUp
		case input.ActionDown:
			r.direction = DirectionDown
		case input.ActionLeft:
			r.direction = DirectionLeft
		case input.ActionRight:
			r.direction = DirectionRight
		}
	}
	return r.Game.Update(r.direction)
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	Draw(screen, r.Score(), r.Body(), r.Food(), r.Crash())
	return nil
}

func (r round) Over() bool { return r.Dead() && *r.shown >= crashTicks }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(fmt.Sprintf("Score: %d", r.Score()))}
}

type Module struct {
	clock    clock.Clock
	screen   render.Screen
	provider input.Provider
	selector FoodSelector
	board    session.Board
}

func NewModule(clk clock.Clock, screen render.Screen, provider input.Provider, selector FoodSelector) Module {
	return Module{clock: clk, screen: screen, provider: provider, selector: selector}
}

// WithBoard gives the module its game's high score table.
func (m Module) WithBoard(b session.Board) Module {
	m.board = b
	return m
}

func (m Module) Run(ctx context.Context) error {
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(func() session.Round {
		return newRound(NewGame(Config{
			Width: boardWidth, Height: boardHeight, Start: Position{X: 1, Y: 1},
			Food:     []Position{{X: 4, Y: 1}},
			Selector: m.selector,
		}))
	}, session.WithBoard(m.board)))
}

var _ session.Helper = round{}
var _ session.SpanishHelper = round{}

// Help explains the goal and the snake, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Eat the food %c to grow %c by one", glyphFood, glyphBody),
			"+1 point for each piece eaten",
			"Hitting a wall or yourself ends it",
		),
		overlay.Text("Arrows/WASD: turn"),
		overlay.Text("P/ESC: pause  ?/H: help  Q: quit"),
	}
}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Come la comida %c: %c crece en uno", glyphFood, glyphBody),
			"+1 punto por cada pieza comida",
			"Chocar con un muro o contigo acaba",
		),
		overlay.Text("Flechas/WASD: girar"),
		overlay.Text("P/ESC: pausa  ?/H: ayuda  Q: salir"),
	}
}
