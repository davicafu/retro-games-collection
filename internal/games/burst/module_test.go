package burst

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

func TestArrowsAimAndSpaceOrUpFires(t *testing.T) {
	for _, c := range []struct {
		action input.Action
		want   int
	}{{input.ActionLeft, -1}, {input.ActionRight, 1}} {
		g := layoutGame(Red, Red, "R")
		update(t, sessionOf(g), press(c.action))
		if g.Aim() != c.want {
			t.Fatalf("%s: aim %d, want %d", c.action, g.Aim(), c.want)
		}
	}
	for _, fire := range []input.Action{input.ActionSelect, input.ActionUp} {
		g := layoutGame(Red, Red, "R")
		update(t, sessionOf(g), press(fire))
		if _, flying := g.Shot(); !flying {
			t.Fatalf("%s must fire", fire)
		}
	}
}

func TestATapAimsAtTheTappedPointAndFires(t *testing.T) {
	g := layoutGame(Red, Red, "R")
	s := sessionOf(g)
	screen := render.NewBufferScreen(80, 24)
	ctx := context.Background()
	if err := s.Render(ctx, screen); err != nil {
		t.Fatal(err)
	}
	f := render.CenterFrame(screen, Width, Rows)
	// Up and to the left, at 45 degrees on screen: 4 rows up is 8 columns
	// across, as a row is twice as tall as a column is wide.
	x, y := f.Cell(Cols-8, Rows-5)
	update(t, s, input.FrameInput{Taps: []input.Point{{X: x, Y: y}}})
	if g.Aim() < -46 || g.Aim() > -44 {
		t.Fatalf("aim after the tap = %d, want about -45", g.Aim())
	}
	if _, flying := g.Shot(); !flying {
		t.Fatal("a tap must fire")
	}
	// A tap on the border neither aims nor fires.
	g = layoutGame(Red, Red, "R")
	s = sessionOf(g)
	if err := s.Render(ctx, screen); err != nil {
		t.Fatal(err)
	}
	x, y = f.Cell(-1, 5)
	update(t, s, input.FrameInput{Taps: []input.Point{{X: x, Y: y}}})
	if _, flying := g.Shot(); flying || g.Aim() != 0 {
		t.Fatalf("a tap on the border fired or aimed (%d)", g.Aim())
	}
}

func TestReachingTheLineShowsTheEndWithScoreAndLevel(t *testing.T) {
	var layout []string
	for r := range LineRow {
		if r%2 == 0 {
			layout = append(layout, ".....R")
		} else {
			layout = append(layout, "....B")
		}
	}
	s := sessionOf(layoutGame(Yellow, Yellow, layout...))
	update(t, s, press(input.ActionSelect))
	for range 120 {
		update(t, s, press())
	}
	m, open := s.Overlay()
	if !open || m.Title() != "CLUSTER OVERFLOW" {
		t.Fatalf("overlay open=%v title %q, want CLUSTER OVERFLOW", open, m.Title())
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
	for _, want := range []string{"Score: 0", "Lv 1", "next", string(glyphGuide)} {
		if !strings.Contains(snap, want) {
			t.Fatalf("screen missing %q:\n%s", want, snap)
		}
	}
}
