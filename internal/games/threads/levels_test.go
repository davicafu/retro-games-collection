package threads

import (
	"fmt"
	"strings"
	"testing"
)

func TestEveryLevelIsA36By18MapWithAForkAJoinAndASaneTarget(t *testing.T) {
	if len(Levels) < 5 {
		t.Fatalf("%d levels, want at least 5", len(Levels))
	}
	for i, l := range Levels {
		t.Run(fmt.Sprintf("level %d", i+1), func(t *testing.T) {
			if len(l.Map) != 18 {
				t.Fatalf("%d rows, want 18", len(l.Map))
			}
			forks, joins := 0, 0
			for y, row := range l.Map {
				if n := len([]rune(row)); n != 36 {
					t.Fatalf("row %d is %d cells, want 36", y, n)
				}
				forks += strings.Count(row, "F")
				joins += strings.Count(row, "J")
			}
			if forks != 1 || joins != 1 {
				t.Fatalf("%d forks and %d joins, want one of each", forks, joins)
			}
			if l.Threads <= 0 || l.Required <= 0 || l.Required > l.Threads || l.Seconds <= 0 {
				t.Fatalf("threads %d, required %d, seconds %d", l.Threads, l.Required, l.Seconds)
			}
		})
	}
}

func TestLevelsAskForMoreSavesAsTheyGo(t *testing.T) {
	for i := 1; i < len(Levels); i++ {
		if Levels[i].Required < Levels[i-1].Required {
			t.Fatalf("level %d asks for %d saves, fewer than level %d's %d", i+1, Levels[i].Required, i, Levels[i-1].Required)
		}
	}
}
