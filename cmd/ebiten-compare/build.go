// build.go compiles cmd/gpu-parity once per Ebiten version. Each version gets
// its own directory holding a COPY of glimmer's go.mod and go.sum, an absolute
// replace for every relative one, the Ebiten replace, go 1.26.0 and no
// toolchain line; the build then reads the copy through -modfile and never
// touches the checkout's own module files.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/mod/modfile"
)

// buildGoVersion is the go directive the per-version go.mod carries. It is
// written as a plain version rather than inherited from the checkout so that
// one comparison does not change meaning when the checkout's go directive
// moves; Ebiten's own releases decide what they need.
const buildGoVersion = "1.26.0"

// versionModFile writes dir/go.mod (and dir/go.sum) for one target and returns
// the go.mod path to pass to -modfile.
//
// goMod and goSum are the checkout's own files, read-only here. The go.sum
// needs no edit for the Ebiten replace: a replacement points at a module in
// the cache, so the go command never checks a sum for the replaced version.
//
// The replace's LEFT side is the module path go.mod requires — glimmer
// requires github.com/hajimehoshi/ebiten/v2 — never the fork's own path: a
// replace of a path that is not a known dependency is silently ignored, so
// comparing the fork's versions would compare the checkout's own Ebiten
// against itself and report "no difference" for every pair.
func versionModFile(dir string, goMod, goSum []byte, root string, t target) (string, error) {
	f, err := modfile.Parse("go.mod", goMod, nil)
	if err != nil {
		return "", fmt.Errorf("parse the checkout's go.mod: %w", err)
	}
	// A relative replace is relative to the go.mod that holds it; the copy
	// lives elsewhere, so every local path is made absolute first.
	for _, r := range f.Replace {
		if r.New.Version != "" || modfile.IsDirectoryPath(r.New.Path) == false {
			continue
		}
		if filepath.IsAbs(r.New.Path) {
			continue
		}
		r.New.Path = filepath.Join(root, r.New.Path)
	}
	if err := f.AddGoStmt(buildGoVersion); err != nil {
		return "", fmt.Errorf("set go %s: %w", buildGoVersion, err)
	}
	f.DropToolchainStmt()
	if err := f.AddReplace(t.LeftPath(), "", t.Path, t.Version); err != nil {
		return "", fmt.Errorf("replace %s with %s: %w", t.LeftPath(), t, err)
	}
	f.Cleanup()
	f.SortBlocks()
	data, err := f.Format()
	if err != nil {
		return "", fmt.Errorf("format go.mod: %w", err)
	}
	modPath := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(modPath, data, 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "go.sum"), goSum, 0o644); err != nil {
		return "", err
	}
	return modPath, nil
}

// buildGPUParity builds cmd/gpu-parity against t into dir/gpu-parity and
// returns its path. The build runs `-modfile` (the copy) and `-mod=mod` (the
// go command may update the copy's requirements to fit the version).
func buildGPUParity(root, dir string, t target) (string, error) {
	goMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	goSum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	modPath, err := versionModFile(dir, goMod, goSum, root, t)
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "gpu-parity")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-modfile", modPath, "-mod=mod", "-o", bin, "./cmd/gpu-parity")
	cmd.Dir = root
	cmd.Env = os.Environ()
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build for %s: %w\n%s", t, err, tail(string(out), 40))
	}
	return bin, nil
}

// tail keeps the last n lines of s: a build's first lines are the command's
// echo, its last lines are the errors.
func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
