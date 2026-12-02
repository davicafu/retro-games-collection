package firewall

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

// round adapts Game to session.Round: arrows (and WASD) move the cursor,
// typed 1, 2 and 3 build a filter, a scanner or a throttle on its cell, x
// sells the defence there and space calls the next wave.
//
// A tap puts the cursor on the tapped cell. frame is where the last render
// put the map, to find that cell.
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
			in.Move.X = -1
		case input.ActionRight:
			in.Move.X = 1
		case input.ActionUp:
			in.Move.Y = -1
		case input.ActionDown:
			in.Move.Y = 1
		case input.ActionSelect:
			in.Call = true
		}
	}
	for _, c := range frame.Text {
		switch c {
		case '1':
			in.Build = Filter
		case '2':
			in.Build = Scanner
		case '3':
			in.Build = Throttle
		case 'x', 'X':
			in.Sell = true
		}
	}
	if n := len(frame.Taps); n > 0 {
		// The legend row under the map is not a cell.
		if col, row, ok := r.frame.At(frame.Taps[n-1].X, frame.Taps[n-1].Y); ok && row < r.Height() {
			in.Cursor = &grid.Point{X: col / 2, Y: row} // cells are two columns wide
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	*r.frame = render.CenterFrame(screen, 2*r.Width(), r.Height()+1)
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: the packets took the server.
func (r round) OverTitle() string { return "SERVER DOWN" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Wave: %d", r.Wave()),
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
			fmt.Sprintf("Packets %s %s %s walk the path %s", spriteProbe, spriteFast, spriteTough, spritePath),
			fmt.Sprintf("from %s to your server %s.", spriteEntry, spriteServer),
			"Each one that gets in costs ♥;",
			"at ♥0 the server is down.",
		),
		overlay.Text(
			fmt.Sprintf("Build on free cells with the %s:", spriteCursor),
			fmt.Sprintf("1 %s filter $%d: fast shots", spriteFilter, Cost(Filter)),
			fmt.Sprintf("2 %s scanner $%d: hits all near", spriteScanner, Cost(Scanner)),
			fmt.Sprintf("3 %s throttle $%d: slows them", spriteThrottle, Cost(Throttle)),
			"X sells one for half its cost.",
			"Stopped packets and waves pay $;",
			"Space calls a wave early for more.",
		),
		overlay.Text(
			"Arrows/WASD/tap: cursor",
			"P/ESC: pause  ?/H: help  Q: quit",
		),
	}
}

// SpanishHelp is Help in Spanish, line for line.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Paquetes %s %s %s siguen la ruta %s", spriteProbe, spriteFast, spriteTough, spritePath),
			fmt.Sprintf("de %s a tu servidor %s.", spriteEntry, spriteServer),
			"Cada uno que entra cuesta un ♥;",
			"con ♥0 el servidor cae.",
		),
		overlay.Text(
			fmt.Sprintf("Construye en celdas libres con el %s:", spriteCursor),
			fmt.Sprintf("1 %s filtro $%d: tiros rápidos", spriteFilter, Cost(Filter)),
			fmt.Sprintf("2 %s escáner $%d: daña a los de cerca", spriteScanner, Cost(Scanner)),
			fmt.Sprintf("3 %s limitador $%d: los ralentiza", spriteThrottle, Cost(Throttle)),
			"X vende uno por la mitad de su coste.",
			"Paquetes detenidos y oleadas dan $;",
			"Espacio adelanta la oleada: da más.",
		),
		overlay.Text(
			"Flechas/WASD/toque: cursor",
			"P/ESC: pausa  ?/H: ayuda  Q: salir",
		),
	}
}

// Module wires Firewall into the runtime with injected clock, screen,
// input and RNG.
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
