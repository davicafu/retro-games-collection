package merge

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

func sessionOf(g *Game) *session.Session {
	return session.New(func() session.Round { return round{g} })
}

func update(t *testing.T, s *session.Session, frames ...input.FrameInput) {
	t.Helper()
	for _, f := range frames {
		if err := s.Update(context.Background(), f); err != nil {
			t.Fatalf("update: %v", err)
		}
	}
}

func TestTheArrowsSlideTheBlocks(t *testing.T) {
	for _, c := range []struct {
		action   input.Action
		row, col int
	}{
		{input.ActionUp, 0, 1}, {input.ActionDown, 3, 1}, {input.ActionLeft, 1, 0}, {input.ActionRight, 1, 3},
	} {
		g := gameWith(Board{{}, {0, 4}}, 0, 1) // the new 2 lands on (0,0)
		update(t, sessionOf(g), press(c.action))
		if got := g.Board()[c.row][c.col]; got != 4 {
			t.Fatalf("%s: the 4 should be at (%d,%d):\n%v", c.action, c.row, c.col, g.Board())
		}
	}
}

func TestUTakesBackTheLastMove(t *testing.T) {
	b := Board{{2, 2}}
	g := gameWith(b, 0, 1)
	s := sessionOf(g)
	update(t, s, press(input.ActionRight))
	if g.Board() == b {
		t.Fatalf("the move should change the grid")
	}
	update(t, s, press(input.ActionUndo))
	if g.Board() != b || g.Score() != 0 {
		t.Fatalf("undo restores the board:\n%v score %d", g.Board(), g.Score())
	}
}

func TestNoMoveLeftEndsTheRoundWithTheScoreAndTopBlock(t *testing.T) {
	almost := Board{
		{2, 4, 2, 4},
		{4, 2, 4, 2},
		{2, 4, 2, 4},
		{0, 8, 16, 8},
	}
	g := gameWith(almost, 0, 1)
	g.score = 340
	s := sessionOf(g)
	update(t, s, press(input.ActionLeft))
	m, open := s.Overlay()
	if !open || m.Title() != "OUT OF MEMORY" {
		t.Fatalf("title = %q, want OUT OF MEMORY", m.Title())
	}
	if content := strings.Join(m.Sections()[0].Lines, "\n"); !strings.Contains(content, "Score: 340") || !strings.Contains(content, "Top block: 16") {
		t.Fatalf("summary %q misses the score or the top block", content)
	}
	if got := (round{g}).Result().Score; got != 340 {
		t.Fatalf("result score %d", got)
	}
}

func TestModuleRunRendersAndQuits(t *testing.T) {
	manual := clock.NewManual()
	screen := render.NewBufferScreen(80, 24)
	provider := &scriptedProvider{frames: []input.FrameInput{press(), press(input.ActionQuit)}}
	module := NewModule(manual, screen, provider, rand.New(rand.NewSource(1)))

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
	if snap := screen.Snapshot(); !strings.Contains(snap, "Score: 0") {
		t.Fatalf("expected the HUD on screen, got:\n%s", snap)
	}
}
