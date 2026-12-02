package defrag

import (
	"testing"

	"github.com/mattn/go-runewidth"
)

// The Spanish help says the same in as many sections, and its box (text plus
// 4 columns of border and padding) fits the 41 columns the game declares.
func TestSpanishHelpHasTheSameSectionsAndFitsTheGameWidth(t *testing.T) {
	help, ayuda := round{}.Help(), round{}.SpanishHelp()
	if len(ayuda) != len(help) {
		t.Fatalf("Spanish help has %d sections, English help %d", len(ayuda), len(help))
	}
	for _, s := range ayuda {
		for _, line := range s.Lines {
			if w := runewidth.StringWidth(line); w > 37 {
				t.Errorf("ayuda line %q is %d columns, at most 37 fit", line, w)
			}
		}
	}
}
