package threads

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
// typed 1, 2 and 3 give the selected thread a job and r restarts the level.
//
// A tap puts the cursor on the tapped cell. frame is where the last render
// put the level, to find that cell.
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
		}
	}
	for _, c := range frame.Text {
		switch c {
		case '1':
			in.Job = JobDig
		case '2':
			in.Job = JobBlock
		case '3':
			in.Job = JobBuild
		case 'r', 'R':
			in.Restart = true
		}
	}
	if n := len(frame.Taps); n > 0 {
		if col, row, ok := r.frame.At(frame.Taps[n-1].X, frame.Taps[n-1].Y); ok {
			in.Cursor = &grid.Point{X: col / 2, Y: row} // cells are two columns wide
		}
	}
	r.Step(in)
	return nil
}

func (r round) Render(_ context.Context, screen render.Screen) error {
	*r.frame = render.CenterFrame(screen, 2*r.Width(), r.Height())
	Draw(screen, r.Game)
	return nil
}

func (r round) Over() bool { return r.Game.Over() }

// OverTitle names the end of the round: every level joined, or the threads
// left stuck for good.
func (r round) OverTitle() string {
	if r.Won() {
		return "ALL JOINED"
	}
	return "DEADLOCK"
}

// Result is the round's entry for the high score table.
func (r round) Result() records.Entry { return records.Entry{Score: r.Score()} }

var _ session.Ranked = round{}

func (r round) Summary() []overlay.Section {
	return []overlay.Section{overlay.Text(
		fmt.Sprintf("Score: %d", r.Score()),
		fmt.Sprintf("Level: %d", r.Level()),
	)}
}

// Rand is what every game's module takes; *math/rand.Rand satisfies it.
type Rand interface {
	Intn(n int) int
}

// Module wires Threads into the runtime with injected clock, screen and
// input.
type Module struct {
	clock    clock.Clock
	screen   render.Screen
	provider input.Provider
	board    session.Board
}

// NewModule takes an RNG like every other game so the catalog starts them
// all alike; Threads ignores it: its levels are hand-made and its rules
// deterministic.
func NewModule(clk clock.Clock, screen render.Screen, provider input.Provider, _ Rand) Module {
	return Module{clock: clk, screen: screen, provider: provider}
}

// WithBoard gives the module its game's high score table.
func (m Module) WithBoard(b session.Board) Module {
	m.board = b
	return m
}

func (m Module) Run(ctx context.Context) error {
	newGame := func() *Game { return NewGame(Config{Levels: Levels}) }
	rt := runtime.New(runtime.Config{Clock: m.clock, Input: m.provider, Screen: m.screen})
	return rt.Run(ctx, session.New(func() session.Round { return newRound(newGame()) }, session.WithBoard(m.board)))
}

var _ session.Helper = round{}

// Help explains the goal and the pieces, drawn as they are on screen.
func (r round) Help() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Threads walk on their own from %s to the join %s", spriteFork, spriteJoin),
			"Save as many as the HUD asks (Saved 3/5) to go on",
		),
		overlay.Text(
			fmt.Sprintf("Move the cursor %s onto a thread and give it a job:", spriteCursor),
			fmt.Sprintf("1 dig down %s, through %s but not metal %s", spriteDigger, spriteSoft, spriteMetal),
			fmt.Sprintf("2 block %s: the others turn around", spriteBlocker),
			fmt.Sprintf("3 build a rising step ahead %s", spriteBuilderRight),
			"Each job has a few uses a level, counted in the HUD",
			fmt.Sprintf("Threads die on %s, from a long fall or off the bottom", spriteFault),
		),
		overlay.Text("Arrows/WASD: cursor   1-3: jobs   R: retry (costs a life)", "P/ESC: pause   ?/H: this help   Q: quit"),
	}
}

var _ session.SpanishHelper = round{}

// SpanishHelp is Help in Spanish.
func (r round) SpanishHelp() []overlay.Section {
	return []overlay.Section{
		overlay.Text(
			fmt.Sprintf("Los hilos caminan solos desde %s hasta la unión %s", spriteFork, spriteJoin),
			"Salva tantos como pide el HUD (Saved 3/5) para seguir",
		),
		overlay.Text(
			fmt.Sprintf("Mueve el cursor %s sobre un hilo y dale una tarea:", spriteCursor),
			fmt.Sprintf("1 excavar hacia abajo %s, a través de %s pero no del metal %s", spriteDigger, spriteSoft, spriteMetal),
			fmt.Sprintf("2 bloquear %s: los demás dan media vuelta", spriteBlocker),
			fmt.Sprintf("3 construir delante un escalón que sube %s", spriteBuilderRight),
			"Cada tarea tiene unos pocos usos por nivel, contados en el HUD",
			fmt.Sprintf("Los hilos mueren en %s, por una caída larga o al salir por abajo", spriteFault),
		),
		overlay.Text("Flechas/WASD: cursor   1-3: tareas   R: reintentar (cuesta una vida)", "P/ESC: pausa   ?/H: esta ayuda   Q: salir"),
	}
}
