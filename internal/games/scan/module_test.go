package scan

import (
	"context"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
)

func sessionOf(g *Game) *session.Session {
	return session.New(func() session.Round { return newRound(g) })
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

func press(actions ...input.Action) input.FrameInput { return input.FrameInput{Actions: actions} }

func TestArrowsMoveTheCursorSpaceScansAndFFlags(t *testing.T) {
	s := sessionOf(newDisk())
	update(t, s, press(input.ActionRight), press(input.ActionDown))
	if got := game(s).Cursor(); got != (Cell{5, 5}) {
		t.Fatalf("cursor at %v, want (5,5)", got)
	}
	update(t, s, press(input.ActionSelect))
	if !game(s).Sector(Cell{5, 5}).Scanned {
		t.Fatal("space did not scan the cursor's sector")
	}
	update(t, s, press(input.ActionLeft), press(input.ActionLeft), press(input.ActionLeft),
		press(input.ActionLeft), press(input.ActionLeft), press(input.ActionUp), press(input.ActionUp),
		press(input.ActionUp), press(input.ActionUp), press(input.ActionUp)) // to (0,0)
	update(t, s, input.FrameInput{Actions: []input.Action{input.ActionFire}, Text: []rune{'f'}})
	if !game(s).Sector(Cell{0, 0}).Flagged {
		t.Fatalf("F did not flag the cursor's sector %v", game(s).Cursor())
	}
}

func TestMSwitchesWhatSpaceDoes(t *testing.T) {
	s := sessionOf(newDisk())
	update(t, s, input.FrameInput{Text: []rune{'m'}})
	if game(s).Mode() != ModeFlag {
		t.Fatal("m did not switch to flagging")
	}
	update(t, s, press(input.ActionSelect))
	if !game(s).Sector(Cell{4, 4}).Flagged {
		t.Fatal("space in flag mode did not flag")
	}
	update(t, s, input.FrameInput{Text: []rune{'M'}})
	if game(s).Mode() != ModeScan {
		t.Fatal("M did not switch back to scanning")
	}
}

func TestATapScansTheSectorUnderIt(t *testing.T) {
	s := sessionOf(newDisk())
	screen := render.NewBufferScreen(80, 24)
	if err := s.Render(context.Background(), screen); err != nil {
		t.Fatal(err)
	}
	f := render.CenterFrame(screen, PlayfieldCols, PlayfieldRows)
	x, y := place(f, game(s), firstScan)
	update(t, s, input.FrameInput{Taps: []input.Point{{X: x - 1, Y: y}}}) // the cell's left half
	if !game(s).Sector(firstScan).Scanned || game(s).Cursor() != firstScan {
		t.Fatalf("tap at (%d,%d) did not scan %v", x-1, y, firstScan)
	}
	before := game(s).Cursor()
	update(t, s, input.FrameInput{Taps: []input.Point{{X: x + 2, Y: y}}}) // right of the disk
	if game(s).Cursor() != before {
		t.Fatal("a tap off the disk moved the cursor")
	}
}

func TestTheRunEndsTitledAndRankedByScoreAndTime(t *testing.T) {
	// Disk 2's corrupted sectors are 16 in a row from the 51st free one: a
	// band across the disk that the first scan's cascade cannot cross.
	rng := layout(firstScan, corrupted...).(*scripted)
	for range DiskAt(2).Corrupted {
		*rng = append(*rng, 50)
	}
	g := NewGame(Config{Rand: rng})
	clearAll(g)
	for range ClearDelay {
		g.Step(Input{})
	}
	r := newRound(g)
	tap(g, Cell{0, 0})
	for row := range g.Rows() {
		for col := range g.Cols() {
			if c := (Cell{col, row}); g.Sector(c).Corrupted && !g.Lost() {
				tap(g, c)
			}
		}
	}
	if !g.Lost() || g.Cleared() != 1 {
		t.Fatalf("lost = %v, cleared = %d; want lost on disk 2", g.Lost(), g.Cleared())
	}
	for g.Lost() && !r.Over() {
		g.Step(Input{})
	}
	if !r.Over() {
		t.Fatal("the run did not end")
	}
	if r.OverTitle() != "DATA LOST" {
		t.Errorf("over title = %q", r.OverTitle())
	}
	if e := r.Result(); e.Score != g.Score() || e.Seconds != g.TotalSeconds() {
		t.Errorf("result = %+v, want score %d in %d s", e, g.Score(), g.TotalSeconds())
	}
}
