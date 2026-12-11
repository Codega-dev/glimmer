package charts

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// haloTestTheme installs the hand-built tokens the chart paint reads (the
// test binary carries no theme) with the panel fill — SurfaceDim, the
// colour chartSurfaceFill reports and the label halo paints in — set to
// panel, and restores the previous theme afterwards.
func haloTestTheme(t *testing.T, panel color.RGBA) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	opaque := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		SpacingBase: 4, Primary: opaque(80, 60, 180), Error: opaque(176, 0, 32),
		Warning: opaque(150, 110, 0), Outline: opaque(120, 120, 128),
		SurfaceVariant: opaque(230, 225, 235), Surface: opaque(250, 250, 252),
		SurfaceDim: panel,
		OnPrimary:  opaque(255, 255, 255), OnError: opaque(255, 255, 255),
		OnSurface: opaque(28, 27, 31), OnSurfaceVariant: opaque(73, 69, 79),
	}})
	return theme.Active().Tokens
}

// TestSankeyCaptionHaloOverRibbon: the captions that ride the ribbons are
// cut out of them by a halo in the panel colour, not the ink. Two passes
// paint the same diagram: once with a zero panel fill — the halo strokes
// are transparent, so the image is the diagram alone — and once with the
// fill in a colour nothing else uses. The pixels that differ are the
// halos; the ones that sat on ribbon tone and carry caption ink within 2px
// are the cut the labels claim.
func TestSankeyCaptionHaloOverRibbon(t *testing.T) {
	s := resolveSankeyFixture(t)
	c := NewChart("sankey-halo")
	ApplyChartVariant(c, "Sankey")
	const w, h = 600, 400
	plot := render.Rect{X: 0, Y: 0, W: w, H: h}
	ground := color.RGBA{240, 240, 240, 255}
	haloCol := color.RGBA{255, 0, 255, 255}
	ink := color.RGBA{28, 27, 31, 255} // OnSurface: the band-label ink
	// The band rest tone: Outline at 0.45 over the ground.
	band := color.RGBA{186, 186, 189, 255}

	haloTestTheme(t, color.RGBA{}) // zero panel fill: no visible halo
	surfA := canvas.NewCPUSurface(w, h)
	surfA.FillRect(image.Rect(0, 0, w, h), ground)
	c.paintSankey(painter{s: surfA}, geom{plot: plot}, s, color.RGBA{})

	haloTestTheme(t, haloCol) // the panel fill is the halo colour
	surfB := canvas.NewCPUSurface(w, h)
	surfB.FillRect(image.Rect(0, 0, w, h), ground)
	c.paintSankey(painter{s: surfB}, geom{plot: plot}, s, color.RGBA{})

	before, after := surfA.Image(), surfB.Image()
	nearBand := func(c color.RGBA) bool {
		d := func(a, b uint8) int {
			v := int(a) - int(b)
			if v < 0 {
				return -v
			}
			return v
		}
		return d(c.R, band.R) <= 4 && d(c.G, band.G) <= 4 && d(c.B, band.B) <= 4
	}
	inkNear := func(x, y int) bool {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				xx, yy := x+dx, y+dy
				if xx < 0 || yy < 0 || xx >= w || yy >= h {
					continue
				}
				if before.RGBAAt(xx, yy) == ink {
					return true
				}
			}
		}
		return false
	}
	cut := false
	for y := 0; y < h && !cut; y++ {
		for x := 0; x < w && !cut; x++ {
			if after.RGBAAt(x, y) == haloCol && nearBand(before.RGBAAt(x, y)) && inkNear(x, y) {
				cut = true
			}
		}
	}
	if !cut {
		t.Error("no caption halo cut a ribbon: no panel-colour pixel over ribbon tone carried caption ink within 2px")
	}
}

// funnelHaloScene is the painted funnel the halo tests read: the image
// plus the window holding the outside count's ink, the bar it rides past,
// and the compare caret it sits before.
type funnelHaloScene struct {
	img    *image.RGBA
	ink    render.Rect
	barX   int
	barW   int
	caretX int
	caretY int
}

// paintFunnelHaloScene paints the funnel whose last stage's count does not
// fit inside its bar — over a compare overlay that reaches past the bar —
// the scene where the count must sit cut out of the overlay. The fill
// override, when set, replaces the panel colour the halo paints in.
func paintFunnelHaloScene(t *testing.T, panel color.RGBA, fill theme.ColorValue) funnelHaloScene {
	t.Helper()
	tk := haloTestTheme(t, panel)
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 300}
	s := series{
		layer: Layer{Mark: MarkFunnel, X: "stage", Y: "count"},
		cats:  []string{"entry", "exit"},
		xs:    []float64{0, 1},
		ys:    []float64{100, 1},
		dwell: []float64{math.NaN(), math.NaN()},
	}
	const w, h = 600, 300
	surf := canvas.NewCPUSurface(w, h)
	ground := color.RGBA{240, 240, 240, 255}
	surf.FillRect(image.Rect(0, 0, w, h), ground)
	c := NewChart("funnel-halo")
	c.Fill = fill
	c.SetBaselineFrames(data.NewFrame("base",
		data.StringField("stage", []string{"entry", "exit"}),
		data.NumberField("count", []float64{100, 50}),
	))
	c.paintFunnel(painter{s: surf}, geom{plot: plot}, s, color.RGBA{})

	barX, barFull := funnelBarGeometry(tk, plot)
	widthOf := func(v float64) int {
		bw := int(v / s.ys[0] * float64(barFull))
		if bw < 2 {
			return 2
		}
		if bw > barFull {
			return barFull
		}
		return bw
	}
	barY, barH := funnelHaloRow(tk, plot, 2, 1)
	caretX := barX + widthOf(50)
	return funnelHaloScene{
		img:    surf.Image(),
		ink:    render.Rect{X: barX + widthOf(1) + 1, Y: barY - 4, W: caretX - 3 - (barX + widthOf(1) + 1), H: barH + 8},
		barX:   barX,
		barW:   widthOf(1),
		caretX: caretX,
		caretY: barY + barH/2,
	}
}

// funnelHaloRow mirrors paintFunnel's slot layout: the bar's y and height
// inside stage i's slot, for n stages in plot.
func funnelHaloRow(tk theme.Tokens, plot render.Rect, n, i int) (barY, barH int) {
	gap := tk.Space(1)
	lineH := render.UITextHeightSmall
	rowGap := tk.Space(4)
	plotH := plot.H
	if plotH >= 260 {
		plotH -= lineH + 2*gap
	}
	slotH := (plotH - (n-1)*rowGap) / n
	if slotH < 2*lineH+8 {
		slotH = 2*lineH + 8
	}
	if n > 1 {
		if total := n*slotH + (n-1)*rowGap; total > plotH {
			rowGap = (plotH - n*slotH) / (n - 1)
			if minGap := tk.Space(1); rowGap < minGap {
				rowGap = minGap
			}
		}
	}
	barH = slotH * 2 / 5
	if barH < lineH+8 {
		barH = lineH + 8
	}
	if barH > 64 {
		barH = 64
	}
	if barH > slotH-2*lineH-4 {
		barH = slotH - 2*lineH - 4
	}
	if barH < 10 {
		barH = 10
	}
	slotY := plot.Y + i*(slotH+rowGap)
	return slotY + (slotH-barH)/2, barH
}

// TestFunnelOutsideCountHasHalo: the count that does not fit inside its
// bar sits right of it, over the compare overlay — and the panel-colour
// halo cuts it out of the overlay instead of leaving it swimming.
func TestFunnelOutsideCountHasHalo(t *testing.T) {
	panel := color.RGBA{255, 0, 255, 255}
	sc := paintFunnelHaloScene(t, panel, theme.ColorValue{})
	if sc.caretX <= sc.barX+sc.barW {
		t.Fatalf("caret x=%d is not past the bar end %d: the scene lost its overlay", sc.caretX, sc.barX+sc.barW)
	}
	// The gap fill under the count: Error at 0.55 over the track, probed
	// clear of the count's ink and its halo.
	gapFill := color.RGBA{200, 101, 124, 255}
	probe := sc.img.RGBAAt(sc.barX+sc.barW+20, sc.caretY)
	d := func(a, b uint8) int {
		v := int(a) - int(b)
		if v < 0 {
			return -v
		}
		return v
	}
	if d(probe.R, gapFill.R) > 6 || d(probe.G, gapFill.G) > 6 || d(probe.B, gapFill.B) > 6 {
		t.Errorf("gap-fill probe = %v, want the Error wash %v: the count does not ride the overlay", probe, gapFill)
	}
	ink := color.RGBA{28, 27, 31, 255}
	inked, haloed := 0, 0
	for y := sc.ink.Y; y < sc.ink.Y+sc.ink.H; y++ {
		for x := sc.ink.X; x < sc.ink.X+sc.ink.W; x++ {
			if sc.img.RGBAAt(x, y) != ink {
				continue
			}
			inked++
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					if sc.img.RGBAAt(x+dx, y+dy) == panel {
						haloed++
					}
				}
			}
		}
	}
	if inked == 0 {
		t.Fatal("no count ink right of the bar: the scene lost its outside count")
	}
	if haloed == 0 {
		t.Error("no panel-colour halo pixel within 2px of the count's ink: the outside count sits uncut on the overlay")
	}
}

// TestFunnelInsideCountNoHalo: the count that fits inside its bar paints
// plain on the bar fill — no halo, nothing cut.
func TestFunnelInsideCountNoHalo(t *testing.T) {
	panel := color.RGBA{255, 0, 255, 255}
	tk := haloTestTheme(t, panel)
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 300}
	s := series{
		layer: Layer{Mark: MarkFunnel, X: "stage", Y: "count"},
		cats:  []string{"entry"},
		xs:    []float64{0},
		ys:    []float64{100},
		dwell: []float64{math.NaN()},
	}
	const w, h = 600, 300
	surf := canvas.NewCPUSurface(w, h)
	ground := color.RGBA{240, 240, 240, 255}
	surf.FillRect(image.Rect(0, 0, w, h), ground)
	c := NewChart("funnel-inside")
	c.paintFunnel(painter{s: surf}, geom{plot: plot}, s, color.RGBA{})
	img := surf.Image()

	// One stage fills the whole track and its count fits inside.
	barX, barFull := funnelBarGeometry(tk, plot)
	barY, barH := funnelHaloRow(tk, plot, 1, 0)
	inked := 0
	for y := barY; y < barY+barH; y++ {
		for x := barX; x < barX+barFull; x++ {
			if img.RGBAAt(x, y) == tk.OnPrimary {
				inked++
			}
		}
	}
	if inked == 0 {
		t.Fatal("no inside-bar count ink: the scene lost its count")
	}
	for y := barY - 4; y < barY+barH+4; y++ {
		for x := barX - 4; x < barX+barFull+4; x++ {
			if img.RGBAAt(x, y) == panel {
				t.Fatalf("panel-colour pixel at (%d,%d): the inside-bar count got a halo", x, y)
			}
		}
	}
}

// TestHaloFollowsFillOverride: the halo paints in the panel the chart
// actually paints — a Chart.Fill override replaces SurfaceDim for the
// halo as much as for the panel itself.
func TestHaloFollowsFillOverride(t *testing.T) {
	panel := color.RGBA{0, 128, 255, 255}  // SurfaceDim: not the halo's colour
	override := color.RGBA{255, 0, 0, 255} // Chart.Fill: the halo's colour
	sc := paintFunnelHaloScene(t, panel, theme.LiteralColor(override))
	ink := color.RGBA{28, 27, 31, 255}
	cut, leaked := 0, 0
	for y := sc.ink.Y; y < sc.ink.Y+sc.ink.H; y++ {
		for x := sc.ink.X; x < sc.ink.X+sc.ink.W; x++ {
			if sc.img.RGBAAt(x, y) != ink {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					switch sc.img.RGBAAt(x+dx, y+dy) {
					case override:
						cut++
					case panel:
						leaked++
					}
				}
			}
		}
	}
	if cut == 0 {
		t.Error("no override-colour halo pixel within 2px of the count's ink: the halo ignored Chart.Fill")
	}
	if leaked != 0 {
		t.Errorf("%d panel-colour pixels within 2px of the count's ink: the halo ignored Chart.Fill", leaked)
	}
}
