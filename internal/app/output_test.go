package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEachWriteToTheTerminalIsOneSynchronizedUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	out := syncedOutput{f}
	for _, frame := range []string{"frame one", "frame two"} {
		if n, err := out.Write([]byte(frame)); err != nil || n != len(frame) {
			t.Fatalf("Write(%q) = %d, %v", frame, n, err)
		}
	}
	f.Close()
	got, _ := os.ReadFile(path)
	want := "\x1b[?2026hframe one\x1b[?2026l\x1b[?2026hframe two\x1b[?2026l"
	if string(got) != want {
		t.Fatalf("terminal got %q, want %q", got, want)
	}
}
