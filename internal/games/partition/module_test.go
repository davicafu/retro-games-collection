package partition

import (
	"context"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
)

func update(t *testing.T, s *session.Session, frames ...input.FrameInput) {
	t.Helper()
	for _, f := range frames {
		if err := s.Update(context.Background(), f); err != nil {
			t.Fatalf("update: %v", err)
		}
	}
}

func TestTheArrowsMoveThePlayerAndTheLastOneInAFrameWins(t *testing.T) {
	g := gameWith([]Enemy{far})
	s := session.New(func() session.Round { return round{g} })
	update(t, s, input.FrameInput{Actions: []input.Action{input.ActionLeft, input.ActionRight}})
	if g.Player() != pt(Start.X+1, 0) {
		t.Fatalf("left then right in one frame moved the player to %v", g.Player())
	}
}

func TestTheRunEndsOnlyAfterTheLastCrashShows(t *testing.T) {
	g := gameWith([]Enemy{far}, Enemy{Cell: pt(21, 1), Vel: pt(-1, -1)})
	r := round{g}
	for !g.Over() {
		g.Step(Input{})
		if r.Over() != g.Over() {
			t.Fatalf("the round is over %v while the game is over %v", r.Over(), g.Over())
		}
	}
	if r.OverTitle() != "DISK LOST" {
		t.Fatalf("over title %q", r.OverTitle())
	}
	if got := r.Result().Score; got != g.Score() {
		t.Fatalf("result score %d, want %d", got, g.Score())
	}
}
