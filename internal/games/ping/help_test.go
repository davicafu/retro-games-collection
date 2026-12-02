package ping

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

// The help box (its text plus 4 columns of border and padding) fits the 42
// columns of a phone held upright.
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

func TestHelpNamesTheKeysAndThePieces(t *testing.T) {
	for _, c := range []struct {
		help []overlay.Section
		want []string
	}{
		{round{}.Help(), []string{"←→", "A/D", "1", "2", string(glyphBall), strings.Repeat(string(glyphBottom), PaddleWidth), "7"}},
		{round{}.SpanishHelp(), []string{"←→", "A/D", "1", "2", string(glyphBall), strings.Repeat(string(glyphBottom), PaddleWidth), "7"}},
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
