package glimmer_test

import (
	"os"
	"os/exec"
	"testing"
)

// TestGlimmerBuildsFor32BitInt checks that all of glimmer compiles on a
// target whose int is 32 bits. TinyGo's wasm target uses a 32-bit int, so
// an expression like `(tr.Hour() % step) * int(time.Hour)` (where the
// constant 3600000000000 overflows int) stops every TinyGo build of
// glimmer; doing the arithmetic in time.Duration instead keeps it
// compiling. GOOS=windows GOARCH=386 needs no C compiler and has a 32-bit
// int, so it is the cheapest proxy. Run it yourself without -short:
// `GOOS=windows GOARCH=386 CGO_ENABLED=0 go build ./...`.
func TestGlimmerBuildsFor32BitInt(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped in -short: cold 32-bit build of glimmer takes over a minute (TinyGo's wasm int is 32 bits)")
	}
	cmd := exec.Command("go", "build", "./...")
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=386", "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build ./... with GOOS=windows GOARCH=386 CGO_ENABLED=0: %v\n%s", err, out)
	}
}
