package charts

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// useDisplayRoleTheme installs a hand-built theme carrying the default type
// roles the flow header reads, as themes.Build materializes them at base 18
// (the themes package would close an import cycle here): Display Small
// FontSize 36 weight 500, Body 16, Label 15.
func useDisplayRoleTheme(t *testing.T) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	opaque := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	tk := theme.Tokens{
		SpacingBase: 4, BaseFontSize: 18,
		Primary: opaque(80, 60, 180), Error: opaque(176, 0, 32),
		Warning: opaque(150, 110, 0), Outline: opaque(120, 120, 128),
		SurfaceVariant: opaque(230, 225, 235), Surface: opaque(250, 250, 252),
		OnPrimary: opaque(255, 255, 255), OnError: opaque(255, 255, 255),
		OnSurface: opaque(28, 27, 31), OnSurfaceVariant: opaque(73, 69, 79),
	}
	tk.UITextStyles[theme.UITextStyleDisplaySmall] = theme.TextStyle{Rem: 2.0, FontSize: 36, LineHeight: 45, Weight: 500}
	tk.UITextStyles[theme.UITextStyleBody] = theme.TextStyle{Rem: 0.875, FontSize: 16, LineHeight: 20}
	tk.UITextStyles[theme.UITextStyleLabel] = theme.TextStyle{Rem: 0.8125, FontSize: 15, LineHeight: 19}
	theme.SetTheme(&theme.Theme{Tokens: tk})
	return theme.Active().Tokens
}

// TestFlowCountsAreDisplayRole pins the flow header numerals to the Display
// Small text role (Plan 655): their line and width are the role's, and painted over
// the sankey fixture they stay inside the chart — inside the plot and above
// the band the header reserves.
func TestFlowCountsAreDisplayRole(t *testing.T) {
	useDisplayRoleTheme(t)
	display := theme.UIText(theme.UITextStyleDisplaySmall)
	lineH, ascent := render.RichTextMetrics(display)
	if got := flowCountHeight(); got != lineH {
		t.Errorf("flowCountHeight() = %d, want the Display Small line height %d", got, lineH)
	}
	if got := flowCountBaseline(); got != ascent {
		t.Errorf("flowCountBaseline() = %d, want the Display Small ascent %d", got, ascent)
	}
	want := render.MeasureRichText("1,000", display)
	if got := flowCountWidth("1,000"); got != want {
		t.Errorf("flowCountWidth(\"1,000\") = %d, want MeasureRichText in Display Small %d", got, want)
	}
	if want != 72 {
		t.Errorf("\"1,000\" in Display Small measures %d, want 72 at the default", want)
	}

	// Paint the fixture into a plot inset in a larger surface: ink in the
	// side or bottom margin escaped the chart. (The top margin is the stage
	// names' business — the numeral line sits below them, checked next.)
	s := resolveSankeyFixture(t)
	c := NewChart("sankey-display")
	ApplyChartVariant(c, "Sankey")
	const margin = 24
	plot := render.Rect{X: margin, Y: margin, W: 600, H: 400}
	w, h := plot.W+2*margin, plot.H+2*margin
	surf := canvas.NewCPUSurface(w, h)
	ground := color.RGBA{240, 240, 240, 255}
	surf.FillRect(image.Rect(0, 0, w, h), ground)
	c.paintSankey(painter{s: surf}, geom{plot: plot}, s, color.RGBA{60, 90, 200, 255})
	img := surf.Image()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out := x < plot.X || x >= plot.X+plot.W || y >= plot.Y+plot.H
			if out && img.RGBAAt(x, y) != ground {
				t.Fatalf("ink at (%d, %d) outside the plot %v", x, y, plot)
			}
		}
	}

	// The numeral line sits under the stage name and ends above the band,
	// leaving the context line room before the pillars start.
	placed, ok := sankeyPlacedFor(s, geom{plot: plot})
	if !ok {
		t.Fatal("no placement")
	}
	countTop := plot.Y + render.UITextHeightSmall
	countBottom := countTop + flowCountHeight()
	if band := int(placed.geom.bandTop); countBottom+render.UITextHeightSmall > band {
		t.Errorf("numeral line ends at %d and its context line at %d, past the band top %d",
			countBottom, countBottom+render.UITextHeightSmall, band)
	}
	inked := false
	for y := countTop; y < countBottom && !inked; y++ {
		for x := plot.X; x < plot.X+plot.W; x++ {
			if img.RGBAAt(x, y) == theme.Active().Tokens.OnSurface {
				inked = true
				break
			}
		}
	}
	if !inked {
		t.Error("no numeral ink in the header's count line")
	}
}
