package partition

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

// round adapts Game to session.Round: the arrows (and WASD, and swipes)
// move; when a frame holds several the last one wins.
type round struct {
	*Game
}

func (r round) Update(_ context.Context, frame input.FrameInput) error {
	var in Input
	for _, a := range frame.Actions {
		switch a {
		case input.ActionUp:
			in.Dir = Up
		case input.ActionDown:
			in.Dir = Down
		case input.ActionLeft:
			in.Dir = Left
		case input.ActionRight:
			in.Dir = Right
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

// OverTitle names the end of the round: the scanners took the disk back.
func (r round) OverTitle() string { return "DISK LOST" }

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var (
	_ session.Ranked        = round{}
	_ session.Helper        = round{}
	_ session.SpanishHelper = round{}
	_ session.OverTitler    = round{}
)

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Level: %d", r.Level()),
	)}
}

// Module wires Partition into the runtime with injected clock, screen,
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
	return rt.Run(ctx, session.New(func() session.Round { return round{newGame()} }, session.WithBoard(m.board)))
}

// Help explains the goal and the pieces, drawn as they are on screen.
// Lines stay within 38 characters so the box fits a phone held upright.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("You %c walk the claimed disk %c.", glyphPlayer, glyphClaimed),
			fmt.Sprintf("Step off it to draw a line %c; reach", glyphLine),
			fmt.Sprintf("%c again and the side with no", glyphClaimed),
			fmt.Sprintf("scanner %c is claimed.", glyphScanner),
			fmt.Sprintf("Claim %d%% to pass the level.", Goal),
		),
		overlay.Text(
			fmt.Sprintf("Scanners %c bounce in the open,", glyphScanner),
			fmt.Sprintf("crawlers %c walk the %c: touching you", glyphCrawler, glyphClaimed),
			fmt.Sprintf("or your line costs a life (%d).", StartLives),
		),
		overlay.Text(
			"Arrows/WASD/swipe: move",
			"Off the disk you keep going and",
			"can't turn straight back.",
			"P/ESC: pause   ?/H: this help",
			"Q: quit",
		),
	}
}

// SpanishHelp is Help in Spanish, line for line, within the same 38 characters.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Tú %c recorres el disco conquistado %c.", glyphPlayer, glyphClaimed),
			fmt.Sprintf("Sal de él para trazar una línea %c;", glyphLine),
			fmt.Sprintf("vuelve a %c y el lado sin escáner %c", glyphClaimed, glyphScanner),
			"queda conquistado.",
			fmt.Sprintf("Conquista el %d%% para pasar de nivel.", Goal),
		),
		overlay.Text(
			fmt.Sprintf("Los escáneres %c rebotan en lo libre,", glyphScanner),
			fmt.Sprintf("los rastreros %c van por el %c: tocarte", glyphCrawler, glyphClaimed),
			fmt.Sprintf("a ti o a tu línea cuesta una vida (%d).", StartLives),
		),
		overlay.Text(
			"Flechas/WASD/deslizar: mover",
			"Fuera del disco sigues avanzando y",
			"no puedes dar media vuelta.",
			"P/ESC: pausa   ?/H: esta ayuda",
			"Q: salir",
		),
	}
}
