package trace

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
	snap := screen.Snapshot()
	for _, s := range help {
		for _, line := range s.Lines {
			if !strings.Contains(snap, line) {
				t.Errorf("help line %q not shown whole:\n%s", line, snap)
			}
		}
	}
}

// Trace plays upright on a phone, 42 columns wide, so its help box must fit.
func TestHelpLinesFitANarrowScreen(t *testing.T) {
	for _, s := range (round{}).Help() {
		for _, line := range s.Lines {
			if n := utf8.RuneCountInString(line); n > 38 {
				t.Errorf("help line %q is %d characters, more than 38", line, n)
			}
		}
	}
}
