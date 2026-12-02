package threads

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
	"github.com/mattn/go-runewidth"
)

func TestHelpIsShownWholeOnAnEightyByTwentyFourScreen(t *testing.T) {
	for title, help := range map[string][]overlay.Section{"HELP": round{}.Help(), "AYUDA": round{}.SpanishHelp()} {
		screen := render.NewBufferScreen(80, 24)
		overlay.Draw(screen, overlay.NewInfo(title, help))
		var snap strings.Builder
		for _, row := range screen.Rows() {
			snap.WriteString(string(row) + "\n")
		}
		for _, s := range help {
			for _, line := range s.Lines {
				if !strings.Contains(snap.String(), line) {
					t.Errorf("%s line %q not shown whole:\n%s", title, line, snap.String())
				}
			}
		}
	}
}

// The Spanish help says the same in as many sections, and its box (text plus
// 4 columns of border and padding) fits the 74 columns the game declares.
func TestSpanishHelpHasTheSameSectionsAndFitsTheGameWidth(t *testing.T) {
	help, ayuda := round{}.Help(), round{}.SpanishHelp()
	if len(ayuda) != len(help) {
		t.Fatalf("Spanish help has %d sections, English help %d", len(ayuda), len(help))
	}
	for _, s := range ayuda {
		for _, line := range s.Lines {
			if w := runewidth.StringWidth(line); w > 70 {
				t.Errorf("ayuda line %q is %d columns, at most 70 fit", line, w)
			}
		}
	}
}
