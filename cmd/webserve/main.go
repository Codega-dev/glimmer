// webserve serves the contents of ./web on http://localhost:8080. Used for
// running the WASM build of cmd/demo in a browser.
package main

import (
	"flag"
	"log"
	"mime"
	"net/http"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	dir := flag.String("dir", "./web", "directory to serve")
	flag.Parse()

	// Ensure .wasm files are served with the correct MIME type so browsers
	// will instantiate them via WebAssembly.instantiateStreaming.
	_ = mime.AddExtensionType(".wasm", "application/wasm")

	fs := http.FileServer(http.Dir(*dir))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Disable caching while iterating on the demo.
		w.Header().Set("Cache-Control", "no-store")
		fs.ServeHTTP(w, r)
	})

	log.Printf("serving %s on http://%s", *dir, *addr)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatal(err)
	}
}
