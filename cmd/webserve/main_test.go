package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func builtSite(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"index.html": "<!doctype html>", "retro.wasm": "\x00asm"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestServesThePageAndTheWasmWithItsType(t *testing.T) {
	h, err := newHandler(builtSite(t))
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "<!doctype html>") {
		t.Errorf("GET / = %d %q, want the index page", page.Code, page.Body.String())
	}

	wasm := get(t, h, "/retro.wasm")
	if wasm.Code != http.StatusOK {
		t.Fatalf("GET /retro.wasm = %d, want 200", wasm.Code)
	}
	if ct := wasm.Header().Get("Content-Type"); ct != "application/wasm" {
		t.Errorf("Content-Type = %q, want application/wasm (browsers need it to stream-compile)", ct)
	}
	if cc := wasm.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store so a rebuild shows on reload", cc)
	}
}

func TestRefusesADirectoryThatWasNotBuilt(t *testing.T) {
	_, err := newHandler(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "scripts/build-web.sh") {
		t.Errorf("err = %v, want one that says to run scripts/build-web.sh", err)
	}
}
