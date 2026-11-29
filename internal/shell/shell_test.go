package shell

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/davidbarreiro/cli-games-collection/internal/catalog"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// ─── mapKeyToAction ─────────────────────────────────────────────────────────

func TestMapKeyToAction(t *testing.T) {
	tests := []struct {
		key  rune
		want input.Action
	}{
		{tea.KeyUp, input.ActionUp},
		{tea.KeyDown, input.ActionDown},
		{tea.KeyLeft, input.ActionLeft},
		{tea.KeyRight, input.ActionRight},
		{tea.KeyEnter, input.Action("")},
		{tea.KeyEscape, input.Action("")},
		{'c', input.Action("")},
		{0, input.Action("")}, // unknown
	}

	for _, tt := range tests {
		got := mapKeyToAction(tt.key)
		if got != tt.want {
			t.Errorf("mapKeyToAction(%v): expected %q, got %q", tt.key, tt.want, got)
		}
	}
}

// ─── Model ──────────────────────────────────────────────────────────────────

func TestNew_CreatesMenuStateWithDefaults(t *testing.T) {
	m := New()
	if m.state != stateMenu {
		t.Fatalf("expected stateMenu, got %v", m.state)
	}
	if len(m.games) != len(catalog.Games()) {
		t.Fatalf("expected %d games, got %d", len(catalog.Games()), len(m.games))
	}
	for i, g := range catalog.Games() {
		if m.games[i].Name != g.Name {
			t.Fatalf("game %d = %q, want %q in the catalog's order", i, m.games[i].Name, g.Name)
		}
	}
	if m.cursor != 0 {
		t.Fatalf("expected cursor 0, got %d", m.cursor)
	}
	if m.width != 80 || m.height != 24 {
		t.Fatalf("expected default size 80x24, got %dx%d", m.width, m.height)
	}
}

func TestNewWithGame_KnownGameSetsPlayingState(t *testing.T) {
	m := NewWithGame("snake")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.gameCtrl == nil {
		t.Fatal("expected gameCtrl to be set")
	}
	if m.chInput == nil {
		t.Fatal("expected chInput to be set")
	}
}

func TestNewWithGame_RunnerSetsPlayingState(t *testing.T) {
	m := NewWithGame("runner")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.games[m.cursor].Name != "Runner" {
		t.Fatalf("expected cursor on Runner, got %q", m.games[m.cursor].Name)
	}
	m.gameCtrl.cancel()
}

func TestNewWithGame_DroneSetsPlayingState(t *testing.T) {
	m := NewWithGame("drone")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.games[m.cursor].Name != "Drone" {
		t.Fatalf("expected cursor on Drone, got %q", m.games[m.cursor].Name)
	}
	m.gameCtrl.cancel()
}

func TestNewWithGame_BreachSetsPlayingState(t *testing.T) {
	m := NewWithGame("breach")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.games[m.cursor].Name != "Breach" {
		t.Fatalf("expected cursor on Breach, got %q", m.games[m.cursor].Name)
	}
	m.gameCtrl.cancel()
}

func TestNewWithGame_BotnetSetsPlayingState(t *testing.T) {
	m := NewWithGame("botnet")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.games[m.cursor].Name != "Botnet" {
		t.Fatalf("expected cursor on Botnet, got %q", m.games[m.cursor].Name)
	}
	m.gameCtrl.cancel()
}

func TestNewWithGame_LeakSetsPlayingState(t *testing.T) {
	m := NewWithGame("leak")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.games[m.cursor].Name != "Leak" {
		t.Fatalf("expected cursor on Leak, got %q", m.games[m.cursor].Name)
	}
	m.gameCtrl.cancel()
}

func TestNewWithGame_PacketSetsPlayingState(t *testing.T) {
	m := NewWithGame("packet")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.games[m.cursor].Name != "Packet" {
		t.Fatalf("expected cursor on Packet, got %q", m.games[m.cursor].Name)
	}
	m.gameCtrl.cancel()
}

func TestNewWithGame_DebrisSetsPlayingState(t *testing.T) {
	m := NewWithGame("debris")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.games[m.cursor].Name != "Debris" {
		t.Fatalf("expected cursor on Debris, got %q", m.games[m.cursor].Name)
	}
	m.gameCtrl.cancel()
}

func TestNewWithGame_RackSetsPlayingState(t *testing.T) {
	m := NewWithGame("rack")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.games[m.cursor].Name != "Rack" {
		t.Fatalf("expected cursor on Rack, got %q", m.games[m.cursor].Name)
	}
	m.gameCtrl.cancel()
}

func TestNewWithGame_DefragSetsPlayingState(t *testing.T) {
	m := NewWithGame("defrag")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.games[m.cursor].Name != "Defrag" {
		t.Fatalf("expected cursor on Defrag, got %q", m.games[m.cursor].Name)
	}
	m.gameCtrl.cancel()
}

func TestNewWithGame_HackSetsPlayingState(t *testing.T) {
	m := NewWithGame("hack")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying, got %v", m.state)
	}
	if m.games[m.cursor].Name != "Hack" {
		t.Fatalf("expected cursor on Hack, got %q", m.games[m.cursor].Name)
	}
	m.gameCtrl.cancel()
}

func TestMenuViewNamesTheGameEachOneIsLike(t *testing.T) {
	// The list scrolls, so look at it with the cursor on every game.
	m := New()
	var view string
	for m.cursor = range m.games {
		view += plain(m.menuView())
	}
	for _, want := range []string{
		"Runner · Chrome Dino-like",
		"Drone · Flappy Bird-like",
		"Breach · Breakout-like",
		"Botnet · Space Invaders-like",
		"Leak · Pac-Man-like",
		"Packet · Subway Surfers-like",
		"Debris · Asteroids-like",
		"Rack · Donkey Kong-like",
		"Defrag · Tetris-like",
		"Fork · Bomberman-like",
		"Patch · Missile Command-like",
		"Threads · Lemmings-like",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("menu missing %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "Snake ·") || strings.Contains(view, "Sokoban ·") || strings.Contains(view, "Hack ·") {
		t.Fatalf("Snake and Sokoban already name their genre, and Hack is original: they need no reference")
	}
}

func TestMenuViewFitsDefaultTerminalWithAllGames(t *testing.T) {
	m := New()
	if lines := strings.Count(m.menuView(), "\n") + 1; lines > m.height {
		t.Fatalf("menu has %d lines, terminal is %d", lines, m.height)
	}
}

func TestMenuViewScrollsSoAnyNumberOfGamesFits(t *testing.T) {
	m := New()
	for i := len(m.games); i < 30; i++ {
		m.games = append(m.games, catalog.Game{Name: fmt.Sprintf("Next%02d", i), Description: "Planned"})
	}
	for i := range m.games {
		m.cursor = i
		view := m.menuView()
		if lines := strings.Count(view, "\n") + 1; lines > m.height {
			t.Fatalf("cursor on %d: menu has %d lines, terminal is %d", i, lines, m.height)
		}
		if !strings.Contains(view, m.games[i].Name) {
			t.Fatalf("cursor on %d: the selected game %s is not shown", i, m.games[i].Name)
		}
	}
	const above, below = "─ ↑ ─", "─ ↓ ─"
	m.cursor = 0
	if view := m.menuView(); strings.Contains(view, above) || !strings.Contains(view, below) {
		t.Fatalf("at the top the list must show only the arrow for games below:\n%s", view)
	}
	m.cursor = len(m.games) - 1
	if view := m.menuView(); !strings.Contains(view, above) || strings.Contains(view, below) {
		t.Fatalf("at the bottom the list must show only the arrow for games above:\n%s", view)
	}
}

func TestMenuViewDescribesOnlyTheSelectedGame(t *testing.T) {
	m := New()
	for i, selected := range m.games {
		m.cursor = i
		view := m.menuView()
		for _, g := range m.games {
			if got := strings.Contains(view, g.Description); got != (g.Name == selected.Name) {
				t.Fatalf("cursor on %s: description of %s shown = %v", selected.Name, g.Name, got)
			}
		}
		if !strings.Contains(view, selected.Name) {
			t.Fatalf("cursor on %s: it is missing from the list", selected.Name)
		}
	}
}

func TestNewWithGame_UnknownGameLeavesMenuState(t *testing.T) {
	m := NewWithGame("unknown")
	if m.state != stateMenu {
		t.Fatalf("expected stateMenu for unknown game, got %v", m.state)
	}
}

func TestNewWithGame_CaseInsensitive(t *testing.T) {
	m := NewWithGame("SNAKE")
	if m.state != statePlaying {
		t.Fatalf("expected statePlaying for 'SNAKE', got %v", m.state)
	}
}

func TestInit_ReturnsNilWhenMenu(t *testing.T) {
	m := New()
	cmd := m.Init()
	if cmd != nil {
		t.Fatal("expected nil cmd for menu state")
	}
}

func TestInit_ReturnsCmdWhenPlaying(t *testing.T) {
	m := NewWithGame("snake")
	cmd := m.Init()
	if cmd == nil {
		t.Fatal("expected non-nil cmd for playing state")
	}
}

func TestUpdate_WindowSizeMsg(t *testing.T) {
	m := New()
	m2, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	model := m2.(Model)
	if model.width != 100 {
		t.Fatalf("expected width 100, got %d", model.width)
	}
	if model.height != 30 {
		t.Fatalf("expected height 30, got %d", model.height)
	}
}

// ─── Menu keyboard ──────────────────────────────────────────────────────────

func TestUpdate_MenuKeyEnter(t *testing.T) {
	m := New()
	m2, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model := m2.(Model)
	if model.state != statePlaying {
		t.Fatalf("expected statePlaying after Enter, got %v", model.state)
	}
	if model.gameCtrl == nil {
		t.Fatal("expected gameCtrl after starting game")
	}
	if cmd == nil {
		t.Fatal("expected non-nil cmd (awaitGameEvent) after Enter")
	}
}

func TestUpdate_MenuCtrlCQuits(t *testing.T) {
	m := New()
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("expected quit cmd for Ctrl+C")
	}
}

func TestUpdate_MenuEscapeQuits(t *testing.T) {
	m := New()
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if cmd == nil {
		t.Fatal("expected quit cmd for Escape")
	}
}

func TestUpdate_MenuQQuits(t *testing.T) {
	m := New()
	_, cmd := m.Update(runeKey('q'))
	if cmd == nil {
		t.Fatal("expected quit cmd for 'q' in menu")
	}
}

func TestUpdate_MenuQUpperQuits(t *testing.T) {
	m := New()
	_, cmd := m.Update(runeKey('Q'))
	if cmd == nil {
		t.Fatal("expected quit cmd for 'Q'")
	}
}

// ─── Playing state machine ──────────────────────────────────────────────────

func TestUpdate_FrameMsgInPlaying(t *testing.T) {
	m := NewWithGame("snake")
	m2, cmd := m.Update(FrameMsg{Frame: "frame-content"})
	model := m2.(Model)
	if model.frame != "frame-content" {
		t.Fatalf("expected frame to be set, got %q", model.frame)
	}
	if cmd == nil {
		t.Fatal("expected non-nil cmd (awaitGameEvent) after FrameMsg")
	}
}

func TestUpdate_FrameMsgInMenuIgnored(t *testing.T) {
	m := New()
	m2, _ := m.Update(FrameMsg{Frame: "should-be-ignored"})
	if m2.(Model).frame != "" {
		t.Fatal("expected frame not to be set when in menu state")
	}
}

func TestUpdate_GameOverMsgReturnsToMenu(t *testing.T) {
	m := NewWithGame("snake")
	m2, _ := m.Update(GameOverMsg{Err: nil})
	model := m2.(Model)
	if model.state != stateMenu {
		t.Fatalf("expected stateMenu after game over, got %v", model.state)
	}
	if model.gameCtrl != nil {
		t.Fatal("expected gameCtrl to be nil after game over")
	}
}

func TestAwaitGameEventReturnsGameOverWhenDoneReadyAndFrameClosed(t *testing.T) {
	frameCh := make(chan string)
	close(frameCh)
	doneCh := make(chan error, 1)
	doneCh <- nil

	m := New()
	m.state = statePlaying
	m.gameCtrl = &gameController{
		cancel:  func() {},
		frameCh: frameCh,
		doneCh:  doneCh,
	}

	msg := m.awaitGameEvent()()
	if msg == nil {
		t.Fatal("expected GameOverMsg when done channel is ready and frame channel is closed")
	}
	if _, ok := msg.(GameOverMsg); !ok {
		t.Fatalf("expected GameOverMsg, got %T", msg)
	}
}

// ─── Playing key routing ────────────────────────────────────────────────────

func TestUpdate_PlayingArrowKeys(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)

	cases := []struct {
		key  rune
		want input.Action
	}{
		{tea.KeyUp, input.ActionUp},
		{tea.KeyDown, input.ActionDown},
		{tea.KeyLeft, input.ActionLeft},
		{tea.KeyRight, input.ActionRight},
	}

	for _, tc := range cases {
		updated, _ := m.Update(tea.KeyPressMsg{Code: tc.key})
		m = updated.(Model)
	}

	fi := m.chInput.Poll()
	if len(fi.Actions) != 4 {
		t.Fatalf("expected 4 actions, got %d", len(fi.Actions))
	}
	for i, tc := range cases {
		if fi.Actions[i] != tc.want {
			t.Errorf("action %d: expected %q, got %q", i, tc.want, fi.Actions[i])
		}
	}
}

func TestUpdate_PlayingWASD(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)

	cases := []struct {
		r    rune
		want input.Action
	}{
		{'w', input.ActionUp},
		{'a', input.ActionLeft},
		{'s', input.ActionDown},
		{'d', input.ActionRight},
	}

	for _, tc := range cases {
		updated, _ := m.Update(runeKey(tc.r))
		m = updated.(Model)
	}

	fi := m.chInput.Poll()
	if len(fi.Actions) != 4 {
		t.Fatalf("expected 4 actions, got %d", len(fi.Actions))
	}
	for i, tc := range cases {
		if fi.Actions[i] != tc.want {
			t.Errorf("action %d: expected %q, got %q", i, tc.want, fi.Actions[i])
		}
	}
}

func TestUpdate_PlayingFSendsFire(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)

	for _, r := range []rune{'f', 'F'} {
		updated, _ := m.Update(runeKey(r))
		m = updated.(Model)
	}
	fi := m.chInput.Poll()
	if len(fi.Actions) != 2 || fi.Actions[0] != input.ActionFire || fi.Actions[1] != input.ActionFire {
		t.Fatalf("expected ActionFire for 'f' and 'F', got %v", fi.Actions)
	}
}

func TestUpdate_PlayingGSendsGuides(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)

	for _, r := range []rune{'g', 'G'} {
		updated, _ := m.Update(runeKey(r))
		m = updated.(Model)
	}
	fi := m.chInput.Poll()
	if len(fi.Actions) != 2 || fi.Actions[0] != input.ActionGuides || fi.Actions[1] != input.ActionGuides {
		t.Fatalf("expected ActionGuides for 'g' and 'G', got %v", fi.Actions)
	}
}

func TestUpdate_PlayingWASDUpper(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)

	updated, _ := m.Update(runeKey('W'))
	m = updated.(Model)
	fi := m.chInput.Poll()
	if len(fi.Actions) != 1 || fi.Actions[0] != input.ActionUp {
		t.Fatalf("expected ActionUp for 'W', got %v", fi.Actions)
	}
}

func TestUpdate_PlayingSendsTypedTextAlongsideActions(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(8)

	for _, msg := range []tea.KeyPressMsg{
		runeKey('l'), runeKey('s'), runeKey(' '), runeKey('q'),
		{Code: tea.KeyBackspace},
	} {
		updated, _ := m.Update(msg)
		m = updated.(Model)
	}
	fi := m.chInput.Poll()
	if string(fi.Text) != "ls q" {
		t.Fatalf("text = %q, want %q", string(fi.Text), "ls q")
	}
	want := []input.Action{input.ActionDown, input.ActionSelect, input.ActionQuit, input.ActionBackspace} // the s of "ls" is down
	if len(fi.Actions) != len(want) {
		t.Fatalf("actions = %v, want %v", fi.Actions, want)
	}
	for i := range want {
		if fi.Actions[i] != want[i] {
			t.Fatalf("actions = %v, want %v", fi.Actions, want)
		}
	}
}

func TestUpdate_PlayingEscapeSendsPause(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = updated.(Model)
	fi := m.chInput.Poll()
	if len(fi.Actions) != 1 || fi.Actions[0] != input.ActionPause {
		t.Fatalf("expected ActionPause for Escape in playing, got %v", fi.Actions)
	}
}

func TestUpdate_PlayingEnterSendsSelect(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(Model)
	fi := m.chInput.Poll()
	if len(fi.Actions) != 1 || fi.Actions[0] != input.ActionSelect {
		t.Fatalf("expected ActionSelect for Enter, got %v", fi.Actions)
	}
}

func TestUpdate_PlayingPSendsPause(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)

	updated, _ := m.Update(runeKey('p'))
	m = updated.(Model)
	fi := m.chInput.Poll()
	if len(fi.Actions) != 1 || fi.Actions[0] != input.ActionPause {
		t.Fatalf("expected ActionPause for 'p', got %v", fi.Actions)
	}
}

func TestUpdate_PlayingSpaceSendsSelect(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)

	updated, _ := m.Update(runeKey(' '))
	m = updated.(Model)
	fi := m.chInput.Poll()
	if len(fi.Actions) != 1 || fi.Actions[0] != input.ActionSelect {
		t.Fatalf("expected ActionSelect for Space, got %v", fi.Actions)
	}
}

func TestUpdate_PlayingQSendsQuit(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)

	updated, _ := m.Update(runeKey('q'))
	m = updated.(Model)
	fi := m.chInput.Poll()
	if len(fi.Actions) != 1 || fi.Actions[0] != input.ActionQuit {
		t.Fatalf("expected ActionQuit for 'q', got %v", fi.Actions)
	}
}

func TestUpdate_PlayingCtrlCSendsQuit(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.chInput = input.NewChannelInput(4)
	m.gameCtrl = &gameController{cancel: func() {}}

	upd, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	_ = upd.(Model)
	if cmd != nil {
		t.Fatal("expected nil cmd for Ctrl+C in playing")
	}
	fi := m.chInput.Poll()
	if len(fi.Actions) != 1 || fi.Actions[0] != input.ActionQuit {
		t.Fatalf("expected ActionQuit for Ctrl+C, got %v", fi.Actions)
	}
}

// ─── FrameBroadcaster ───────────────────────────────────────────────────────

func TestFrameBroadcaster_PresentSendsSnapshot(t *testing.T) {
	ch := make(chan string, 1)
	bs := render.NewBufferScreen(10, 5)
	fb := &frameBroadcaster{
		BufferScreen: bs,
		frameCh:      ch,
	}

	bs.SetCell(3, 2, render.Cell{Rune: 'X'})
	err := fb.Present()
	if err != nil {
		t.Fatalf("Present returned error: %v", err)
	}

	frame := <-ch
	if !strings.Contains(frame, "X") {
		t.Fatalf("expected frame to contain 'X', got %q", frame)
	}
}

func TestFrameBroadcaster_SendsColours(t *testing.T) {
	ch := make(chan string, 1)
	bs := render.NewBufferScreen(4, 1)
	fb := &frameBroadcaster{BufferScreen: bs, frameCh: ch}

	bs.SetCell(1, 0, render.Cell{Rune: 'X', Color: render.ColorYellow})
	if err := fb.Present(); err != nil {
		t.Fatalf("Present returned error: %v", err)
	}
	if frame := <-ch; !strings.Contains(frame, "\x1b[93mX\x1b[0m") {
		t.Fatalf("expected the yellow X with its colour codes, got %q", frame)
	}
}

func TestFrameBroadcaster_NonBlockingWhenFull(t *testing.T) {
	ch := make(chan string, 1)
	bs := render.NewBufferScreen(10, 2)
	fb := &frameBroadcaster{
		BufferScreen: bs,
		frameCh:      ch,
	}

	// Fill the channel
	ch <- "existing"

	// This should not block
	err := fb.Present()
	if err != nil {
		t.Fatalf("Present should not return error on full channel, got: %v", err)
	}
}

// ─── View rendering ─────────────────────────────────────────────────────────

func TestMenuView_ContainsGameContent(t *testing.T) {
	m := New()
	view := m.View().Content

	checks := []string{
		"CLI GAMES COLLECTION",
		"Snake",
		"Navigate, eat, survive",
		"navigate",
		"select",
		"quit",
		"╔", "╗", "╚", "╝",
	}

	for _, c := range checks {
		if !strings.Contains(view, c) {
			t.Errorf("menu view should contain %q", c)
		}
	}
}

func TestPlayingView_StartingPlaceholder(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.frame = ""

	view := m.View().Content
	if !strings.Contains(view, "Starting...") {
		t.Fatalf("expected 'Starting...' when no frame, got %q", view)
	}
}

func TestPlayingView_ShowsFrameAndOverlay(t *testing.T) {
	m := New()
	m.state = statePlaying
	m.frame = "game-content"

	view := m.View().Content
	if !strings.Contains(view, "game-content") {
		t.Fatalf("expected view to contain frame content, got %q", view)
	}
	if !strings.Contains(view, "ESC") {
		t.Fatalf("expected view to contain ESC hint, got %q", view)
	}
}

func TestEveryGamesHintFitsTheTerminalAndAlwaysOffersHelp(t *testing.T) {
	for _, g := range New().games {
		for _, width := range []int{80, 60} {
			lines := hintLines(g, width)
			for _, line := range lines {
				if n := len([]rune(line)); n > width {
					t.Errorf("%s at %d columns: hint line is %d wide: %q", g.Name, width, n, line)
				}
			}
			all := strings.Join(lines, "  ")
			for _, part := range strings.Split(g.Controls, "  ") {
				if !strings.Contains(all, part) {
					t.Errorf("%s at %d columns: hint lost %q: %q", g.Name, width, part, lines)
				}
			}
			if !g.Typing && !strings.Contains(lines[0], "[?] help") {
				t.Errorf("%s at %d columns: [?] help must lead the hint: %q", g.Name, width, lines)
			}
		}
	}
}

func TestTheGameScreenLeavesRoomForTheHint(t *testing.T) {
	m, _ := New().Update(tea.WindowSizeMsg{Width: 60, Height: 24})
	model := m.(Model)
	for i, g := range model.games {
		if g.Name == "Debris" {
			model.cursor = i
		}
	}
	model = model.launchGame(model.games[model.cursor], false)
	defer model.gameCtrl.cancel()
	frame := <-model.gameCtrl.frameCh
	model.frame = frame
	if n := len(strings.Split(model.playingView(), "\n")); n > 24 {
		t.Fatalf("frame and hint take %d rows of a 24-row terminal", n)
	}
	if n := len(hintLines(model.games[model.cursor], 60)); n < 2 {
		t.Fatalf("Debris's hint should wrap at 60 columns, got %d line", n)
	}
}

func TestPlayingView_ShowsControlsOfTheRunningGame(t *testing.T) {
	cases := map[string][]string{
		"Snake":   {"[ESC] pause", "[?] help", "[q] quit", "[arrows/WASD] move"},
		"Sokoban": {"[ESC] pause", "[?] help", "[q] quit", "[arrows/WASD] move", "[u] undo"},
		"Runner":  {"[ESC] pause", "[?] help", "[q] quit", "[↑/W/space] jump", "[↓/S] duck"},
		"Drone":   {"[ESC] pause", "[?] help", "[q] quit", "[↑/W/space] thrust"},
		"Breach":  {"[ESC] pause", "[?] help", "[q] quit", "[←→/AD] move", "[↑/W/space] launch"},
		"Botnet":  {"[ESC] pause", "[?] help", "[q] quit", "[←→/AD] move", "[↑/W/space] fire"},
		"Leak":    {"[ESC] pause", "[?] help", "[q] quit", "[arrows/WASD] move"},
		"Packet":  {"[ESC] pause", "[?] help", "[q] quit", "[↑↓/WS] switch link"},
		"Debris":  {"[ESC] pause", "[?] help", "[q] quit", "[←→/AD] turn", "[↑/W] thrust", "[↓/S] brake", "[space] fire"},
		"Rack":    {"[ESC] pause", "[?] help", "[q] quit", "[arrows/WASD] walk/climb", "[space] jump", "[f] throw"},
		"Defrag":  {"[ESC] pause", "[?] help", "[q] quit", "[←→↓/ASD] move", "[↑/W] rotate", "[space] slam", "[g] guides"},
		"Hack":    {"[ESC] pause", "[ctrl+c] quit", "[enter] run", "[↑↓] history", "[arrows/space] breach"},
	}
	for name, want := range cases {
		m := New()
		for i, g := range m.games {
			if g.Name == name {
				m.cursor = i
			}
		}
		m.state = statePlaying
		m.frame = "game-content"

		view := m.View().Content
		for _, hint := range want {
			if !strings.Contains(view, hint) {
				t.Fatalf("%s: view missing %q, got %q", name, hint, view)
			}
		}
		if name == "Hack" && strings.Contains(view, "[q] quit") {
			t.Fatalf("Hack takes q as text, so its hint must not offer [q] quit, got %q", view)
		}
		if name == "Runner" && strings.Contains(view, "move") {
			t.Fatalf("Runner hint must not say move, got %q", view)
		}
	}
}

func TestMenuListIsCenteredInTheFrame(t *testing.T) {
	ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for _, line := range strings.Split(ansi.ReplaceAllString(New().menuView(), ""), "\n") {
		r := []rune(line)
		if len(r) < 2 || r[0] != '║' || !strings.ContainsAny(line, "┌│└") {
			continue
		}
		inside := string(r[1 : len(r)-1])
		left := len(inside) - len(strings.TrimLeft(inside, " "))
		right := len(inside) - len(strings.TrimRight(inside, " "))
		if left != right {
			t.Fatalf("list line has %d columns of margin on the left and %d on the right: %q", left, right, line)
		}
	}
}

func TestMenusAreCentredInTheTerminalAndNeverCutBelowTheirSize(t *testing.T) {
	sized := func(w, h int) Model {
		m, _ := New().Update(tea.WindowSizeMsg{Width: w, Height: h})
		return m.(Model)
	}
	// where reports the column and row of the box's top left corner.
	where := func(view string) (int, int) {
		for y, line := range strings.Split(plain(view), "\n") {
			if x := strings.Index(line, "╔"); x >= 0 {
				return len([]rune(line[:x])), y
			}
		}
		t.Fatalf("no box in view:\n%s", view)
		return 0, 0
	}
	box := strings.Split(plain(New().menuView()), "\n")
	boxW, boxH := len([]rune(box[0])), len(box)

	m := sized(100, 40)
	if x, y := where(m.View().Content); x != (100-boxW)/2 || y != (40-boxH)/2 {
		t.Errorf("menu at %d,%d in 100x40, want %d,%d", x, y, (100-boxW)/2, (40-boxH)/2)
	}
	m.state = stateScores
	if x, _ := where(m.View().Content); x != (100-boxW)/2 {
		t.Errorf("scores at column %d in 100 columns, want %d", x, (100-boxW)/2)
	}
	if x, y := where(sized(20, 10).View().Content); x != 0 || y != 0 {
		t.Errorf("menu at %d,%d in a terminal smaller than it, want 0,0", x, y)
	}
}

// ─── Held keys (key releases) ───────────────────────────────────────────────

// holding is a model playing Debris, whose turn and thrust keys glide, in a
// terminal that reports key releases.
func holding(t *testing.T) Model {
	t.Helper()
	m := cursorOn(New(), "Debris")
	m.state = statePlaying
	m.chInput = input.NewChannelInput(16)
	updated, _ := m.Update(tea.KeyboardEnhancementsMsg{Flags: xansi.KittyReportEventTypes})
	return updated.(Model)
}

func step(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	updated, cmd := m.Update(msg)
	return updated.(Model), cmd
}

func TestViewAsksTheTerminalForKeyReleases(t *testing.T) {
	if !New().View().KeyboardEnhancements.ReportEventTypes {
		t.Fatal("the view must ask for key release events")
	}
}

func TestAHeldGlideKeyRepeatsSteadilyUntilItIsReleased(t *testing.T) {
	m := holding(t)
	m, cmd := step(t, m, tea.KeyPressMsg{Code: tea.KeyLeft})
	if cmd == nil {
		t.Fatal("pressing a glide key must start the hold ticks")
	}
	if got := m.chInput.Poll().Actions; len(got) != 1 || got[0] != input.ActionLeft {
		t.Fatalf("press sent %v, want one left", got)
	}
	// The terminal's own repeats are ignored: the hold ticks repeat instead.
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyLeft, IsRepeat: true})
	for i := 1; i < holdDelayTicks; i++ {
		m, _ = step(t, m, holdTickMsg{})
	}
	if got := m.chInput.Poll().Actions; len(got) != 0 {
		t.Fatalf("before the hold delay sent %v, want nothing", got)
	}
	for i := 0; i < 3; i++ {
		m, cmd = step(t, m, holdTickMsg{})
		if cmd == nil {
			t.Fatal("hold ticks must go on while a key is held")
		}
		if got := m.chInput.Poll().Actions; len(got) != 1 || got[0] != input.ActionLeft {
			t.Fatalf("hold tick %d sent %v, want one left", i, got)
		}
	}
	m, _ = step(t, m, tea.KeyReleaseMsg{Code: tea.KeyLeft})
	m, cmd = step(t, m, holdTickMsg{})
	if got := m.chInput.Poll().Actions; len(got) != 0 || cmd != nil {
		t.Fatalf("after release sent %v (ticks go on: %v), want nothing and no more ticks", got, cmd != nil)
	}
}

func TestTwoGlideKeysAreHeldTogether(t *testing.T) {
	m := holding(t)
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyUp})
	m, _ = step(t, m, runeKey('d')) // D turns right
	m.chInput.Poll()
	for i := 0; i < holdDelayTicks; i++ {
		m, _ = step(t, m, holdTickMsg{})
	}
	got := m.chInput.Poll().Actions
	if len(got) != 2 || !slices.Contains(got, input.ActionUp) || !slices.Contains(got, input.ActionRight) {
		t.Fatalf("held up and D sent %v, want up and right", got)
	}
}

func TestOtherKeysAndTerminalsWithoutReleasesRepeatAsBefore(t *testing.T) {
	// Space is not a glide key: each of the terminal's repeats fires.
	m := holding(t)
	m, _ = step(t, m, runeKey(' '))
	repeat := runeKey(' ')
	repeat.IsRepeat = true
	m, _ = step(t, m, repeat)
	if got := m.chInput.Poll().Actions; len(got) != 2 {
		t.Fatalf("space and its repeat sent %v, want two actions", got)
	}
	// Without release events every press is sent and no ticks start.
	m = cursorOn(New(), "Debris")
	m.state = statePlaying
	m.chInput = input.NewChannelInput(16)
	for i := 0; i < 2; i++ {
		var cmd tea.Cmd
		if m, cmd = step(t, m, tea.KeyPressMsg{Code: tea.KeyLeft}); cmd != nil {
			t.Fatal("no hold ticks without release events")
		}
	}
	if got := m.chInput.Poll().Actions; len(got) != 2 {
		t.Fatalf("two presses sent %v, want two lefts", got)
	}
}

func TestPausingLetsGoOfHeldKeys(t *testing.T) {
	m := holding(t)
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyLeft})
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	m.chInput.Poll()
	for i := 0; i < holdDelayTicks+1; i++ {
		m, _ = step(t, m, holdTickMsg{})
	}
	if got := m.chInput.Poll().Actions; len(got) != 0 {
		t.Fatalf("after pausing sent %v, want nothing", got)
	}
}
