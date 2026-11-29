package scan

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

func TestHelpIsShownWholeOnAnEightyByTwentyFourScreen(t *testing.T) {
	screen := render.NewBufferScreen(80, 24)
	help := round{}.Help()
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

// The help box, with its borders and padding, is no wider than the board,
// so it fits wherever the board does.
func TestHelpIsNoWiderThanTheBoard(t *testing.T) {
	for _, s := range (round{}).Help() {
		for _, line := range s.Lines {
			if n := len([]rune(line)); n > PlayfieldCols-2 {
				t.Errorf("help line %q is %d characters, more than %d", line, n, PlayfieldCols-2)
			}
		}
	}
}

func TestHelpNamesThePiecesAndTheKeys(t *testing.T) {
	var text strings.Builder
	for _, s := range (round{}).Help() {
		text.WriteString(strings.Join(s.Lines, "\n"))
	}
	for _, want := range []string{
		string(glyphUnscanned), string(glyphClean), string(glyphFlag), string(glyphCorrupted),
		"Space", "F", "M", "Arrows/WASD",
	} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("help does not mention %q:\n%s", want, text.String())
		}
	}
}
