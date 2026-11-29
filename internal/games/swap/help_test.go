package swap

import (
	"strings"
	"testing"
	"unicode/utf8"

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

// The game is narrow enough to play upright on a phone, so its help fits
// a phone's width too.
func TestHelpLinesFitAPhoneUpright(t *testing.T) {
	for _, s := range (round{}).Help() {
		for _, line := range s.Lines {
			if n := utf8.RuneCountInString(line); n > 38 {
				t.Errorf("help line %q is %d characters, want at most 38", line, n)
			}
		}
	}
}
