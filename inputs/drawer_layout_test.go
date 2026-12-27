package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestDrawerChildrenFillContent(t *testing.T) {
	d := NewDrawer("d")
	d.Open = true
	d.slide = 1
	a := NewContainer("a")
	b := NewContainer("b")
	d.AddChild(a)
	d.AddChild(b)

	d.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 400})

	for _, ch := range []struct {
		name string
		w    *Container
	}{
		{"a", a},
		{"b", b},
	} {
		got := ch.w.Bounds()
		want := render.Rect{X: 0, Y: 0, W: 240, H: 400}
		if got != want {
			t.Errorf("child %s bounds: got %+v, want %+v (full content rect)", ch.name, got, want)
		}
	}
}

func TestDrawerChildrenFillContentWithHandle(t *testing.T) {
	d := NewDrawer("d")
	d.Open = true
	d.slide = 1
	d.Anchor = DrawerBottom
	d.ShowHandle = true
	child := NewContainer("child")
	d.AddChild(child)

	d.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 400})

	inset := drawerHandlePad() + drawerHandleH() + drawerHandlePad()
	want := render.Rect{X: 0, Y: inset, W: 240, H: 400 - inset}
	if got := child.Bounds(); got != want {
		t.Errorf("child bounds with Bottom handle: got %+v, want %+v (handle inset reserved)", got, want)
	}
}
