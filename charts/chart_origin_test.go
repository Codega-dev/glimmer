package charts

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// hangFrames never answers, so a bound chart waits.
type hangFrames struct {
	changes core.Publisher[data.Change[data.Frame]]
}

func (s *hangFrames) Changes() *core.Publisher[data.Change[data.Frame]] { return &s.changes }
func (s *hangFrames) QueryFrames(_ data.SeriesQuery, done func([]data.Frame, error)) {
	// Never calls done: the chart stays waiting.
}

func useOriginTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	op := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		SpacingBase: 4, BaseFontSize: 18,
		Primary: op(80, 60, 180), Error: op(176, 0, 32),
		Surface: op(250, 250, 252), SurfaceDim: op(232, 230, 236),
		OnSurface: op(28, 27, 31), OnSurfaceVariant: op(73, 69, 79),
		SkeletonOpacityMin: 0.4, SkeletonOpacityMax: 0.7,
	}})
}

func assertSkeletonInBounds(t *testing.T, draw func(canvas.Surface), what string) {
	t.Helper()
	useOriginTheme(t)
	surf := canvas.NewCPUSurface(800, 600)
	draw(surf)
	img := surf.Image()
	inside := 0
	for y := 150; y < 350; y++ {
		for x := 200; x < 500; x++ {
			if img.RGBAAt(x, y) != (color.RGBA{}) {
				inside++
			}
		}
	}
	if inside < 1000 {
		t.Fatalf("%s: painted pixels inside bounds = %d, want a skeleton picture", what, inside)
	}
	for y := 0; y < 150; y++ {
		for x := 0; x < 800; x++ {
			if img.RGBAAt(x, y) != (color.RGBA{}) {
				t.Fatalf("%s: painted pixel at (%d,%d) above its bounds", what, x, y)
			}
		}
	}
	for y := 150; y < 350; y++ {
		for x := 0; x < 200; x++ {
			if img.RGBAAt(x, y) != (color.RGBA{}) {
				t.Fatalf("%s: painted pixel at (%d,%d) left of its bounds", what, x, y)
			}
		}
	}
}

func TestChartWaitingSkeletonStaysInBounds(t *testing.T) {
	c := NewChart("origin-chart")
	c.Layers = []Layer{{Mark: MarkLine, Y: "value"}}
	c.SetSource(&hangFrames{})
	c.Layout(render.Rect{X: 200, Y: 150, W: 300, H: 200})
	assertSkeletonInBounds(t, c.Draw, "Chart")
}

func TestScatter3DWaitingSkeletonStaysInBounds(t *testing.T) {
	s := NewScatter3D("origin-scatter")
	s.SetSource(&hangFrames{})
	s.Layout(render.Rect{X: 200, Y: 150, W: 300, H: 200})
	assertSkeletonInBounds(t, s.Draw, "Scatter3D")
}
