package threads

import (
	"context"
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

func typed(r rune) input.FrameInput {
	f := input.FrameInput{Text: []rune{r}}
	if a := input.RuneAction(r); a != "" {
		f.Actions = []input.Action{a}
	}
	return f
}

func sessionOf(newGame func() *Game) *session.Session {
	return session.New(func() session.Round { return newRound(newGame()) })
}

func update(t *testing.T, s *session.Session, frames ...input.FrameInput) {
	t.Helper()
	for _, f := range frames {
		if err := s.Update(context.Background(), f); err != nil {
			t.Fatalf("update: %v", err)
		}
	}
}

func TestTheJobKeysAndTheRestartKeyAreFreeOfActions(t *testing.T) {
	for _, r := range "123rR" {
		if a := input.RuneAction(r); a != "" {
			t.Fatalf("%q stands for %q", r, a)
		}
	}
}

func TestRoundMapsArrowsToTheCursorDigitsToJobsAndRToRestart(t *testing.T) {
	l := jobs(level(
		"F         ",
		"          ",
		"==========",
	), 1, 1, 1)
	l.Threads = 2 // the second is out long after this test
	s := sessionOf(func() *Game { return newTestGame(l) })
	g := s.Round().(round).Game
	update(t, s, press(input.ActionRight, input.ActionDown))
	if g.Cursor() != pt(1, 1) {
		t.Fatalf("right+down: cursor at %v, want (1,1)", g.Cursor())
	}
	update(t, s, typed('d'), press(), press(), press(), press())
	if g.Cursor() != pt(2, 1) {
		t.Fatalf("d: cursor at %v, want (2,1)", g.Cursor())
	}
	for _, c := range []struct {
		key rune
		job Job
	}{{'1', JobDig}, {'2', JobBlock}, {'3', JobBuild}} {
		g.threads = []Thread{{Pos: pt(2, 1), Dir: 1}}
		update(t, s, typed(c.key))
		if th := g.Threads()[0]; th.Job != c.job || g.Allowance(c.job) != 0 {
			t.Fatalf("key %q: %+v, want job %v given", c.key, th, c.job)
		}
	}
	update(t, s, typed('r'))
	if g.Lives() != StartLives-1 {
		t.Fatalf("r: lives %d, want the level restarted for a life", g.Lives())
	}
}

func TestTheRoundEndsDeadlockedOrAllJoined(t *testing.T) {
	s := sessionOf(func() *Game {
		g := newTestGame(lostOnAFault())
		g.lives, g.score = 1, 1200
		return g
	})
	update(t, s, make([]input.FrameInput, 2*WalkTicks)...)
	m, open := s.Overlay()
	if !open || m.Title() != "DEADLOCK" {
		t.Fatalf("title = %q, want DEADLOCK", m.Title())
	}
	if content := strings.Join(m.Sections()[0].Lines, "\n"); !strings.Contains(content, "Score: 1200") || !strings.Contains(content, "Level: 1") {
		t.Fatalf("summary %q missing score or level", content)
	}

	s = sessionOf(func() *Game { return newTestGame(twoThreadsToTheJoin()) })
	update(t, s, make([]input.FrameInput, SpawnTicks+2*WalkTicks)...)
	if m, open := s.Overlay(); !open || m.Title() != "ALL JOINED" {
		t.Fatalf("title = %q, want ALL JOINED", m.Title())
	}
}

func TestModuleRunRendersAndQuits(t *testing.T) {
	manual := clock.NewManual()
	screen := render.NewBufferScreen(80, 24)
	provider := &scriptedProvider{frames: []input.FrameInput{press(), press(input.ActionQuit)}}
	module := NewModule(manual, screen, provider, nil)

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
	if !strings.Contains(snap, "Level 1") || !strings.Contains(snap, spriteSoft) || !strings.Contains(snap, spriteJoin) {
		t.Fatalf("expected HUD, terrain and join on screen, got:\n%s", snap)
	}
}

func TestATapPutsTheCursorOnTheTappedCell(t *testing.T) {
	g := NewGame(Config{Levels: Levels})
	s := sessionOf(func() *Game { return g })
	screen := render.NewBufferScreen(80, 24)
	ctx := context.Background()
	if err := s.Render(ctx, screen); err != nil {
		t.Fatal(err)
	}
	f := render.CenterFrame(screen, 2*g.Width(), g.Height())
	for _, half := range []int{0, 1} { // a cell is two columns wide
		x, y := f.Cell(2*5+half, 3)
		if err := s.Update(ctx, input.FrameInput{Taps: []input.Point{{X: x, Y: y}}}); err != nil {
			t.Fatal(err)
		}
		if got := g.Cursor(); got != (grid.Point{X: 5, Y: 3}) {
			t.Fatalf("cursor after a tap on half %d = %+v, want 5,3", half, got)
		}
		x, y = f.Cell(0, 0)
		s.Update(ctx, input.FrameInput{Taps: []input.Point{{X: x, Y: y}}})
	}
}
