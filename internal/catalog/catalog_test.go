package catalog

import (
	"context"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/session"
)

func TestGamesListsTheCollectionInMenuOrder(t *testing.T) {
	want := []string{"Snake", "Sokoban", "Runner", "Drone", "Breach", "Botnet", "Leak", "Packet", "Debris", "Rack", "Defrag", "Fork", "Patch", "Threads", "Merge", "Scan", "Swap", "Route", "Ping", "Trace", "Partition", "Burst", "Firewall", "Root", "Hack"}
	games := Games()
	if len(games) != len(want) {
		t.Fatalf("got %d games, want %d", len(games), len(want))
	}
	for i, g := range games {
		if g.Name != want[i] {
			t.Errorf("game %d = %q, want %q", i, g.Name, want[i])
		}
		if g.Description == "" || g.Controls == "" || g.Start == nil {
			t.Errorf("%s is missing its description, controls or starter", g.Name)
		}
	}
}

func TestGamesReturnsACopyCallersCanChange(t *testing.T) {
	Games()[0].Name = "changed"
	if got := Games()[0].Name; got != "Snake" {
		t.Fatalf("first game = %q after a caller changed its copy", got)
	}
}

func TestOnlyHackTakesTypedTextAndIsSaved(t *testing.T) {
	for _, g := range Games() {
		hack := g.Name == "Hack"
		if g.Typing != hack || g.Saved != hack {
			t.Errorf("%s: Typing=%v Saved=%v", g.Name, g.Typing, g.Saved)
		}
	}
}

func TestFindIgnoresCase(t *testing.T) {
	g, ok := Find("dEfRaG")
	if !ok || g.Name != "Defrag" {
		t.Fatalf("Find(dEfRaG) = %q, %v", g.Name, ok)
	}
	if _, ok := Find("pong"); ok {
		t.Fatal("Find(pong) found a game")
	}
}

func TestKeyIsTheLowercaseName(t *testing.T) {
	g, _ := Find("Snake")
	if g.Key() != "snake" {
		t.Fatalf("Key = %q", g.Key())
	}
}

// Every starter runs its game until the context ends.
func TestEveryGameStartsAndStopsWithItsContext(t *testing.T) {
	book, _ := records.Open("")
	saves, _ := records.OpenSaves("")
	for _, g := range Games() {
		t.Run(g.Name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			l := Launch{Board: book.Board(g.Key())}
			if g.Saved {
				l.Save = saves.Slot(g.Key())
			}
			done := make(chan error, 1)
			go func() { done <- g.Start(ctx, input.NewChannelInput(1), render.NewBufferScreen(80, 24), l) }()
			cancel()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("game did not stop after its context was cancelled")
			}
		})
	}
}

func TestOnlyTheShipPaddleAndCrosshairGamesGlideWhileAKeyIsHeld(t *testing.T) {
	sides := []input.Action{input.ActionLeft, input.ActionRight}
	want := map[string][]input.Action{
		"breach":    sides,
		"botnet":    sides,
		"ping":      sides,
		"burst":     sides,
		"debris":    {input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown},
		"firewall":  {input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown},
		"fork":      {input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown},
		"patch":     {input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown},
		"partition": {input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown},
		"threads":   {input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown},
	}
	for _, g := range Games() {
		if got := g.Glides; !reflect.DeepEqual(got, want[g.Key()]) {
			t.Errorf("%s glides %v, want %v", g.Name, got, want[g.Key()])
		}
	}
}

// widthScreen notes, at each frame, the columns drawn on so far and
// whether the help was shown in English and in Spanish.
type widthScreen struct {
	*render.BufferScreen
	mu          sync.Mutex
	left, right int
	help, ayuda bool
}

func (s *widthScreen) Present() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, row := range s.Rows() {
		s.help = s.help || strings.Contains(string(row), "HELP")
		s.ayuda = s.ayuda || strings.Contains(string(row), "AYUDA")
		for x, r := range row {
			if r != ' ' && r != 0 {
				s.left, s.right = min(s.left, x), max(s.right, x)
			}
		}
	}
	return nil
}

// drawnWidth plays g for a moment on a wide screen, opens its help, switches
// it to Spanish, opens its pause menu, and returns how many columns it drew
// on and whether the help showed in English and in Spanish.
func drawnWidth(g Game) (int, bool, bool) {
	defer session.SetHelpLanguage(session.English)
	book, _ := records.Open("")
	saves, _ := records.OpenSaves("")
	l := Launch{Board: book.Board(g.Key())}
	if g.Saved {
		l.Save = saves.Slot(g.Key())
	}
	screen := &widthScreen{BufferScreen: render.NewBufferScreen(120, 30), left: 120, right: -1}
	keys := input.NewChannelInput(4)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- g.Start(ctx, keys, screen, l) }()
	time.Sleep(150 * time.Millisecond)
	keys.Type('?')
	time.Sleep(150 * time.Millisecond)
	keys.Type('?')
	time.Sleep(150 * time.Millisecond)
	keys.Send(input.ActionPause)
	keys.Send(input.ActionPause)
	time.Sleep(150 * time.Millisecond)
	cancel()
	<-done
	screen.mu.Lock()
	defer screen.mu.Unlock()
	return screen.right - screen.left + 1, screen.help, screen.ayuda
}

func TestEachGameDrawsWithinTheWidthItDeclares(t *testing.T) {
	for _, g := range Games() {
		t.Run(g.Name, func(t *testing.T) {
			if got, _, _ := drawnWidth(g); got > g.Width || got < g.Width-2 {
				t.Errorf("%s draws on %d columns, declares %d", g.Name, got, g.Width)
			}
		})
	}
}

// Hack types ? and h as letters and has its own help command.
func TestEveryGameButHackShowsItsHelpInEnglishAndSpanish(t *testing.T) {
	for _, g := range Games() {
		if g.Typing {
			continue
		}
		t.Run(g.Name, func(t *testing.T) {
			_, help, ayuda := drawnWidth(g)
			if !help {
				t.Errorf("%s shows no HELP on ?", g.Name)
			}
			if !ayuda {
				t.Errorf("%s shows no AYUDA on a second ?", g.Name)
			}
		})
	}
}
