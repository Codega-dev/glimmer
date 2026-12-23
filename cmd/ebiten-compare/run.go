// run.go drives the whole comparison: build gpu-parity once per version, run
// each build's -dump in one window at a time, compare every later version's
// dump with the first one's, and write the report.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// run builds and dumps every target under a temporary working directory,
// writes the report and the side-by-side PNGs into outDir, and returns an
// error only for a failure that stops the comparison (a build or a dump that
// did not run). Differences between versions are the report's content, not an
// error: this command exists to show them.
func run(root string, mods []target, outDir string, keep bool) error {
	work, err := os.MkdirTemp("", "ebiten-compare-")
	if err != nil {
		return err
	}
	if keep {
		fmt.Printf("ebiten-compare: keeping %s\n", work)
	} else {
		defer os.RemoveAll(work)
	}

	// One version at a time, and one window at a time inside it: the dumps
	// run sequentially (the plan's rule), and a version's dump finishes
	// before the next version is built.
	dumps := make([]string, len(mods))
	for i, t := range mods {
		dir := filepath.Join(work, fmt.Sprintf("v%d", i))
		fmt.Printf("ebiten-compare: %s: building gpu-parity\n", t)
		bin, err := buildGPUParity(root, dir, t)
		if err != nil {
			return err
		}
		dumpDir := filepath.Join(dir, "dump")
		fmt.Printf("ebiten-compare: %s: dumping scenes\n", t)
		if err := runDump(bin, dumpDir); err != nil {
			return err
		}
		dumps[i] = dumpDir
	}

	base := dumps[0]
	var report strings.Builder
	fmt.Fprintf(&report, "# ebiten-compare\n\nbaseline: %s\n\n", mods[0])
	for _, t := range mods[1:] {
		fmt.Fprintf(&report, "compared: %s\n", t)
	}
	report.WriteString("\n")
	var differing int
	for i := 1; i < len(mods); i++ {
		section, changed, err := compareDumps(base, dumps[i], mods[0], mods[i], outDir)
		if err != nil {
			return err
		}
		differing += changed
		fmt.Fprintf(&report, "## %s\n\n", mods[i])
		report.WriteString(section)
	}

	reportPath := filepath.Join(outDir, "report.md")
	if err := os.WriteFile(reportPath, []byte(report.String()), 0o644); err != nil {
		return err
	}
	if differing > 0 {
		fmt.Printf("ebiten-compare: %d differing scene(s) across %d version(s); report %s\n", differing, len(mods), reportPath)
	} else {
		fmt.Printf("ebiten-compare: no difference across %d version(s); report %s\n", len(mods), reportPath)
	}
	return nil
}

// runDump runs one gpu-parity build with -dump dir. It inherits the
// environment, which is where DISPLAY comes from: the dump opens a window.
func runDump(bin, dir string) error {
	cmd := exec.Command(bin, "-dump", dir)
	cmd.Env = os.Environ()
	cmd.Stdout = os.Stderr // the progress lines are not part of the report
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("gpu-parity -dump %s: %w", dir, err)
	}
	return nil
}
