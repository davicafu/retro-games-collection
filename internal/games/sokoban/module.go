package sokoban

import (
	"context"
	"fmt"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	gamesession "github.com/davidbarreiro/cli-games-collection/internal/engine/session"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/ui/highscore"
	gameoverlay "github.com/davidbarreiro/cli-games-collection/internal/engine/ui/overlay"
	"github.com/mattn/go-runewidth"
)

const (
	restartPenaltyIncrement = 5 * time.Second
	nextLevelSkipPenalty    = 25 * time.Second
)

const (
	pauseOptionIDContinue  = "continue"
	pauseOptionIDRestart   = "restart-level"
	pauseOptionIDNextLevel = "next-level"
	pauseOptionIDQuit      = "back-to-menu"

	summaryOptionIDBackToMenu = "back-to-menu"
)

var finalSummaryInitialDelay = 5 * time.Second

type levelResultKind int

const (
	levelResultUnknown levelResultKind = iota
	levelResultCompleted
	levelResultRestart
	levelResultNextLevel
	levelResultQuitToMenu
)

type levelResult struct {
	kind    levelResultKind
	elapsed time.Duration
}

type completedLevel struct {
	levelIdx int
	elapsed  time.Duration
}

type runSession struct {
	currentLevelIdx int
	remainingUndos  int
	active          bool
	completedLevels []completedLevel
	totalElapsed    time.Duration
	totalLevels     int
}

type runResult string

const (
	runResultCompleted runResult = "completed"
	runResultAbandoned runResult = "abandoned"
)

type runSummary struct {
	result          runResult
	totalTime       time.Duration
	levelsCompleted int
	levelReached    int
	undosUsed       int
	undosRemaining  int
	levelTimes      []time.Duration
}

func newRunSession(totalLevels int) *runSession {
	return &runSession{
		currentLevelIdx: 0,
		remainingUndos:  4,
		active:          totalLevels > 0,
		completedLevels: make([]completedLevel, 0, totalLevels),
		totalLevels:     totalLevels,
	}
}

func (s *runSession) completeLevel(elapsed time.Duration) {
	if !s.active {
		return
	}
	if s.currentLevelIdx >= s.totalLevels {
		s.active = false
		return
	}

	s.completedLevels = append(s.completedLevels, completedLevel{levelIdx: s.currentLevelIdx, elapsed: elapsed})
	s.totalElapsed += elapsed
	s.currentLevelIdx++

	if s.currentLevelIdx >= s.totalLevels {
		s.active = false
	}
}

func (s *runSession) isActive() bool {
	return s.active
}

func (s *runSession) currentLevel() int {
	return s.currentLevelIdx
}

func (s *runSession) consumeUndo() bool {
	if s.remainingUndos == 0 {
		return false
	}
	s.remainingUndos--
	return true
}

func (s *runSession) levelTimes() []time.Duration {
	times := make([]time.Duration, 0, len(s.completedLevels))
	for _, completed := range s.completedLevels {
		times = append(times, completed.elapsed)
	}
	return times
}

func (s *runSession) summary(result runResult) runSummary {
	levelReached := s.currentLevelIdx + 1
	if levelReached > s.totalLevels {
		levelReached = s.totalLevels
	}
	if levelReached < 1 && s.totalLevels > 0 {
		levelReached = 1
	}

	return runSummary{
		result:          result,
		totalTime:       s.totalElapsed,
		levelsCompleted: len(s.completedLevels),
		levelReached:    levelReached,
		undosUsed:       4 - s.remainingUndos,
		undosRemaining:  s.remainingUndos,
		levelTimes:      s.levelTimes(),
	}
}

var (
	runLevelFn = func(m Module, ctx context.Context, game *Game, levelIdx int, initialPenalty time.Duration, session *runSession) (levelResult, error) {
		return m.runLevel(ctx, game, levelIdx, initialPenalty, session)
	}
	showLevelCompleteFn = func(m Module, ctx context.Context, levelIdx int, elapsed time.Duration) error {
		return m.showLevelComplete(ctx, levelIdx, elapsed)
	}
	showFinalSummaryFn = func(m Module, ctx context.Context, summary runSummary) error {
		return m.showFinalSummary(ctx, summary)
	}
	showTableFn = func(m Module, ctx context.Context, table []string) error {
		return m.showTable(ctx, table)
	}
)

// Module is the runnable entry point for Sokoban.
type Module struct {
	Screen   render.Screen
	Provider input.Provider
	board    highscore.Board
}

// WithBoard gives the module its high score table: a finished run ranks by
// levels completed, then by less total time.
func (m Module) WithBoard(b highscore.Board) Module {
	m.board = b
	return m
}

// NewModule creates a new Sokoban module.
func NewModule(screen render.Screen, provider input.Provider) Module {
	return Module{
		Screen:   screen,
		Provider: provider,
	}
}

// Run starts the Sokoban game loop.
// It loads levels sequentially and advances on win.
func (m Module) Run(ctx context.Context) error {
	session := newRunSession(len(Levels))

	for session.isActive() {
		levelIdx := session.currentLevel()
		restartPenalty := time.Duration(0)

		for {
			game, err := ParseLevelString(Levels[levelIdx])
			if err != nil {
				return fmt.Errorf("failed to load level %d: %w", levelIdx, err)
			}

			result, err := runLevelFn(m, ctx, game, levelIdx, restartPenalty, session)
			if err != nil {
				return err
			}

			switch result.kind {
			case levelResultQuitToMenu:
				return nil
			case levelResultCompleted:
				session.completeLevel(result.elapsed)
				if err := showLevelCompleteFn(m, ctx, levelIdx, result.elapsed); err != nil {
					return err
				}
			case levelResultRestart:
				restartPenalty += restartPenaltyIncrement
				continue
			case levelResultNextLevel:
				session.completeLevel(result.elapsed)
			default:
				return fmt.Errorf("unknown level result kind %d", result.kind)
			}

			break
		}
	}

	summary := session.summary(runResultCompleted)
	table, err := m.record(ctx, summary)
	if err != nil {
		return err
	}
	if table != nil {
		if err := showTableFn(m, ctx, table); err != nil {
			return err
		}
	}
	return showFinalSummaryFn(m, ctx, summary)
}

// record enters a finished run on the high score table, asking for a name
// when it gets on it, and returns the table's lines.
func (m Module) record(ctx context.Context, summary runSummary) ([]string, error) {
	if m.board == nil {
		return nil, nil
	}
	e := records.Entry{Score: summary.levelsCompleted, Seconds: int(summary.totalTime / time.Second)}
	if !m.board.Qualifies(e) {
		return highscore.Lines(m.board.Top(), 0, nil), nil
	}
	prompt := highscore.NewPrompt(e)
	for {
		m.Screen.Clear()
		gameoverlay.Draw(m.Screen, prompt.Overlay())
		if err := m.Screen.Present(); err != nil {
			return nil, err
		}
		if prompt.Update(m.Provider.Poll()) {
			break
		}
		if err := sleepWithContext(ctx, 50*time.Millisecond); err != nil {
			return nil, err
		}
	}
	rank, err := m.board.Add(prompt.Entry())
	return highscore.Lines(m.board.Top(), rank, err), nil
}

// runLevel runs a single level until the player wins or quits.
// Returns explicit level exit semantics and elapsed time when completed.
func (m Module) runLevel(ctx context.Context, game *Game, levelIdx int, initialPenalty time.Duration, session *runSession) (levelResult, error) {
	start := time.Now()
	elapsedWithPenalty := initialPenalty

	m.drawLevel(game, levelIdx, elapsedWithPenalty, session)

	if err := m.Screen.Present(); err != nil {
		return levelResult{}, err
	}

	for {
		select {
		case <-ctx.Done():
			return levelResult{}, ctx.Err()
		default:
		}

		frame := m.Provider.Poll()

		for _, action := range frame.Actions {
			switch action {
			case input.ActionUp, input.ActionDown, input.ActionLeft, input.ActionRight:
				game.Move(action)
				m.drawLevel(game, levelIdx, time.Since(start)+initialPenalty, session)

			case input.ActionUndo:
				if session.remainingUndos > 0 && game.Undo() {
					session.consumeUndo()
				}
				m.drawLevel(game, levelIdx, time.Since(start)+initialPenalty, session)

			case input.ActionHelp:
				if err := m.showHelpOverlay(ctx, game, levelIdx, time.Since(start)+initialPenalty, session); err != nil {
					return levelResult{}, err
				}

			case input.ActionQuit:
				return levelResult{kind: levelResultQuitToMenu}, nil

			case input.ActionPause:
				pausedAt := time.Now()
				result, err := m.showPauseMenu(ctx, levelIdx)
				if err != nil {
					return levelResult{}, err
				}
				start = start.Add(time.Since(pausedAt))
				switch result {
				case pauseContinue:
					m.drawLevel(game, levelIdx, time.Since(start)+initialPenalty, session)
				case pauseRestart:
					return levelResult{kind: levelResultRestart}, nil
				case pauseNext:
					return levelResult{kind: levelResultNextLevel, elapsed: time.Since(start) + initialPenalty + nextLevelSkipPenalty}, nil
				case pauseQuit:
					return levelResult{kind: levelResultQuitToMenu}, nil
				}
			}
		}

		if game.Won() {
			elapsed := time.Since(start) + initialPenalty
			return levelResult{kind: levelResultCompleted, elapsed: elapsed}, nil
		}

		if err := m.Screen.Present(); err != nil {
			return levelResult{}, err
		}

		time.Sleep(10 * time.Millisecond)
	}
}

// drawLevel renders the level in the common frame, like every game: the
// level, time and undos left above the map. The keys are listed with the
// other games' controls.
func (m Module) drawLevel(game *Game, levelIdx int, elapsed time.Duration, session *runSession) {
	m.Screen.Clear()
	f := render.CenterFrame(m.Screen, BoardCols, BoardRows)
	f.Draw(m.Screen, fmt.Sprintf("Level %d/%d   Time %s   Undos %d", levelIdx+1, len(Levels), fmtClock(elapsed), session.remainingUndos))
	DrawIn(m.Screen, f, game)
}

// fmtClock shows a level's time as minutes and seconds.
func fmtClock(d time.Duration) string {
	s := int(d / time.Second)
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

// showLevelComplete displays a completion message with elapsed time.
func (m Module) showLevelComplete(ctx context.Context, levelIdx int, elapsed time.Duration) error {
	m.Screen.Clear()
	gameoverlay.Draw(m.Screen, m.buildLevelCompleteOverlay(levelIdx, elapsed))

	if err := m.Screen.Present(); err != nil {
		return err
	}

	return sleepWithContext(ctx, 2*time.Second)
}

// showFinalSummary displays a summary table with all level times and total as overlay.
func (m Module) showFinalSummary(ctx context.Context, summary runSummary) error {
	model := m.buildFinalSummaryOverlay(summary)
	showSummaryOnce := false
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		m.Screen.Clear()
		gameoverlay.Draw(m.Screen, model)
		if err := m.Screen.Present(); err != nil {
			return err
		}

		if !showSummaryOnce {
			showSummaryOnce = true
			if err := sleepWithContext(ctx, finalSummaryInitialDelay); err != nil {
				return err
			}
		}

		frame := m.Provider.Poll()
		for _, action := range frame.Actions {
			switch action {
			case input.ActionSelect:
				result := model.Apply(gameoverlay.IntentConfirm)
				if result.Kind == gameoverlay.ResultKindConfirmed && result.OptionID == summaryOptionIDBackToMenu {
					return nil
				}
			case input.ActionQuit, input.ActionPause:
				return nil
			}
		}

		if err := sleepWithContext(ctx, 50*time.Millisecond); err != nil {
			return err
		}
	}
}

// showHelpOverlay displays the help screen as overlay, then the level again.
func (m Module) showHelpOverlay(ctx context.Context, game *Game, levelIdx int, elapsed time.Duration, session *runSession) error {
	if err := m.waitHelp(ctx); err != nil {
		return err
	}
	m.drawLevel(game, levelIdx, elapsed, session)
	return m.Screen.Present()
}

// waitHelp shows the help until a key other than the help key, or a tap.
func (m Module) waitHelp(ctx context.Context) error {
	show := func() error {
		m.Screen.Clear()
		gameoverlay.Draw(m.Screen, m.buildHelpOverlay())
		return m.Screen.Present()
	}
	if err := show(); err != nil {
		return err
	}

	// The help key switches language; any other key or a tap dismisses.
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		frame := m.Provider.Poll()
		if len(frame.Actions) == 1 && frame.Actions[0] == input.ActionHelp && len(frame.Taps) == 0 {
			gamesession.SetHelpLanguage(1 - gamesession.HelpLanguage())
			if err := show(); err != nil {
				return err
			}
			continue
		}
		if len(frame.Actions) > 0 || len(frame.Taps) > 0 {
			break
		}
		if err := sleepWithContext(ctx, 50*time.Millisecond); err != nil {
			return err
		}
	}

	return nil
}

type pauseResult int

const (
	pauseContinue pauseResult = iota
	pauseRestart
	pauseNext
	pauseQuit
)

// showPauseMenu displays the pause menu using the overlay system.
func (m Module) showPauseMenu(ctx context.Context, levelIdx int) (pauseResult, error) {
	model := m.buildPauseOverlay(levelIdx).WithDismissPolicy(gameoverlay.DismissPolicyClose)

	m.Screen.Clear()
	gameoverlay.Draw(m.Screen, model)
	if err := m.Screen.Present(); err != nil {
		return pauseContinue, err
	}

	for {
		select {
		case <-ctx.Done():
			return pauseContinue, ctx.Err()
		default:
		}

		frame := m.Provider.Poll()

		for _, action := range frame.Actions {
			switch action {
			case input.ActionUp:
				model.Apply(gameoverlay.IntentMoveUp)
			case input.ActionDown:
				model.Apply(gameoverlay.IntentMoveDown)
			case input.ActionSelect:
				return m.resolvePauseOverlayResult(model.Apply(gameoverlay.IntentConfirm), levelIdx), nil
			case input.ActionPause:
				return m.resolvePauseOverlayResult(model.Apply(gameoverlay.IntentClose), levelIdx), nil
			case input.ActionQuit:
				return pauseQuit, nil
			case input.ActionHelp:
				// The loop draws the pause menu again once the help closes.
				if err := m.waitHelp(ctx); err != nil {
					return pauseContinue, err
				}
			}
		}

		m.Screen.Clear()
		gameoverlay.Draw(m.Screen, model)
		if err := m.Screen.Present(); err != nil {
			return pauseContinue, err
		}
		if err := sleepWithContext(ctx, 50*time.Millisecond); err != nil {
			return pauseContinue, err
		}
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (m Module) buildPauseOverlay(levelIdx int) gameoverlay.Model {
	options := []gameoverlay.Option{
		{ID: pauseOptionIDContinue, Label: "Continue", Enabled: true},
		{ID: pauseOptionIDRestart, Label: "Restart level (+5s)", Enabled: true},
	}
	if levelIdx < len(Levels)-1 {
		options = append(options, gameoverlay.Option{ID: pauseOptionIDNextLevel, Label: "Skip level (+25s)", Enabled: true})
	}
	options = append(options, gameoverlay.Option{ID: pauseOptionIDQuit, Label: "Menu", Enabled: true})

	return gameoverlay.NewAction("PAUSED", nil, options)
}

// buildHelpOverlay is the help in the language helps open in.
func (m Module) buildHelpOverlay() gameoverlay.Model {
	if gamesession.HelpLanguage() == gamesession.Spanish {
		return gamesession.HelpOverlay(gamesession.Spanish, []gameoverlay.Section{
			gameoverlay.Text("Lleva cada caja a un objetivo (▗▖)"),
			gameoverlay.Text("Flechas/WASD: mover", "U: deshacer (4 por partida)", "P/ESC: pausa", "?/H: esta ayuda", "Q: volver al menú"),
		})
	}
	return gamesession.HelpOverlay(gamesession.English, []gameoverlay.Section{
		gameoverlay.Text("Push every box onto a target (▗▖)"),
		gameoverlay.Text("Arrows/WASD: move", "U: undo (4 per run)", "P/ESC: pause", "?/H: this help", "Q: quit to the menu"),
	})
}

func (m Module) buildLevelCompleteOverlay(levelIdx int, elapsed time.Duration) gameoverlay.Model {
	title := fmt.Sprintf("Level %d complete!", levelIdx+1)
	subtitle := "All levels complete!"
	if levelIdx < len(Levels)-1 {
		subtitle = "Next level..."
	}

	return gameoverlay.NewInfo(
		title,
		[]gameoverlay.Section{gameoverlay.Text(fmt.Sprintf("Time: %s", fmtDuration(elapsed)), subtitle)},
	)
}

func (m Module) buildFinalSummaryOverlay(summary runSummary) gameoverlay.Model {
	lines := make([]string, 0, len(summary.levelTimes)+5)
	lines = append(lines,
		fmt.Sprintf("Result: %s", summary.result),
		fmt.Sprintf("Total time: %s", fmtDuration(summary.totalTime)),
		fmt.Sprintf("Levels completed: %d/%d", summary.levelsCompleted, len(Levels)),
		fmt.Sprintf("Undos used: %d", summary.undosUsed),
		fmt.Sprintf("Undos left: %d", summary.undosRemaining),
	)
	for i, t := range summary.levelTimes {
		lines = append(lines, fmt.Sprintf("Level %d: %s", i+1, fmtDuration(t)))
	}
	lines = append(lines, fmt.Sprintf("TOTAL: %s", fmtDuration(summary.totalTime)))
	maxWidth := 0
	for _, line := range lines {
		if width := runewidth.StringWidth(line); width > maxWidth {
			maxWidth = width
		}
	}
	for i := range lines {
		lines[i] = padRightDisplay(lines[i], maxWidth)
	}

	return gameoverlay.NewAction(
		"GAME COMPLETE",
		[]gameoverlay.Section{gameoverlay.Text(lines...)},
		[]gameoverlay.Option{{ID: summaryOptionIDBackToMenu, Label: "Menu", Enabled: true}},
	)
}
func padRightDisplay(s string, width int) string {
	current := runewidth.StringWidth(s)
	if current >= width {
		return s
	}
	return s + fmt.Sprintf("%*s", width-current, "")
}

func (m Module) resolvePauseOverlayResult(result gameoverlay.Result, _ int) pauseResult {
	if result.Kind != gameoverlay.ResultKindConfirmed {
		return pauseContinue
	}

	switch result.OptionID {
	case pauseOptionIDContinue:
		return pauseContinue
	case pauseOptionIDRestart:
		return pauseRestart
	case pauseOptionIDNextLevel:
		return pauseNext
	case pauseOptionIDQuit:
		return pauseQuit
	default:
		return pauseContinue
	}
}

// fmtDuration formats a duration as MM:SS.mmm.
func fmtDuration(d time.Duration) string {
	total := d.Milliseconds()
	min := total / 60000
	sec := (total % 60000) / 1000
	millis := total % 1000
	return fmt.Sprintf("%02d:%02d.%03d", min, sec, millis)
}

// showTable shows the high score table until a key is pressed; the final
// summary has no room left for it.
func (m Module) showTable(ctx context.Context, table []string) error {
	model := gameoverlay.NewInfo("HIGH SCORES", []gameoverlay.Section{gameoverlay.Text(table[1:]...), gameoverlay.Text("Press any key...")})
	for {
		m.Screen.Clear()
		gameoverlay.Draw(m.Screen, model)
		if err := m.Screen.Present(); err != nil {
			return err
		}
		if len(m.Provider.Poll().Actions) > 0 {
			return nil
		}
		if err := sleepWithContext(ctx, 50*time.Millisecond); err != nil {
			return err
		}
	}
}
