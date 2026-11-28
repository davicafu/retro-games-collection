// Package web adapts the engine to a browser. Key presses come in as DOM
// KeyboardEvent.key values; frames go out as rows of text plus one colour
// byte per cell, which the page draws in the visual style the player chose.
//
// This file holds the logic that tests run natively; the syscall/js glue
// lives in files built only for js/wasm.
package web

import (
	"strings"
	"unicode/utf8"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// Forward queues what one browser key press means to a game, the way the
// terminal shell forwards key presses while playing. It reports whether the
// key was used, so the page can stop the browser from acting on it too.
func Forward(q *input.ChannelInput, key string) bool {
	switch key {
	case "ArrowUp":
		q.Send(input.ActionUp)
	case "ArrowDown":
		q.Send(input.ActionDown)
	case "ArrowLeft":
		q.Send(input.ActionLeft)
	case "ArrowRight":
		q.Send(input.ActionRight)
	case "Enter":
		q.Send(input.ActionSelect)
	case "Escape":
		q.Send(input.ActionPause)
	case "Backspace":
		q.Send(input.ActionBackspace)
	default:
		// A printable key's value is the one character it types; named keys
		// ("Shift", "Tab", "F5") are longer.
		r, size := utf8.DecodeRuneInString(key)
		if size == 0 || size != len(key) || r == utf8.RuneError {
			return false
		}
		q.Type(r)
	}
	return true
}

// HeldKeys lists the browser keys that send the given actions: the arrow
// key, then the letters that stand for it (see input.RuneAction), in both
// cases. The page repeats these steadily while they are held.
func HeldKeys(actions []input.Action) []string {
	arrows := map[input.Action]string{
		input.ActionUp: "ArrowUp", input.ActionDown: "ArrowDown",
		input.ActionLeft: "ArrowLeft", input.ActionRight: "ArrowRight",
	}
	var keys []string
	for _, a := range actions {
		if k, ok := arrows[a]; ok {
			keys = append(keys, k)
		}
	}
	for _, a := range actions {
		for r := 'a'; r <= 'z'; r++ {
			if input.RuneAction(r) == a {
				keys = append(keys, string(r), strings.ToUpper(string(r)))
			}
		}
	}
	return keys
}

// Encode returns a frame as the page draws it: the rows joined by newlines,
// and the colour of every cell, row by row.
func Encode(s *render.BufferScreen) (text string, colors []byte) {
	width, height := s.Size()
	colors = make([]byte, 0, width*height)
	for _, row := range s.Colors() {
		for _, c := range row {
			colors = append(colors, byte(c))
		}
	}
	return s.Snapshot(), colors
}
