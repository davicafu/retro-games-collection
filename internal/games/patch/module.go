package patch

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

// The playfield fits an 80x24 terminal with the frame's HUD and borders;
// nine sites seven columns apart.
const (
	playfieldCols = 63
	playfieldRows = 18
)

// round adapts Game to session.Round: the arrows (and WASD) move the
// crosshair and space fires; a tap on the sky aims there and fires. frame
// is where the last render put the playfield, to find the tapped cell.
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
			in.Fire = true
		}
	}
	in.MoveX, in.MoveY = max(-1, min(in.MoveX, 1)), max(-1, min(in.MoveY, 1))
	if n := len(frame.Taps); n > 0 {
		if col, row, ok := r.frame.At(frame.Taps[n-1].X, frame.Taps[n-1].Y); ok {
			in.Aim, in.Fire = &Cell{Col: col, Row: row}, true
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	*r.frame = render.CenterFrame(screen, r.Cols(), r.Rows())
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: every server fell to the exploits.
func (r round) OverTitle() string { return "NETWORK DOWN" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Wave: %d", r.Wave()),
	)}
}

// Module wires Patch into the runtime with injected clock, screen, input and RNG.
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
		return NewGame(Config{Cols: playfieldCols, Rows: playfieldRows, Rand: m.rng})
	}
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(func() session.Round { return newRound(newGame()) }, session.WithBoard(m.board)))
}

var _ session.Helper = round{}

// Help explains the goal and the pieces, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Keep your servers %s up: exploits %c fall from the top", spriteServer, glyphHeadHigh),
			"The game ends when every server is down",
		),
		overlay.Text(
			fmt.Sprintf("Move the crosshair %c and fire: the nearest uplink %s", glyphCrosshair, spriteUplink),
			fmt.Sprintf("sends a patch that bursts %c%c where you aimed", glyphBurstCore, glyphBurstRim),
			"A burst destroys every exploit in it, and they burst too",
			fmt.Sprintf("Each uplink has %d patches a wave; aim ahead of an exploit", PatchesPerUplink),
		),
		overlay.Text("Arrows/WASD: aim   Space: fire", "P/ESC: pause   ?/H: this help   Q: quit"),
	}
}

var _ session.SpanishHelper = round{}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Mantén en pie tus servidores %s: caen exploits %c de arriba", spriteServer, glyphHeadHigh),
			"La partida acaba cuando caen todos los servidores",
		),
		overlay.Text(
			fmt.Sprintf("Mueve la mira %c y dispara: el enlace %s más cercano", glyphCrosshair, spriteUplink),
			fmt.Sprintf("envía un parche que estalla %c%c donde apuntaste", glyphBurstCore, glyphBurstRim),
			"Destruye los exploits que toca, y estos también estallan",
			fmt.Sprintf("%d parches por enlace y oleada; apunta delante del exploit", PatchesPerUplink),
		),
		overlay.Text("Flechas/WASD: apuntar   Espacio: disparar", "P/ESC: pausa   ?/H: esta ayuda   Q: salir"),
	}
}
