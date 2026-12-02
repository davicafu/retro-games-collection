package packet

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
	playfieldWidth = 44
	playerColumn   = 6
	startLink      = 1
)

// round adapts Game to session.Round: up and down (and W/S) switch links;
// when a frame holds several, the last one wins.
type round struct {
	*Game
}

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	var in Input
	for _, a := range frame.Actions {
		switch a {
		case input.ActionUp:
			in.Switch = -1
		case input.ActionDown:
			in.Switch = 1
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Dropped() }

// OverTitle names the end of the round: a firewall dropped the packet.
func (r round) OverTitle() string { return "PACKET DROPPED" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Distance: %d", r.Distance()),
	)}
}

// Module wires Packet into the runtime with injected clock, screen, input and RNG.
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
		return NewGame(Config{
			Width:   playfieldWidth,
			PlayerX: playerColumn,
			Link:    startLink,
			Spawner: NewRandomSpawner(m.rng),
		})
	}
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(func() session.Round { return round{newGame()} }, session.WithBoard(m.board)))
}

var _ session.Helper = round{}
var _ session.SpanishHelper = round{}

// Help explains the goal, the firewalls and the tokens, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Switch links to dodge the firewalls %c", glyphFirewall),
			fmt.Sprintf("1 point per cell, tokens %c 50 more", glyphToken),
			fmt.Sprintf("A firewall drops the packet %c: it ends", glyphPacket),
			"It speeds up as you go",
		),
		overlay.Text("↑↓/WS: switch link"),
		overlay.Text("P/ESC: pause   ?/H: this help   Q: quit"),
	}
}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Cambia de enlace para esquivar firewalls %c", glyphFirewall),
			fmt.Sprintf("1 punto por celda, fichas %c 50 más", glyphToken),
			fmt.Sprintf("Un firewall descarta el paquete %c: fin", glyphPacket),
			"Acelera a medida que avanzas",
		),
		overlay.Text("↑↓/WS: cambiar de enlace"),
		overlay.Text("P/ESC: pausa   ?/H: esta ayuda   Q: salir"),
	}
}
