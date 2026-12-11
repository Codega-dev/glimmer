package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

func measureOverlay(t *testing.T, cw, ch int) *inputs.DrawOverlay {
	t.Helper()
	overlayTheme(t)
	d := inputs.NewDrawOverlay("ov")
	d.SetContent(testutil.NewFakeLeaf("content", cw, ch))
	return d
}

func TestDrawOverlay_MeasureHeightFollowsWidth(t *testing.T) {
	for _, c := range []struct {
		name   string
		cw, ch int
	}{{"wide", 400, 200}, {"tall", 200, 400}} {
		t.Run(c.name, func(t *testing.T) {
			d := measureOverlay(t, c.cw, c.ch)
			got := d.Measure(render.Constraints{MaxW: c.cw / 2})
			if want := (render.Size{W: c.cw / 2, H: c.ch / 2}); got != want {
				t.Errorf("Measure(MaxW half) = %+v, want %+v", got, want)
			}
			nat := render.Size{W: c.cw, H: c.ch}
			if got := d.Measure(render.Constraints{}); got != nat {
				t.Errorf("Measure(no limit) = %+v, want %+v", got, nat)
			}
			if got := d.Measure(render.Constraints{MaxW: c.cw * 2}); got != nat {
				t.Errorf("Measure(wider limit) = %+v, want %+v", got, nat)
			}
		})
	}
}

func TestDrawOverlay_MeasureHintsMaxWWins(t *testing.T) {
	d := measureOverlay(t, 400, 200)
	d.Hints.Max.W = 100
	if got, want := d.Measure(render.Constraints{MaxW: 300}), (render.Size{W: 100, H: 50}); got != want {
		t.Errorf("Measure = %+v, want %+v", got, want)
	}
}

func TestDrawOverlay_NoBandInNarrowVerticalLayout(t *testing.T) {
	overlayTheme(t)
	d := inputs.NewDrawOverlay("ov")
	d.SetContent(testutil.NewFakeLeaf("content", 400, 200))
	d.SetStretch(0, 0)
	root := inputs.NewContainer("root")
	root.SetLayout(layout.NewVerticalLayout(0))
	root.AddChild(d)
	root.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 600})
	if d.ContentRect().Y != d.Bounds().Y {
		t.Errorf("ContentRect.Y = %d, Bounds.Y = %d", d.ContentRect().Y, d.Bounds().Y)
	}
	if d.Bounds().H != d.ContentRect().H || d.ContentRect().W >= 400 {
		t.Errorf("Bounds %+v, ContentRect %+v: want equal heights in a narrow column", d.Bounds(), d.ContentRect())
	}
}

func TestDrawOverlay_LayoutTopAligned(t *testing.T) {
	d, _ := newOverlay(t, 100, 100) // 400x300 rect -> 300x300 content
	if got, want := d.ContentRect(), (render.Rect{X: 50, Y: 0, W: 300, H: 300}); got != want {
		t.Errorf("ContentRect = %+v, want %+v", got, want)
	}
	d.Layout(render.Rect{X: 10, Y: 20, W: 400, H: 500})
	if got, want := d.ContentRect(), (render.Rect{X: 10, Y: 20, W: 400, H: 400}); got != want {
		t.Errorf("tall ContentRect = %+v, want %+v", got, want)
	}
}

func TestDrawOverlay_MarkRect(t *testing.T) {
	d, _ := newOverlay(t, 200, 100) // content rect 0,0,400,200
	d.SetStrokes([]inputs.Stroke{
		boxStroke(1, .5, .5, .8, .8),
		boxStroke(2, 0, 0, .3, .3),
	})
	size := theme.Active().Tokens.Space(5)
	cr := d.ContentRect()

	r, ok := d.MarkRect(1)
	if !ok {
		t.Fatal("MarkRect(1) not found")
	}
	if want := (render.Rect{X: 200 - size/2, Y: 100 - size/2, W: size, H: size}); r != want {
		t.Errorf("MarkRect(1) = %+v, want %+v", r, want)
	}

	r2, ok := d.MarkRect(2)
	if !ok {
		t.Fatal("MarkRect(2) not found")
	}
	if r2.X != cr.X || r2.Y != cr.Y || r2.W != size || r2.H != size {
		t.Errorf("MarkRect(2) = %+v, want clamped into the corner of %+v", r2, cr)
	}

	if _, ok := d.MarkRect(0); ok {
		t.Error("MarkRect(0) reported true")
	}
	if _, ok := d.MarkRect(9); ok {
		t.Error("MarkRect(9) reported true")
	}

	for _, n := range []int{1, 2} {
		r, _ := d.MarkRect(n)
		runSteps(t, d, click(r.X+r.W/2, r.Y+r.H/2)...)
		if d.SelectedMark() != n {
			t.Errorf("click at MarkRect(%d) centre selected %d", n, d.SelectedMark())
		}
	}
}
