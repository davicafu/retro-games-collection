package trace

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/grid"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

func drawn(g *Game) (*render.BufferScreen, render.Frame) {
	screen := render.NewBufferScreen(80, 24)
	Draw(screen, g)
	return screen, render.CenterFrame(screen, Width, Height)
}

func cellAt(screen *render.BufferScreen, f render.Frame, p grid.Point) render.Cell {
	x, y := f.Cell(p.X, p.Y)
	return render.Cell{Rune: screen.Rows()[y][x], Color: screen.Colors()[y][x]}
}

func TestTheHUDShowsScoreLivesAndLevel(t *testing.T) {
	g := newTestGame(1)
	g.score = 300
	screen, _ := drawn(g)
	if snap := screen.Snapshot(); !strings.Contains(snap, "Score: 300  Lives: 3  Level: 1") {
		t.Fatalf("HUD missing:\n%s", snap)
	}
}

func TestInTwoPlayersTheHUDShowsTheMatch(t *testing.T) {
	g := newTestGame(2)
	g.wins = [2]int{2, 1}
	screen, _ := drawn(g)
	if snap := screen.Snapshot(); !strings.Contains(snap, "P1 arrows 2 : 1 WASD P2") {
		t.Fatalf("match HUD missing:\n%s", snap)
	}
}

func TestYouAreCyanAndRivalsRedWithTheirTrails(t *testing.T) {
	g := newTestGame(1)
	ready(g)
	moves(g, 1)
	screen, f := drawn(g)
	you, rival := g.Cycles()[0], g.Cycles()[1]
	if c := cellAt(screen, f, you.Head); c.Rune != '▶' || c.Color != render.ColorCyan {
		t.Fatalf("your head: %q %v", c.Rune, c.Color)
	}
	if c := cellAt(screen, f, you.Head.Add(Left)); c.Rune != '━' || c.Color != render.ColorCyan {
		t.Fatalf("your trail: %q %v", c.Rune, c.Color)
	}
	if c := cellAt(screen, f, rival.Head); c.Color != render.ColorRed {
		t.Fatalf("rival head: %q %v", c.Rune, c.Color)
	}
}

func TestATurnDrawsACorner(t *testing.T) {
	g := newTestGame(1)
	start := g.Cycles()[0].Head
	ready(g)
	moves(g, 1)
	g.Turn(0, Up)
	moves(g, 1)
	screen, f := drawn(g)
	if c := cellAt(screen, f, start.Add(Right)); c.Rune != '┛' {
		t.Fatalf("right then up joins left and up: %q", c.Rune)
	}
}

func TestTheCrashIsLitYellow(t *testing.T) {
	g := newTestGame(1)
	g.Turn(0, Up)
	ready(g)
	moves(g, g.Cycles()[0].Head.Y+1)
	screen, f := drawn(g)
	if c := cellAt(screen, f, g.Crashes()[0]); c.Color != render.ColorYellow {
		t.Fatalf("crash cell: %q %v", c.Rune, c.Color)
	}
	if snap := screen.Snapshot(); !strings.Contains(snap, "CRASHED") {
		t.Fatalf("crash banner missing:\n%s", snap)
	}
}

func TestReadyIsAnnouncedBeforeTheStart(t *testing.T) {
	g := newTestGame(1)
	screen, _ := drawn(g)
	if !strings.Contains(screen.Snapshot(), "READY") {
		t.Fatalf("READY missing:\n%s", screen.Snapshot())
	}
	ready(g)
	if screen, _ := drawn(g); strings.Contains(screen.Snapshot(), "READY") {
		t.Fatalf("READY must go once the cycles move")
	}
}
