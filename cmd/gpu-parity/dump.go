// dump.go is the -dump mode: instead of only asserting the hand-made parity
// scenes, it draws them and every registered widget scene on both backends,
// reads the GPU's pixels back, and writes the pictures as PNGs plus a
// metrics.json of the text measurements and the texture memory. Two Ebiten
// versions then produce comparable directories, and cmd/ebiten-compare diffs
// them. Nothing here is a gate: a dump reports, it does not judge.
package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
	_ "github.com/ricochet2200/glimmer/scenes/all"
	"github.com/ricochet2200/glimmer/theme"
)

// dumpPin is the instant every scene in a dump draws at. It is the scene
// sweep's pinned clock (scenes/render.go pins the same time): a widget that
// reads clock.Now() would otherwise bake today's date into its picture, and
// two dumps of the same version would differ. Keep it in step with
// scenes.pinnedNow; a drift only costs the CPU dump's byte-identity with the
// committed shots, not its determinism.
var dumpPin = time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)

// dumpStrings are the strings every theme text style is measured at, one per
// script the framework has to shape differently: Latin, an accent (a combining
// form the face may compose), CJK (fallback faces), an emoji (a colour/bitmap
// fallback) and a tab (the tab expansion the paint path applies).
var dumpStrings = []struct{ name, text string }{
	{"latin", "Hamburgefonstiv"},
	{"accent", "Café crème"},
	{"cjk", "日本語のテキスト"},
	{"emoji", "🎉"},
	{"tab", "a\tb"},
}

// dumpScene is one picture a dump writes: a name, the canvas it is drawn at,
// and a painter that fills a surface of that size. A painter that builds
// widgets must build fresh ones on every call: a widget drawn on one backend
// caches backend-bound layers and cannot then be drawn on the other (see
// Scene B in main.go).
type dumpScene struct {
	name  string
	w, h  int
	paint func(canvas.Surface)
}

// dumpMetrics is DIR/metrics.json: what a dump measured besides pixels. Its
// shape is the contract with cmd/ebiten-compare, which decodes it field by
// field; add a field rather than renaming one.
type dumpMetrics struct {
	// Ebiten is the Ebiten the binary was built with, from
	// debug.ReadBuildInfo.
	Ebiten dumpModule `json:"ebiten"`
	// GraphicsLibrary is ebiten's graphics backend, from ReadDebugInfo.
	GraphicsLibrary string `json:"graphicsLibrary"`
	// TextStyles is one entry per theme UITextStyleVariant, in the order
	// theme.UITextStyleVariants lists them.
	TextStyles []dumpTextStyle `json:"textStyles"`
	// TextureMemory is ebiten's total GPU image memory after the sweep.
	TextureMemory dumpTextureMemory `json:"textureMemory"`
}

// dumpModule names a module and the version it was replaced with.
type dumpModule struct {
	Path    string `json:"path"`
	Version string `json:"version"`
	Replace string `json:"replace,omitempty"`
}

// dumpTextStyle is one theme text style's measurements.
type dumpTextStyle struct {
	// Variant is the UITextStyleVariant's numeric value and Name its
	// display name, so a reader can tell which style moved.
	Variant int    `json:"variant"`
	Name    string `json:"name"`
	// Advance is the pixel advance of each dumpStrings entry, keyed by its
	// name.
	Advance map[string]int `json:"advance"`
	// LineHeight and Ascent are render.RichTextMetrics of the style.
	LineHeight int `json:"lineHeight"`
	Ascent     int `json:"ascent"`
}

// dumpTextureMemory is the GPU image memory reading, in bytes (MiB is the
// same number made readable, not a different measurement).
type dumpTextureMemory struct {
	Bytes int64   `json:"bytes"`
	MiB   float64 `json:"mib"`
}

// ebitenModulePath is the module whose version a dump records.
const ebitenModulePath = "github.com/hajimehoshi/ebiten/v2"

// dumpParityScenes returns the harness's own picture scenes. The texture
// budget scenario is not one: it measures memory rather than drawing a
// picture, and its number is the texture memory in metrics.json.
func dumpParityScenes() []dumpScene {
	return []dumpScene{
		{name: "parity-primitives", w: 120, h: 80, paint: paintFrameScene},
		{name: "parity-tree", w: 260, h: 240, paint: paintTreeDumpScene},
		{name: "parity-concave", w: 180, h: 90, paint: paintConcaveScene},
		{name: "parity-large-rounded", w: 640, h: 400, paint: paintLargeRoundedScene},
		{name: "parity-dashed", w: 200, h: 120, paint: paintDashedScene},
		{name: "parity-halo", w: 200, h: 80, paint: paintHaloScene},
		{name: "parity-clipped-image", w: 64, h: 64, paint: paintClippedImageDumpScene},
		{name: "parity-dots", w: 260, h: 120, paint: paintDotsScene},
	}
}

// paintTreeDumpScene draws a real Tree, built fresh for this call.
func paintTreeDumpScene(s canvas.Surface) {
	tt := buildTree()
	tt.Layout(render.Rect{X: 6, Y: 6, W: 240, H: 220})
	tt.Draw(s)
}

// paintClippedImageDumpScene draws the corner-clipped image, built fresh for
// this call.
func paintClippedImageDumpScene(s canvas.Surface) {
	clipSrc := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			clipSrc.Set(x, y, clipImgCol)
		}
	}
	im := inputs.NewImage("parity-clipped-dump", clipSrc)
	im.SetCornerRadii(render.Corners{TL: 8, TR: 8})
	im.Measure(render.Constraints{MaxW: 40, MaxH: 40})
	im.Layout(render.Rect{X: 12, Y: 12, W: 40, H: 40})
	im.Draw(s)
}

// registeredDumpScenes returns every registered widget scene as a picture, in
// registry order.
func registeredDumpScenes() []dumpScene {
	all := scenes.All()
	out := make([]dumpScene, 0, len(all))
	for _, sc := range all {
		sc := sc
		out = append(out, dumpScene{
			name: sc.Name, w: sc.W, h: sc.H,
			paint: func(s canvas.Surface) { paintRegisteredScene(s, sc) },
		})
	}
	return out
}

// paintRegisteredScene stages one registered scene onto s exactly as
// scenes.Render stages it onto a CPU surface: the page fill, the one
// measure-and-place path, the widget, then the overlay pass that open
// dropdowns and menus need. The same staging on both backends is what makes
// the two dumps of a scene comparable pixel for pixel.
func paintRegisteredScene(s canvas.Surface, sc scenes.Scene) {
	bg := theme.Active().Tokens.SurfaceDim
	if bg.A == 0 {
		bg = color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff}
	}
	s.FillRect(image.Rect(0, 0, sc.W, sc.H), bg)
	w := scenes.Place(sc)
	w.Draw(s)
	if ov, ok := w.(overlay.Overlay); ok {
		ov.DrawOverlay(s)
	}
}

// dumpAll writes DIR/gpu/<scene>.png and DIR/cpu/<scene>.png for the harness's
// own scenes and every registered widget scene, then DIR/metrics.json. It
// returns the problems it hit (a scene that panicked, a file it could not
// write) and keeps going: one scene must not cost the other seven hundred.
//
// Every scene is staged twice from scratch, once per backend, and drawn one
// after the other in this one window.
func dumpAll(dir string) []string {
	var problems []string
	for _, sub := range []string{"gpu", "cpu"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return []string{fmt.Sprintf("dump: %v", err)}
		}
	}
	defer clock.Set(clock.Fixed(dumpPin))()

	all := append(dumpParityScenes(), registeredDumpScenes()...)
	for i, ds := range all {
		cpuSurf := canvas.NewCPUSurface(ds.w, ds.h)
		problems = append(problems, guardScene(ds.name+"/cpu", func() { ds.paint(cpuSurf) })...)
		problems = append(problems, writeScenePNG(filepath.Join(dir, "cpu", ds.name+".png"), cpuSurf.Image())...)

		raw := gpu.NewRenderTarget(ds.w, ds.h)
		gpuSurf := gpu.NewEbitenSurface(raw)
		problems = append(problems, guardScene(ds.name+"/gpu", func() { ds.paint(gpuSurf) })...)
		problems = append(problems, writeScenePNG(filepath.Join(dir, "gpu", ds.name+".png"), readBack(raw))...)
		gpuSurf.Release()

		// Unmanaged textures are not Go heap, so the collector never feels
		// them; a periodic collection is what keeps a sweep of hundreds of
		// scenes from holding every layer it ever drew at once.
		if (i+1)%10 == 0 {
			settleGPU()
			fmt.Printf("dump: %d/%d scenes\n", i+1, len(all))
		}
	}
	settleGPU()

	m := measureDumpMetrics()
	if err := writeDumpMetrics(filepath.Join(dir, "metrics.json"), m); err != nil {
		problems = append(problems, fmt.Sprintf("dump: %v", err))
	}
	fmt.Printf("dump: %d scenes, ebiten %s, texture memory %.1f MiB -> %s\n",
		len(all), m.Ebiten.Version, m.TextureMemory.MiB, dir)
	return problems
}

// guardScene runs f, turning a panic into a reported problem.
func guardScene(name string, f func()) (problems []string) {
	defer func() {
		if r := recover(); r != nil {
			problems = append(problems, fmt.Sprintf("%s: panicked: %v", name, r))
		}
	}()
	f()
	return nil
}

// writeScenePNG encodes img to path, reporting a create, encode or close
// failure rather than leaving a truncated file behind.
func writeScenePNG(path string, img image.Image) []string {
	f, err := os.Create(path)
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", path, err)}
	}
	err = png.Encode(f, img)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
		return []string{fmt.Sprintf("%s: %v", path, err)}
	}
	return nil
}

// settleGPU runs the collector and then a read-back, twice: ebiten frees an
// image's texture from a runtime cleanup, the cleanup only queues the
// deallocation for the next pixel read, and a second collection picks up what
// the first one's cleanups queued. After settleGPU the debug reading counts the
// textures still referenced, not the ones merely uncollected, so two runs of
// one version report the same number.
func settleGPU() {
	for i := 0; i < 2; i++ {
		runtime.GC()
		probe := gpu.NewRenderTarget(1, 1)
		readBack(probe)
		gpu.NewEbitenSurface(probe).Release()
	}
}

// measureDumpMetrics reads the text measurements and the texture memory. It
// must run after the sweep, so the memory reading is what the sweep left.
func measureDumpMetrics() dumpMetrics {
	m := dumpMetrics{Ebiten: dumpModule{Path: ebitenModulePath}}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, d := range bi.Deps {
			if d.Path != ebitenModulePath {
				continue
			}
			m.Ebiten.Version = d.Version
			if d.Replace != nil {
				m.Ebiten.Replace = d.Replace.Version
			}
		}
	}
	for _, opt := range theme.UITextStyleVariants() {
		attr := theme.UIText(opt.Variant)
		adv := make(map[string]int, len(dumpStrings))
		for _, ds := range dumpStrings {
			adv[ds.name] = render.MeasureRichText(ds.text, attr)
		}
		height, ascent := theme.UITextMetrics(opt.Variant)
		m.TextStyles = append(m.TextStyles, dumpTextStyle{
			Variant:    int(opt.Variant),
			Name:       opt.Name,
			Advance:    adv,
			LineHeight: height,
			Ascent:     ascent,
		})
	}
	var di ebiten.DebugInfo
	ebiten.ReadDebugInfo(&di)
	m.GraphicsLibrary = di.GraphicsLibrary.String()
	m.TextureMemory = dumpTextureMemory{
		Bytes: di.TotalGPUImageMemoryUsageInBytes,
		MiB:   float64(di.TotalGPUImageMemoryUsageInBytes) / (1 << 20),
	}
	return m
}

// writeDumpMetrics writes m as indented JSON. encoding/json sorts map keys, so
// the same measurements always produce the same bytes.
func writeDumpMetrics(path string, m dumpMetrics) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("metrics: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("metrics: %w", err)
	}
	return nil
}
