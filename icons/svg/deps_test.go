package svg

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// bannedSVGDeps are packages the SVG leaf must not link in a browser build.
// golang.org/x/net/html/charset (reached through upstream oksvg's
// ReadIconStream) pulls golang.org/x/text/encoding/htmlindex and with it
// every Chinese, Japanese and Korean encoding table — about 0.78 MB of
// garnish's browser binary that no UTF-8 icon needs.
var bannedSVGDeps = []string{
	"golang.org/x/net/html/charset",
	"golang.org/x/text/encoding/htmlindex",
	"github.com/srwiley/oksvg",
}

// TestSVGLeafLinksNoLegacyEncodings lists the js/wasm dependencies of this
// package (it compiles nothing, so it also runs under -short) and fails if
// any banned package is among them.
func TestSVGLeafLinksNoLegacyEncodings(t *testing.T) {
	args := []string{"list"}
	gate, err := filepath.Abs(filepath.Join("..", "..", "go.gate.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(gate); err == nil {
		args = append(args, "-modfile="+gate)
	}
	args = append(args, "-deps", ".")
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	deps := map[string]bool{}
	for _, line := range strings.Fields(string(out)) {
		deps[line] = true
	}
	for _, banned := range bannedSVGDeps {
		if deps[banned] {
			t.Errorf("icons/svg links %s for js/wasm: the legacy CJK encoding tables it keeps cost about 0.78 MB of garnish's browser binary; parse through icons/svg/internal/oksvg, whose charset reader handles only UTF-8, US-ASCII and ISO-8859-1", banned)
		}
	}
}
