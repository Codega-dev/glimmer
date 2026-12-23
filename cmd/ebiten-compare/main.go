// ebiten-compare renders glimmer on two or more Ebiten versions and reports
// what changed between them: per scene, the number of differing pixels and the
// worst difference per channel, plus a side-by-side PNG for each scene that
// differs. It exists because glimmer's committed goldens are CPU-rasterised
// and so never see Ebiten's drawing at all; only the GPU's own pictures can
// say whether a new Ebiten paints glimmer differently.
//
// Usage:
//
//	go run ./cmd/ebiten-compare github.com/hajimehoshi/ebiten/v2@v2.9.9 github.com/hajimehoshi/ebiten/v2@v2.11.0-alpha
//
// The first version is the baseline every later one is compared with. Each
// version is built in its own temporary directory from a copy of glimmer's
// go.mod and go.sum, so this checkout's module files are never touched. Every
// version runs cmd/gpu-parity -dump in one window at a time, and the report
// goes to DIR (see -out).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	out := flag.String("out", "", "directory for the report and the side-by-side PNGs (default: a fresh directory under the system temp dir)")
	keep := flag.Bool("keep", false, "keep the per-version build and dump directories")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: %s [-out DIR] [-keep] <module path>@<version> <module path>@<version> [...]\n", filepath.Base(os.Args[0]))
		fmt.Fprintln(flag.CommandLine.Output(), "  builds gpu-parity against each Ebiten version and compares each one's dump with the first's")
	}
	flag.Parse()

	mods, err := parseTargets(flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		flag.Usage()
		os.Exit(2)
	}

	root, err := moduleRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ebiten-compare: %v\n", err)
		os.Exit(1)
	}

	// The checkout's own go.mod is read here and copied per version; nothing
	// in this program ever writes it.
	outDir := *out
	if outDir == "" {
		dir, err := os.MkdirTemp("", "ebiten-compare-report-")
		if err != nil {
			fmt.Fprintf(os.Stderr, "ebiten-compare: %v\n", err)
			os.Exit(1)
		}
		outDir = dir
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "ebiten-compare: %v\n", err)
		os.Exit(1)
	}

	if err := run(root, mods, outDir, *keep); err != nil {
		fmt.Fprintf(os.Stderr, "ebiten-compare: %v\n", err)
		os.Exit(1)
	}
}
