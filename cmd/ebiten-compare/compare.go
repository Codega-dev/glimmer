// compare.go compares two dump directories: the per-scene pictures (GPU and
// CPU) and metrics.json. It reports numbers for every scene and writes a
// side-by-side PNG only for a scene that differs, so a report on two equal
// versions is empty and costs no disk.
package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/imagediff"
)

// diffTolerance is what counts as a differing pixel. The two versions are the
// same code drawn by the same driver, so a difference is a real one; the
// slop only absorbs the last-bit rounding a GPU's blend leaves between runs
// of the same shader.
var diffTolerance = imagediff.Tolerance{ChannelDelta: 1}

// sceneDiff is one scene's comparison result.
type sceneDiff struct {
	// Backend is "gpu" or "cpu": the picture the difference is in.
	Backend string
	Name    string
	// ChangedPixels and TotalPixels count pixels past the tolerance.
	ChangedPixels int
	TotalPixels   int
	// MaxChannelDelta is the worst single-channel difference (0-255).
	MaxChannelDelta int
	// Note explains a scene that could not be compared (a missing or
	// size-mismatched picture).
	Note string
	// SideBySide is the written (first, second, difference) PNG, "" when the
	// scene did not differ.
	SideBySide string
}

// Differing reports whether the scene differs, a size mismatch and a missing
// picture counting as a difference.
func (d sceneDiff) Differing() bool {
	return d.Note != "" || d.ChangedPixels > 0
}

// String renders one report line.
func (d sceneDiff) String() string {
	if d.Note != "" {
		return fmt.Sprintf("%s/%s: %s", d.Backend, d.Name, d.Note)
	}
	if d.ChangedPixels == 0 {
		return fmt.Sprintf("%s/%s: identical (%d px, worst channel delta 0)", d.Backend, d.Name, d.TotalPixels)
	}
	return fmt.Sprintf("%s/%s: %d/%d px differ, worst channel delta %d -> %s",
		d.Backend, d.Name, d.ChangedPixels, d.TotalPixels, d.MaxChannelDelta, d.SideBySide)
}

// metricDiff is one metrics.json field that differs between versions.
type metricDiff struct {
	Field     string
	Base      string
	Candidate string
}

func (d metricDiff) String() string {
	return fmt.Sprintf("%s: %s -> %s", d.Field, d.Base, d.Candidate)
}

// compareDumps compares the candidate dump against the baseline and writes
// the side-by-side PNGs into outDir. It returns the report section (scenes
// and metrics that differ) and how many scenes differed.
func compareDumps(base, candidate string, baseMod, candMod target, outDir string) (string, int, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "baseline %s, candidate %s\n\n", baseMod, candMod)

	diffs, err := comparePictures(base, candidate, outDir)
	if err != nil {
		return "", 0, err
	}
	changed := 0
	for _, d := range diffs {
		if d.Differing() {
			changed++
			fmt.Fprintln(&b, d)
		}
	}
	if changed == 0 {
		fmt.Fprintf(&b, "no scene differs (%d scenes, gpu and cpu)\n", len(diffs)/2)
	}
	b.WriteString("\n")

	md, err := compareMetrics(filepath.Join(base, "metrics.json"), filepath.Join(candidate, "metrics.json"))
	if err != nil {
		return "", 0, err
	}
	if len(md) == 0 {
		fmt.Fprintln(&b, "metrics.json: identical")
	} else {
		for _, d := range md {
			fmt.Fprintln(&b, "metrics", d)
		}
	}
	b.WriteString("\n")
	return b.String(), changed, nil
}

// backendDirs are the picture subdirectories of a dump, in report order.
var backendDirs = []string{"gpu", "cpu"}

// comparePictures compares every scene picture in both dump directories. A
// scene present in one and not the other is reported, and so is a size change:
// a widget whose geometry moved is a difference even though no pixel of the
// common area would be.
func comparePictures(base, candidate, outDir string) ([]sceneDiff, error) {
	var out []sceneDiff
	for _, backend := range backendDirs {
		names, err := pictureNames(filepath.Join(base, backend), filepath.Join(candidate, backend))
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			d := sceneDiff{Backend: backend, Name: name}
			a, aerr := imagediff.LoadPNG(filepath.Join(base, backend, name+".png"))
			c, cerr := imagediff.LoadPNG(filepath.Join(candidate, backend, name+".png"))
			switch {
			case aerr != nil && cerr != nil:
				d.Note = "missing in both dumps"
			case aerr != nil:
				d.Note = "missing from the baseline"
			case cerr != nil:
				d.Note = "missing from the candidate"
			default:
				rep := imagediff.Compare(c, a, diffTolerance)
				d.ChangedPixels = rep.ChangedPixels
				d.TotalPixels = rep.TotalPixels
				d.MaxChannelDelta = rep.MaxChannelDelta
				if rep.SizeMismatch {
					d.Note = fmt.Sprintf("size %dx%d -> %dx%d", rep.GoldenW, rep.GoldenH, rep.ActualW, rep.ActualH)
					break
				}
				if rep.ChangedPixels > 0 {
					path := filepath.Join(outDir, fmt.Sprintf("%s-%s.png", backend, name))
					if err := writeSideBySide(path, a, c); err != nil {
						return nil, err
					}
					d.SideBySide = path
				}
			}
			out = append(out, d)
		}
	}
	return out, nil
}

// pictureNames returns the union of the scene PNGs in two directories, sorted,
// so both dumps' scenes and a scene only one side has are all reported.
func pictureNames(a, b string) ([]string, error) {
	seen := map[string]bool{}
	for _, dir := range []string{a, b} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".png") {
				seen[strings.TrimSuffix(e.Name(), ".png")] = true
			}
		}
	}
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, nil
}

// sideGap is the gap between the three panels of a side-by-side PNG, filled
// with backdrop so the panels read as separate pictures.
const sideGap = 4

// backdrop is the gap and margin colour: the theme's page grey, the same
// SurfaceDim a scene is staged on, so a transparent corner of a picture reads
// as page rather than as black.
var backdrop = color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff}

// writeSideBySide writes first, second and the difference image left to right,
// labelled by position rather than by text: the first panel is the baseline,
// the middle the candidate, the right the magenta-highlighted difference
// imagediff already renders. On a size mismatch the panels are aligned at
// their top-left corner and the canvas is the larger size, so the extra rows or
// columns of one version are visible rather than cropped.
func writeSideBySide(path string, first, second *image.RGBA) error {
	diff := imagediff.Compare(second, first, diffTolerance).Diff
	if diff == nil {
		diff = image.NewRGBA(image.Rect(0, 0, 0, 0))
	}
	panels := []image.Image{first, second, diff}
	w, h := 0, 0
	for _, p := range panels {
		b := p.Bounds()
		w += b.Dx() + sideGap
		if b.Dy() > h {
			h = b.Dy()
		}
	}
	w -= sideGap
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), image.NewUniform(backdrop), image.Point{}, draw.Src)
	x := 0
	for _, p := range panels {
		b := p.Bounds()
		draw.Draw(out, image.Rect(x, 0, x+b.Dx(), b.Dy()), p, b.Min, draw.Src)
		x += b.Dx() + sideGap
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, out); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	return f.Close()
}

// compareMetrics decodes both metrics.json files and reports, field by field,
// what differs: the Ebiten version, the graphics library, every text style's
// advances and line height, and the texture memory. A missing file is reported
// as a difference of the whole file rather than an error, so a dump that wrote
// no metrics still produces a comparison.
func compareMetrics(basePath, candPath string) ([]metricDiff, error) {
	base, err := loadMetrics(basePath)
	if err != nil {
		return nil, err
	}
	cand, err := loadMetrics(candPath)
	if err != nil {
		return nil, err
	}
	return diffMetrics(base, cand), nil
}

// loadMetrics reads one dump's metrics.json.
func loadMetrics(path string) (*dumpMetrics, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil // reported as a whole-file difference, not an error
	}
	var m dumpMetrics
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &m, nil
}

// dumpMetrics mirrors cmd/gpu-parity's DIR/metrics.json. It is a copy rather
// than a shared type on purpose: cmd/gpu-parity is a main package, nothing can
// import it, and the JSON field names are the contract between the two.
type dumpMetrics struct {
	Ebiten struct {
		Path    string `json:"path"`
		Version string `json:"version"`
		Replace string `json:"replace"`
	} `json:"ebiten"`
	GraphicsLibrary string `json:"graphicsLibrary"`
	TextStyles      []struct {
		Variant    int            `json:"variant"`
		Name       string         `json:"name"`
		Advance    map[string]int `json:"advance"`
		LineHeight int            `json:"lineHeight"`
		Ascent     int            `json:"ascent"`
	} `json:"textStyles"`
	TextureMemory struct {
		Bytes int64   `json:"bytes"`
		MiB   float64 `json:"mib"`
	} `json:"textureMemory"`
}

// diffMetrics returns one entry per differing metric, in a fixed order.
func diffMetrics(base, cand *dumpMetrics) []metricDiff {
	if base == nil || cand == nil {
		switch {
		case base == nil && cand == nil:
			return []metricDiff{{Field: "metrics.json", Base: "missing", Candidate: "missing"}}
		case base == nil:
			return []metricDiff{{Field: "metrics.json", Base: "missing", Candidate: "present"}}
		default:
			return []metricDiff{{Field: "metrics.json", Base: "present", Candidate: "missing"}}
		}
	}
	var out []metricDiff
	add := func(field, b, c string) {
		if b != c {
			out = append(out, metricDiff{Field: field, Base: b, Candidate: c})
		}
	}
	add("ebiten.version", base.Ebiten.Version, cand.Ebiten.Version)
	add("ebiten.replace", base.Ebiten.Replace, cand.Ebiten.Replace)
	add("graphicsLibrary", base.GraphicsLibrary, cand.GraphicsLibrary)
	add("textureMemory.bytes", fmt.Sprint(base.TextureMemory.Bytes), fmt.Sprint(cand.TextureMemory.Bytes))
	byVariant := map[int]int{}
	for i, s := range cand.TextStyles {
		byVariant[s.Variant] = i
	}
	for _, s := range base.TextStyles {
		field := fmt.Sprintf("textStyles[%s]", s.Name)
		j, ok := byVariant[s.Variant]
		if !ok {
			add(field, "present", "missing")
			continue
		}
		c := cand.TextStyles[j]
		add(field+".lineHeight", fmt.Sprint(s.LineHeight), fmt.Sprint(c.LineHeight))
		add(field+".ascent", fmt.Sprint(s.Ascent), fmt.Sprint(c.Ascent))
		// The advances' keys are the measured strings; the union covers a
		// string one version measured and the other did not.
		keys := map[string]bool{}
		for k := range s.Advance {
			keys[k] = true
		}
		for k := range c.Advance {
			keys[k] = true
		}
		names := make([]string, 0, len(keys))
		for k := range keys {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			bv, bok := s.Advance[k]
			cv, cok := c.Advance[k]
			switch {
			case !bok:
				add(field+".advance."+k, "missing", fmt.Sprint(cv))
			case !cok:
				add(field+".advance."+k, fmt.Sprint(bv), "missing")
			default:
				add(field+".advance."+k, fmt.Sprint(bv), fmt.Sprint(cv))
			}
		}
	}
	for _, s := range cand.TextStyles {
		found := false
		for _, b := range base.TextStyles {
			if b.Variant == s.Variant {
				found = true
				break
			}
		}
		if !found {
			add(fmt.Sprintf("textStyles[%s]", s.Name), "missing", "present")
		}
	}
	return out
}
