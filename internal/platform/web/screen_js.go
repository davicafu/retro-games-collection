//go:build js && wasm

package web

import (
	"syscall/js"

	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

// Screen is a render.Screen whose Present hands each frame to a JavaScript
// function present(text, colors), colors being a Uint8Array reused between
// frames.
type Screen struct {
	*render.BufferScreen
	present js.Value
	colors  js.Value
}

// NewScreen returns a width×height screen that presents through present.
func NewScreen(width, height int, present js.Value) *Screen {
	return &Screen{
		BufferScreen: render.NewBufferScreen(width, height),
		present:      present,
		colors:       js.Global().Get("Uint8Array").New(width * height),
	}
}

func (s *Screen) Present() error {
	text, colors := Encode(s.BufferScreen)
	js.CopyBytesToJS(s.colors, colors)
	s.present.Invoke(text, s.colors)
	return nil
}
