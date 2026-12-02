package packet

import (
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
	"github.com/mattn/go-runewidth"
)

// The help box (its text plus 4 columns of border and padding) fits the 46
// columns the game declares, in English and in Spanish.
func TestHelpFitsTheGameWidthInBothLanguages(t *testing.T) {
	for _, help := range [][]overlay.Section{round{}.Help(), round{}.SpanishHelp()} {
		for _, s := range help {
			for _, line := range s.Lines {
				if w := runewidth.StringWidth(line); w > 42 {
					t.Errorf("help line %q is %d columns, at most 42 fit", line, w)
				}
			}
		}
	}
}

func TestSpanishHelpHasTheSameSectionsAsTheEnglishOne(t *testing.T) {
	if en, es := len(round{}.Help()), len(round{}.SpanishHelp()); es != en {
		t.Errorf("Spanish help has %d sections, English has %d", es, en)
	}
}
