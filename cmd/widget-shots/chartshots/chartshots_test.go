package chartshots

import (
	"bytes"
	"testing"

	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// shotScene returns the registered scene for a chart shot name.
func shotScene(t *testing.T, name string) scenes.Scene {
	t.Helper()
	for _, s := range All() {
		if s.Name == name {
			return scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: s.Make}
		}
	}
	t.Fatalf("chart shot %q not found", name)
	return scenes.Scene{}
}

// TestSharedColorsFitsItsCanvas requires the stacked shared-colour panels to
// hold their subject: nothing may touch the canvas edge.
func TestSharedColorsFitsItsCanvas(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	bg := theme.Active().Tokens.SurfaceDim

	img := scenes.Render(shotScene(t, "chart-shared-colors"))
	if got := scenes.TouchedEdges(img, bg); got != "" {
		t.Errorf("chart-shared-colors: touches canvas edge(s) %q, want the panels fully inside", got)
	}
}

// TestChartShotsShareOneCanvas requires every Chart scene to sit on the same
// 460x420 canvas: TestCanvasUniformPerWidget in scenes holds a widget's
// scenes to one size.
func TestChartShotsShareOneCanvas(t *testing.T) {
	const wantW, wantH = 460, 420
	for _, s := range All() {
		if s.W != wantW || s.H != wantH {
			t.Errorf("%s: canvas %dx%d, want the shared chart canvas %dx%d", s.Name, s.W, s.H, wantW, wantH)
		}
	}
}

// TestSingleSeriesIsNotTheErrorBand requires chart-single-series to be a
// plain line, not a second copy of the error band: its pixels must differ
// from chart-errorband's.
func TestSingleSeriesIsNotTheErrorBand(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	single := scenes.Render(shotScene(t, "chart-single-series"))
	band := scenes.Render(shotScene(t, "chart-errorband"))
	if bytes.Equal(single.Pix, band.Pix) {
		t.Error("chart-single-series renders byte-identical to chart-errorband, want one line with no band")
	}
}
