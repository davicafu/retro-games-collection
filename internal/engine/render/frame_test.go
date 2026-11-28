package render

import (
	"strings"
	"testing"
)

func TestCenterFrameCentresHUDAndBoxOnTheScreen(t *testing.T) {
	s := NewBufferScreen(20, 9)
	f := CenterFrame(s, 6, 3) // frame: 8 wide, HUD + blank row + 5 box rows = 7 tall

	if f.X != 6 || f.Y != 1 {
		t.Fatalf("frame origin = (%d,%d), want (6,1)", f.X, f.Y)
	}
	if x, y := f.Cell(0, 0); x != 7 || y != 4 {
		t.Fatalf("cell (0,0) = (%d,%d), want (7,4) inside the box", x, y)
	}
	if x, y := f.Cell(5, 3); x != 12 || y != 7 {
		t.Fatalf("cell (5,3) = (%d,%d), want (12,7) on the bottom border", x, y)
	}
}

func TestCenterFrameNeverStartsOffScreen(t *testing.T) {
	f := CenterFrame(NewBufferScreen(4, 2), 10, 10)
	if f.X != 0 || f.Y != 0 {
		t.Fatalf("frame origin = (%d,%d), want (0,0) on a small screen", f.X, f.Y)
	}
}

func TestFrameDrawWritesThePaddedHUDARowAboveTheBox(t *testing.T) {
	s := NewBufferScreen(10, 7)
	f := CenterFrame(s, 6, 3)
	WriteText(s, 2, 0, "stale!") // old HUD text must be overwritten

	f.Draw(s, "HUD")

	want := strings.Join([]string{
		"  HUD     ",
		"          ",
		" ┌──────┐ ",
		" │      │ ",
		" │      │ ",
		" │      │ ",
		" └──────┘ ",
	}, "\n")
	if got := s.Snapshot(); got != want {
		t.Fatalf("frame =\n%s\nwant\n%s", got, want)
	}
}

func TestFrameAtFindsThePlayfieldCellOfAScreenCell(t *testing.T) {
	f := CenterFrame(NewBufferScreen(40, 20), 10, 6)
	for _, c := range [][2]int{{0, 0}, {9, 5}, {4, 2}} {
		x, y := f.Cell(c[0], c[1])
		if col, row, ok := f.At(x, y); !ok || col != c[0] || row != c[1] {
			t.Errorf("At(Cell(%d,%d)) = %d,%d,%v", c[0], c[1], col, row, ok)
		}
	}
	for _, c := range [][2]int{{-1, 0}, {10, 0}, {0, -1}, {0, 6}} {
		x, y := f.Cell(c[0], c[1])
		if _, _, ok := f.At(x, y); ok {
			t.Errorf("At(Cell(%d,%d)) is on the border or outside, want not ok", c[0], c[1])
		}
	}
}
