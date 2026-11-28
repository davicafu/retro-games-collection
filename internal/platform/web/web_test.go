package web

import (
	"reflect"
	"testing"

	"github.com/davidbarreiro/cli-games-collection/internal/catalog"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/input"
	"github.com/davidbarreiro/cli-games-collection/internal/engine/render"
)

func TestForwardMapsBrowserKeysLikeTheTerminalShell(t *testing.T) {
	tests := []struct {
		key  string
		want input.FrameInput
	}{
		{"ArrowUp", input.FrameInput{Actions: []input.Action{input.ActionUp}}},
		{"ArrowDown", input.FrameInput{Actions: []input.Action{input.ActionDown}}},
		{"ArrowLeft", input.FrameInput{Actions: []input.Action{input.ActionLeft}}},
		{"ArrowRight", input.FrameInput{Actions: []input.Action{input.ActionRight}}},
		{"Enter", input.FrameInput{Actions: []input.Action{input.ActionSelect}}},
		{"Escape", input.FrameInput{Actions: []input.Action{input.ActionPause}}},
		{"Backspace", input.FrameInput{Actions: []input.Action{input.ActionBackspace}}},
		// Typed characters arrive as text and as the action they stand for.
		{"w", input.FrameInput{Actions: []input.Action{input.ActionUp}, Text: []rune{'w'}}},
		{" ", input.FrameInput{Actions: []input.Action{input.ActionSelect}, Text: []rune{' '}}},
		{"x", input.FrameInput{Text: []rune{'x'}}},
		{"ñ", input.FrameInput{Text: []rune{'ñ'}}},
	}
	for _, tt := range tests {
		q := input.NewChannelInput(4)
		if !Forward(q, tt.key) {
			t.Errorf("Forward(%q) = false, want handled", tt.key)
		}
		if got := q.Poll(); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Forward(%q) queued %+v, want %+v", tt.key, got, tt.want)
		}
	}
}

func TestForwardIgnoresKeysThatTypeNothing(t *testing.T) {
	for _, key := range []string{"Shift", "Tab", "F5", "Meta", "Dead", ""} {
		q := input.NewChannelInput(4)
		if Forward(q, key) {
			t.Errorf("Forward(%q) = true, want ignored so the browser keeps it", key)
		}
		if got := q.Poll(); len(got.Actions) != 0 || len(got.Text) != 0 {
			t.Errorf("Forward(%q) queued %+v, want nothing", key, got)
		}
	}
}

func TestEncodeSendsTextRowsAndOneColourPerCell(t *testing.T) {
	s := render.NewBufferScreen(3, 2)
	s.SetCell(0, 0, render.Cell{Rune: '█', Color: render.ColorGreen})
	s.SetCell(2, 1, render.Cell{Rune: '*', Color: render.ColorRed})

	text, colors := Encode(s)

	if want := "█  \n  *"; text != want {
		t.Errorf("text = %q, want %q", text, want)
	}
	want := []byte{
		byte(render.ColorGreen), byte(render.ColorDefault), byte(render.ColorDefault),
		byte(render.ColorDefault), byte(render.ColorDefault), byte(render.ColorRed),
	}
	if !reflect.DeepEqual(colors, want) {
		t.Errorf("colors = %v, want %v", colors, want)
	}
}

func TestHeldKeysAreTheBrowserKeysThatSendTheActions(t *testing.T) {
	got := HeldKeys([]input.Action{input.ActionLeft, input.ActionUp})
	want := []string{"ArrowLeft", "ArrowUp", "a", "A", "w", "W"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("HeldKeys = %v, want %v", got, want)
	}
	if got := HeldKeys(nil); len(got) != 0 {
		t.Errorf("HeldKeys(nil) = %v, want none", got)
	}
}

func TestEveryTouchButtonSendsAKeyTheGamesTake(t *testing.T) {
	for _, g := range catalog.Games() {
		for _, b := range g.Buttons {
			if b.Label == "" || !Forward(input.NewChannelInput(1), b.Key) {
				t.Errorf("%s button %+v: needs a label and a key the game takes", g.Name, b)
			}
		}
	}
}
