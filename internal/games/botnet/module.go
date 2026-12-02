package botnet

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

const (
	playfieldWidth  = 40
	playfieldHeight = 18
)

// round adapts Game to session.Round: Left/Right move the server, Up and
// Select fire.
type round struct {
	*Game
}

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	var in Input
	for _, a := range frame.Actions {
		switch a {
		case input.ActionLeft:
			in.Move--
		case input.ActionRight:
			in.Move++
		case input.ActionUp, input.ActionSelect:
			in.Fire = true
		}
	}
	in.Move = max(-1, min(in.Move, 1))
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: the antivirus caught the botnet.
func (r round) OverTitle() string { return "QUARANTINED" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Wave: %d", r.Wave()),
	)}
}

// Module wires Botnet into the runtime with injected clock, screen, input and RNG.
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
	newGame := func() *Game {
		return NewGame(Config{Width: playfieldWidth, Height: playfieldHeight, Rand: m.rng})
	}
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(func() session.Round { return round{newGame()} }, session.WithBoard(m.board)))
}

var _ session.Helper = round{}
var _ session.SpanishHelper = round{}

// Help explains the goal, the scanners and the cover, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Shoot the scanners before they land",
			fmt.Sprintf("%s 30   %s 20   %s 10 points", scannerSprites[KindHigh][0], scannerSprites[KindMid][0], scannerSprites[KindLow][0]),
			fmt.Sprintf("Their shots %c on %s cost a life %c", glyphShotLow, spriteServer, glyphLife),
			fmt.Sprintf("Proxies %c shield you, and wear out", glyphProxyFull),
			"Waves come lower, faster, forever",
		),
		overlay.Text("←→/AD: move   ↑/W/Space: fire"),
		overlay.Text("P/ESC: pause  ?/H: help  Q: quit"),
	}
}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			"Dispara: que ningún escáner aterrice",
			fmt.Sprintf("%s 30   %s 20   %s 10 puntos", scannerSprites[KindHigh][0], scannerSprites[KindMid][0], scannerSprites[KindLow][0]),
			fmt.Sprintf("Sus tiros %c en %s cuestan una vida %c", glyphShotLow, spriteServer, glyphLife),
			fmt.Sprintf("Los proxies %c te cubren y se gastan", glyphProxyFull),
			"Oleadas sin fin, más bajas y rápidas",
		),
		overlay.Text("←→/AD: mover   ↑/W/Espacio: disparar"),
		overlay.Text("P/ESC: pausa  ?/H: ayuda  Q: salir"),
	}
}
