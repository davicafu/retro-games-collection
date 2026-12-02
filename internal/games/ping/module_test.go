package ping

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

// typed is a typed character as the terminal sends it: as text, and as the
// action it stands for, if any.
func typed(r rune) input.FrameInput {
	f := input.FrameInput{Text: []rune{r}}
	if a := input.RuneAction(r); a != "" {
		f.Actions = []input.Action{a}
	}
	return f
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

func TestWithTheRivalTheArrowsOrADMoveYourPaddle(t *testing.T) {
	for _, f := range []input.FrameInput{press(input.ActionLeft), typed('a')} {
		g := newTestGame(false)
		start, _ := g.Paddles()
		update(t, sessionOf(g), f)
		if x, _ := g.Paddles(); x != start-1 {
			t.Fatalf("%+v: paddle at %d, want %d", f, x, start-1)
		}
	}
}

func TestKeyTwoSwitchesToTwoPlayersAndRestartsTheMatch(t *testing.T) {
	g := newTestGame(false)
	g.pts = [2]int{3, 2}
	s := sessionOf(g)
	update(t, s, typed('2'))
	if b, top := g.Points(); !g.TwoPlayer() || b != 0 || top != 0 {
		t.Fatalf("two players %v, points %d-%d: 2 starts a two-player match", g.TwoPlayer(), b, top)
	}
	bottom, top := g.Paddles()
	update(t, s, typed('d'))
	if b, tp := g.Paddles(); b != bottom || tp != top+1 {
		t.Fatalf("D moves the top paddle only: bottom %d→%d, top %d→%d", bottom, b, top, tp)
	}
	bottom, top = g.Paddles()
	update(t, s, press(input.ActionLeft))
	if b, tp := g.Paddles(); b != bottom-1 || tp != top {
		t.Fatalf("← moves the bottom paddle only: bottom %d→%d, top %d→%d", bottom, b, top, tp)
	}
}

func TestKeyOneGoesBackToTheRivalAndRestartsTheMatch(t *testing.T) {
	g := newTestGame(true)
	g.pts = [2]int{1, 4}
	update(t, sessionOf(g), typed('1'))
	if b, top := g.Points(); g.TwoPlayer() || b != 0 || top != 0 {
		t.Fatalf("two players %v, points %d-%d: 1 goes back to the rival", g.TwoPlayer(), b, top)
	}
}

func TestLosingTheSetEndsTheRoundWithTheScore(t *testing.T) {
	g := newTestGame(false)
	g.score = 120
	g.pts = [2]int{2, PointsToWin - 1}
	s := sessionOf(g)
	x, _ := g.Paddles()
	place(g, (x+PaddleWidth+3)%CourtWidth, bottomRow, 0, 150)
	update(t, s, press())
	m, open := s.Overlay()
	if !open || m.Title() != "LINK DOWN" {
		t.Fatalf("title = %q, want LINK DOWN", m.Title())
	}
	if content := strings.Join(m.Sections()[0].Lines, "\n"); !strings.Contains(content, "Score: 120") || !strings.Contains(content, "Set 1: 2-7") {
		t.Fatalf("summary %q misses the score or the set", content)
	}
	if got := (round{g}).Result().Score; got != 120 {
		t.Fatalf("result score %d", got)
	}
}

func TestATwoPlayerMatchNamesTheWinner(t *testing.T) {
	g := newTestGame(true)
	g.pts = [2]int{PointsToWin - 1, 3}
	s := sessionOf(g)
	_, tx := g.Paddles()
	place(g, (tx+PaddleWidth+3)%CourtWidth, topRow, 0, -150)
	update(t, s, press())
	if m, _ := s.Overlay(); m.Title() != "BOTTOM WINS" {
		t.Fatalf("title = %q, want BOTTOM WINS", m.Title())
	}
}

func TestModuleRunRendersAndQuits(t *testing.T) {
	manual := clock.NewManual()
	screen := render.NewBufferScreen(80, 24)
	provider := &scriptedProvider{frames: []input.FrameInput{press(), press(input.ActionQuit)}}
	module := NewModule(manual, screen, provider, rand.New(rand.NewSource(1)))

	errCh := make(chan error, 1)
	go func() { errCh <- module.Run(context.Background()) }()
	manual.Advance(TickPeriod)
	manual.Advance(TickPeriod)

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
