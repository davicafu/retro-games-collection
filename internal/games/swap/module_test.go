package swap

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

func update(t *testing.T, s *session.Session, frames ...input.FrameInput) {
	t.Helper()
	for _, f := range frames {
		if err := s.Update(context.Background(), f); err != nil {
			t.Fatalf("update: %v", err)
		}
	}
}

func TestTheGameTicksSixtyTimesASecond(t *testing.T) {
	if TickPeriod != time.Second/60 {
		t.Fatalf("TickPeriod = %v, want a sixtieth of a second", TickPeriod)
	}
}

func TestRoundMapsArrowsToTheCursorAndSpaceToSelect(t *testing.T) {
	g := newTestGame(&script{values: []int{0, 1, 2}}, swapBoard()...)
	s := sessionOf(func() *Game { return g })
	update(t, s, press(input.ActionRight), press(input.ActionDown))
	if g.Cursor() != pt(1, 1) {
		t.Fatalf("right, down: cursor at %v, want (1,1)", g.Cursor())
	}
	update(t, s, press(input.ActionUp, input.ActionLeft)) // the last arrow wins
	if g.Cursor() != pt(0, 1) {
		t.Fatalf("up+left: cursor at %v, want (0,1)", g.Cursor())
	}
	update(t, s, press(input.ActionSelect))
	if !g.Selected() {
		t.Fatal("space did not select")
	}
}

func TestATapActsOnTheTappedCell(t *testing.T) {
	g := newTestGame(&script{values: []int{0, 1, 2}}, swapBoard()...)
	s := sessionOf(func() *Game { return g })
	screen := render.NewBufferScreen(42, 24)
	ctx := context.Background()
	if err := s.Render(ctx, screen); err != nil {
		t.Fatal(err)
	}
	f := render.CenterFrame(screen, Cols*cellWidth, Rows*cellHeight)
	tap := func(col, row int) input.FrameInput {
		x, y := f.Cell(col, row)
		return input.FrameInput{Taps: []input.Point{{X: x, Y: y}}}
	}
	// Any character of a cell, either of its rows, is that cell.
	update(t, s, tap(2*cellWidth+cellWidth-1, 6*cellHeight+cellHeight-1))
	if g.Cursor() != pt(2, 6) || !g.Selected() {
		t.Fatalf("tap: cursor %v selected %v, want (2,6) selected", g.Cursor(), g.Selected())
	}
	update(t, s, tap(2*cellWidth, 7*cellHeight))
	if g.Score() != 3*PointsPerToken {
		t.Fatalf("score %d after tapping the neighbour, want the swap's line", g.Score())
	}
	// A tap on the box or outside it does nothing.
	update(t, s, tap(-1, 0))
	if g.Cursor() != pt(2, 7) || g.Selected() {
		t.Fatalf("a tap on the border moved the cursor to %v or selected", g.Cursor())
	}
}

func TestTheRoundEndsTimedOutWithItsScoreAndBestCombo(t *testing.T) {
	g := newTestGame(&script{values: []int{0}}, base...)
	r := newRound(g)
	steps(g, StartTime)
	if !r.Over() || r.OverTitle() != "TIMED OUT" {
		t.Fatalf("over %v titled %q, want over and TIMED OUT", r.Over(), r.OverTitle())
	}
	if r.Result().Score != g.Score() {
		t.Fatalf("result score %d, want %d", r.Result().Score, g.Score())
	}
	lines := strings.Join(r.Summary()[0].Lines, "\n")
	if !strings.Contains(lines, "Score: 0") || !strings.Contains(lines, "Best combo: x0") {
		t.Fatalf("summary %q, want the score and the best combo", lines)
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
	if snap := screen.Snapshot(); !strings.Contains(snap, "Score 0") || !strings.Contains(snap, "[") {
		t.Fatalf("expected the HUD and the cursor on screen, got:\n%s", snap)
	}
}
