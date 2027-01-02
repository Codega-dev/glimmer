package glimmer_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dock"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"

	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/slides"
	_ "github.com/ricochet2200/glimmer/slides/slideedit"
	_ "github.com/ricochet2200/glimmer/uml"
)

// exampleContentCount reports how much content a widget holds, by type:
// the public count that a second Example application must not grow.
func exampleContentCount(w core.Widget) int {
	switch t := w.(type) {
	case *inputs.Stepper:
		return t.Count()
	case *inputs.TabView:
		return t.Stack().Count()
	case *inputs.StackedWidget:
		return t.Count()
	case *inputs.AppShell:
		return t.PageCount()
	case *inputs.ButtonGroup:
		return len(t.Children())
	case *inputs.Badge:
		return t.Count
	case *inputs.Container:
		return len(t.Children())
	case *inputs.Timeline:
		return t.Count()
	case *inputs.IconDropdown:
		return len(t.Options())
	case *inputs.MenuBar:
		return len(t.Children())
	case *inputs.GanttBar:
		if t.Scheduled {
			return 1
		}
		return 0
	case *editors.Editor:
		if t.Source() == "" {
			return 0
		}
		return 1
	case *dock.DockArea:
		if t.Root() != nil {
			return 1
		}
		return 0
	case *graphs.Graph:
		return len(t.Nodes())
	case *inputs.NotificationList:
		// postedItems is unexported; a fresh list's Source is nil and
		// children are the stack host's — count via Children length of
		// the public surface is unstable across layouts, so use the
		// example's own marker: Source stays nil and Open flips on Show.
		if t.Open {
			return 1
		}
		return 0
	}
	return len(w.Children())
}

// examplePicture renders w to a fixed-size CPU surface and returns its
// pixels, for comparing once vs twice applied Examples.
func examplePicture(w core.Widget) []byte {
	surf := canvas.NewCPUSurface(320, 240)
	surf.FillRect(image.Rect(0, 0, 320, 240), color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff})
	natural := w.Measure(render.Constraints{MaxW: 320, MaxH: 240})
	rw, rh := min(natural.W, 320), min(natural.H, 240)
	w.Layout(render.Rect{X: 0, Y: 0, W: rw, H: rh})
	w.Draw(surf)
	out := make([]byte, 0, len(surf.Image().Pix))
	return append(out, surf.Image().Pix...)
}

// TestExamplesAreIdempotent applies every catalog Example twice to a fresh
// instance and requires the same content count and the same picture as
// applying it once.
func TestExamplesAreIdempotent(t *testing.T) {
	for _, entry := range catalog.All() {
		if entry.Example == nil || entry.New == nil {
			continue
		}
		once := entry.New("example-once")
		catalog.ApplyExample(once, entry.Name)
		twice := entry.New("example-twice")
		catalog.ApplyExample(twice, entry.Name)
		catalog.ApplyExample(twice, entry.Name)
		if got, want := exampleContentCount(twice), exampleContentCount(once); got != want {
			t.Errorf("%s: content count after two applications = %d, want %d after one", entry.Name, got, want)
		}
		p1, p2 := examplePicture(once), examplePicture(twice)
		if string(p1) != string(p2) {
			t.Errorf("%s: picture after two applications differs from one", entry.Name)
		}
	}
}
