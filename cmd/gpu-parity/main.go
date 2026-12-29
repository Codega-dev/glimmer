// gpu-parity proves the ebiten GPU backend agrees with the CPU rasterizer on
// the pixels that must not differ between them — the frame ring and the fills
// beside it. The CPU backend is the testing source of truth (cgo-free, runs on
// headless Linux CI); the live app draws on the GPU. This harness closes the
// gap the two-backend split leaves: a paint-order or coverage bug that only
// reproduces on the GPU is invisible to every `go test` run, so the GPU's
// behaviour is asserted here, on a machine with a window, and CI trusts the
// CPU tests plus this contract.
//
// It opens a real (tiny) ebiten window for one frame, renders the scenes to
// offscreen GPU images, reads the pixels back, and exits 0 on agreement /
// 1 with a report on any violation. Run directly, or via the env-gated
// TestGPUParity in tests (GLIMMER_GPU_PARITY=1).
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

var (
	borderCol = color.RGBA{121, 116, 126, 255}
	bgCol     = color.RGBA{238, 232, 240, 255}
	bandCol   = color.RGBA{246, 240, 248, 255}
)

// paintFrameScene draws the Tree-frame paint pattern on any backend: the
// fill-difference border ring, an interior band clipped to the inner box, and
// the authoritative DrawRoundedFrame ring on top. This is the primitive
// sequence Tree.Draw relies on, minus the widget.
func paintFrameScene(s canvas.Surface) {
	r := image.Rect(4, 4, 116, 76)
	canvas.DrawRoundedFilled(s, r, 10, borderCol)
	canvas.DrawRoundedFilled(s, r.Inset(1), 9, bgCol)
	inner := s.SubSurface(r.Inset(1))
	// The band spans the full widget width; the clip must keep it off the ring.
	inner.FillRect(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+24), bandCol)
	canvas.DrawRoundedFrame(s, r, 10, 1, borderCol)
}

// assertRing checks the frame ring of the scene painted by paintFrameScene:
// every straight-run pixel must be exactly the border colour — full coverage,
// no wash beside the band, none beside the body.
func assertRing(name string, img *image.RGBA) []string {
	var bad []string
	r := image.Rect(4, 4, 116, 76)
	const arc = 12 // stay clear of the corner arcs
	for y := r.Min.Y + arc; y < r.Max.Y-arc; y++ {
		for _, x := range []int{r.Min.X, r.Max.X - 1} {
			if got := img.RGBAAt(x, y); got != borderCol {
				bad = append(bad, fmt.Sprintf("%s: ring (%d,%d) = %v, want %v", name, x, y, got, borderCol))
			}
		}
	}
	for x := r.Min.X + arc; x < r.Max.X-arc; x++ {
		for _, y := range []int{r.Min.Y, r.Max.Y - 1} {
			if got := img.RGBAAt(x, y); got != borderCol {
				bad = append(bad, fmt.Sprintf("%s: ring (%d,%d) = %v, want %v", name, x, y, got, borderCol))
			}
		}
	}
	return bad
}

// crossDiff compares the two backends' renders of the same scene. Straight
// runs and flat fills must agree exactly (assertRing already pins the ring);
// here the whole image is held to a per-channel tolerance that the corner
// arcs' differing AA implementations fit under, but a coverage bug (the old
// half-opacity stroke was ~63/channel off) does not.
func crossDiff(name string, cpu, gpuImg *image.RGBA, tol, maxCount int) []string {
	var bad []string
	b := cpu.Bounds()
	count, worst := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c, g := cpu.RGBAAt(x, y), gpuImg.RGBAAt(x, y)
			d := absInt(int(c.R)-int(g.R)) + absInt(int(c.G)-int(g.G)) + absInt(int(c.B)-int(g.B))
			if d > worst {
				worst = d
			}
			if d > tol {
				count++
				if count <= 3 {
					bad = append(bad, fmt.Sprintf("%s: (%d,%d) cpu=%v gpu=%v (Δ%d)", name, x, y, c, g, d))
				}
			}
		}
	}
	if count > maxCount {
		bad = append(bad, fmt.Sprintf("%s: %d pixels beyond tolerance %d (max allowed %d), worst Δ%d",
			name, count, tol, maxCount, worst))
	} else if len(bad) > 0 && count <= maxCount {
		bad = nil // few outliers within the allowed count — arcs, not a coverage bug
	}
	fmt.Printf("%s: worst per-pixel Δ=%d, pixels beyond tol(%d)=%d\n", name, worst, tol, count)
	return bad
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// pow2Up rounds v up to a power of two: the driver layer sizes an unmanaged
// image's texture to powers of two, so this is what each side costs.
func pow2Up(v int) int {
	p := 1
	for p < v {
		p <<= 1
	}
	return p
}

var (
	sBandFillCol = color.RGBA{60, 110, 200, 128}
	sBandClipCol = color.RGBA{220, 90, 60, 255}
)

// sBand is a Sankey-style forward band: a concave S whose bounding box is
// mostly empty. dx shifts it right so two copies share one scene.
func sBand(dx float32) *canvas.Path {
	var p canvas.Path
	p.MoveTo(10+dx, 10)
	p.CubeTo(45+dx, 10, 45+dx, 60, 80+dx, 60)
	p.LineTo(80+dx, 75)
	p.CubeTo(45+dx, 75, 45+dx, 25, 10+dx, 25)
	p.Close()
	return &p
}

// paintConcaveScene fills a translucent S-band (a concave fill, where a bare
// triangle fan overfills and double-blends) and stamps a solid layer clipped to
// a second S-band (where a clip that only visits covered pixels leaves the whole
// bounding box painted). Both shapes are what Sankey bands paint.
func paintConcaveScene(s canvas.Surface) {
	s.FillRect(image.Rect(0, 0, 180, 90), bgCol)
	s.Fill(sBand(0), sBandFillCol)
	layer := s.NewLayer(80, 70)
	layer.FillRect(image.Rect(0, 0, 80, 70), sBandClipCol)
	s.DrawSurfaceClipped(layer, image.Pt(90, 8), sBand(90))
}

// paintDashedScene strokes a zig-zag four times: width 2 and 1.5, dashed and
// dotted, so the GPU's round caps on the 0.01px dot segments are compared with
// the CPU stroker's.
func paintDashedScene(s canvas.Surface) {
	s.FillRect(image.Rect(0, 0, 200, 120), bgCol)
	zig := func(y float64) [][2]float64 {
		return [][2]float64{{10, y + 10}, {50, y}, {90, y + 10}, {130, y}, {190, y + 10}}
	}
	ink := color.RGBA{60, 110, 200, 255}
	dashed := []float64{6, 4}
	dotted := []float64{0, 5}
	canvas.DrawAADashedPolyline(s, zig(5), 2, dashed, ink)
	canvas.DrawAADashedPolyline(s, zig(35), 1.5, dashed, ink)
	canvas.DrawAADashedPolyline(s, zig(65), 2, dotted, ink)
	canvas.DrawAADashedPolyline(s, zig(95), 1.5, dotted, ink)
}

var (
	haloMarkCol = color.RGBA{220, 90, 60, 255}
	haloInkCol  = color.RGBA{30, 30, 34, 255}
)

// paintHaloScene draws chart-label text sitting on a mark: a red bar, the
// word's glyph outlines stroked white behind it (the halo that cuts the mark
// back around the glyphs), then the text itself — the pattern p18-chart-halo
// uses for Sankey, funnel and chart labels.
func paintHaloScene(s canvas.Surface) {
	s.FillRect(image.Rect(0, 0, 200, 80), bgCol)
	s.FillRect(image.Rect(50, 24, 150, 64), haloMarkCol)
	attr := render.UITextBoldAttr()
	render.DrawTextHalo(s, "Halo", 58, 52, attr, 6, color.White)
	render.DrawUITextBold(s, "Halo", 58, 52, haloInkCol)
}

// paintDotsScene fills a batch of dots across the sizes the GPU's dot sheet
// covers and one past it, translucent and overlapping, so the order of a batch
// shows as well as the edges.
func paintDotsScene(s canvas.Surface) {
	s.FillRect(image.Rect(0, 0, 260, 120), bgCol)
	var dots []canvas.Dot
	x := float32(8)
	for i, r := range []float32{1, 1.5, 2.5, 3, 5, 7.5, 12, 20} {
		c := borderCol
		if i%2 == 1 {
			c = clipImgCol
		}
		dots = append(dots,
			canvas.Dot{X: x + r, Y: 28.5, R: r, Color: c},
			canvas.Dot{X: x + 1.6*r, Y: 32, R: r, Color: color.RGBA{R: c.G, G: c.B, B: c.R, A: 0x90}})
		x += 2.6*r + 6
	}
	dots = append(dots, canvas.Dot{X: 200, Y: 80, R: 36, Color: clipImgCol}, canvas.Dot{X: 180, Y: 80, R: 10, Color: borderCol})
	canvas.DrawDots(s, dots)
}

// assertConcave probes the concave scene: inside each band carries its paint,
// and the empty corner of each band's bounding box stays background exactly.
func assertConcave(name string, img *image.RGBA) []string {
	var bad []string
	for _, p := range []struct {
		x, y   int
		inside bool
		what   string
	}{
		{70, 15, false, "fill bbox corner"},
		{20, 70, false, "fill bbox corner"},
		{160, 15, false, "clip bbox corner"},
		{110, 70, false, "clip bbox corner"},
		{14, 17, true, "fill interior"},
		{104, 17, true, "clip interior"},
	} {
		got := img.RGBAAt(p.x, p.y)
		if !p.inside && got != bgCol {
			bad = append(bad, fmt.Sprintf("%s: %s (%d,%d) = %v, want background %v", name, p.what, p.x, p.y, got, bgCol))
		}
		if p.inside && got == bgCol {
			bad = append(bad, fmt.Sprintf("%s: %s (%d,%d) unpainted", name, p.what, p.x, p.y))
		}
	}
	return bad
}

// paintLargeRoundedScene draws the rounded-split shapes on a 640 x 400
// target over the scene background: a half-transparent uniform fill, a
// two-rounded-corners fill, and a width-1 and a width-2 frame ring over them.
// Every shape is at least 300 x 200 (past the GPU split's area threshold),
// so the GPU backend draws each as rectangles plus corner paths while the CPU
// backend draws one path.
func paintLargeRoundedScene(s canvas.Surface) {
	s.FillRect(image.Rect(0, 0, 640, 400), bgCol)
	fillR := image.Rect(10, 10, 630, 215)
	cornersR := image.Rect(10, 185, 630, 390)
	canvas.DrawRoundedFilled(s, fillR, 16, color.RGBA{60, 110, 200, 128})
	canvas.DrawRoundedFilledCornersAA(s, cornersR, 16, 16, 0, 0, sBandClipCol)
	canvas.DrawRoundedFrame(s, fillR, 16, 1, borderCol)
	canvas.DrawRoundedFrame(s, cornersR, 16, 2, borderCol)
}

// assertLargeRoundedRing checks the frame rings of the scene painted by
// paintLargeRoundedScene: every straight-run pixel of each ring must be
// exactly the border colour — the split's FillRect runs carry FULL coverage,
// the way assertRing pins for the small scene.
func assertLargeRoundedRing(name string, img *image.RGBA) []string {
	var bad []string
	for _, fr := range []image.Rectangle{
		image.Rect(10, 10, 630, 215),
		image.Rect(10, 185, 630, 390),
	} {
		const arc = 28 // stay clear of the radius-16 corner arcs
		for y := fr.Min.Y + arc; y < fr.Max.Y-arc; y++ {
			for _, x := range []int{fr.Min.X, fr.Max.X - 1} {
				if got := img.RGBAAt(x, y); got != borderCol {
					bad = append(bad, fmt.Sprintf("%s: ring (%d,%d) = %v, want %v", name, x, y, got, borderCol))
				}
			}
		}
		for x := fr.Min.X + arc; x < fr.Max.X-arc; x++ {
			for _, y := range []int{fr.Min.Y, fr.Max.Y - 1} {
				if got := img.RGBAAt(x, y); got != borderCol {
					bad = append(bad, fmt.Sprintf("%s: ring (%d,%d) = %v, want %v", name, x, y, got, borderCol))
				}
			}
		}
	}
	return bad
}

// clipImgCol is the opaque fill of the clipped-image scene's source.
var clipImgCol = color.RGBA{42, 156, 95, 255}

// assertClippedImage checks the corner-clipped image scene: the rounded TL/TR
// corners are clipped away (their corner pixels transparent), the square BL/BR
// corners and the centre are fully painted, and the arcs carry anti-aliased
// edge pixels — the clip is one Bézier rounded-rect path replayed on both
// backends.
func assertClippedImage(name string, img *image.RGBA) []string {
	var bad []string
	clear4 := color.RGBA{A: 0}
	for _, tc := range []struct {
		what string
		x, y int
		want color.RGBA
	}{
		{"TL corner", 12, 12, clear4},
		{"TR corner", 51, 12, clear4},
		{"BL corner", 12, 51, clipImgCol},
		{"BR corner", 51, 51, clipImgCol},
		{"centre", 32, 32, clipImgCol},
	} {
		if got := img.RGBAAt(tc.x, tc.y); got != tc.want {
			bad = append(bad, fmt.Sprintf("%s: %s (%d,%d) = %v, want %v", name, tc.what, tc.x, tc.y, got, tc.want))
		}
	}
	aa := false
	for y := 12; y < 20; y++ {
		for x := 12; x < 20; x++ {
			if c := img.RGBAAt(x, y); c.A > 0 && c.A < 255 {
				aa = true
			}
		}
	}
	if !aa {
		bad = append(bad, name+": no anti-aliased pixel in the TL corner band")
	}
	return bad
}

// buildTree mirrors the inputs test-suite's frame subject: a bordered table
// with a top band, header strip, selection, and a scrollbar gutter.
func buildTree() *inputs.Tree {
	tt := inputs.NewTree("parity")
	tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}, {Title: "Status"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.OverflowY = inputs.OverflowAuto
	rows := make([]inputs.Row, 0, 40)
	for i := 0; i < 40; i++ {
		rows = append(rows, inputs.Row{Key: inputs.RowKey(fmt.Sprintf("row#%d", i+1)), Label: "row", Texts: []string{"", "Paid"}})
	}
	tt.SetSource(&inputs.SliceSource[inputs.Row]{Items: rows, Key: func(r inputs.Row) inputs.RowKey {
		return r.Key
	}, Row: func(r inputs.Row) inputs.Row {
		return r
	}})
	tt.SubscribeAddRow(func() {})
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == "row#2" {
			tt.Select(n)
			break
		}
	}
	return tt
}

// assertTreeRing walks the Tree render's border columns exactly like
// inputs.TestTreeFrame does on the CPU: every straight-run pixel of the frame
// must be the Outline token.
func assertTreeRing(name string, img *image.RGBA, b render.Rect) []string {
	outline := theme.Active().Tokens.Outline
	var bad []string
	const arc = 24
	for y := b.Y + arc; y < b.Bottom()-arc; y++ {
		for _, x := range []int{b.X, b.Right() - 1} {
			if got := img.RGBAAt(x, y); got != outline {
				bad = append(bad, fmt.Sprintf("%s: border (%d,%d) = %v, want %v", name, x, y, got, outline))
			}
		}
	}
	return bad
}

type game struct {
	done bool
	code int

	// dumpDir is the -dump directory; empty runs the parity assertions as
	// the harness always has.
	dumpDir string
}

func (g *game) Update() error {
	if g.done {
		return ebiten.Termination
	}
	g.done = true

	if g.dumpDir != "" {
		for _, p := range dumpAll(g.dumpDir) {
			fmt.Fprintln(os.Stderr, "FAIL "+p)
			g.code = 1
		}
		return ebiten.Termination
	}

	var failures []string

	// Scene A — the primitive sequence, both backends.
	cpuA := canvas.NewCPUSurface(120, 80)
	paintFrameScene(cpuA)
	gpuRaw := ebiten.NewImage(120, 80)
	gpuA := gpu.NewEbitenSurface(gpuRaw)
	paintFrameScene(gpuA)
	gpuAImg := readBack(gpuRaw)
	failures = append(failures, assertRing("cpu/primitives", cpuA.Image())...)
	failures = append(failures, assertRing("gpu/primitives", gpuAImg)...)
	failures = append(failures, crossDiff("primitives", cpuA.Image(), gpuAImg, 32, 260)...)

	// Scene B — a real Tree. Text glyphs legitimately differ between the two
	// text stacks, so no cross-diff here: the assertion is the frame property
	// itself, on the GPU pixels.
	theme.SetTheme(themes.Light())
	tt := buildTree()
	tb := render.Rect{X: 6, Y: 6, W: 240, H: 220}
	tt.Layout(tb)
	cpuB := canvas.NewCPUSurface(260, 240)
	tt.Draw(cpuB)
	gpuRawB := ebiten.NewImage(260, 240)
	gpuB := gpu.NewEbitenSurface(gpuRawB)
	// A fresh Tree for the GPU draw. The Tree caches its frame chrome in a
	// core.SurfaceCache, so reusing the CPU-drawn Tree hands the GPU surface
	// the cached CPU layer, which gpu.EbitenSurface cannot draw. The ring then
	// read as unpainted on the GPU (bug f6333b94, 2026-12-05). A real app never
	// draws one widget on two backends.
	tt = buildTree()
	tt.Layout(tb)
	tt.Draw(gpuB)
	gpuBImg := readBack(gpuRawB)
	failures = append(failures, assertTreeRing("cpu/tree", cpuB.Image(), tb)...)
	failures = append(failures, assertTreeRing("gpu/tree", gpuBImg, tb)...)

	// Scene C — concave fill and concave clip, both backends.
	cpuC := canvas.NewCPUSurface(180, 90)
	paintConcaveScene(cpuC)
	gpuRawC := ebiten.NewImage(180, 90)
	paintConcaveScene(gpu.NewEbitenSurface(gpuRawC))
	gpuCImg := readBack(gpuRawC)
	failures = append(failures, assertConcave("cpu/concave", cpuC.Image())...)
	failures = append(failures, assertConcave("gpu/concave", gpuCImg)...)
	// The two S-bands carry ~600 px of curved edge, where the backends flatten
	// cubics differently by a fraction of a pixel; that edge AA is what the
	// count allows. The old clip bug painted ~3000 px of empty bounding box.
	failures = append(failures, crossDiff("concave", cpuC.Image(), gpuCImg, 32, 400)...)

	// Scene D — texture budget: the layer mix measured in garnish (one
	// near-window layer, sixteen medium, forty small, one hundred sixty tiny),
	// every layer an unmanaged render target through NewLayer. The small ones
	// are created first. Each layer carries a rounded fill plus a frame, then
	// is composited onto a 1920 x 1009 layer; every layer stays referenced
	// until after the debug read so nothing is collected first.
	sizes := make([][2]int, 0, 217)
	for i := 0; i < 160; i++ {
		sizes = append(sizes, [2]int{398, 16})
	}
	for i := 0; i < 40; i++ {
		sizes = append(sizes, [2]int{430, 96})
	}
	for i := 0; i < 16; i++ {
		sizes = append(sizes, [2]int{454, 950})
	}
	sizes = append(sizes, [2]int{1840, 994})
	composite := gpu.NewEbitenSurface(gpu.NewRenderTarget(1920, 1009))
	layers := make([]canvas.Surface, 0, len(sizes))
	for _, s := range sizes {
		l := composite.NewLayer(s[0], s[1])
		r := image.Rect(0, 0, s[0], s[1])
		canvas.DrawRoundedFilled(l, r, 12, bgCol)
		canvas.DrawRoundedFrame(l, r, 12, 1, borderCol)
		composite.DrawSurface(l, image.Pt(0, 0))
		layers = append(layers, l)
	}
	var di ebiten.DebugInfo
	ebiten.ReadDebugInfo(&di)
	measured := di.TotalGPUImageMemoryUsageInBytes
	budget := int64(128 << 20) // stencil buffer plus the source page
	for _, s := range append(sizes, [2]int{1920, 1009}) {
		budget += int64(4 * pow2Up(s[0]) * pow2Up(s[1]))
	}
	fmt.Printf("texture budget: measured %.1f MiB, budget %.1f MiB\n", float64(measured)/(1<<20), float64(budget)/(1<<20))
	if measured > budget {
		failures = append(failures, fmt.Sprintf("texture budget: measured %.1f MiB over budget %.1f MiB", float64(measured)/(1<<20), float64(budget)/(1<<20)))
	}
	if len(layers) != len(sizes) || composite == nil {
		failures = append(failures, "texture budget: layers were collected before the read")
	}

	// Scene E — the rounded split: shapes large enough for the GPU backend
	// to draw through rectangles plus corner paths, compared against the CPU
	// backend's single path. The fourteen radius-16 corner arcs carry ~700
	// edge pixels where the backends flatten cubics a fraction of a pixel
	// apart; that is what the count allows.
	cpuE := canvas.NewCPUSurface(640, 400)
	paintLargeRoundedScene(cpuE)
	gpuRawE := ebiten.NewImage(640, 400)
	paintLargeRoundedScene(gpu.NewEbitenSurface(gpuRawE))
	gpuEImg := readBack(gpuRawE)
	failures = append(failures, assertLargeRoundedRing("cpu/large-rounded", cpuE.Image())...)
	failures = append(failures, assertLargeRoundedRing("gpu/large-rounded", gpuEImg)...)
	failures = append(failures, crossDiff("large rounded", cpuE.Image(), gpuEImg, 32, 800)...)

	// Scene F — dashed polylines: a zig-zag at width 2 and 1.5, Dashed and
	// Dotted, through the canvas dasher; the GPU strokes the same dashed path
	// the CPU does, so only edge AA may differ.
	cpuF := canvas.NewCPUSurface(200, 120)
	paintDashedScene(cpuF)
	gpuRawF := ebiten.NewImage(200, 120)
	paintDashedScene(gpu.NewEbitenSurface(gpuRawF))
	gpuFImg := readBack(gpuRawF)
	failures = append(failures, crossDiff("dashed polyline", cpuF.Image(), gpuFImg, 48, 600)...)

	// Scene G — the text halo: the word's glyph outlines stroked behind
	// labels sitting on a mark. The halo is ONE path replayed on both
	// backends, so only the text's glyph AA and the stroke edges' AA may
	// differ; the count allows both.
	cpuG := canvas.NewCPUSurface(200, 80)
	paintHaloScene(cpuG)
	gpuRawG := ebiten.NewImage(200, 80)
	paintHaloScene(gpu.NewEbitenSurface(gpuRawG))
	gpuGImg := readBack(gpuRawG)
	failures = append(failures, crossDiff("halo", cpuG.Image(), gpuGImg, 48, 800)...)

	// Scene H — a corner-clipped image: the per-corner rounded clip a Card's
	// bleeding media band rides on. The clip is one Bézier rounded-rect path
	// replayed on both backends and the blit is 1:1, so only the arcs' AA may
	// differ. A fresh Image per backend: its cache and clip layers are
	// backend-bound (Scene B's lesson), and a real app never draws one widget
	// on two backends.
	clipSrc := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			clipSrc.Set(x, y, clipImgCol)
		}
	}
	newClippedImage := func(id string) *inputs.Image {
		im := inputs.NewImage(id, clipSrc)
		im.SetCornerRadii(render.Corners{TL: 8, TR: 8})
		im.Measure(render.Constraints{MaxW: 40, MaxH: 40})
		im.Layout(render.Rect{X: 12, Y: 12, W: 40, H: 40})
		return im
	}
	cpuH := canvas.NewCPUSurface(64, 64)
	newClippedImage("parity-clipped-cpu").Draw(cpuH)
	gpuRawH := ebiten.NewImage(64, 64)
	newClippedImage("parity-clipped-gpu").Draw(gpu.NewEbitenSurface(gpuRawH))
	cpuHImg, gpuHImg := cpuH.Image(), readBack(gpuRawH)
	failures = append(failures, assertClippedImage("cpu/clipped-image", cpuHImg)...)
	failures = append(failures, assertClippedImage("gpu/clipped-image", gpuHImg)...)
	failures = append(failures, crossDiff("clipped image", cpuHImg, gpuHImg, 32, 120)...)

	// Scene I — a batch of dots: one textured quad each on the GPU, one circle
	// path each on the CPU. Only the dots' edges may differ.
	cpuI := canvas.NewCPUSurface(260, 120)
	paintDotsScene(cpuI)
	gpuRawI := ebiten.NewImage(260, 120)
	paintDotsScene(gpu.NewEbitenSurface(gpuRawI))
	failures = append(failures, crossDiff("dots", cpuI.Image(), readBack(gpuRawI), 48, 200)...)

	if len(failures) > 0 {
		for _, f := range failures {
			fmt.Fprintln(os.Stderr, "FAIL "+f)
		}
		g.code = 1
		return ebiten.Termination
	}
	fmt.Println("ok  gpu-parity: frame ring exact on both backends; primitives, concave fill/clip, dashed strokes, the text halo, the clipped image and a batch of dots within AA tolerance")
	return ebiten.Termination
}

// readBack copies an ebiten image's pixels into an *image.RGBA. Only valid
// while the game loop is running (which is the whole reason this is a windowed
// harness and not a `go test`).
func readBack(img *ebiten.Image) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(b)
	img.ReadPixels(out.Pix)
	return out
}

func (g *game) Draw(screen *ebiten.Image)  {}
func (g *game) Layout(w, h int) (int, int) { return 64, 64 }

func main() {
	// -dump turns the harness into a picture recorder: it writes both
	// backends' renders of every scene plus the text and memory metrics, and
	// skips the assertions. Without it nothing changes: the same scenes are
	// drawn, asserted and reported.
	dump := flag.String("dump", "", "write every scene's GPU and CPU render as PNGs plus metrics.json into this directory instead of asserting")
	flag.Parse()

	theme.SetTheme(themes.Light())
	ebiten.SetWindowSize(64, 64)
	ebiten.SetWindowTitle("gpu-parity")
	g := &game{dumpDir: *dump}
	if err := ebiten.RunGame(g); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(g.code)
}
