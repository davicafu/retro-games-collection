package firewall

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

// The game is 42 columns wide: its help keeps to 38 so the overlay fits.
func TestHelpLinesFitTheGamesWidth(t *testing.T) {
	for _, s := range (round{}).Help() {
		for _, line := range s.Lines {
			if n := len([]rune(line)); n > 38 {
				t.Errorf("help line %q is %d long, want at most 38", line, n)
			}
		}
	}
}

func TestHelpShowsThePiecesAndTheKeys(t *testing.T) {
	var all strings.Builder
	for _, s := range (round{}).Help() {
		all.WriteString(strings.Join(s.Lines, "\n") + "\n")
	}
	for _, want := range []string{spriteServer, spriteProbe, spriteFast, spriteTough, spriteFilter, spriteScanner, spriteThrottle, spriteCursor, "X", "Space", "Arrows"} {
		if !strings.Contains(all.String(), want) {
			t.Errorf("help misses %q:\n%s", want, all.String())
		}
	}
}
