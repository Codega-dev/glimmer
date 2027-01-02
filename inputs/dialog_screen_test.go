package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"image/color"
)

// checkOpensOnScreen shows w in a dialog on a screen of 1400x900 and checks that
// each of open puts its own dialog on that screen, not in the card of the first.
func checkOpensOnScreen(t *testing.T, w core.Widget, open map[string]func()) {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachOverlayLayer(overlay.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	host := dialogs.NewDialog("host")
	host.SetContent(w)
	host.Show(1400, 900)
	for name, fn := range open {
		fn()
		shown := overlay.Widgets()
		top, ok := shown[len(shown)-1].(interface {
			ScreenSize() (w, h int)
			Close()
		})
		if !ok || len(shown) != 2 {
			t.Errorf("%s: %d dialogs are shown, want 2", name, len(shown))
			continue
		}
		if w, h := top.ScreenSize(); w != 1400 || h != 900 {
			t.Errorf("%s: opened on a screen of %dx%d", name, w, h)
		}
		top.Close()
	}
}

func TestColorPicker_OpensOnTheScreenFromADialog(t *testing.T) {
	f := NewColorField("f")
	p := NewColorPickerDialog("p")
	checkOpensOnScreen(t, f, map[string]func(){
		"color picker": func() { p.Open(f, color.RGBA{A: 0xff}, func(color.RGBA) {}) },
	})
}

// A popover is the top of its own tree as a dialog is.
func TestDialog_OpensOnTheScreenFromAPopover(t *testing.T) {
	content := newFixed("content", 80, 90)
	pop := NewPopover("pop", newAnchor(render.Rect{X: 10, Y: 20, W: 100, H: 40}), content)
	pop.Draw(canvas.NewCPUSurface(700, 500))
	if w, h := dialogs.ScreenOf(content); w != 700 || h != 500 {
		t.Errorf("the screen of a popover's content is %dx%d", w, h)
	}
}
