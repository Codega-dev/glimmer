package svg

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
)

// wantMaterialMaskHash is the SHA-256 over every embedded Material Symbols
// SVG rasterized at 24 and 48 px, captured through upstream
// github.com/srwiley/oksvg before the internal copy replaced it. The copy
// must reproduce every mask byte for byte.
//
// The hash is that of a GOAMD64=v3 build, the default of Red Hat's Go and
// what CI sets. v3 fuses multiply-adds, which rounds some edge pixels
// differently: a GOAMD64=v1 build of the same source gives f1729fe9…5890.
const wantMaterialMaskHash = "3583779c1eb1751c5067de3dcec99b9d8e18217f07232e663797e5e4f8a15fee"

func TestMaterialMasksUnchanged(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "material", "assets", "*.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no Material SVGs found under ../material/assets")
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(p)
		for _, size := range []int{24, 48} {
			mask, err := rasterize(data, size)
			if err != nil {
				t.Fatalf("rasterize(%s, %d): %v", name, size, err)
			}
			h.Write([]byte(name))
			var sz [8]byte
			binary.LittleEndian.PutUint64(sz[:], uint64(size))
			h.Write(sz[:])
			h.Write(mask.Pix)
		}
	}
	got := hex.EncodeToString(h.Sum(nil))
	if got != wantMaterialMaskHash {
		t.Errorf("Material mask hash = %s, want %s (%d SVGs): the rasterizer no longer reproduces upstream oksvg's masks, or this is not a GOAMD64=v3 build (built with %s on %s/%s)", got, wantMaterialMaskHash, len(paths), runtime.Version(), runtime.GOOS, runtime.GOARCH)
	}
}
