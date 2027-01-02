package inputs_test

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func fitWidth(content core.Widget) *inputs.FitWidth {
	f := inputs.NewFitWidth("fit")
	if content != nil {
		f.AddChild(content)
	}
	f.SetContentWidth(1200)
	return f
}

// Where there is less room the content keeps its own width, and what shows at a point of
// the screen is what a click there meets.
func TestFitWidth_Smaller(t *testing.T) {
	btn := inputs.NewButton("go", "Go")
	f := fitWidth(btn)
	f.Layout(render.Rect{X: 100, Y: 50, W: 600, H: 400})
	if b := btn.Bounds(); b != (render.Rect{W: 1200, H: 800}) || f.Scale() != 0.5 {
		t.Fatalf("the content is %v at %v", b, f.Scale())
	}
	at := f.LocalToScreen(render.Point{X: 800, Y: 600})
	if at != (render.ScreenPoint{X: 500, Y: 350}) || f.TransformCursor(at) != (render.Point{X: 800, Y: 600}) {
		t.Errorf("800,600 shows at %v, which is %v of the content", at, f.TransformCursor(at))
	}
	if hit := dispatch.HitTest(f, render.Point(at)); hit == nil || hit.ID() != "go" {
		t.Errorf("a click there meets %v", hit)
	}
}

// With room, or for content of any width, the content is where the widget is.
func TestFitWidth_Room(t *testing.T) {
	for _, w := range []int{0, 600, 500} {
		btn := inputs.NewButton("go", "Go")
		f := fitWidth(btn)
		r := render.Rect{X: 100, Y: 50, W: 600, H: 400}
		f.Layout(r)
		f.SetContentWidth(w)
		if btn.Bounds() != r || f.Scale() != 1 {
			t.Errorf("for %d the content is %v at %v", w, btn.Bounds(), f.Scale())
		}
	}
}

// It draws within its bounds, and all the content's width, also after the size changes.
func TestFitWidth_Draws(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	theme.SetTheme(themes.Light())
	btn := inputs.NewButton("go", "Go")
	btn.SetVariant(theme.ButtonFilled)
	f := fitWidth(btn)
	for _, r := range []render.Rect{{X: 20, Y: 20, W: 300, H: 100}, {X: 20, Y: 20, W: 200, H: 60}} {
		f.Layout(r)
		s := canvas.NewCPUSurface(400, 200)
		f.Draw(s)
		inked := func(x, y int) bool { return s.Image().RGBAAt(x, y) != (color.RGBA{}) }
		if !inked(r.X+r.W-10, r.Y+r.H/2) || !inked(r.X+10, r.Y+r.H/2) {
			t.Errorf("in %v the content does not reach both sides", r)
		}
		if inked(r.X-5, r.Y+r.H/2) || inked(r.X+r.W+5, r.Y+r.H/2) || inked(r.X+r.W/2, r.Y+r.H+5) {
			t.Errorf("in %v it draws outside", r)
		}
	}
}

// Without content it has a size and draws nothing, and new content takes the old one's place.
func TestFitWidth_Content(t *testing.T) {
	f := fitWidth(nil)
	r := render.Rect{W: 600, H: 400}
	f.Layout(r)
	f.Draw(canvas.NewCPUSurface(600, 400))
	if n := f.Measure(render.Constraints{MaxW: 600, MaxH: 400}); n.W <= 0 || n.H <= 0 {
		t.Errorf("empty it measures %v", n)
	}
	one, two := inputs.NewButton("one", "1"), inputs.NewButton("two", "2")
	f.AddChild(one)
	f.RemoveChild(one)
	f.AddChild(two)
	f.Layout(r)
	if f.Content() != core.Widget(two) || len(f.Children()) != 1 || two.Bounds().W != 1200 || one.Parent() != nil {
		t.Errorf("it holds %v, %d children, at %v", f.Content(), len(f.Children()), two.Bounds())
	}
}
