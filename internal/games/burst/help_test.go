package burst

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
	"github.com/mattn/go-runewidth"
)

func TestHelpIsShownWholeOnAnEightyByTwentyFourScreen(t *testing.T) {
	for title, help := range bothHelps() {
		screen := render.NewBufferScreen(80, 24)
		if len(help) == 0 {
			t.Fatal("no help")
		}
		overlay.Draw(screen, overlay.NewInfo(title, help))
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
}

// A game at most 42 columns wide plays upright on a phone, and the help box
// is its text plus 4 columns, so no help line may pass 38.
func TestHelpFitsAPhoneHeldUpright(t *testing.T) {
	for _, help := range bothHelps() {
		for _, s := range help {
			for _, line := range s.Lines {
				if w := runewidth.StringWidth(line); w > 38 {
					t.Errorf("help line %q is %d columns, at most 38 fit", line, w)
				}
			}
		}
	}
}

// bothHelps is the help in English and in Spanish, by the title it is shown under.
func bothHelps() map[string][]overlay.Section {
	return map[string][]overlay.Section{"HELP": round{}.Help(), "AYUDA": round{}.SpanishHelp()}
}
