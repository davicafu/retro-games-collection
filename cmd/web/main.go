//go:build js && wasm

// Command web is the collection compiled to WebAssembly for the browser.
// It exposes these functions to the page:
//
//	retroGames() lists the catalog: name, key, like, description, controls
//	and whether the game takes typed text;
//	retroStart(game, cols, rows, present, done) starts a game on a cols×rows
//	grid, calls present(text, colors) for every frame and done(error) once
//	it ends (an empty string when it ended normally);
//	retroKey(key) forwards a KeyboardEvent.key and reports whether it was used;
//	retroStop() ends the running game, for games where q is a letter.
//
// High scores and saved runs live in the browser's localStorage, in the
// same format as the terminal's files; where it is blocked they last until
// the page reloads.
//
// Build it with scripts/build-web.sh.
package main

import (
	"context"
	"errors"
	"syscall/js"

	"github.com/davidbarreiro/cli-games-collection/internal/catalog"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/records"
	"github.com/davidbarreiro/cli-games-collection/internal/platform/web"
)

func main() {
	queue := input.NewChannelInput(8)
	stop := func() {}
	book, err := records.OpenStorage(web.LocalStorage("retro-games.records"))
	if err != nil {
		js.Global().Get("console").Call("warn", "high scores will not be kept: "+err.Error())
		book, _ = records.Open("")
	}
	saves, err := records.OpenSavesStorage(web.LocalStorage("retro-games.saves"))
	if err != nil {
		js.Global().Get("console").Call("warn", "saved runs will not be kept: "+err.Error())
		saves, _ = records.OpenSaves("")
	}

	js.Global().Set("retroGames", js.FuncOf(func(js.Value, []js.Value) any {
		var list []any
		for _, g := range catalog.Games() {
			list = append(list, map[string]any{
				"name": g.Name, "key": g.Key(), "like": g.Like,
				"description": g.Description, "controls": g.Controls, "typing": g.Typing,
			})
		}
		return list
	}))

	js.Global().Set("retroStop", js.FuncOf(func(js.Value, []js.Value) any {
		stop()
		return nil
	}))

	js.Global().Set("retroKey", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return web.Forward(queue, args[0].String())
	}))

	js.Global().Set("retroStart", js.FuncOf(func(_ js.Value, args []js.Value) any {
		game, ok := catalog.Find(args[0].String())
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
			l := catalog.Launch{Board: book.Board(game.Key())}
			if game.Saved {
				l.Save = saves.Slot(game.Key())
			}
			err := game.Start(ctx, queue, web.NewScreen(cols, rows, present), l)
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
