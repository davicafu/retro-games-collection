package scan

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

// round adapts Game to session.Round: the arrows (and WASD) move the
// cursor, space scans (or flags, in flag mode), F flags and M switches the
// mode; a tap on a sector acts on it as the mode says. frame is where the
// last render put the playfield, to find the tapped sector.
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
			in.MoveX--
		case input.ActionRight:
			in.MoveX++
		case input.ActionUp:
			in.MoveY--
		case input.ActionDown:
			in.MoveY++
		case input.ActionSelect:
			in.Scan = true
		case input.ActionFire:
			in.Flag = true
		}
	}
	in.MoveX, in.MoveY = max(-1, min(in.MoveX, 1)), max(-1, min(in.MoveY, 1))
	for _, ch := range frame.Text {
		if ch == 'm' || ch == 'M' {
			in.SwitchMode = !in.SwitchMode
		}
	}
	if n := len(frame.Taps); n > 0 {
		if c, ok := sectorAt(*r.frame, r.Game, frame.Taps[n-1].X, frame.Taps[n-1].Y); ok {
			in.Tap = &c
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	*r.frame = render.CenterFrame(screen, PlayfieldCols, PlayfieldRows)
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the run: a corrupted sector was scanned.
func (r round) OverTitle() string { return "DATA LOST" }

// Result is the run's entry for the high score table; the less time, the
// better on equal scores.
func (r round) Result() records.Entry {
	return records.Entry{Score: r.Score(), Seconds: r.TotalSeconds()}
}

var (
	_ session.Ranked        = round{}
	_ session.OverTitler    = round{}
	_ session.Helper        = round{}
	_ session.SpanishHelper = round{}
)

func (r round) Summary() []overlay.Section {
	s := r.TotalSeconds()
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Disks cleared: %d", r.Cleared()),
		fmt.Sprintf("Time: %d:%02d", s/60, s%60),
	)}
}

// Module wires Scan into the runtime with injected clock, screen, input and RNG.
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

// Help explains the goal and the pieces, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Scan every sector %c that is clean,", glyphUnscanned),
			fmt.Sprintf("but never a corrupted one %c", glyphCorrupted),
			"A number counts the corrupted sectors",
			fmt.Sprintf("among its eight neighbours; %c has none", glyphClean),
			"The first scan of a disk is always clean",
		),
		overlay.Text(
			fmt.Sprintf("Flag %c the sectors you know are corrupted:", glyphFlag),
			"a flagged sector cannot be scanned",
			"Each disk cleared is bigger or denser;",
			"clear it fast for a time bonus",
		),
		overlay.Text(
			"Arrows/WASD: move   Space: scan",
			"F: flag   M: Space and taps flag/scan",
			"P/ESC: pause   ?/H: this help   Q: quit",
		),
	}
}

// SpanishHelp is Help in Spanish, line for line.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Escanea cada sector %c que esté limpio,", glyphUnscanned),
			fmt.Sprintf("pero nunca uno corrupto %c", glyphCorrupted),
			"Un número cuenta los sectores corruptos",
			fmt.Sprintf("entre sus ocho vecinos; %c no tiene", glyphClean),
			"El primer escaneo de cada disco es limpio",
		),
		overlay.Text(
			fmt.Sprintf("Marca %c los sectores que sepas corruptos:", glyphFlag),
			"un sector marcado no se puede escanear",
			"Cada disco despejado es mayor o más denso;",
			"despéjalo rápido para un bonus de tiempo",
		),
		overlay.Text(
			"Flechas/WASD: mover   Espacio: escanear",
			"F: marcar   M: Espacio/toque marca/escanea",
			"P/ESC: pausa   ?/H: esta ayuda   Q: salir",
		),
	}
}
