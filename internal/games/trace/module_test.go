package trace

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

func press(actions ...input.Action) input.FrameInput { return input.FrameInput{Actions: actions} }

// typed is a frame of typed text: letters that stand for actions arrive as
// both, as from a keyboard.
func typed(text string) input.FrameInput {
	f := input.FrameInput{Text: []rune(text)}
	for _, r := range text {
		if a := input.RuneAction(r); a != "" {
			f.Actions = append(f.Actions, a)
		}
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

// idle sends n empty frames, one tick each.
func idle(t *testing.T, s *session.Session, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		update(t, s, press())
	}
}

func TestArrowsAndWASDBothSteerYouInOnePlayer(t *testing.T) {
	for _, f := range []input.FrameInput{press(input.ActionUp), typed("w")} {
		g := newTestGame(1)
		start := g.Cycles()[0].Head
		s := sessionOf(g)
		update(t, s, f)
		idle(t, s, readyTicks+g.MoveTicks())
		if got := g.Cycles()[0].Head; got != start.Add(Up) {
			t.Fatalf("%+v: head %v, want %v", f, got, start.Add(Up))
		}
	}
}

func TestInTwoPlayersArrowsSteerP1AndWASDSteerP2(t *testing.T) {
	g := newTestGame(1)
	s := sessionOf(g)
	update(t, s, typed("2"))
	p1, p2 := g.Cycles()[0].Head, g.Cycles()[1].Head
	update(t, s, press(input.ActionUp), typed("s"))
	idle(t, s, readyTicks+g.MoveTicks())
	if got := g.Cycles()[0].Head; got != p1.Add(Up) {
		t.Fatalf("P1 follows the arrow only: %v, want %v", got, p1.Add(Up))
	}
	if got := g.Cycles()[1].Head; got != p2.Add(Down) {
		t.Fatalf("P2 follows S: %v, want %v", got, p2.Add(Down))
	}
}

func TestKeysTwoAndOneSwitchPlayersAndRestart(t *testing.T) {
	g := newTestGame(1)
	s := sessionOf(g)
	idle(t, s, readyTicks+3*g.MoveTicks())
	update(t, s, typed("2"))
	if g.Players() != 2 || len(g.Cycles()) != 2 {
		t.Fatalf("2 starts a two-player match: %d players", g.Players())
	}
	update(t, s, typed("1"))
	if g.Players() != 1 || g.Lives() != Lives || g.Score() != 0 {
		t.Fatalf("1 goes back to the rivals: %d players", g.Players())
	}
}

func TestTheGameOverComesAfterTheCrashWithTheScoreAndLevel(t *testing.T) {
	g := newTestGame(1)
	g.lives, g.score = 1, 700
	s := sessionOf(g)
	update(t, s, press(input.ActionUp))
	idle(t, s, readyTicks+(g.Cycles()[0].Head.Y+1)*g.MoveTicks())
	if _, open := s.Overlay(); open || g.Cycles()[0].Alive {
		t.Fatalf("the crash shows before the end")
	}
	idle(t, s, endTicks)
	m, open := s.Overlay()
	if !open || m.Title() != "SIGNAL LOST" {
		t.Fatalf("title %q, want SIGNAL LOST", m.Title())
	}
	if c := strings.Join(m.Sections()[0].Lines, "\n"); !strings.Contains(c, "Score: 700") || !strings.Contains(c, "Level: 1") {
		t.Fatalf("summary %q", c)
	}
	if got := (round{g}).Result().Score; got != 700 {
		t.Fatalf("result %d", got)
	}
}

func TestATwoPlayerMatchEndsNamingTheWinner(t *testing.T) {
	g := newTestGame(2)
	g.wins = [2]int{0, WinsToMatch - 1}
	s := sessionOf(g)
	update(t, s, press(input.ActionDown)) // P1 drives into the bottom wall
	idle(t, s, readyTicks+(Height-g.Cycles()[0].Head.Y)*g.MoveTicks()+endTicks)
	m, open := s.Overlay()
	if !open || m.Title() != "P2 WINS" {
		t.Fatalf("title %q, want P2 WINS", m.Title())
	}
	if got := (round{g}).Result().Score; got != 0 {
		t.Fatalf("a two-player match goes on no table: %d", got)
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
