package merge

import (
	"strconv"
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// drawn renders g on an 80x24 screen and returns the screen, the frame and
// the HUD row.
func drawn(g *Game) (*render.BufferScreen, render.Frame, string) {
	s := render.NewBufferScreen(80, 24)
	Draw(s, g)
	f := render.CenterFrame(s, boardCols, boardRows)
	return s, f, string(s.Rows()[f.Y])
}

// block returns the middle row of the block at row r, column c, and the
// colour it is drawn in.
func block(s *render.BufferScreen, f render.Frame, r, c int) (string, render.Color) {
	x, y := f.Cell(1+c*(blockCols+1), 1+r*(blockRows+1)+blockRows/2)
	return string(s.Rows()[y][x : x+blockCols]), s.Colors()[y][x]
}

func TestTheBoardFitsAnEightyByTwentyFourScreenAndAPhone(t *testing.T) {
	_, f, hud := drawn(gameWith(Board{{2}}))
	if f.X < 0 || f.Y < 0 || f.X+f.Width+2 > 80 || f.Y+4+f.Height > 24 {
		t.Fatalf("frame %+v does not fit 80x24", f)
	}
	if f.Width+2 > 42 {
		t.Fatalf("frame is %d columns, more than a phone held upright", f.Width+2)
	}
	if !strings.Contains(hud, "Score: 0") || !strings.Contains(hud, "Top: 2") {
		t.Fatalf("HUD %q misses the score or the top block", hud)
	}
}

func TestEachBlockShowsItsValueInItsOwnStyle(t *testing.T) {
	seen := map[string]int{}
	for v := 2; v <= Goal; v *= 2 {
		s, f, _ := drawn(gameWith(Board{{}, {0, 0, v}}))
		mid, color := block(s, f, 1, 2)
		if !strings.Contains(mid, " "+strconv.Itoa(v)+" ") {
			t.Fatalf("block %d drawn as %q", v, mid)
		}
		style := string([]rune(mid)[0]) + strconv.Itoa(int(color))
		if other, ok := seen[style]; ok {
			t.Fatalf("blocks %d and %d look the same (%q)", other, v, style)
		}
		seen[style] = v
	}
}

func TestAnEmptyCellIsDrawnAsADot(t *testing.T) {
	s, f, _ := drawn(gameWith(Board{{2}}))
	if mid, _ := block(s, f, 0, 1); strings.TrimSpace(mid) != "·" {
		t.Fatalf("empty cell drawn as %q", mid)
	}
}

func TestTheHUDOffersUndoOnlyWhenThereIsAMoveToTakeBack(t *testing.T) {
	g := gameWith(Board{{2}}, 0, 1)
	if _, _, hud := drawn(g); strings.Contains(hud, "Undo") {
		t.Fatalf("no move to undo yet: %q", hud)
	}
	g.Slide(Right)
	if _, _, hud := drawn(g); !strings.Contains(hud, "Undo") {
		t.Fatalf("the move can be undone: %q", hud)
	}
}

func TestReachingTheGoalIsAnnouncedOnTheBoard(t *testing.T) {
	g := gameWith(Board{{1024, 1024}}, 0, 1)
	g.Slide(Left)
	s, _, _ := drawn(g)
	if !strings.Contains(s.Snapshot(), bannerGoal) {
		t.Fatalf("2048 is announced:\n%s", s.Snapshot())
	}
	g.Slide(Down)
	if s, _, _ := drawn(g); strings.Contains(s.Snapshot(), bannerGoal) {
		t.Fatalf("the announcement goes after the next move")
	}
}
