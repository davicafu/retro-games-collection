package route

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

// The help overlay is 4 columns wider than its longest line; it must stay
// within the frame's 38 so the game fits a phone held upright.
func TestHelpFitsTheFrameWidth(t *testing.T) {
	for _, s := range (round{}).Help() {
		for _, line := range s.Lines {
			if n := len([]rune(line)); n+4 > PlayCols+2 {
				t.Errorf("help line %q is %d long", line, n)
			}
		}
	}
}
