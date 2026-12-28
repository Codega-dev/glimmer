package tests

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/mainwindow"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
)

// A live window draws a frame, and lays one out, only when something was
// invalidated, so a widget that marks itself on every pass keeps the whole
// window redrawing at the frame rate. These sweeps hold every catalog widget
// and every scene to the rule in docs/kb/core-widget-model.md: a settled tree
// marks nothing, at write and at read access.
//
// The usual mistake is a setter called from Layout, Update or Draw that
// repaints without checking that anything changed.

// animatesByDesign names the catalog widgets and scenes that keep drawing while
// they are shown, because that is what they are for. A name listed here that
// goes idle fails, so the list cannot hide a widget that stopped moving.
var animatesByDesign = map[string]string{
	"Skeleton":                "the shimmer runs until the content replaces it",
	"skeleton-text":           "the shimmer runs until the content replaces it",
	"skeleton-rect":           "the shimmer runs until the content replaces it",
	"skeleton-circle":         "the shimmer runs until the content replaces it",
	"kanban-loading":          "its lanes hold skeletons until the source answers",
	"button-loading":          "the spinner turns while the button is loading",
	"button-loading-outlined": "the spinner turns while the button is loading",
}

// opensFromLayout names the scenes that call Dialog.Show from their own Layout,
// so each pass opens the dialog again. The scene never settles, whatever the
// dialog does; TestIdleSweep_OpenDialog covers a dialog opened once.
var opensFromLayout = map[string]bool{
	"colorpicker-dialog-custom":       true,
	"colorpicker-dialog-themes":       true,
	"colorpicker-dialog-nolink":       true,
	"dialog-basic":                    true,
	"dialog-scrollable":               true,
	"dialog-form":                     true,
	"dialog-fullscreen":               true,
	"dialog-size-xs":                  true,
	"dialog-size-md":                  true,
	"dialog-non-modal":                true,
	"dialog-layout-host":              true,
	"editor-link-dialog":              true,
	"editor-image-dialog":             true,
	"editor-image-dialog-inline-data": true,
}

var idleAccesses = []core.Access{core.AccessWrite, core.AccessRead}

func TestIdleSweep_Catalog(t *testing.T) {
	for _, e := range catalog.All() {
		t.Run(e.Name, func(t *testing.T) {
			for _, a := range idleAccesses {
				reportIdle(t, e.Name, idleProblems(e.New("idle-"+e.Name), 640, 480, a, nil))
			}
		})
	}
}

func TestSceneSweep_GoesIdle(t *testing.T) {
	for _, a := range idleAccesses {
		t.Run(a.String(), func(t *testing.T) {
			sweep(t, "idle", func(s scenes.Scene) []string {
				if opensFromLayout[s.Name] {
					return nil
				}
				problems := idleProblems(build(s), s.W, s.H, a, nil)
				if why, ok := animatesByDesign[s.Name]; ok {
					if len(problems) == 0 {
						return []string{fmt.Sprintf("listed as animating (%s) but it goes idle now; delete the entry", why)}
					}
					return nil
				}
				return problems
			})
		})
	}
}

// TestIdleSweep_OpenDialog opens one dialog of fields once, as a host does, and
// requires the window to go quiet behind it.
func TestIdleSweep_OpenDialog(t *testing.T) {
	for _, a := range idleAccesses {
		d := dialogs.NewDialog("idle-dialog")
		d.Title = "Add people"
		d.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
		chips := inputs.NewChipInput("idle-dialog-chips")
		chips.SetValues([]string{"jane@acme.com"})
		d.AddChild(chips)
		d.AddChild(inputs.NewNumberInput("idle-dialog-number"))
		d.AddChild(inputs.NewNotice("idle-dialog-notice", "They get an email."))
		d.SetAccess(a)
		reportIdle(t, "", idleProblems(inputs.NewLabel("page", "Page"), 640, 480, a, func() { d.Show(640, 480) }))
	}
}

// TestIdleSweep_KanbanLoading holds the loading board to what its entry in
// animatesByDesign says: only the skeletons keep it drawing. Without their
// shimmer it goes idle, and so it does once the wait for the source is over.
func TestIdleSweep_KanbanLoading(t *testing.T) {
	for _, s := range scenes.All() {
		if s.Name != "kanban-loading" {
			continue
		}
		for _, a := range idleAccesses {
			still := build(s)
			if n := stopSkeletons(still); n == 0 {
				t.Fatal("the loading board holds no skeleton")
			}
			reportIdle(t, "", idleProblems(still, s.W, s.H, a, nil))

			answered := build(s).(*inputs.Kanban)
			reportIdle(t, "", idleProblems(answered, s.W, s.H, a, func() { answered.SetSource(nil) }))
		}
		return
	}
	t.Fatal("no kanban-loading scene")
}

// stopSkeletons turns off the animation of every skeleton under w and returns
// how many there are.
func stopSkeletons(w core.Widget) int {
	n := 0
	if s, ok := w.(*inputs.Skeleton); ok {
		s.Animation = inputs.SkeletonAnimationNone
		n++
	}
	for _, c := range w.Children() {
		n += stopSkeletons(c)
	}
	return n
}

// TestIdleSweep_ListsNameRealWidgets fails when an exemption outlives what it
// names.
func TestIdleSweep_ListsNameRealWidgets(t *testing.T) {
	real := map[string]bool{}
	for _, e := range catalog.All() {
		real[e.Name] = true
	}
	for _, s := range scenes.All() {
		real[s.Name] = true
	}
	for name := range animatesByDesign {
		if !real[name] {
			t.Errorf("animatesByDesign names %q, which is neither a catalog widget nor a scene", name)
		}
	}
	for name := range opensFromLayout {
		if !real[name] {
			t.Errorf("opensFromLayout names %q, which is not a scene", name)
		}
	}
}

func reportIdle(t *testing.T, name string, problems []string) {
	t.Helper()
	why, animates := animatesByDesign[name]
	switch {
	case animates && len(problems) == 0:
		t.Errorf("listed as animating (%s) but it goes idle now; delete the entry", why)
	case !animates && len(problems) > 0:
		t.Error(strings.Join(problems, "\n"))
	}
}

// idleProblems hosts w in a small tree at access a and runs frames with no
// input until a run of them invalidates nothing: nil when that happens, else
// the widgets that kept marking and the calls that marked them. open, when set,
// runs once after the first frame.
//
// Every frame lays the tree out, which a live window skips while nothing is
// invalidated: one pass that marks is enough to keep a live window going, so
// the sweep asks about every pass. It draws only what a live window would.
func idleProblems(w core.Widget, width, height int, a core.Access, open func()) []string {
	const quietRun, maxFrames = 5, 60

	now := time.Date(2026, time.May, 28, 9, 30, 0, 0, time.UTC)
	defer clock.Set(func() time.Time { return now })()
	defer dispatch.SetActiveDispatcher(dispatch.ActiveDispatcher())

	host := inputs.NewContainer("idle-host")
	host.SetVariant(theme.ContainerPlain)
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(w)
	host.SetAccess(a)
	mw := mainwindow.NewMainWindow(host)
	defer mw.Close()
	in := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(in)
	defer dispatch.SetInputSource(prevIn)

	surf := canvas.NewCPUSurface(width, height)
	var drawn uint64
	frame := func() (marked bool) {
		now = now.Add(time.Second / 60)
		gen := core.FrameGeneration()
		mw.MeasureAndLayout(width, height)
		mw.UpdateRoot()
		if g := core.FrameGeneration(); g != drawn {
			drawn = g // taken before drawing: a mark made by Draw costs another frame
			mw.DrawSurface(surf)
		}
		in.NextFrame()
		return core.FrameGeneration() != gen
	}
	frame()
	if open != nil {
		open()
	}
	for n, quiet := 0, 0; n < maxFrames; n++ {
		if frame() {
			quiet = 0
		} else if quiet++; quiet == quietRun {
			return nil
		}
	}

	core.PerfSample()
	core.SetPerfTracing(true)
	defer core.SetPerfTracing(false)
	const traced, shown = 10, 4
	for n := 0; n < traced; n++ {
		frame()
	}
	out := []string{fmt.Sprintf("never went idle in %d frames at %s access: something invalidates every frame", maxFrames, a)}
	for i, m := range core.PerfSample() {
		if i == shown {
			break
		}
		out = append(out, fmt.Sprintf("%s marked via %s x%d in %d frames:\n%s", m.ID, m.Mark, m.Marks, traced, m.Stack))
	}
	return out
}
