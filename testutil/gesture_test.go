package testutil

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func newGestureDispatcher(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	d.AttachDragLayer(dnd.NewController())
	return d, si
}

func TestGesture_ButtonClickFires(t *testing.T) {
	btn := inputs.NewButton("gbtn", "OK")
	clicks := 0
	orig := btn.Base().OnClick
	btn.Base().OnClick = func(ev *core.MouseEvent) {
		clicks++
		if orig != nil {
			orig(ev)
		}
	}
	const w, h = 200, 60
	btn.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	b := btn.Bounds()
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	d, si := newGestureDispatcher(t)
	problems := RunGesture(t, btn, w, h, Gesture{Steps: []Step{
		{Kind: GestureMove, X: cx, Y: cy},
		{Kind: GesturePress, X: cx, Y: cy},
		{Kind: GestureRelease, X: cx, Y: cy},
	}}, nil, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	if clicks != 1 {
		t.Fatalf("OnClick fired %d times, want 1", clicks)
	}
}

func TestGesture_TreeRowDragReorders(t *testing.T) {
	tt := inputs.NewTree("gtree")
	tt.SuppressHeader = true
	tt.HideRoot = true
	tt.RowReorder = inputs.RowReorderFlat
	// static2source:ignore — row reorder on a sourced tree needs a
	// MoveSource; this gesture test covers the static reorder path.
	tt.SetRoot(&inputs.TreeNode{Label: "root", Expanded: true, Children: []*inputs.TreeNode{
		{Label: "A"}, {Label: "B"},
	}})

	const w, h = 300, 600
	tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	y0, ok0 := tt.RowCenterY(0)
	y1, ok1 := tt.RowCenterY(1)
	if !ok0 || !ok1 {
		t.Fatalf("RowCenterY before drag: (%d,%v) (%d,%v)", y0, ok0, y1, ok1)
	}
	rowH := y1 - y0
	pressX := tt.Bounds().X + 4
	pressY := y0
	dropX := pressX
	dropY := y1 + rowH/2 - 3
	d, si := newGestureDispatcher(t)
	problems := RunGesture(t, tt, w, h, Gesture{Steps: []Step{
		{Kind: GesturePress, X: pressX, Y: pressY},
		{Kind: GestureMove, X: dropX, Y: dropY},
		{Kind: GestureRelease, X: dropX, Y: dropY},
	}}, nil, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	vis := tt.VisibleNodes()
	if len(vis) != 2 {
		t.Fatalf("visible rows = %d, want 2", len(vis))
	}
	if vis[0].Label != "B" || vis[1].Label != "A" {
		t.Fatalf("order after drag = %q,%q, want B,A", vis[0].Label, vis[1].Label)
	}
}

func TestGesture_WheelScrollsContainer(t *testing.T) {
	c := inputs.NewContainer("gscroll")
	c.SetVariant(theme.ContainerPlain)
	c.OverflowY = inputs.OverflowAuto
	c.AddChild(NewFakeLeaf("gbody", 100, 200))
	const w, h = 100, 50
	d, si := newGestureDispatcher(t)
	problems := RunGesture(t, c, w, h, Gesture{Steps: []Step{
		{Kind: GestureMove, X: 50, Y: 25},
		{Kind: GestureWheel, X: 50, Y: 25, DY: -3},
	}}, nil, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	_, y := c.ScrollOffset()
	if y <= 0 {
		t.Fatalf("ScrollOffset Y = %d after wheel, want > 0", y)
	}
}

func TestGesture_TypedTextReachesTextInput(t *testing.T) {
	ti := inputs.NewTextInput("gti")
	const w, h = 200, 40
	ti.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	b := ti.Bounds()
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	d, si := newGestureDispatcher(t)
	problems := RunGesture(t, ti, w, h, Gesture{Steps: []Step{
		{Kind: GestureMove, X: cx, Y: cy},
		{Kind: GesturePress, X: cx, Y: cy},
		{Kind: GestureRelease, X: cx, Y: cy},
		{Kind: GestureType, Text: "hi"},
	}}, nil, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	if got := ti.Text(); got != "hi" {
		t.Fatalf("Text() = %q, want %q", got, "hi")
	}
}
