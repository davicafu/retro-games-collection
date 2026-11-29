package route

import (
	"context"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
)

type scriptedProvider struct {
	frames []input.FrameInput
	idx    int
}

func (p *scriptedProvider) Poll() input.FrameInput {
	if p.idx >= len(p.frames) {
		return input.FrameInput{}
	}
	frame := p.frames[p.idx]
	p.idx++
	return frame
}

func press(actions ...input.Action) input.FrameInput {
	return input.FrameInput{Actions: actions}
}

func sessionOf(g *Game) *session.Session {
	return session.New(func() session.Round { return newRound(g) })
}

func update(t *testing.T, s *session.Session, frames ...input.FrameInput) {
	t.Helper()
	for _, f := range frames {
		if err := s.Update(context.Background(), f); err != nil {
			t.Fatalf("update: %v", err)
		}
	}
}

func TestArrowsMoveSpaceLaysAndFRushes(t *testing.T) {
	g := emptyGame(grid.Point{X: 5, Y: 4}, East)
	s := sessionOf(g)
	update(t, s, press(input.ActionRight), press(input.ActionDown), press(input.ActionDown), press(input.ActionLeft, input.ActionRight))
	if g.Cursor() != (grid.Point{X: 1, Y: 2}) {
		t.Fatalf("cursor %+v, want 1,2 (left+right cancel)", g.Cursor())
	}
	next := g.Queue()[0]
	update(t, s, press(input.ActionSelect))
	if g.Piece(grid.Point{X: 1, Y: 2}) != next {
		t.Fatalf("space laid %v, want %v", g.Piece(grid.Point{X: 1, Y: 2}), next)
	}
	update(t, s, press(input.ActionFire))
	if !g.Rushed() || !g.Flowing() {
		t.Fatalf("F must start the stream and rush it")
	}
}

func TestATapMovesTheCursorThereAndLays(t *testing.T) {
	g := emptyGame(grid.Point{X: 5, Y: 4}, East)
	s := sessionOf(g)
	screen := render.NewBufferScreen(80, 24)
	ctx := context.Background()
	if err := s.Render(ctx, screen); err != nil {
		t.Fatal(err)
	}
	f := render.CenterFrame(screen, PlayCols, Rows)
	next := g.Queue()[0]
	x, y := f.Cell(3*7+2, 5) // the right character of cell 7,5
	update(t, s, input.FrameInput{Taps: []input.Point{{X: x, Y: y}}})
	if g.Cursor() != (grid.Point{X: 7, Y: 5}) || g.Piece(grid.Point{X: 7, Y: 5}) != next {
		t.Fatalf("cursor %+v holding %v, want 7,5 holding %v", g.Cursor(), g.Piece(grid.Point{X: 7, Y: 5}), next)
	}
	queue := g.Queue()
	// A tap on the queue, the box or outside it does nothing.
	for _, col := range []int{3 * Cols, PlayCols - 1, -1} {
		x, y = f.Cell(col, 2)
		update(t, s, input.FrameInput{Taps: []input.Point{{X: x, Y: y}}})
	}
	if g.Cursor() != (grid.Point{X: 7, Y: 5}) || g.Queue()[0] != queue[0] {
		t.Fatalf("a tap off the grid moved the cursor to %+v or laid", g.Cursor())
	}
}

func TestALostStreamShowsTheEndWithScoreAndLevel(t *testing.T) {
	g := emptyGame(grid.Point{X: 2, Y: 3}, East)
	s := sessionOf(g)
	g.Step(Input{Rush: true})
	for range 2*RushFlowTicks + LeakTicks {
		update(t, s, press())
	}
	m, open := s.Overlay()
	if !open || m.Title() != "STREAM LOST" {
		t.Fatalf("overlay open=%v title %q, want STREAM LOST", open, m.Title())
	}
	if content := strings.Join(m.Sections()[0].Lines, "\n"); !strings.Contains(content, "Score: 0") || !strings.Contains(content, "Level: 1") {
		t.Fatalf("summary %q missing score or level", content)
	}
}

func TestModuleRunRendersOn80x24AndQuits(t *testing.T) {
	manual := clock.NewManual()
	screen := render.NewBufferScreen(80, 24)
	provider := &scriptedProvider{frames: []input.FrameInput{press(), press(input.ActionQuit)}}
	module := NewModule(manual, screen, provider, rand.New(rand.NewSource(1))).WithBoard(nil)

	errCh := make(chan error, 1)
	go func() { errCh <- module.Run(context.Background()) }()
	manual.Advance(time.Millisecond)
	manual.Advance(time.Millisecond)

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("module did not quit")
	}
	snap := screen.Snapshot()
	for _, want := range []string{"Level 1", "Score 0", "Route 0/8", "Next", "20s"} {
		if !strings.Contains(snap, want) {
			t.Fatalf("screen missing %q:\n%s", want, snap)
		}
	}
}
