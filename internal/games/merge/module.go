package merge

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

// TickPeriod is how often the loop reads the keys and redraws. Merge is
// turn-based: nothing moves between keys.
const TickPeriod = time.Second / 60

// round adapts Game to session.Round: every arrow (or WASD, or a swipe)
// slides the blocks, in the order pressed; U undoes the last move.
type round struct {
	*Game
}

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	for _, a := range frame.Actions {
		if r.Over() {
			break
		}
		switch a {
		case input.ActionUp:
			r.Slide(Up)
		case input.ActionDown:
			r.Slide(Down)
		case input.ActionLeft:
			r.Slide(Left)
		case input.ActionRight:
			r.Slide(Right)
		case input.ActionUndo:
			r.Undo()
		}
	}
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: the memory is full.
func (r round) OverTitle() string { return "OUT OF MEMORY" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Top block: %d", r.Largest()),
	)}
}

// Module wires Merge into the runtime with injected clock, screen, input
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
	newGame := func() *Game { return NewGame(Config{Rand: m.rng}) }
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(func() session.Round { return round{newGame()} }, session.WithBoard(m.board)))
}

var _ session.Helper = round{}
var _ session.OverTitler = round{}

// sample draws a block as it looks on screen, e.g. ░ 2 ░.
func sample(v int) string {
	f := string(styleOf(v).fill)
	return fmt.Sprintf("%s %d %s", f, v, f)
}

// Help explains the goal and the blocks, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Each move slides every block;",
			"two equal blocks that meet merge",
			"into their sum, and you score it.",
			"A new 2 or 4 appears every move.",
		),
		overlay.Text(
			fmt.Sprintf("Small %s, big %s", sample(2), sample(256)),
			fmt.Sprintf("Make %s, then go on:", sample(Goal)),
			"it ends when no move is left.",
		),
		overlay.Text(
			"Arrows/WASD/swipe: slide",
			"U: undo the last move, once",
			"P/ESC: pause   ?/H: this help",
			"Q: quit",
		),
	}
}

var _ session.SpanishHelper = round{}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Cada jugada desliza cada bloque;",
			"dos bloques iguales que chocan se",
			"unen en su suma, y la puntúas.",
			"Sale un 2 o un 4 nuevo por jugada.",
		),
		overlay.Text(
			fmt.Sprintf("Pequeño %s, grande %s", sample(2), sample(256)),
			fmt.Sprintf("Consigue %s y luego sigue:", sample(Goal)),
			"acaba cuando no quedan jugadas.",
		),
		overlay.Text(
			"Flechas/WASD/arrastrar: deslizar",
			"U: deshacer última jugada, una vez",
			"P/ESC: pausa   ?/H: esta ayuda",
			"Q: salir",
		),
	}
}
