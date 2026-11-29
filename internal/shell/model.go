package shell

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/davidbarreiro/cli-games-collection/internal/catalog"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/highscore"
	"github.com/davidbarreiro/cli-games-collection/internal/games/hack"
)

// FrameMsg is sent each time the game produces a new rendered frame.
type FrameMsg struct{ Frame string }

// GameOverMsg is sent when the game loop exits.
type GameOverMsg struct{ Err error }

type appState int

const (
	stateMenu appState = iota
	statePlaying
	// stateScores shows one game's high score table.
	stateScores
	// stateResume asks whether to continue a saved run or start a new one.
	stateResume
)

// Model is the root Bubble Tea model that orchestrates the entire app.
type Model struct {
	state appState

	// Menu
	cursor int
	games  []catalog.Game

	// Playing
	gameCtrl *gameController
	frame    string
	chInput  *input.ChannelInput

	// Held keys: releases is set once the terminal reports key releases;
	// held are the glide keys down, each with the hold ticks it has seen;
	// ticking is set while a hold tick is on its way.
	releases bool
	held     map[input.Action]int
	ticking  bool

	// Layout
	width  int
	height int

	// Records
	book   *records.Book
	saves  *records.Saves
	scores int // the game whose table is shown
	// newGame selects "New game" instead of "Continue" while asking.
	newGame bool
}

// Option configures the model.
type Option func(*Model)

// WithRecords keeps the high score tables in book and saved runs in saves;
// without it they live in memory only.
func WithRecords(book *records.Book, saves *records.Saves) Option {
	return func(m *Model) { m.book, m.saves = book, saves }
}

type gameController struct {
	cancel  context.CancelFunc
	frameCh chan string
	doneCh  chan error
}

// New creates the root model with available games.
func New(opts ...Option) Model {
	m := Model{
		state:  stateMenu,
		cursor: 0,
		games:  catalog.Games(),
		width:  80,
		height: 24,
	}
	for _, o := range opts {
		o(&m)
	}
	if m.book == nil {
		m.book, _ = records.Open("")
	}
	if m.saves == nil {
		m.saves, _ = records.OpenSaves("")
	}
	return m
}

// NewWithGame creates a model that starts a specific game immediately,
// skipping the menu. Used by the play command.
func NewWithGame(name string, opts ...Option) Model {
	m := New(opts...)
	for i, g := range m.games {
		if strings.EqualFold(g.Name, name) {
			m.cursor = i
			m = m.choose(g)
			break
		}
	}
	return m
}

func (m Model) Init() tea.Cmd {
	if m.state == statePlaying {
		return m.awaitGameEvent()
	}
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyPressMsg:
		switch m.state {
		case stateMenu:
			return m.updateMenu(msg)
		case statePlaying:
			return m.updatePlaying(msg)
		case stateScores:
			return m.updateScores(msg), nil
		case stateResume:
			return m.updateResume(msg)
		}

	case tea.KeyboardEnhancementsMsg:
		m.releases = msg.SupportsEventTypes()
		return m, nil

	case tea.KeyReleaseMsg:
		delete(m.held, keyAction(msg.Code))
		return m, nil

	case holdTickMsg:
		return m.repeatHeld()

	case FrameMsg:
		if m.state == statePlaying {
			m.frame = msg.Frame
			return m, m.awaitGameEvent()
		}

	case GameOverMsg:
		m.state = stateMenu
		m.gameCtrl = nil
		m.frame = ""
		m.held = nil
		return m, nil
	}

	return m, nil
}

func (m Model) updateMenu(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.Code {
	case tea.KeyUp:
		if m.cursor > 0 {
			m.cursor--
		}
	case tea.KeyDown:
		if m.cursor < len(m.games)-1 {
			m.cursor++
		}
	case tea.KeyEnter:
		m = m.choose(m.games[m.cursor])
		if m.state == statePlaying {
			return m, m.awaitGameEvent()
		}
		return m, nil
	case tea.KeyEscape:
		return m, tea.Quit
	}
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	// Rune-based keys
	switch msg.String() {
	case "q", "Q":
		return m, tea.Quit
	case "r", "R":
		m.state, m.scores = stateScores, m.cursor
	}
	return m, nil
}

// choose starts the game, or first asks whether to continue its saved run.
func (m Model) choose(entry catalog.Game) Model {
	if _, ok := m.savedLevel(entry); ok {
		m.state, m.newGame = stateResume, false
		return m
	}
	return m.startGame(entry)
}

// savedLevel is the level, from 1, a saved game's run continues at.
func (m Model) savedLevel(entry catalog.Game) (int, bool) {
	if !entry.Saved {
		return 0, false
	}
	var cp hack.Checkpoint
	if ok, _ := m.saves.Slot(entry.Key()).Load(&cp); !ok {
		return 0, false
	}
	return cp.Level + 1, true
}

// updateScores moves between games' tables with ←→; esc, q or r go back.
func (m Model) updateScores(msg tea.KeyPressMsg) Model {
	switch msg.Code {
	case tea.KeyLeft:
		m.scores = (m.scores + len(m.games) - 1) % len(m.games)
	case tea.KeyRight:
		m.scores = (m.scores + 1) % len(m.games)
	case tea.KeyEscape:
		m.state = stateMenu
	}
	switch msg.String() {
	case "q", "Q", "r", "R":
		m.state = stateMenu
	}
	return m
}

// updateResume picks Continue or New game with ↑↓ and enter; esc goes back.
func (m Model) updateResume(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.Code {
	case tea.KeyUp:
		m.newGame = false
	case tea.KeyDown:
		m.newGame = true
	case tea.KeyEnter:
		m = m.launchGame(m.games[m.cursor], !m.newGame)
		return m, m.awaitGameEvent()
	case tea.KeyEscape:
		m.state = stateMenu
	}
	return m, nil
}

func (m Model) updatePlaying(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		m.chInput.Send(input.ActionQuit)
		if m.gameCtrl != nil {
			m.gameCtrl.cancel()
		}
		return m, nil
	}
	var cmd tea.Cmd
	if a := m.glideAction(msg.Code); a != "" {
		if _, down := m.held[a]; down && msg.IsRepeat {
			return m, nil // the hold ticks repeat it
		}
		m, cmd = m.hold(a)
	}
	switch msg.Code {
	case tea.KeyEnter:
		m.chInput.Send(input.ActionSelect)
		return m, nil
	case tea.KeyEscape:
		m.chInput.Send(input.ActionPause)
		clear(m.held)
		return m, nil
	case tea.KeyUp, tea.KeyDown, tea.KeyLeft, tea.KeyRight:
		m.chInput.Send(mapKeyToAction(msg.Code))
		return m, cmd
	}

	// Typed characters: each arrives as text and as the action it stands
	// for (input.RuneAction), so games keep WASD, Q, P and the rest.
	switch {
	case msg.Code == tea.KeyBackspace:
		m.chInput.Send(input.ActionBackspace)
	case msg.Text != "" && msg.Mod&(tea.ModAlt|tea.ModCtrl) == 0:
		for _, r := range msg.Text {
			m.chInput.Type(r)
		}
	}

	return m, cmd
}

// Held glide keys are sent as the browser sends them (web/app.js): once on
// press, then every holdRepeat once held about 150 ms, until released.
const (
	holdRepeat     = 33 * time.Millisecond
	holdDelayTicks = 5 // 5 × 33 ms ≈ 150 ms, longer than a tap
)

// holdTickMsg repeats the held glide keys.
type holdTickMsg struct{}

func holdTick() tea.Cmd {
	return tea.Tick(holdRepeat, func(time.Time) tea.Msg { return holdTickMsg{} })
}

// glideAction is the action of a key the running game glides on, when the
// terminal reports releases; otherwise "" and the key repeats as the
// terminal repeats it.
func (m Model) glideAction(code rune) input.Action {
	if !m.releases || m.state != statePlaying {
		return ""
	}
	if a := keyAction(code); a != "" && slices.Contains(m.games[m.cursor].Glides, a) {
		return a
	}
	return ""
}

// hold marks a as down and starts the hold ticks if they are not running.
func (m Model) hold(a input.Action) (Model, tea.Cmd) {
	if m.held == nil {
		m.held = map[input.Action]int{}
	}
	m.held[a] = 0
	if m.ticking {
		return m, nil
	}
	m.ticking = true
	return m, holdTick()
}

// repeatHeld sends every key held past the delay, and stops ticking once
// none is held.
func (m Model) repeatHeld() (tea.Model, tea.Cmd) {
	if m.state != statePlaying || len(m.held) == 0 {
		m.ticking = false
		return m, nil
	}
	for a, ticks := range m.held {
		m.held[a] = ticks + 1
		if ticks+1 >= holdDelayTicks {
			m.chInput.Send(a)
		}
	}
	return m, holdTick()
}

// keyAction is the action an arrow or a letter key stands for.
func keyAction(code rune) input.Action {
	if a := mapKeyToAction(code); a != "" {
		return a
	}
	return input.RuneAction(code)
}

// startGame starts a new game of entry.
func (m Model) startGame(entry catalog.Game) Model { return m.launchGame(entry, false) }

// launchGame starts entry; resume continues its saved run.
func (m Model) launchGame(entry catalog.Game, resume bool) Model {
	frameCh := make(chan string, 1)
	doneCh := make(chan error, 1)
	ctx, cancel := context.WithCancel(context.Background())

	m.state = statePlaying
	m.gameCtrl = &gameController{
		cancel:  cancel,
		frameCh: frameCh,
		doneCh:  doneCh,
	}
	m.chInput = input.NewChannelInput(4)

	// The hint sits under the game, so the game gets the rows above it.
	screen := render.NewBufferScreen(m.width, max(0, m.height-len(hintLines(entry, m.width))))
	provider := m.chInput

	go func() {
		defer close(frameCh)
		defer close(doneCh)

		broadcaster := &frameBroadcaster{
			BufferScreen: screen,
			frameCh:      frameCh,
		}

		l := catalog.Launch{Board: m.book.Board(entry.Key()), Resume: resume}
		if entry.Saved {
			l.Save = m.saves.Slot(entry.Key())
		}
		err := entry.Start(ctx, provider, broadcaster, l)
		if err != nil {
			doneCh <- err
			return
		}
		doneCh <- nil
	}()

	return m
}

func (m Model) awaitGameEvent() tea.Cmd {
	return func() tea.Msg {
		if m.gameCtrl == nil {
			return nil
		}
		select {
		case err := <-m.gameCtrl.doneCh:
			return GameOverMsg{Err: err}
		default:
		}
		select {
		case frame, ok := <-m.gameCtrl.frameCh:
			if !ok {
				select {
				case err := <-m.gameCtrl.doneCh:
					return GameOverMsg{Err: err}
				default:
					return GameOverMsg{Err: nil}
				}
			}
			return FrameMsg{Frame: frame}
		case err := <-m.gameCtrl.doneCh:
			return GameOverMsg{Err: err}
		}
	}
}

func (m Model) View() tea.View {
	v := tea.NewView(m.content())
	// Terminals that can report key releases do, so held keys glide.
	v.KeyboardEnhancements.ReportEventTypes = true
	return v
}

// content is the text of the current screen.
func (m Model) content() string {
	switch m.state {
	case stateMenu:
		return m.centred(m.menuView())
	case statePlaying:
		return m.playingView()
	case stateScores:
		return m.centred(m.scoresView())
	case stateResume:
		return m.centred(m.resumeView())
	}
	return ""
}

// centred places a panel in the middle of the terminal, as the games centre
// their frame. A terminal smaller than the panel shows it from its top left.
func (m Model) centred(panel string) string {
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, panel)
}

func (m Model) menuView() string {
	const width = 44
	const inner = width - 2 // 42 — espacio visible entre ║║
	const innerBox = 36     // 42 - 6 — espacio entre ││ del inner box, 2 de margen a cada lado
	const textArea = 34     // innerBox - 2 — texto entre los espacios │ ▸ text │

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("220")).
		Render("🎮  CLI GAMES COLLECTION")

	sep := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Render(strings.Repeat("─", inner))

	hintsStyle := lipgloss.NewStyle().
		Width(inner).
		Foreground(lipgloss.Color("240"))
	hints := hintsStyle.Render("  ↑↓ navigate  ↵ select  r scores  q quit")

	var b strings.Builder
	b.Grow(width * 18)

	// Helper: escribe ║ + line(42) + ║\n  (line ya debe tener 42 cols visibles)
	boxLine := func(line42 string) {
		b.WriteString("║" + line42 + "║\n")
	}

	// ─── Outer box ──────────────────────────────────────────────
	b.WriteString("╔" + strings.Repeat("═", inner) + "╗\n")
	boxLine(lipgloss.NewStyle().Width(inner).Align(lipgloss.Center).Render(title))
	boxLine(sep)
	boxLine(strings.Repeat(" ", inner))

	// ─── Inner game list box ────────────────────────────────────
	// The list shows menuRows games at a time and scrolls with the cursor;
	// an arrow on the box's edge says more games are above or below.
	first := max(0, m.cursor-menuRows+1)
	last := min(len(m.games), first+menuRows)
	boxLine(listEdge("┌", "┐", "↑", first > 0))

	for i := first; i < last; i++ {
		g := m.games[i]
		cur := "  "
		nameStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
		if i == m.cursor {
			cur = "▸ "
			nameStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("46"))
		}

		// "  │ ▸ Snake                        │  " (cols 0-1 margen, 2│, 3 , 4-37 texto, 38 , 39│, 40-41 margen)
		label := nameStyle.Render(g.Name)
		if g.Like != "" {
			label += lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(" · " + g.Like + "-like")
		}
		if _, ok := m.savedLevel(g); ok {
			label += lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Render(" · saved run")
		}
		nameText := lipgloss.NewStyle().Width(textArea).Render(cur + label)
		boxLine("  │ " + nameText + " │  ")
	}

	boxLine(listEdge("└", "┘", "↓", last < len(m.games)))

	// Only the selected game is described, below the list, so the menu fits
	// a 24-row terminal with every game of the roadmap.
	descStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	desc := lipgloss.NewStyle().Width(inner).Render("    " + descStyle.Render(m.games[m.cursor].Description))
	boxLine(desc)

	// ─── Footer ─────────────────────────────────────────────────
	boxLine(strings.Repeat(" ", inner))
	boxLine(hints)
	b.WriteString("╚" + strings.Repeat("═", inner) + "╝")

	return b.String()
}

// menuRows is how many games the menu lists at once, so it fits a 24-row
// terminal however many games the collection has.
const menuRows = 12

// listEdge is the top or bottom edge of the menu's game list, 36 columns
// between its corners, with arrow in the middle when more games are hidden
// past that edge.
func listEdge(left, right, arrow string, more bool) string {
	const width = 36
	if !more {
		return "  " + left + strings.Repeat("─", width) + right + "  "
	}
	side := (width - 3) / 2
	return "  " + left + strings.Repeat("─", side) + " " + arrow + " " + strings.Repeat("─", width-3-side) + right + "  "
}

// panel draws a box like the menu's: a title, a separator, the lines and
// a hint row, every row inner columns wide.
func panel(title string, lines []string, hint string) string {
	const inner = 42
	row := func(text string) string {
		return "║" + lipgloss.NewStyle().Width(inner).Render(text) + "║\n"
	}
	var b strings.Builder
	b.WriteString("╔" + strings.Repeat("═", inner) + "╗\n")
	b.WriteString("║" + lipgloss.NewStyle().Width(inner).Align(lipgloss.Center).Render(
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("220")).Render(title)) + "║\n")
	b.WriteString("║" + lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(strings.Repeat("─", inner)) + "║\n")
	b.WriteString(row(""))
	for _, l := range lines {
		b.WriteString(row("  " + l))
	}
	b.WriteString(row(""))
	b.WriteString(row(lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("  " + hint)))
	b.WriteString("╚" + strings.Repeat("═", inner) + "╝")
	return b.String()
}

// scoresView is one game's high score table.
func (m Model) scoresView() string {
	g := m.games[m.scores]
	lines := highscore.Lines(m.book.Top(g.Key()), 0, nil)[1:]
	return panel("HIGH SCORES · "+g.Name, lines, "←→ game  esc back")
}

// resumeView asks whether to continue the saved run or start a new one.
func (m Model) resumeView() string {
	g := m.games[m.cursor]
	level, _ := m.savedLevel(g)
	options := []string{fmt.Sprintf("Continue (level %d)", level), "New game"}
	selected := 0
	if m.newGame {
		selected = 1
	}
	for i := range options {
		cur := "  "
		if i == selected {
			cur = "▸ "
			options[i] = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("46")).Render(options[i])
		}
		options[i] = cur + options[i]
	}
	return panel(g.Name+" · saved run", options, "↑↓ choose  ↵ start  esc back")
}

func (m Model) playingView() string {
	if m.frame == "" {
		return "Starting..."
	}

	hint := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Render(strings.Join(hintLines(m.games[m.cursor], m.width), "\n"))

	return m.frame + "\n" + hint
}

// hintLines is the hint under a game: pause, help (but in Hack, where ? is
// text and help is a command) and quit, then the game's controls, wrapped
// at their separators to fit width columns (80 when unknown).
func hintLines(g catalog.Game, width int) []string {
	if width <= 0 {
		width = 80
	}
	parts := []string{"[ESC] pause"}
	if !g.Typing {
		parts = append(parts, "[?] help")
	}
	parts = append(parts, quitKey(g))
	parts = append(parts, strings.Split(g.Controls, "  ")...)
	var lines []string
	line := ""
	for _, p := range parts {
		switch {
		case line == "":
			line = "  " + p
		case len([]rune(line+"  "+p)) > width:
			lines = append(lines, line)
			line = "  " + p
		default:
			line += "  " + p
		}
	}
	return append(lines, line)
}

// frameBroadcaster wraps BufferScreen and sends snapshots, with their
// colours, after each Present.
type frameBroadcaster struct {
	*render.BufferScreen
	frameCh chan<- string
}

func (f *frameBroadcaster) Present() error {
	select {
	case f.frameCh <- f.StyledSnapshot():
	default:
	}
	return nil
}

func mapKeyToAction(code rune) input.Action {
	switch code {
	case tea.KeyUp:
		return input.ActionUp
	case tea.KeyDown:
		return input.ActionDown
	case tea.KeyLeft:
		return input.ActionLeft
	case tea.KeyRight:
		return input.ActionRight
	default:
		return ""
	}
}

// quitKey is the hint for leaving a game: q, or ctrl+c where q is text.
func quitKey(g catalog.Game) string {
	if g.Typing {
		return "[ctrl+c] quit"
	}
	return "[q] quit"
}
