// fetch-icons downloads the curated Material Symbols subset into
// icons/material/assets and writes the pre-rasterized PNG masks into
// icons/material/assets_png. Re-run whenever you want to refresh the set
// or extend the curated list.
//
//	go run ./cmd/fetch-icons
//
// SVGs are pulled from the @material-symbols/svg-400@0.49.0 jsDelivr mirror
// at the "outlined" weight. A name listed in filledForms is a symbol's filled
// form instead, which the mirror publishes beside the outlined one. Files
// that already exist are skipped so you can re-run after adding to
// curatedNames without re-downloading the whole set. PNG masks are written only for curated names that lack one:
// existing masks are never rewritten, so re-runs leave them byte-identical.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/cmd/fetch-icons/iconnames"
	"github.com/ricochet2200/glimmer/icons"

	// Link the svg leaf so the PNG step rasterizes with the same
	// rasterizer the widgets use at draw time.
	_ "github.com/ricochet2200/glimmer/icons/svg"
)

// mirrorVersion pins the @material-symbols/svg-400 jsDelivr mirror. The
// "latest" tag renames and removes symbols over time (expand_more and
// image_not_supported no longer exist upstream), so an unpinned URL would
// fail on old names and could silently restyle others; a pinned version
// keeps re-runs byte-identical. Bumping this version is a deliberate change
// that must re-check every committed name against the new file list.
const mirrorVersion = "0.49.0"

const urlTemplate = "https://cdn.jsdelivr.net/npm/@material-symbols/svg-400@" + mirrorVersion + "/outlined/%s.svg"

// maxIconBytes is the largest response body fetch accepts for one SVG. A
// real Material Symbols SVG is under 2 KiB, so anything larger is either a
// wrong URL or a substituted response.
const maxIconBytes = 1 << 20 // 1 MiB

// manifestPath is where the pinned mirror's per-icon SHA-256 hashes live.
const manifestPath = "cmd/fetch-icons/icons.sha256"

// The curated list and mirrored name tables live in the importable
// iconnames package so the drift test can regenerate the constants table
// without running the fetcher. These aliases keep main and its tests terse.
var (
	curatedNames = iconnames.CuratedNames
	filledForms  = iconnames.FilledForms
	legacyNames  = iconnames.LegacyNames
)

// remoteFile is the mirror's file stem for a curated name.
func remoteFile(name string) string {
	if symbol, ok := filledForms[name]; ok {
		return symbol + "-fill"
	}
	if symbol, ok := legacyNames[name]; ok {
		return symbol
	}
	return name
}

func main() {
	dest := flag.String("dest", "icons/material/assets", "destination directory for SVGs")
	pngDest := flag.String("pngdest", "icons/material/assets_png", "destination directory for pre-rasterized PNG masks")
	constsOut := flag.String("consts", "icons/material/names_gen.go", "output path for the typed-constants file")
	force := flag.Bool("force", false, "redownload even if the destination file already exists")
	manifestFile := flag.String("manifest", manifestPath, "SHA-256 manifest file for the pinned mirror")
	updateManifest := flag.Bool("update-manifest", false, "record hashes for icons missing from the manifest")
	flag.Parse()

	want, err := loadManifest(*manifestFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "manifest:", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(*dest, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "mkdir:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(*pngDest, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "mkdir png:", err)
		os.Exit(1)
	}

	names := append([]string(nil), curatedNames...)
	sort.Strings(names)

	client := &http.Client{Timeout: 30 * time.Second}
	var failures []string
	for _, name := range names {
		path := filepath.Join(*dest, name+".svg")
		if !*force {
			if _, err := os.Stat(path); err == nil {
				fmt.Println("skip", name)
				continue
			}
		}
		url := fmt.Sprintf(urlTemplate, remoteFile(name))
		if err := fetchIcon(client, url, name, path, want, *updateManifest); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			failures = append(failures, name)
			continue
		}
		fmt.Println("get ", name)
	}
	if *updateManifest {
		if err := writeManifest(*manifestFile, want); err != nil {
			fmt.Fprintln(os.Stderr, "manifest:", err)
			os.Exit(1)
		}
	}
	if len(failures) > 0 {
		fmt.Fprintf(os.Stderr, "\n%d icons failed:\n", len(failures))
		for _, n := range failures {
			fmt.Fprintln(os.Stderr, "  ", n)
		}
		os.Exit(1)
	}
	if err := writeConsts(*constsOut, names); err != nil {
		fmt.Fprintln(os.Stderr, "consts:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", *constsOut)
	if err := writeMissingMasks(names, *dest, *pngDest); err != nil {
		fmt.Fprintln(os.Stderr, "masks:", err)
		os.Exit(1)
	}
}

// writeConsts emits names_gen.go with one untyped string constant per
// curated icon. The rendering lives in iconnames so the drift test can call
// it without touching the network.
func writeConsts(path string, names []string) error {
	formatted, err := iconnames.RenderConsts(names)
	if err != nil {
		return err
	}
	return os.WriteFile(path, formatted, 0o644)
}

// maskSize is the PNG mask edge in pixels. It matches the committed
// assets_png files (96x96 RGBA, white with alpha); Get scales the mask
// down to the requested size, so one large mask serves every size.
const maskSize = 96

// writeMissingMasks rasterizes the SVG of every curated name that lacks a
// pre-rasterized PNG mask and writes it to pngDir. Names that already have
// a mask are never rewritten, so re-runs leave them byte-identical.
// Rasterization goes through the icons/svg leaf — the same rasterizer the
// widgets use at draw time — so the mask matches what a linked leaf would
// draw; the committed files are 96x96 white-with-alpha (RGB == A).
func writeMissingMasks(names []string, svgDir, pngDir string) error {
	set := icons.NewSet("fetch-icons")
	var failures []string
	for _, name := range names {
		path := filepath.Join(pngDir, name+".png")
		if _, err := os.Stat(path); err == nil {
			continue
		}
		svg, err := os.ReadFile(filepath.Join(svgDir, name+".svg"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "mask %s: %v\n", name, err)
			failures = append(failures, name)
			continue
		}
		if err := set.Register(name, svg); err != nil {
			fmt.Fprintf(os.Stderr, "mask %s: %v\n", name, err)
			failures = append(failures, name)
			continue
		}
		img := set.Get(name, maskSize)
		if img == nil {
			fmt.Fprintf(os.Stderr, "mask %s: rasterization returned nil\n", name)
			failures = append(failures, name)
			continue
		}
		if b := img.Bounds(); b.Dx() != maskSize || b.Dy() != maskSize {
			fmt.Fprintf(os.Stderr, "mask %s: got %dx%d, want %dx%d\n", name, b.Dx(), b.Dy(), maskSize, maskSize)
			failures = append(failures, name)
			continue
		}
		f, err := os.Create(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mask %s: %v\n", name, err)
			failures = append(failures, name)
			continue
		}
		err = png.Encode(f, img)
		cerr := f.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "mask %s: %v\n", name, err)
			failures = append(failures, name)
			continue
		}
		if cerr != nil {
			fmt.Fprintf(os.Stderr, "mask %s: %v\n", name, cerr)
			failures = append(failures, name)
			continue
		}
		fmt.Println("mask", name)
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d masks failed: %s", len(failures), strings.Join(failures, ", "))
	}
	return nil
}

// camelCase turns a snake_case icon name into its exported constant
// identifier; see iconnames.CamelCase.
func camelCase(s string) string { return iconnames.CamelCase(s) }

func fetch(c *http.Client, url string) ([]byte, error) {
	resp, err := c.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxIconBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxIconBytes {
		return nil, fmt.Errorf("response body exceeds %d bytes", maxIconBytes)
	}
	if !hasSVGRoot(body) {
		return nil, fmt.Errorf("response body has no <svg root element")
	}
	return body, nil
}

// sha256Hex returns the lowercase hex SHA-256 of b.
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// manifest maps a curated icon name to the lowercase hex SHA-256 of its
// committed SVG for the pinned mirrorVersion.
type manifest map[string]string

// loadManifest reads a manifest of "SHA-256 name" lines. A missing file is
// an empty manifest so a fresh checkout reports its entries as missing
// rather than failing before the download loop.
func loadManifest(path string) (manifest, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return manifest{}, nil
	}
	if err != nil {
		return nil, err
	}
	m := manifest{}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("%s:%d: want \"SHA-256 name\", got %q", path, i+1, line)
		}
		sum, name := strings.ToLower(fields[0]), fields[1]
		if len(sum) != sha256.Size*2 {
			return nil, fmt.Errorf("%s:%d: invalid SHA-256 %q", path, i+1, fields[0])
		}
		if _, dup := m[name]; dup {
			return nil, fmt.Errorf("%s:%d: duplicate entry for %q", path, i+1, name)
		}
		m[name] = sum
	}
	return m, nil
}

// writeManifest writes m sorted by icon name, one "SHA-256 name" line each.
func writeManifest(path string, m manifest) error {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	for _, name := range names {
		fmt.Fprintf(&buf, "%s  %s\n", m[name], name)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// fetchIcon downloads one icon, verifies it against m and writes it to path.
// A hash mismatch always fails without writing. An entry missing from m
// fails without writing unless update is set, in which case the downloaded
// hash is recorded in m. Nothing is written when the download or check fails.
func fetchIcon(c *http.Client, url, name, path string, m manifest, update bool) error {
	body, err := fetch(c, url)
	if err != nil {
		return err
	}
	sum := sha256Hex(body)
	want, ok := m[name]
	if !ok {
		if !update {
			return fmt.Errorf("missing manifest entry for %s; pass -update-manifest to record it", name)
		}
	} else if want != sum {
		return fmt.Errorf("sha256 mismatch for %s: manifest %s, downloaded %s", name, want, sum)
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	if !ok {
		m[name] = sum
	}
	return nil
}

// hasSVGRoot reports whether body's root element is <svg, allowing a BOM,
// leading whitespace, an XML declaration, comments or a DOCTYPE before it.
func hasSVGRoot(body []byte) bool {
	b := bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))
	for {
		b = bytes.TrimSpace(b)
		switch {
		case bytes.HasPrefix(b, []byte("<?xml")):
			end := bytes.Index(b, []byte("?>"))
			if end < 0 {
				return false
			}
			b = b[end+2:]
		case bytes.HasPrefix(b, []byte("<!--")):
			end := bytes.Index(b, []byte("-->"))
			if end < 0 {
				return false
			}
			b = b[end+3:]
		case bytes.HasPrefix(b, []byte("<!DOCTYPE")):
			end := bytes.IndexByte(b, '>')
			if end < 0 {
				return false
			}
			b = b[end+1:]
		default:
			if !bytes.HasPrefix(b, []byte("<svg")) {
				return false
			}
			rest := b[len("<svg"):]
			if len(rest) == 0 {
				return false
			}
			switch rest[0] {
			case ' ', '\t', '\n', '\r', '>', '/':
				return true
			}
			return false
		}
	}
}
