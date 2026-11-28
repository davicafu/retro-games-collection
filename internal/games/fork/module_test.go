package fork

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

func sessionOf(newGame func() *Game) *session.Session {
	return session.New(func() session.Round { return round{newGame()} })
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

func TestRoundWalksWithTheArrowsAndTheLastOneWins(t *testing.T) {
	for _, c := range []struct {
		actions []input.Action
		want    grid.Point
	}{
		{[]input.Action{input.ActionUp}, pt(3, 2)},
		{[]input.Action{input.ActionDown}, pt(3, 4)},
		{[]input.Action{input.ActionLeft}, pt(2, 3)},
		{[]input.Action{input.ActionRight}, pt(4, 3)},
		{[]input.Action{input.ActionDown, input.ActionRight}, pt(4, 3)},
	} {
		s := sessionOf(func() *Game { return newTestGame(open...) })
		game(s).player = pt(3, 3)
		update(t, s, press(c.actions...))
		if got := game(s).Player(); got != c.want {
			t.Fatalf("%v: player at %v, want %v", c.actions, got, c.want)
		}
	}
}

func TestRoundDropsABombWithSpace(t *testing.T) {
	s := sessionOf(func() *Game { return newTestGame(open...) })
	update(t, s, press(input.ActionSelect))
	if bombs := game(s).Bombs(); len(bombs) != 1 || bombs[0].Cell != pt(5, 5) {
		t.Fatalf("bombs = %v, want one where the player stands", bombs)
	}
}

func TestBeingKilledShowsTheEndTitleWithScoreAndLevel(t *testing.T) {
	s := sessionOf(func() *Game {
		g := newTestGame(corridor...)
		g.lives, g.score, g.level = 1, 340, 2
		return g
	})
	update(t, s, press(input.ActionSelect))
	for i := 0; i < FuseTicks; i++ {
		update(t, s, press())
	}
	m, open := s.Overlay()
	if !open || m.Title() != "PROCESS KILLED" {
		t.Fatalf("title = %q, want PROCESS KILLED", m.Title())
	}
	if content := strings.Join(m.Sections()[0].Lines, "\n"); !strings.Contains(content, "Score: 340") || !strings.Contains(content, "Level: 2") {
		t.Fatalf("summary %q missing score or level", content)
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
	snap := screen.Snapshot()
	if !strings.Contains(snap, "Level 1") || !strings.Contains(snap, spritePlayer) || !strings.Contains(snap, spriteDaemon[KindWanderer]) {
		t.Fatalf("expected HUD, player and daemons on screen, got:\n%s", snap)
	}
}
