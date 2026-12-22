// webserve serves the contents of ./web on http://localhost:8080. Used for
// running the WASM build of cmd/demo in a browser.
package main

import (
	"flag"
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"time"
)

// checkAddr refuses a non-loopback listen address unless public is set, so a
// developer does not accidentally expose the demo server to the local
// network. The returned error says why the address was refused.
func checkAddr(addr string, public bool) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid address %q: %w", addr, err)
	}
	if public || isLoopbackHost(host) {
		return nil
	}
	return fmt.Errorf("refusing to listen on non-loopback address %q without -public: other machines on the network could reach the server; pass -public to allow it", addr)
}

// isLoopbackHost reports whether host names a loopback interface. An empty
// host means every interface, which is not loopback.
func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	dir := flag.String("dir", "./web", "directory to serve")
	public := flag.Bool("public", false, "allow listening on a non-loopback address")
	flag.Parse()

	if err := checkAddr(*addr, *public); err != nil {
		log.Fatal(err)
	}

	// Ensure .wasm files are served with the correct MIME type so browsers
	// will instantiate them via WebAssembly.instantiateStreaming.
	_ = mime.AddExtensionType(".wasm", "application/wasm")

	fs := http.FileServer(http.Dir(*dir))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Disable caching while iterating on the demo.
		w.Header().Set("Cache-Control", "no-store")
		fs.ServeHTTP(w, r)
	})

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      120 * time.Second, // wasm bundles are large
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("serving %s on http://%s", *dir, *addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
