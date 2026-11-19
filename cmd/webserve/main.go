// Command webserve serves the built web app to this machine for development:
//
//	./scripts/build-web.sh
//	go run ./cmd/webserve            # http://127.0.0.1:8080
//
// It listens on localhost only unless -addr says otherwise.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	dir := flag.String("dir", "web/dist", "directory with the built web app")
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	flag.Parse()

	h, err := newHandler(*dir)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("serving %s at http://%s (ctrl+c to stop)", *dir, *addr)
	log.Fatal(http.ListenAndServe(*addr, h))
}

// newHandler serves dir, which must hold a built web app. Responses are
// never cached, so a rebuild shows on the next reload.
func newHandler(dir string) (http.Handler, error) {
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s has no index.html: run ./scripts/build-web.sh first", dir)
		}
		return nil, err
	}
	// Browsers only stream-compile WebAssembly served with this type.
	if err := mime.AddExtensionType(".wasm", "application/wasm"); err != nil {
		return nil, err
	}
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	}), nil
}
