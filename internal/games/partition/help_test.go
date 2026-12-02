package partition

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

func TestHelpIsShownWholeOnAnEightyByTwentyFourScreen(t *testing.T) {
	screen := render.NewBufferScreen(80, 24)
	help := append(round{}.Help(), overlay.Text("Press any key..."))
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
			// The game is 42 columns wide: the help box must fit it too.
			if n := utf8.RuneCountInString(line); n > 38 {
				t.Errorf("help line %q is %d characters, more than 38", line, n)
			}
		}
	}
}

func TestHelpNamesTheGoalThePiecesAndTheKeys(t *testing.T) {
	var all strings.Builder
	for _, s := range (round{}).Help() {
		all.WriteString(strings.Join(s.Lines, "\n") + "\n")
	}
	for _, want := range []string{"75%", string(glyphClaimed), string(glyphLine), string(glyphScanner), string(glyphCrawler), "Arrows/WASD", "P/ESC", "Q: quit"} {
		if !strings.Contains(all.String(), want) {
			t.Errorf("help misses %q:\n%s", want, all.String())
		}
	}
}
