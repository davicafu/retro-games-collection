//go:build js && wasm

// Command web is the collection compiled to WebAssembly for the browser.
// It exposes two functions to the page:
//
//	retroStart(game, cols, rows, present, done) starts a game on a cols×rows
//	grid, calls present(text, colors) for every frame and done(error) once
//	it ends (an empty string when it ended normally);
//	retroKey(key) forwards a KeyboardEvent.key and reports whether it was used.
//
// Build it with scripts/build-web.sh.
package main

import (
	"context"
	"errors"
	"math/rand"
	"syscall/js"
	"time"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/clock"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
	"github.com/davidbarreiro/cli-games-collection/internal/games/snake"
	"github.com/davidbarreiro/cli-games-collection/internal/platform/web"
)

// games are the ones the spike runs; the full catalog comes with T1.
var games = map[string]func(ctx context.Context, provider input.Provider, screen render.Screen) error{
	"snake": runSnake,
}

func runSnake(ctx context.Context, provider input.Provider, screen render.Screen) error {
	ticker := clock.NewTicker(120 * time.Millisecond)
	defer ticker.Stop()
	selector := snake.NewRandomSelector(rand.New(rand.NewSource(time.Now().UnixNano())))
	return snake.NewModule(ticker, screen, provider, selector).Run(ctx)
}

func main() {
	queue := input.NewChannelInput(8)
	stop := func() {}

	js.Global().Set("retroKey", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return web.Forward(queue, args[0].String())
	}))

	js.Global().Set("retroStart", js.FuncOf(func(_ js.Value, args []js.Value) any {
		run, ok := games[args[0].String()]
		if !ok {
			return "unknown game: " + args[0].String()
		}
		cols, rows, present, done := args[1].Int(), args[2].Int(), args[3], args[4]

		stop()
		queue.Poll() // keys pressed before this game do not belong to it
		ctx, cancel := context.WithCancel(context.Background())
		stop = cancel

		go func() {
			defer cancel()
			err := run(ctx, queue, web.NewScreen(cols, rows, present))
			msg := ""
			if err != nil && !errors.Is(err, context.Canceled) {
				msg = err.Error()
			}
			done.Invoke(msg)
		}()
		return ""
	}))

	select {} // the page calls in from now on
}
