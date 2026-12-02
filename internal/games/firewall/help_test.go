package firewall

import (
	"strings"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
)

func TestHelpIsShownWholeOnAnEightyByTwentyFourScreen(t *testing.T) {
	for title, help := range bothHelps() {
		screen := render.NewBufferScreen(80, 24)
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

// The game is 42 columns wide: its help keeps to 38 so the overlay fits.
func TestHelpLinesFitTheGamesWidth(t *testing.T) {
	for _, help := range bothHelps() {
		for _, s := range help {
			for _, line := range s.Lines {
				if n := len([]rune(line)); n > 38 {
					t.Errorf("help line %q is %d long, want at most 38", line, n)
				}
			}
		}
	}
}

func TestHelpShowsThePiecesAndTheKeys(t *testing.T) {
	for _, c := range []struct {
		help []overlay.Section
		want []string
	}{
		{round{}.Help(), []string{spriteServer, spriteProbe, spriteFast, spriteTough, spriteFilter, spriteScanner, spriteThrottle, spriteCursor, "X", "Space", "Arrows"}},
		{round{}.SpanishHelp(), []string{spriteServer, spriteProbe, spriteFast, spriteTough, spriteFilter, spriteScanner, spriteThrottle, spriteCursor, "X", "Espacio", "Flechas"}},
	} {
		var all strings.Builder
		for _, s := range c.help {
			all.WriteString(strings.Join(s.Lines, "\n") + "\n")
		}
		for _, want := range c.want {
			if !strings.Contains(all.String(), want) {
				t.Errorf("help misses %q:\n%s", want, all.String())
			}
		}
	}
}

// bothHelps is the help in English and in Spanish, by the title it is shown under.
func bothHelps() map[string][]overlay.Section {
	return map[string][]overlay.Section{"HELP": round{}.Help(), "AYUDA": round{}.SpanishHelp()}
}
