package rack

import (
	"context"
	"fmt"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/runtime"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

// round adapts Game to session.Round: arrows (and WASD) walk and climb,
// space jumps and F throws a wrench; of two moves in a frame the last one wins.
type round struct {
	*Game
}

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
			in.Jump = true
		case input.ActionFire:
			in.Throw = true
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

// OverTitle names the end of the round: the data center locked the
// technician out.
func (r round) OverTitle() string { return "ACCESS DENIED" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Level: %d", r.Level()),
	)}
}

// Module wires Rack into the runtime with injected clock, screen, input and RNG.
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
	newGame := func() *Game { return NewGame(Config{Levels: Levels, Rand: m.rng}) }
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(func() session.Round { return round{newGame()} }, session.WithBoard(m.board)))
}

var _ session.Helper = round{}

// Help explains the goal, the hazards and the wrenches, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Grab every disk %s (100), then reach the open door %s (500)", spriteDisk, spriteDoorOpen),
			fmt.Sprintf("Cables %s and bots %s cost a life %c and restart the level", spriteCable, spriteBot, glyphLife),
			fmt.Sprintf("Jump a cable for 50; a toolbox %s gives 3 wrenches %s", spriteToolbox, spriteWrench),
			"Throw one along your row: a bot is 300, a cable 100",
		),
		overlay.Text(fmt.Sprintf("Arrows/WASD: walk and climb %s   Space: jump   F: throw", spriteLadder)),
		overlay.Text("P/ESC: pause   ?/H: this help   Q: quit"),
	}
}

var _ session.SpanishHelper = round{}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Recoge cada disco %s (100) y luego ve a la puerta abierta %s (500)", spriteDisk, spriteDoorOpen),
			fmt.Sprintf("Cables %s y bots %s te quitan una vida %c y reinician el nivel", spriteCable, spriteBot, glyphLife),
			fmt.Sprintf("Saltar un cable da 50; una caja de herramientas %s da 3 llaves %s", spriteToolbox, spriteWrench),
			"Lanza una por tu fila: un bot vale 300, un cable 100",
		),
		overlay.Text(fmt.Sprintf("Flechas/WASD: andar y trepar %s   Espacio: saltar   F: lanzar", spriteLadder)),
		overlay.Text("P/ESC: pausa   ?/H: esta ayuda   Q: salir"),
	}
}
