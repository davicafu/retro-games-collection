package burst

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

// A game at most 42 columns wide plays upright on a phone, and the help box
// is its text plus 4 columns, so no help line may pass 38.
func TestHelpFitsAPhoneHeldUpright(t *testing.T) {
	for _, s := range (round{}).Help() {
		for _, line := range s.Lines {
			if w := runewidth.StringWidth(line); w > 38 {
				t.Errorf("help line %q is %d columns, at most 38 fit", line, w)
			}
		}
	}
}
