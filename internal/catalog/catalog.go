// Package catalog is the collection's list of games: what each one is
// called, how it is played and how it starts. The terminal shell and the
// web app both read it, so a game is added in one place.
package catalog

import (
	"context"
	"math/rand"
	"strings"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/games/botnet"
	"github.com/davidbarreiro/cli-games-collection/internal/games/breach"
	"github.com/davidbarreiro/cli-games-collection/internal/games/burst"
	"github.com/davidbarreiro/cli-games-collection/internal/games/debris"
	"github.com/davidbarreiro/cli-games-collection/internal/games/defrag"
	"github.com/davidbarreiro/cli-games-collection/internal/games/drone"
	"github.com/davidbarreiro/cli-games-collection/internal/games/firewall"
	"github.com/davidbarreiro/cli-games-collection/internal/games/fork"
	"github.com/davidbarreiro/cli-games-collection/internal/games/hack"
	"github.com/davidbarreiro/cli-games-collection/internal/games/leak"
	"github.com/davidbarreiro/cli-games-collection/internal/games/merge"
	"github.com/davidbarreiro/cli-games-collection/internal/games/packet"
	"github.com/davidbarreiro/cli-games-collection/internal/games/partition"
	"github.com/davidbarreiro/cli-games-collection/internal/games/patch"
	"github.com/davidbarreiro/cli-games-collection/internal/games/ping"
	"github.com/davidbarreiro/cli-games-collection/internal/games/rack"
	"github.com/davidbarreiro/cli-games-collection/internal/games/root"
	"github.com/davidbarreiro/cli-games-collection/internal/games/route"
	"github.com/davidbarreiro/cli-games-collection/internal/games/runner"
	"github.com/davidbarreiro/cli-games-collection/internal/games/scan"
	"github.com/davidbarreiro/cli-games-collection/internal/games/snake"
	"github.com/davidbarreiro/cli-games-collection/internal/games/sokoban"
	"github.com/davidbarreiro/cli-games-collection/internal/games/swap"
	"github.com/davidbarreiro/cli-games-collection/internal/games/threads"
	"github.com/davidbarreiro/cli-games-collection/internal/games/trace"
)

// Launch is what a game starts with: its high score table and, for a saved
// game, its slot and whether to continue the saved run.
type Launch struct {
	Board  records.Board
	Save   records.Slot
	Resume bool
}

// Starter runs a game until it ends or ctx is cancelled.
type Starter func(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error

// Game describes a playable game.
type Game struct {
	Name string
	// Like names the classic the game is inspired by, shown next to its
	// name so a menu says what each game plays like; empty when the name
	// already says it.
	Like        string
	Description string
	Controls    string // game-specific keys shown while playing
	// Typing marks a game that takes typed text: q is a letter there, so
	// its hint offers ctrl+c to quit instead.
	Typing bool
	// Saved marks the game whose run is saved between plays.
	Saved bool
	// Glides lists the moves that keep going while their key is held, such
	// as a ship turning or a paddle sliding. Terminals report key repeats
	// only for the last key pressed, and after a delay; a browser sees every
	// held key, so it sends these steadily for as long as they are held.
	Glides []input.Action
	// Buttons are the game's own buttons on a touch screen, next to the
	// d-pad, OK and pause every game gets in the web app.
	Buttons []Button
	// Width is how many columns the game draws on, its overlays included,
	// so the web app knows which games fit a phone held upright.
	Width int
	Start Starter
}

// Button is an on-screen button of the web app's touch controls: its label
// and the key it sends, named as the browser names keys.
type Button struct{ Label, Key string }

// Key names the game in the records files.
func (g Game) Key() string { return strings.ToLower(g.Name) }

// Games is the collection in menu order. Each call returns a new slice.
func Games() []Game {
	sides := []input.Action{input.ActionLeft, input.ActionRight}
	help := Button{"?", "?"}
	fire := func(label string) Button { return Button{label, " "} }
	return []Game{
		{Name: "Snake", Description: "Navigate, eat, survive", Controls: "[arrows/WASD] move", Buttons: []Button{help}, Width: 38, Start: runSnakeGame},
		{Name: "Sokoban", Description: "Push boxes to their targets", Controls: "[arrows/WASD] move  [u] undo", Buttons: []Button{{"Undo", "u"}, help}, Width: 38, Start: runSokobanGame},
		{Name: "Runner", Like: "Chrome Dino", Description: "Jump, duck, keep running", Controls: "[↑/W/space] jump  [↓/S] duck", Buttons: []Button{fire("Jump"), help}, Width: 50, Start: runRunnerGame},
		{Name: "Drone", Like: "Flappy Bird", Description: "Fly between the antennas", Controls: "[↑/W/space] thrust", Buttons: []Button{fire("Thrust"), help}, Width: 50, Start: runDroneGame},
		{Name: "Breach", Like: "Breakout", Description: "Infect your way through the firewall", Controls: "[←→/AD] move  [↑/W/space] launch", Glides: sides, Buttons: []Button{fire("Launch"), help}, Width: 42, Start: runBreachGame},
		{Name: "Botnet", Like: "Space Invaders", Description: "Fire back at the antivirus waves", Controls: "[←→/AD] move  [↑/W/space] fire", Glides: sides, Buttons: []Button{fire("Fire"), help}, Width: 42, Start: runBotnetGame},
		{Name: "Leak", Like: "Pac-Man", Description: "Leak memory, dodge the collectors", Controls: "[arrows/WASD] move", Buttons: []Button{help}, Width: 37, Start: runLeakGame},
		{Name: "Packet", Like: "Subway Surfers", Description: "Switch links, dodge the firewalls", Controls: "[↑↓/WS] switch link", Buttons: []Button{help}, Width: 46, Start: runPacketGame},
		{Name: "Debris", Like: "Asteroids", Description: "Clear the orbit of space debris", Controls: "[←→/AD] turn  [↑/W] thrust  [↓/S] brake  [space] fire", Glides: []input.Action{input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown}, Buttons: []Button{fire("Fire"), help}, Width: 74, Start: runDebrisGame},
		{Name: "Rack", Like: "Donkey Kong", Description: "Climb the data center, grab the disks", Controls: "[arrows/WASD] walk/climb  [space] jump  [f] throw", Buttons: []Button{fire("Jump"), {"Throw", "f"}, help}, Width: 74, Start: runRackGame},
		{Name: "Defrag", Like: "Tetris", Description: "Fit the fragments, free the sectors", Controls: "[←→↓/ASD] move  [↑/W] rotate  [space] slam  [g] guides", Buttons: []Button{fire("Slam"), {"Guides", "g"}, help}, Width: 41, Start: runDefragGame},
		{Name: "Fork", Like: "Bomberman", Description: "Fork bomb the watchdogs, find the exit", Controls: "[arrows/WASD] move  [space] bomb", Glides: []input.Action{input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown}, Buttons: []Button{fire("Bomb"), help}, Width: 60, Start: runForkGame},
		{Name: "Patch", Like: "Missile Command", Description: "Patch the exploits before they land", Controls: "[arrows/WASD] aim  [space] fire", Glides: []input.Action{input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown}, Buttons: []Button{fire("Fire"), help}, Width: 65, Start: runPatchGame},
		{Name: "Threads", Like: "Lemmings", Description: "Guide the threads to the join", Controls: "[arrows/WASD] cursor  [1-3] jobs  [r] retry", Glides: []input.Action{input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown}, Buttons: []Button{{"Dig", "1"}, {"Block", "2"}, {"Build", "3"}, {"Retry", "r"}, help}, Width: 74, Start: runThreadsGame},
		{Name: "Merge", Like: "2048", Description: "Merge the blocks, keep memory free", Controls: "[arrows/WASD] slide  [u] undo", Buttons: []Button{{"Undo", "u"}, help}, Width: 39, Start: runMergeGame},
		{Name: "Scan", Like: "Minesweeper", Description: "Scan the disk, flag bad sectors", Controls: "[arrows/WASD] move  [space] scan  [f] flag  [m] mode", Buttons: []Button{{"Flag", "m"}, help}, Width: 47, Start: runScanGame},
		{Name: "Swap", Like: "Bejeweled", Description: "Swap tokens, line up three of a kind", Controls: "[arrows/WASD] move/swap  [space] select", Buttons: []Button{help}, Width: 42, Start: runSwapGame},
		{Name: "Route", Like: "Pipe Mania", Description: "Lay the cables before the data flows", Controls: "[arrows/WASD] move  [space] lay  [f] flow now", Buttons: []Button{fire("Lay"), {"Flow", "f"}, help}, Width: 38, Start: runRouteGame},
		{Name: "Ping", Like: "Pong", Description: "Bounce the packet past the rival", Controls: "[←→/AD] move  [1/2] players", Glides: sides, Buttons: []Button{help}, Width: 40, Start: runPingGame},
		{Name: "Trace", Like: "Tron", Description: "Outlast the daemons' light trails", Controls: "[arrows/WASD] turn  [1/2] players", Buttons: []Button{help}, Width: 42, Start: runTraceGame},
		{Name: "Partition", Like: "Qix", Description: "Claim the disk, dodge the scanners", Controls: "[arrows/WASD] move/draw", Glides: []input.Action{input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown}, Buttons: []Button{help}, Width: 42, Start: runPartitionGame},
		{Name: "Burst", Like: "Puzzle Bobble", Description: "Pop the packet cluster", Controls: "[←→/AD] aim  [↑/W/space] fire", Glides: sides, Buttons: []Button{fire("Fire"), help}, Width: 41, Start: runBurstGame},
		{Name: "Firewall", Like: "Tower defense", Description: "Build defences, stop the packets", Controls: "[arrows/WASD] cursor  [1-3] build  [x] sell  [space] wave", Glides: []input.Action{input.ActionLeft, input.ActionRight, input.ActionUp, input.ActionDown}, Buttons: []Button{{"Filter", "1"}, {"Scanner", "2"}, {"Throttle", "3"}, {"Sell", "x"}, fire("Wave"), help}, Width: 42, Start: runFirewallGame},
		{Name: "Root", Like: "Rogue", Description: "Descend the directory tree to root", Controls: "[arrows/WASD] move/attack  [.] wait  [e] patch", Buttons: []Button{{"Wait", "."}, {"Patch", "e"}, help}, Width: 42, Start: runRootGame},
		{Name: "Hack", Description: "Crack the network, read its secret", Controls: "[enter] run  [↑↓] history  [arrows/space] breach", Typing: true, Saved: true, Width: 74, Start: runHackGame},
	}
}

// Find is the game called name, ignoring case.
func Find(name string) (Game, bool) {
	for _, g := range Games() {
		if strings.EqualFold(g.Name, name) {
			return g, true
		}
	}
	return Game{}, false
}

func runSnakeGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(120 * time.Millisecond)
	defer ticker.Stop()

	selector := snake.NewRandomSelector(rand.New(rand.NewSource(time.Now().UnixNano())))
	module := snake.NewModule(ticker, screen, provider, selector).WithBoard(l.Board)
	return module.Run(ctx)
}

func runSokobanGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	module := sokoban.NewModule(screen, provider).WithBoard(l.Board)
	return module.Run(ctx)
}

func runRunnerGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := runner.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runDroneGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(drone.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := drone.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runBreachGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(breach.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := breach.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runBotnetGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(botnet.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := botnet.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runLeakGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(leak.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := leak.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runPacketGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(packet.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := packet.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runDebrisGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(debris.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := debris.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runRackGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(rack.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := rack.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runDefragGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(defrag.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := defrag.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runHackGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(hack.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := hack.NewModule(ticker, screen, provider, rng).WithBoard(l.Board).WithSave(l.Save, l.Resume)
	return module.Run(ctx)
}

func runPatchGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(patch.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := patch.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runThreadsGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(threads.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := threads.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runForkGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(fork.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := fork.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runMergeGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(merge.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := merge.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runScanGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(scan.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := scan.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runSwapGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(swap.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := swap.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runRouteGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(route.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := route.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runPingGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(ping.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := ping.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runTraceGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(trace.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := trace.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runBurstGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(burst.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := burst.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runPartitionGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(partition.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := partition.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runRootGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(root.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := root.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}

func runFirewallGame(ctx context.Context, provider input.Provider, screen render.Screen, l Launch) error {
	ticker := clock.NewTicker(firewall.TickPeriod)
	defer ticker.Stop()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	module := firewall.NewModule(ticker, screen, provider, rng).WithBoard(l.Board)
	return module.Run(ctx)
}
