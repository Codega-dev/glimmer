package shots

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
)

// ManifestName is the manifest file inside the widgets root.
const ManifestName = "shots.manifest"

// Manifest maps each screenshot path (relative to the widgets root) to the
// hash of its catalog inputs.
type Manifest map[string]string

// InputHash hashes the inputs that determine one screenshot: widget name,
// variant, combo identity and value, theme and the render-settings version.
func InputHash(p Page, c Combo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "widget=%s\n", p.Widget.Name)
	fmt.Fprintf(&b, "variant=%s\n", p.Variant)
	fmt.Fprintf(&b, "combo=%s\n", c.Name)
	fmt.Fprintf(&b, "field=%s\n", c.Field)
	fmt.Fprintf(&b, "value=%v\n", c.Value)
	fmt.Fprintf(&b, "state=%s\n", c.State.String())
	fmt.Fprintf(&b, "theme=%s\n", ThemeName)
	fmt.Fprintf(&b, "settings=%s\n", RenderSettingsVersion)
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// LoadManifest reads a manifest of "hash  path" lines.
func LoadManifest(path string) (Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	m := Manifest{}
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Fields(text)
		if len(fields) != 2 {
			return nil, fmt.Errorf("%s:%d: want \"hash  path\", got %q", path, line, text)
		}
		sum, rel := strings.ToLower(fields[0]), fields[1]
		if len(sum) != sha256.Size*2 {
			return nil, fmt.Errorf("%s:%d: invalid hash %q", path, line, fields[0])
		}
		if seen[rel] {
			return nil, fmt.Errorf("%s:%d: duplicate entry for %q", path, line, rel)
		}
		seen[rel] = true
		m[rel] = sum
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return m, nil
}

// WriteManifest writes m sorted by screenshot path, one "hash  path" line each.
func WriteManifest(path string, m Manifest) error {
	paths := make([]string, 0, len(m))
	for rel := range m {
		paths = append(paths, rel)
	}
	sort.Strings(paths)
	var b strings.Builder
	for _, rel := range paths {
		fmt.Fprintf(&b, "%s  %s\n", m[rel], rel)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// ManifestForPages hashes every successfully rendered screenshot in pages.
func ManifestForPages(pages []Page) Manifest {
	m := Manifest{}
	for _, p := range pages {
		for _, r := range p.Results {
			if r.Err != "" {
				continue
			}
			m[p.ShotPath(r.Combo)] = InputHash(p, r.Combo)
		}
	}
	return m
}

// Problem is one stale screenshot finding from Check. Kind is "missing",
// "orphaned", "changed" or "blank".
type Problem struct {
	Path   string
	Kind   string
	Detail string
}

type expectedShot struct {
	hash  string
	state bool // interaction-state shots can be dropped when identical to base
}

func expectedScreens() map[string]expectedShot {
	out := map[string]expectedShot{}
	for _, p := range BuildPages("") {
		for _, c := range p.Combos {
			out[p.ShotPath(c)] = expectedShot{
				hash:  InputHash(p, c),
				state: c.State != catalog.ShotNormal,
			}
		}
	}
	return out
}

// Check compares outDir's shots.manifest and committed screenshots against
// the catalog plan. It reports screenshots missing from the manifest or disk,
// orphaned (no catalog variant/combo any more), or whose catalog inputs
// changed since the manifest was written. It does not render and cannot detect
// a widget drawing-code change; bump RenderSettingsVersion for deliberate
// setting changes and regenerate for visual changes.
func Check(outDir string) ([]Problem, error) {
	restore := PinEnvironment()
	defer restore()

	expected := expectedScreens()
	manifest, err := LoadManifest(filepath.Join(outDir, ManifestName))
	if err != nil {
		return nil, err
	}

	onDisk := map[string]bool{}
	err = filepath.WalkDir(outDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".png") {
			return nil
		}
		rel, err := filepath.Rel(outDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if strings.Contains(rel, ".assets/") {
			onDisk[rel] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	var problems []Problem
	add := func(path, kind, detail string) {
		key := path + "\x00" + kind
		if seen[key] {
			return
		}
		seen[key] = true
		problems = append(problems, Problem{Path: path, Kind: kind, Detail: detail})
	}

	expectedPaths := make([]string, 0, len(expected))
	for path := range expected {
		expectedPaths = append(expectedPaths, path)
	}
	sort.Strings(expectedPaths)
	for _, path := range expectedPaths {
		e := expected[path]
		got, inManifest := manifest[path]
		onFile := onDisk[path]
		if !inManifest && !onFile && e.state {
			// An interaction-state combo that rendered byte-identical to base
			// is intentionally omitted by the renderer, so it has no entry.
			continue
		}
		switch {
		case !inManifest && !onFile:
			add(path, "missing", "not in shots.manifest and file absent")
		case !inManifest:
			add(path, "missing", "not in shots.manifest")
		case !onFile:
			add(path, "missing", "file absent")
		case got != e.hash:
			add(path, "changed", fmt.Sprintf("catalog inputs changed: manifest %s, catalog %s", shortHash(got), shortHash(e.hash)))
		}
	}

	manifestPaths := make([]string, 0, len(manifest))
	for path := range manifest {
		manifestPaths = append(manifestPaths, path)
	}
	sort.Strings(manifestPaths)
	for _, path := range manifestPaths {
		if _, ok := expected[path]; !ok {
			add(path, "orphaned", "no catalog variant/combo")
		}
	}

	diskPaths := make([]string, 0, len(onDisk))
	for path := range onDisk {
		diskPaths = append(diskPaths, path)
	}
	sort.Strings(diskPaths)
	for _, path := range diskPaths {
		if _, ok := expected[path]; !ok {
			add(path, "orphaned", "no catalog variant/combo")
		}
	}

	problems = append(problems, checkBlankBases(outDir)...)

	sort.Slice(problems, func(i, j int) bool {
		if problems[i].Path != problems[j].Path {
			return problems[i].Path < problems[j].Path
		}
		return problems[i].Kind < problems[j].Kind
	})
	return problems, nil
}

func shortHash(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

// Prune removes screenshots under outDir that the current catalog no longer
// produces: whole .assets directories for pages not in pages, and files in a
// current page's .assets directory that are not in that page's successful
// results. It touches only PNG screenshots inside .assets directories.
func Prune(outDir string, pages []Page) error {
	currentDirs := map[string]bool{}
	keep := map[string]bool{}
	for _, p := range pages {
		dir := p.AssetDir()
		currentDirs[dir] = true
		for _, r := range p.Results {
			if r.Err == "" {
				keep[p.ShotPath(r.Combo)] = true
			}
		}
	}

	var pruneErr error
	err := filepath.WalkDir(outDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() || !strings.HasSuffix(d.Name(), ".assets") {
			return nil
		}
		rel, err := filepath.Rel(outDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !currentDirs[rel] {
			if err := os.RemoveAll(path); err != nil && pruneErr == nil {
				pruneErr = err
			}
			return filepath.SkipDir
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".png") {
				continue
			}
			shotRel := rel + "/" + e.Name()
			if !keep[shotRel] {
				if err := os.Remove(filepath.Join(path, e.Name())); err != nil && pruneErr == nil {
					pruneErr = err
				}
			}
		}
		return nil
	})
	if pruneErr != nil {
		return pruneErr
	}
	return err
}
