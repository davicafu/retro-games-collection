package swap

import (
	"context"
	"fmt"
	"strings"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/runtime"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

// round adapts Game to session.Round: the arrows (and WASD) move the
// cursor, or swap the selected token, the last one winning when a frame
// holds several; space selects. A tap acts on the tapped cell. frame is
// where the last render put the board, to find that cell.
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
			in.Move = grid.Point{X: -1}
		case input.ActionRight:
			in.Move = grid.Point{X: 1}
		case input.ActionUp:
			in.Move = grid.Point{Y: -1}
		case input.ActionDown:
			in.Move = grid.Point{Y: 1}
		case input.ActionSelect:
			in.Select = true
		}
	}
	if n := len(frame.Taps); n > 0 {
		if col, row, ok := r.frame.At(frame.Taps[n-1].X, frame.Taps[n-1].Y); ok {
			in.Tap = &grid.Point{X: col / cellWidth, Y: row / cellHeight}
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	*r.frame = render.CenterFrame(screen, Cols*cellWidth, Rows*cellHeight)
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: the clock ran out.
func (r round) OverTitle() string { return "TIMED OUT" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Best combo: x%d", r.BestCombo()),
	)}
}

// Module wires Swap into the runtime with injected clock, screen, input and RNG.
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

// Help explains the goal and the pieces, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Line up 3 or more alike: "+strings.Join(glyphToken[:], " "),
			"They clear, the tokens above fall",
			"and new ones drop in from the top",
			"Lines the fall makes clear as a combo",
			"that scores double, triple and on",
		),
		overlay.Text(
			"Space selects the token in [ ] and an",
			"arrow swaps it with that neighbour,",
			"or tap a token, then a neighbour",
			"A swap stands only if it makes a line",
		),
		overlay.Text(
			"Every cleared token adds time; the",
			"game ends when the clock runs out",
			"No swap left: the board is reshuffled",
		),
		overlay.Text("Arrows/WASD: move   Space: select", "P/ESC: pause  ?/H: help  Q: quit"),
	}
}
