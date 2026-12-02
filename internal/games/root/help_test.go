package root

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
	"github.com/mattn/go-runewidth"
)

func TestHelpIsShownWholeOnAnEightyByTwentyFourScreen(t *testing.T) {
	screen := render.NewBufferScreen(80, 24)
	help := round{}.Help()
	if len(help) == 0 {
		t.Fatal("no help")
	}
	overlay.Draw(screen, overlay.NewInfo("HELP", help))
	var snap strings.Builder
	for _, row := range screen.Rows() {
		snap.WriteString(string(row) + "\n")
	}
	for _, s := range help {
		for _, line := range s.Lines {
			if !strings.Contains(snap.String(), line) {
				t.Errorf("help line %q not shown whole:\n%s", line, snap.String())
			}
		}
	}
}

// The game is 42 columns wide (the 40-column level and its borders), so the
// help box, its text plus 4 columns, keeps to 42 and each line to 38.
func TestHelpLinesFitThirtyEightColumns(t *testing.T) {
	for _, s := range (round{}).Help() {
		for _, line := range s.Lines {
			if w := runewidth.StringWidth(line); w > 38 {
				t.Errorf("help line %q is %d columns, at most 38 fit", line, w)
			}
		}
	}
}

func TestHelpNamesThePiecesAndTheKeys(t *testing.T) {
	var all strings.Builder
	for _, s := range (round{}).Help() {
		all.WriteString(strings.Join(s.Lines, "\n") + "\n")
	}
	for _, want := range []string{"@", ">", "+", "w", "d", "k", "Arrows", ". or space", "E:"} {
		if !strings.Contains(all.String(), want) {
			t.Errorf("help misses %q:\n%s", want, all.String())
		}
	}
}
