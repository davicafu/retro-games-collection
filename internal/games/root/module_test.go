package root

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

// play runs the frames through a session around g, rendered on 80×24 first
// so taps find the playfield.
func play(t *testing.T, g *Game, frames ...input.FrameInput) *session.Session {
	t.Helper()
	s := session.New(func() session.Round { return newRound(g) })
	screen := render.NewBufferScreen(80, 24)
	for _, f := range frames {
		if err := s.Render(context.Background(), screen); err != nil {
			t.Fatalf("render: %v", err)
		}
		if err := s.Update(context.Background(), f); err != nil {
			t.Fatalf("update: %v", err)
		}
	}
	return s
}

func TestTheArrowsMove(t *testing.T) {
	for _, c := range []struct {
		action input.Action
		want   grid.Point
	}{
		{input.ActionUp, grid.Point{X: 2, Y: 0}}, {input.ActionDown, grid.Point{X: 2, Y: 2}},
		{input.ActionLeft, grid.Point{X: 1, Y: 1}}, {input.ActionRight, grid.Point{X: 3, Y: 1}},
	} {
		g := gameFrom("....", ".@..", "....")
		g.player = grid.Point{X: 2, Y: 1}
		play(t, g, input.FrameInput{Actions: []input.Action{c.action}})
		if g.Player() != c.want {
			t.Errorf("%s: player at %v, want %v", c.action, g.Player(), c.want)
		}
	}
}

func TestDotAndSpaceWaitATurn(t *testing.T) {
	for name, f := range map[string]input.FrameInput{
		".":     {Text: []rune{'.'}},
		"space": {Actions: []input.Action{input.ActionSelect}, Text: []rune{' '}},
	} {
		g := gameFrom("#@w.#")
		play(t, g, f)
		if g.HP() != 19 {
			t.Errorf("%s: the worm should bite during the wait, hp %d", name, g.HP())
		}
	}
}

func TestEUsesAPatchKit(t *testing.T) {
	g := gameFrom("#@.#")
	g.hp, g.kits = 10, 1
	play(t, g, input.FrameInput{Text: []rune{'e'}})
	if g.HP() != 18 || g.Kits() != 0 {
		t.Fatalf("hp %d kits %d, want 18 and 0", g.HP(), g.Kits())
	}
}

func TestATapOnANeighbouringCellMovesThereAndAFartherOneDoesNothing(t *testing.T) {
	g := gameFrom("#@...#")
	f := render.CenterFrame(render.NewBufferScreen(80, 24), Cols, Rows)
	tap := func(col, row int) input.FrameInput {
		x, y := f.Cell(col, row)
		return input.FrameInput{Taps: []input.Point{{X: x, Y: y}}}
	}
	play(t, g, tap(3, 0))
	if g.Player() != (grid.Point{X: 1, Y: 0}) {
		t.Fatalf("a tap two cells away moved the player to %v", g.Player())
	}
	play(t, g, tap(2, 0))
	if g.Player() != (grid.Point{X: 2, Y: 0}) {
		t.Fatalf("a tap next to the player should move there, player at %v", g.Player())
	}
}

func TestTheRunEndsKilledOrAtRootWithScoreLevelAndKills(t *testing.T) {
	dead := gameFrom("#@k#")
	dead.hp, dead.score, dead.kills = 3, 340, 4
	s := play(t, dead, input.FrameInput{Text: []rune{'.'}})
	m, open := s.Overlay()
	if !open || m.Title() != "PROCESS KILLED" {
		t.Fatalf("title %q, want PROCESS KILLED", m.Title())
	}
	content := strings.Join(m.Sections()[0].Lines, "\n")
	for _, want := range []string{"Score: 340", "Level: 1", "Kills: 4"} {
		if !strings.Contains(content, want) {
			t.Errorf("summary %q misses %q", content, want)
		}
	}
	if got := newRound(dead).Result().Score; got != 340 {
		t.Fatalf("result score %d", got)
	}

	won := gameFrom("#@>#")
	won.depth = RootDepth
	s = play(t, won, input.FrameInput{Actions: []input.Action{input.ActionRight}})
	if m, _ := s.Overlay(); m.Title() != "ROOT ACCESS" {
		t.Fatalf("title %q, want ROOT ACCESS", m.Title())
	}
}

func TestModuleRunRendersAndQuits(t *testing.T) {
	manual := clock.NewManual()
	screen := render.NewBufferScreen(80, 24)
	provider := &scriptedProvider{frames: []input.FrameInput{{}, {Actions: []input.Action{input.ActionQuit}}}}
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
	if snap := screen.Snapshot(); !strings.Contains(snap, "Lvl 1  HP 20/20") || !strings.Contains(snap, "@") {
		t.Fatalf("expected the HUD and the player on screen, got:\n%s", snap)
	}
}
