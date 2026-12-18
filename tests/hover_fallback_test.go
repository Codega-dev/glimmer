package tests

import (
	"context"
	"image"
	"image/color"
	"sync"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
	"github.com/ricochet2200/glimmer/uml"
)

// TestHoverOnlyAffordancesHaveTouchPaths drives each hover-only affordance
// through real scripted touches on a fresh dispatcher, and asserts the
// affordance becomes visible: ink on
// the frame's image, Visible() for the tooltip, or the painted popup for the
// editor. This is the rule in docs/kb/contributing.md ("Nothing is reachable
// only by hovering"), stated and covered across every widget that used to
// hide an affordance behind hover.
func TestHoverOnlyAffordancesHaveTouchPaths(t *testing.T) {
	t.Run("TooltipLongPress", testHoverTooltipLongPress)
	t.Run("TreeRowActionsAndTrash", testHoverTreeRowActionsAndTrash)
	t.Run("TabViewClose", testHoverTabViewClose)
	t.Run("GraphAndUMLEdgeLabels", testHoverGraphAndUMLEdgeLabels)
	t.Run("ChartReadout", testHoverChartReadout)
	t.Run("BadgeLayerOutline", testHoverBadgeLayerOutline)
	t.Run("EditorHoverPopup", testHoverEditorHoverPopup)
}

// hoverUseLightTheme installs the standard light theme for one headless
// render test and restores the previous theme on cleanup.
func hoverUseLightTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// hoverRunGesture installs a fresh dispatcher and script input for one
// gesture run, restoring both on cleanup, and drives g through RunGesture.
func hoverRunGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture, observe func(testutil.Frame)) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	d.AttachDragLayer(dnd.NewController())
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}
}

// hoverRectHasInk reports whether r holds any pixel differing from its own
// top-left corner — something was painted over the rect's plain background.
func hoverRectHasInk(img *image.RGBA, r image.Rectangle) bool {
	r = r.Intersect(img.Bounds())
	if r.Empty() {
		return false
	}
	bg := img.RGBAAt(r.Min.X, r.Min.Y)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.RGBAAt(x, y) != bg {
				return true
			}
		}
	}
	return false
}

// hoverChangedPixels counts pixels that differ between a and b inside r.
func hoverChangedPixels(a, b *image.RGBA, r image.Rectangle) int {
	r = r.Intersect(a.Bounds()).Intersect(b.Bounds())
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

// hoverImageHasColor reports whether img holds a pixel of exact colour c.
func hoverImageHasColor(img *image.RGBA, c color.RGBA) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) == c {
				return true
			}
		}
	}
	return false
}

// testHoverTooltipLongPress: a finger cannot hover, so resting press reaches
// the anchor's OnLongPress, which shows the tooltip (dispatch/touch_longpress_test.go
// pins the precise frame).
func testHoverTooltipLongPress(t *testing.T) {
	hoverUseLightTheme(t)
	btn := inputs.NewButton("hover-tip-btn", "Info")
	tip := inputs.AttachToolTip(btn, "tip")
	tip.HoverDelay = 5

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 30},
		{Kind: testutil.GestureWait, Frames: dispatch.LongPressFrames},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	sawVisibleAt := -1
	hoverRunGesture(t, btn, 120, 60, g, func(f testutil.Frame) {
		tip.Update()
		if tip.Visible() && sawVisibleAt < 0 {
			sawVisibleAt = f.Index
		}
	})
	if sawVisibleAt < 0 {
		t.Fatal("long-press on the tooltip anchor never made the tooltip Visible")
	}
	if sawVisibleAt != dispatch.LongPressFrames {
		t.Errorf("tooltip became Visible at frame %d, want the long-press frame %d", sawVisibleAt, dispatch.LongPressFrames)
	}
}

// testHoverTreeRowActionsAndTrash: with hover unavailable a tap selects the
// row, and the selected row exposes its floating action widget and Deletable
// trash with ink in their laid-out bounds.
func testHoverTreeRowActionsAndTrash(t *testing.T) {
	hoverUseLightTheme(t)

	const actionPrefix = "hover-tree-act-"
	tt := inputs.NewTree("hover-tree")
	tt.SuppressHeader = true
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.Deletable = true
	tt.SetColumns([]inputs.TreeColumn{
		{Title: "Name", Field: "name", Sizing: inputs.ColumnStretch},
		{Title: "State", Field: "state", Sizing: inputs.ColumnContent},
		{Title: "Action", CellType: "action", Sizing: inputs.ColumnFixed, Width: 72},
	})
	tt.Designer.CellFromType = func(n *inputs.TreeNode, col int, typeName string) core.Widget {
		return inputs.NewButton(actionPrefix+n.Label, "act")
	}
	names := []string{"row0", "row1", "row2"}
	items := make([]inputs.Row, len(names))
	for i, name := range names {
		items[i] = inputs.Row{
			Key:    inputs.RowKey(name),
			Label:  name,
			Texts:  []string{name, "open", ""},
			Record: map[string]any{"name": name, "state": "open"},
		}
	}
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: items,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	tt.SetActionsReveal(inputs.ActionsRevealOnHover)
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 640, H: 240})

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureWait, Frames: 1},
		{Kind: testutil.GestureTouch, ID: 1, X: 20, Y: 14},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	var frames []*image.RGBA
	restActionShown, restTrashShown := false, false
	hoverRunGesture(t, tt, 640, 240, g, func(f testutil.Frame) {
		frames = append(frames, f.Image)
		if f.Index == 0 {
			if w := core.FindByID(tt, actionPrefix+"row0"); w != nil && !w.Bounds().IsEmpty() {
				restActionShown = true
			}
			if w := core.FindByID(tt, tt.ID()+"-del"); w != nil && !w.Bounds().IsEmpty() {
				restTrashShown = true
			}
		}
	})
	if len(frames) < 3 {
		t.Fatalf("gesture rendered %d frames, want at least 3", len(frames))
	}
	if restActionShown {
		t.Error("precondition: row0's action was shown before any tap")
	}
	if restTrashShown {
		t.Error("precondition: a trash button was shown before any tap")
	}

	final := frames[len(frames)-1]
	act := core.FindByID(tt, actionPrefix+"row0")
	if act == nil {
		t.Fatal("tap on row0 did not expose its row-action widget")
	}
	trash := core.FindByID(tt, tt.ID()+"-del")
	if trash == nil {
		t.Fatal("tap on row0 did not expose the selected row's trash button")
	}
	for _, item := range []struct {
		name string
		w    core.Widget
	}{
		{"row action", act},
		{"trash", trash},
	} {
		b := item.w.Bounds()
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s %q has empty bounds %+v after the tap", item.name, item.w.ID(), b)
		}
		r := image.Rect(b.X, b.Y, b.Right(), b.Bottom())
		if !hoverRectHasInk(final, r) {
			t.Errorf("%s painted no ink in %v on the frame after the tap", item.name, r)
		}
	}
}

// testHoverTabViewClose: a finger cannot hover, so every closable tab paints
// its close glyph, including the inactive tab whose × normally waits for hover.
func testHoverTabViewClose(t *testing.T) {
	hoverUseLightTheme(t)
	tv := inputs.NewTabView("hover-tv")
	tv.Closable = true
	tv.AddTab("One", core.NewBaseWidget("one"))
	tv.AddTab("Two", core.NewBaseWidget("two"))

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureWait, Frames: 1},
		{Kind: testutil.GestureTouch, ID: 1, X: 300, Y: 160},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	var frames []*image.RGBA
	hoverRunGesture(t, tv, 320, 200, g, func(f testutil.Frame) {
		frames = append(frames, f.Image)
	})
	if len(frames) < 3 {
		t.Fatalf("gesture rendered %d frames, want at least 3", len(frames))
	}
	cb := core.FindByID(tv, "hover-tv_close_1")
	if cb == nil {
		t.Fatal("inactive tab has no close button widget")
	}
	b := cb.Bounds()
	if b.IsEmpty() {
		t.Fatal("inactive tab close button has empty bounds")
	}
	r := image.Rect(b.X, b.Y, b.Right(), b.Bottom())
	final := frames[len(frames)-1]
	if !hoverRectHasInk(final, r) {
		t.Errorf("inactive tab's close glyph painted no ink in %v after a touch", r)
	}
}

// hoverEdgeLabelBox returns the screen rect in which an edge's text label
// draws, matching the geometry graphs/edge_labels draw with.
func hoverEdgeLabelBox(anchorX, baselineY int, text string) image.Rectangle {
	w := render.MeasureUITextWidth(text)
	x := anchorX - w/2
	return image.Rect(x-1, baselineY-14, x+w+1, baselineY+4)
}

// testHoverGraphAndUMLEdgeLabels: with EdgeLabelsOnHover and hover
// unavailable, tapping a node selects it and draws the labels of its edges;
// the unrelated edge's labels stay hidden. Both the raw Graph and the UML
// Diagram that wraps one are driven through the dispatcher.
func testHoverGraphAndUMLEdgeLabels(t *testing.T) {
	hoverUseLightTheme(t)

	addFixture := func(g *graphs.Graph) {
		g.EdgeLabelsOnHover = true
		for _, n := range []*graphs.GraphNode{
			{NodeID: "a", X: 20, Y: 40, W: 40, H: 40},
			{NodeID: "b", X: 260, Y: 40, W: 40, H: 40},
			{NodeID: "c", X: 20, Y: 200, W: 40, H: 40},
			{NodeID: "d", X: 260, Y: 200, W: 40, H: 40},
		} {
			if err := g.AddNode(n); err != nil {
				t.Fatalf("AddNode(%s): %v", n.NodeID, err)
			}
		}
		if err := g.AddEdge(&graphs.GraphEdge{
			FromID: "a", ToID: "b", Style: graphs.EdgeStraight,
			Label: "ab", SourceLabel: "src", TargetLabel: "dst",
		}); err != nil {
			t.Fatalf("AddEdge(a-b): %v", err)
		}
		if err := g.AddEdge(&graphs.GraphEdge{
			FromID: "c", ToID: "d", Style: graphs.EdgeStraight,
			Label: "cd", SourceLabel: "csrc", TargetLabel: "cdst",
		}); err != nil {
			t.Fatalf("AddEdge(c-d): %v", err)
		}
	}

	gesture := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureWait, Frames: 1},
		{Kind: testutil.GestureTouch, ID: 1, X: 40, Y: 60},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	checkSelectedLabels := func(t *testing.T, label string, frames []*image.RGBA) {
		t.Helper()
		if len(frames) < 3 {
			t.Fatalf("%s: gesture rendered %d frames, want at least 3", label, len(frames))
		}
		before, after := frames[0], frames[len(frames)-1]
		selected := []image.Rectangle{
			hoverEdgeLabelBox(160, 56, "ab"),
			hoverEdgeLabelBox(74, 68, "src"),
			hoverEdgeLabelBox(246, 68, "dst"),
		}
		for _, box := range selected {
			if n := hoverChangedPixels(before, after, box); n == 0 {
				t.Errorf("%s: tapping node a drew no edge-label ink in %v", label, box)
			}
		}
		unrelated := []image.Rectangle{
			hoverEdgeLabelBox(160, 216, "cd"),
			hoverEdgeLabelBox(74, 228, "csrc"),
			hoverEdgeLabelBox(246, 228, "cdst"),
		}
		for _, box := range unrelated {
			if n := hoverChangedPixels(before, after, box); n != 0 {
				t.Errorf("%s: unrelated edge label drew %d pixels in %v", label, n, box)
			}
		}
	}

	drive := func(label string, root core.Widget) {
		root.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 320})
		var frames []*image.RGBA
		hoverRunGesture(t, root, 400, 320, gesture, func(f testutil.Frame) {
			frames = append(frames, f.Image)
		})
		checkSelectedLabels(t, label, frames)
	}
	g := graphs.NewGraph("hover-graph")
	addFixture(g)
	drive("graph", g)
	d := uml.NewDiagram("hover-uml")
	addFixture(d.Graph())
	drive("uml", d)
}

// testHoverChartReadout: with hover unavailable a tap pins the crosshair
// read-out at the tapped point, and the lift's hover leave does not clear it.
func testHoverChartReadout(t *testing.T) {
	hoverUseLightTheme(t)
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	times := make([]time.Time, 5)
	for i := range times {
		times[i] = base.Add(time.Duration(i) * time.Minute)
	}
	c := charts.NewChart("hover-chart")
	c.ShowCrosshair = true
	c.Layers = []charts.Layer{{Mark: charts.MarkLine, X: "time", Y: "value"}}
	c.SetFrames(data.NewFrame("f",
		data.TimeField("time", times),
		data.NumberField("value", []float64{10, 20, 30, 40, 50}),
	))

	const w, h = 640, 300
	const tapX, tapY = 320, 150
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureWait, Frames: 1},
		{Kind: testutil.GestureTouch, ID: 1, X: tapX, Y: tapY},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	var frames []*image.RGBA
	hoverRunGesture(t, c, w, h, g, func(f testutil.Frame) {
		frames = append(frames, f.Image)
	})
	if len(frames) < 3 {
		t.Fatalf("gesture rendered %d frames, want at least 3", len(frames))
	}
	before, after := frames[0], frames[len(frames)-1]
	// The crosshair draws a vertical rule at the tapped x across the plot.
	probe := image.Rect(tapX-2, 20, tapX+3, h-20)
	if n := hoverChangedPixels(before, after, probe); n == 0 {
		t.Errorf("a tap in the plot raised no crosshair ink in %v", probe)
	}
}

// hoverScene lays its children out at explicit rects so a BadgeLayer target
// can sit away from the layer's edges.
type hoverScene struct {
	*core.BaseWidget
	kids  []core.Widget
	rects []render.Rect
}

func newHoverScene() *hoverScene {
	return &hoverScene{BaseWidget: core.NewBaseWidget("hover-scene")}
}

func (s *hoverScene) add(w core.Widget, r render.Rect) core.Widget {
	w.SetParent(s)
	s.kids = append(s.kids, w)
	s.rects = append(s.rects, r)
	return w
}

func (s *hoverScene) Children() []core.Widget { return s.kids }

func (s *hoverScene) Measure(c render.Constraints) render.Size {
	return render.Size{W: c.MaxW, H: c.MaxH}
}

func (s *hoverScene) Layout(r render.Rect) {
	s.SetBounds(r)
	for i, k := range s.kids {
		q := s.rects[i]
		k.Layout(render.Rect{X: r.X + q.X, Y: r.Y + q.Y, W: q.W, H: q.H})
	}
}

// testHoverBadgeLayerOutline: with hover unavailable, tapping a badge pins
// the outline around its target; the badge sits on the scene from the Start.
func testHoverBadgeLayerOutline(t *testing.T) {
	hoverUseLightTheme(t)
	const layerW, layerH = 200, 120
	s := newHoverScene()
	targetRect := render.Rect{X: 30, Y: 30, W: 110, H: 50}
	target := s.add(core.NewBaseWidget("hover-target"), targetRect)
	b := inputs.NewBadge("hover-badge")
	b.SetCount(1)
	layer := inputs.NewBadgeLayer("hover-layer", s)
	layer.Mark(target, b, nil)
	layer.Layout(render.Rect{X: 0, Y: 0, W: layerW, H: layerH})

	kids := layer.Children()
	if len(kids) < 3 {
		t.Fatalf("layer has %d children, want content, pad and badge", len(kids))
	}
	pad, ok := kids[len(kids)-2].(*core.BaseWidget)
	if !ok {
		t.Fatalf("expected the hit pad immediately before the badge, got %T", kids[len(kids)-2])
	}
	pc := pad.Bounds()
	tapX, tapY := pc.X+pc.W/2, pc.Y+pc.H/2

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureWait, Frames: 1},
		{Kind: testutil.GestureTouch, ID: 1, X: tapX, Y: tapY},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	var frames []*image.RGBA
	hoverRunGesture(t, layer, layerW, layerH, g, func(f testutil.Frame) {
		frames = append(frames, f.Image)
	})
	if len(frames) < 3 {
		t.Fatalf("gesture rendered %d frames, want at least 3", len(frames))
	}
	before, after := frames[0], frames[len(frames)-1]
	midY := targetRect.Y + targetRect.H/2
	edge := image.Rect(targetRect.X-6, midY-8, targetRect.X+8, midY+8)
	if n := hoverChangedPixels(before, after, edge); n == 0 {
		t.Errorf("tapping the badge drew no outline ink on the target edge in %v", edge)
	}
}

// testHoverEditorHoverPopup: with hover unavailable a long-press at a word
// opens the editor's hover popup with the HoverProvider's text. The popup is
// painted with a distinctive surface colour so its ink is unmistakable.
func testHoverEditorHoverPopup(t *testing.T) {
	popupInk := color.RGBA{R: 0x01, G: 0xfe, B: 0x02, A: 0xff}
	prev := theme.Active()
	th := themes.Light()
	th.Editor.HoverPopupSurface = popupInk
	th.Editor.HoverPopupBorder = popupInk
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })

	e := editors.NewEditorFromSource("hover-editor", "func foo() {}", editors.PlainTextFlavor{})
	t.Cleanup(e.Close)
	const want = "hover fallback docs"
	called := make(chan struct{})
	var once sync.Once
	e.HoverProvider = func(ctx context.Context, root editors.Node, pos editors.Position) string {
		once.Do(func() { close(called) })
		return want
	}

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 100, Y: 62},
		{Kind: testutil.GestureWait, Frames: dispatch.LongPressFrames},
		{Kind: testutil.GestureWait, Frames: 4},
		{Kind: testutil.GestureLift, ID: 1},
		{Kind: testutil.GestureWait, Frames: 1},
	}}
	popupSeen := false
	providerChecked := false
	hoverRunGesture(t, e, 320, 260, g, func(f testutil.Frame) {
		if hoverImageHasColor(f.Image, popupInk) {
			popupSeen = true
		}
		if f.Index >= dispatch.LongPressFrames && !providerChecked {
			providerChecked = true
			select {
			case <-called:
				// The provider returned on its goroutine; give the install
				// and Repaint a moment so the next frame paints the popup.
				time.Sleep(20 * time.Millisecond)
			case <-time.After(2 * time.Second):
				t.Error("long-press never called the editor's HoverProvider")
			}
		}
	})
	if !popupSeen {
		t.Fatal("long-press never painted the hover popup")
	}
}
