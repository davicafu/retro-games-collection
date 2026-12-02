package swap

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

func TestHelpIsShownWholeOnAnEightyByTwentyFourScreen(t *testing.T) {
	for _, help := range [][]overlay.Section{round{}.Help(), round{}.SpanishHelp()} {
		showsWhole(t, help)
	}
}

func showsWhole(t *testing.T, help []overlay.Section) {
	t.Helper()
	screen := render.NewBufferScreen(80, 24)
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
	for _, s := range append(round{}.Help(), round{}.SpanishHelp()...) {
		for _, line := range s.Lines {
			if n := utf8.RuneCountInString(line); n > 38 {
				t.Errorf("help line %q is %d characters, want at most 38", line, n)
			}
		}
	}
}
