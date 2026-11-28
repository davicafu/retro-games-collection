package patch

import (
	"context"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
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

func sessionOf(newGame func() *Game) *session.Session {
	return session.New(func() session.Round { return newRound(newGame()) })
}

func game(s *session.Session) *Game { return s.Round().(round).Game }

func update(t *testing.T, s *session.Session, frames ...input.FrameInput) {
	t.Helper()
	for _, f := range frames {
		if err := s.Update(context.Background(), f); err != nil {
			t.Fatalf("update: %v", err)
		}
	}
}

func TestArrowsMoveTheCrosshairAndSpaceFires(t *testing.T) {
	cases := []struct {
		action input.Action
		want   Cell
	}{
		{input.ActionLeft, Cell{-1, 0}}, {input.ActionRight, Cell{1, 0}},
		{input.ActionUp, Cell{0, -1}}, {input.ActionDown, Cell{0, 1}},
	}
	for _, c := range cases {
		s := sessionOf(func() *Game { return quietGame() })
		start := game(s).Crosshair()
		update(t, s, press(c.action))
		if got := game(s).Crosshair(); got != (Cell{start.Col + c.want.Col, start.Row + c.want.Row}) {
			t.Fatalf("%s: crosshair %+v → %+v", c.action, start, got)
		}
	}
	s := sessionOf(func() *Game { return quietGame() })
	update(t, s, press(input.ActionLeft, input.ActionRight))
	if got := game(s).Crosshair(); got != (Cell{testCols / 2, testRows / 2}) {
		t.Fatalf("left+right in one frame must cancel, crosshair = %+v", got)
	}
	update(t, s, press(input.ActionSelect))
	if len(game(s).Patches()) != 1 {
		t.Fatalf("space must fire a patch")
	}
}

func TestLosingEveryServerShowsTheEndWithScoreAndWave(t *testing.T) {
	s := sessionOf(lastServerStanding)
	update(t, s, press())
	m, open := s.Overlay()
	if !open || m.Title() != "NETWORK DOWN" {
		t.Fatalf("overlay open=%v title %q, want NETWORK DOWN", open, m.Title())
	}
	if content := strings.Join(m.Sections()[0].Lines, "\n"); !strings.Contains(content, "Score: 0") || !strings.Contains(content, "Wave: 1") {
		t.Fatalf("summary %q missing score or wave", content)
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
	for _, want := range []string{"Score: 0", spriteServer, spriteUplink, string(glyphCrosshair)} {
		if !strings.Contains(snap, want) {
			t.Fatalf("screen missing %q:\n%s", want, snap)
		}
	}
}

func TestATapAimsAndFiresAtTheTappedCell(t *testing.T) {
	g := NewGame(Config{Cols: playfieldCols, Rows: playfieldRows, Rand: rand.New(rand.NewSource(1))})
	s := sessionOf(func() *Game { return g })
	screen := render.NewBufferScreen(80, 24)
	ctx := context.Background()
	if err := s.Render(ctx, screen); err != nil {
		t.Fatal(err)
	}
	f := render.CenterFrame(screen, g.Cols(), g.Rows())
	x, y := f.Cell(10, 5)
	if err := s.Update(ctx, input.FrameInput{Taps: []input.Point{{X: x, Y: y}}}); err != nil {
		t.Fatal(err)
	}
	if got := g.Crosshair(); got != (Cell{Col: 10, Row: 5}) {
		t.Fatalf("crosshair after the tap = %+v, want 10,5", got)
	}
	if len(g.Patches()) != 1 {
		t.Fatalf("patches in flight = %d, want the tap to fire one", len(g.Patches()))
	}
	// A tap on the box or outside it neither aims nor fires.
	x, y = f.Cell(-1, 5)
	if err := s.Update(ctx, input.FrameInput{Taps: []input.Point{{X: x, Y: y}}}); err != nil {
		t.Fatal(err)
	}
	if got := g.Crosshair(); got != (Cell{Col: 10, Row: 5}) || len(g.Patches()) != 1 {
		t.Fatalf("a tap on the border moved the crosshair to %+v or fired (%d patches)", got, len(g.Patches()))
	}
}
