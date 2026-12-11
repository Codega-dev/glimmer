package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestContainer_EmptyBackgroundHoldsNoLayer is the regression for the
// full-size-layer-of-nothing bug: a Container whose background and border
// paint no pixel (the Plain variant) must hold no cached layer, while giving
// it a background (and later clearing it) reallocates (and drops) the
// layer — with a child's pixels unchanged throughout.
func TestContainer_EmptyBackgroundHoldsNoLayer(t *testing.T) {
	red := color.RGBA{R: 0xff, A: 0xff}
	green := color.RGBA{G: 0xff, A: 0xff}

	c := NewContainer("empty")
	c.SetVariant(theme.ContainerPlain)
	child := core.NewBaseWidget("child")
	child.SetFixedSize(20, 20)
	child.SetStyle(&render.Style{BackgroundColor: &green})
	c.AddChild(child)
	c.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 20})

	draw := func() *image.RGBA {
		s := canvas.NewCPUSurface(40, 20)
		c.Draw(s)
		return s.Image()
	}
	childPixels := func(img *image.RGBA) []color.RGBA {
		out := make([]color.RGBA, 0, 20*20)
		for y := 0; y < 20; y++ {
			for x := 0; x < 20; x++ {
				out = append(out, img.RGBAAt(x, y))
			}
		}
		return out
	}
	equal := func(a, b []color.RGBA) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}

	// Plain paints no background and no border: no layer.
	first := draw()
	if c.CacheImage() != nil {
		t.Fatalf("CacheImage() non-nil for a Plain container with no background and no border")
	}
	wantChild := childPixels(first)

	// A background allocates a layer; the child paints the same.
	c.Fill = theme.ColorValueForColor(red)
	c.Repaint()
	second := draw()
	if c.CacheImage() == nil {
		t.Fatalf("CacheImage() nil after a background was set")
	}
	if !equal(childPixels(second), wantChild) {
		t.Fatalf("child pixels changed when the background was set")
	}

	// Clearing the background drops the layer again; the child is unchanged.
	c.Fill = theme.ColorValue{}
	c.Repaint()
	third := draw()
	if c.CacheImage() != nil {
		t.Fatalf("CacheImage() non-nil after the background was cleared")
	}
	if !equal(childPixels(third), wantChild) {
		t.Fatalf("child pixels changed when the background was cleared")
	}
}
