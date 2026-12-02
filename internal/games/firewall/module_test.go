package firewall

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

func typed(r rune) input.FrameInput {
	f := input.FrameInput{Text: []rune{r}}
	if a := input.RuneAction(r); a != "" {
		f.Actions = []input.Action{a}
	}
	return f
}

func update(t *testing.T, s *session.Session, frames ...input.FrameInput) {
	t.Helper()
	for _, f := range frames {
		if err := s.Update(context.Background(), f); err != nil {
			t.Fatalf("update: %v", err)
		}
	}
}

func TestTheBuildAndSellKeysAreFreeOfActions(t *testing.T) {
	for _, r := range "123xX" {
		if a := input.RuneAction(r); a != "" {
			t.Fatalf("%q stands for %q", r, a)
		}
	}
}

func TestKeysMoveTheCursorBuildSellAndCallTheWave(t *testing.T) {
	g := newTestGame(corridor)
	g.credits = 100
	s := session.New(func() session.Round { return newRound(g) })
	update(t, s, press(input.ActionUp), typed('1'))
	if tw, ok := g.Tower(pt(5, 0)); !ok || tw.Defence != Filter {
		t.Fatalf("up then 1: no filter at (5,0), cursor %v", g.Cursor())
	}
	update(t, s, typed('x'))
	if _, ok := g.Tower(pt(5, 0)); ok {
		t.Fatal("x did not sell the filter")
	}
	for _, c := range []struct {
		key  rune
		want Defence
	}{{'2', Scanner}, {'3', Throttle}} {
		update(t, s, make([]input.FrameInput, CursorGlide)...) // let the last press settle
		update(t, s, press(input.ActionLeft), typed(c.key))
		if tw, ok := g.Tower(g.Cursor()); !ok || tw.Defence != c.want {
			t.Fatalf("%q built %+v at %v, want %v", c.key, tw, g.Cursor(), c.want)
		}
	}
	update(t, s, typed(' '))
	if g.Wave() != 1 {
		t.Fatalf("space: wave %d, want the first called", g.Wave())
	}
}

func TestATapPutsTheCursorOnTheTappedCell(t *testing.T) {
	g := newTestGame(Maps[0])
	r := newRound(g)
	s := session.New(func() session.Round { return r })
	screen := render.NewBufferScreen(80, 24)
	if err := s.Render(context.Background(), screen); err != nil {
		t.Fatal(err)
	}
	f := render.CenterFrame(screen, 2*g.Width(), g.Height()+1)
	x, y := f.Cell(2*7+1, 3) // the right half of cell (7,3)
	update(t, s, input.FrameInput{Taps: []input.Point{{X: x, Y: y}}})
	if g.Cursor() != pt(7, 3) {
		t.Fatalf("tap on (7,3): cursor %v", g.Cursor())
	}
	x, y = f.Cell(2, g.Height()) // the legend
	update(t, s, input.FrameInput{Taps: []input.Point{{X: x, Y: y}}})
	if g.Cursor() != pt(7, 3) {
		t.Fatalf("a tap on the legend moved the cursor to %v", g.Cursor())
	}
}

func TestTheRoundEndsWithTheServerDown(t *testing.T) {
	g := newTestGame(corridor)
	g.integrity, g.score = 1, 340
	s := session.New(func() session.Round { return newRound(g) })
	update(t, s, typed(' '))
	update(t, s, make([]input.FrameInput, 300)...)
	m, open := s.Overlay()
	if !open || m.Title() != "SERVER DOWN" {
		t.Fatalf("title = %q, want SERVER DOWN", m.Title())
	}
	content := strings.Join(m.Sections()[0].Lines, "\n")
	if !strings.Contains(content, "Score: 365") || !strings.Contains(content, "Wave: 1") {
		t.Fatalf("summary %q missing score or wave", content)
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
	if !strings.Contains(snap, "Wave 0") || !strings.Contains(snap, spriteServer) || !strings.Contains(snap, "x sell") {
		t.Fatalf("expected HUD, map and legend on screen, got:\n%s", snap)
	}
}
