package root

import (
	"context"
	"fmt"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/runtime"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

// TickPeriod is how often the loop reads the keys and redraws. Root is
// turn-based: nothing moves between keys.
const TickPeriod = time.Second / 60

// round adapts Game to session.Round: every arrow (or WASD, or a swipe)
// moves or attacks, '.' and space wait, E uses a patch kit, and a tap on a
// cell next to you moves there. frame is where the last render put the
// level, to find the tapped cell.
type round struct {
	*Game
	frame *render.Frame
}

func newRound(g *Game) round { return round{Game: g, frame: new(render.Frame)} }

var steps = map[input.Action]grid.Point{
	input.ActionUp:    {X: 0, Y: -1},
	input.ActionDown:  {X: 0, Y: 1},
	input.ActionLeft:  {X: -1, Y: 0},
	input.ActionRight: {X: 1, Y: 0},
}

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	for _, a := range frame.Actions {
		if d, ok := steps[a]; ok {
			r.Move(d)
		} else if a == input.ActionSelect {
			r.Wait()
		}
	}
	for _, c := range frame.Text {
		switch c {
		case '.':
			r.Wait()
		case 'e', 'E':
			r.UseKit()
		}
	}
	if n := len(frame.Taps); n > 0 {
		if col, row, ok := r.frame.At(frame.Taps[n-1].X, frame.Taps[n-1].Y); ok {
			if d := (grid.Point{X: col - r.player.X, Y: row - r.player.Y}); abs(d.X)+abs(d.Y) == 1 {
				r.Move(d)
			}
		}
	}
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	*r.frame = Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the run: root reached, or killed on the way.
func (r round) OverTitle() string {
	if r.Won() {
		return "ROOT ACCESS"
	}
	return "PROCESS KILLED"
}

// Result is the run's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Level: %d", r.Depth()),
		fmt.Sprintf("Kills: %d", r.Kills()),
	)}
}

// Help explains the goal and the pieces, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Go down the > stairs, level by level;",
			fmt.Sprintf("the stairs of level %d reach root.", RootDepth),
			"You see only what is in sight;",
			"what you saw stays drawn in blue.",
		),
		overlay.Text(
			"@ you   + patch kit: E heals 8 HP",
			"w worm  d daemon  k rootkit: they",
			"chase you once they see you.",
			"Walk into one to hit it. Each move",
			"is a turn, then they move or hit.",
		),
		overlay.Text(
			"Arrows/WASD/swipe: move or attack",
			"Tap a cell next to you: move there",
			". or space: wait   E: use a kit",
			"P/ESC: pause  ?/H: help  Q: quit",
		),
	}
}

// SpanishHelp is Help in Spanish, line for line.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Baja las escaleras >, nivel a nivel;",
			fmt.Sprintf("las del nivel %d llegan a root.", RootDepth),
			"Solo ves lo que tienes a la vista;",
			"lo que viste queda dibujado en azul.",
		),
		overlay.Text(
			"@ tú   + kit de parche: E cura 8 HP",
			"w gusano  d demonio  k rootkit: te",
			"persiguen en cuanto te ven.",
			"Choca con uno para pegarle. Cada paso",
			"es un turno: luego mueven o pegan.",
		),
		overlay.Text(
			"Flechas/WASD/deslizar: mover o atacar",
			"Toca una celda contigua: ve allí",
			". o espacio: esperar   E: usar un kit",
			"P/ESC: pausa  ?/H: ayuda  Q: salir",
		),
	}
}

// Module wires Root into the runtime with injected clock, screen, input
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
	return rt.Run(ctx, session.New(func() session.Round { return newRound(NewGame(m.rng)) }, session.WithBoard(m.board)))
}

var (
	_ session.Ranked        = round{}
	_ session.Helper        = round{}
	_ session.SpanishHelper = round{}
	_ session.OverTitler    = round{}
)
