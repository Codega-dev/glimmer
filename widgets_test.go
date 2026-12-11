package glimmer_test

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// drawSize is the offscreen image used by smoke-test draws. Big enough that
// every widget's natural size fits with margin.
const drawSize = 200

// smokeTest runs construct → measure → layout on a freshly-themed widget and
// verifies the bounds are non-zero. It also calls Draw, but recovers from
// panics caused by Ebiten's "command queue not available" guard — that
// limitation only fires outside of RunGame and isn't a widget bug.
func smokeTest(t *testing.T, name string, w core.Widget) {
	t.Helper()
	natural := w.Measure(render.Constraints{MaxW: drawSize, MaxH: drawSize})
	if natural.W <= 0 || natural.H <= 0 {
		t.Fatalf("%s: expected non-zero natural size, got %+v", name, natural)
	}
	w.Layout(render.Rect{X: 0, Y: 0, W: drawSize, H: drawSize})
	if w.Bounds().IsEmpty() {
		t.Fatalf("%s: bounds empty after Layout", name)
	}
	img := ebiten.NewImage(drawSize, drawSize)
	defer func() {
		if r := recover(); r != nil {
			// drawRoundedFilled (used by checkbox/radio indicators) calls
			// At/Set on the screen image, which Ebiten only permits while
			// a game is running. We don't have one in unit tests; treat
			// that specific panic as expected and let other panics fail
			// the test.
			if !isEbitenQueuePanic(r) {
				panic(r)
			}
		}
	}()
	w.Draw(gpu.NewEbitenSurface(img))
}

// isEbitenQueuePanic recognizes the "command queue is not available" panic
// that Ebiten throws when ReadPixels/At is called outside of RunGame.
func isEbitenQueuePanic(r interface{}) bool {
	s, ok := r.(string)
	if !ok {
		if e, ok := r.(error); ok {
			s = e.Error()
		} else {
			return false
		}
	}
	return s != "" && (containsString(s, "command queue is not available") || containsString(s, "ReadPixels"))
}

func containsString(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestLabel_Smoke(t *testing.T) { smokeTest(t, "Label", inputs.NewLabel("l", "hello")) }

func TestButton_Smoke(t *testing.T) {
	smokeTest(t, "Button", inputs.NewButton("b", "click"))
}

func TestTextInput_Smoke(t *testing.T) {
	ti := inputs.NewTextInput("ti")
	ti.SetText("abc")
	smokeTest(t, "TextInput", ti)
}

func TestCheckbox_Smoke(t *testing.T) {
	cb := inputs.NewCheckbox("cb", []string{"one", "two", "three"})
	cb.Selected[0] = true
	smokeTest(t, "Checkbox", cb)
}

func TestRadioButton_Smoke(t *testing.T) {
	rb := inputs.NewRadioButton("rb", []string{"a", "b", "c"})
	rb.SelectedIndex = 1
	smokeTest(t, "RadioButton", rb)
}

func TestComboBox_Smoke(t *testing.T) {
	smokeTest(t, "ComboBox", inputs.NewComboBox("cmb", []string{"x", "y"}))
}

func TestContainer_Smoke(t *testing.T) {
	c := inputs.NewContainer("c")
	c.Layout(render.Rect{X: 0, Y: 0, W: drawSize, H: drawSize})
	if c.Bounds().IsEmpty() {
		t.Fatalf("container bounds empty after Layout")
	}
	img := ebiten.NewImage(drawSize, drawSize)
	defer func() {
		if r := recover(); r != nil && !isEbitenQueuePanic(r) {
			panic(r)
		}
	}()
	c.Draw(gpu.NewEbitenSurface(img))
}

func TestSpacer_Smoke(t *testing.T) {
	s := inputs.NewSpacer("s")
	s.SetMinSize(20, 10)
	if got := s.Measure(render.Constraints{MaxW: 100, MaxH: 100}); got.W != 20 || got.H != 10 {
		t.Fatalf("spacer should clamp to min, got %+v", got)
	}
}

func TestProgressBar_Smoke(t *testing.T) {
	p := inputs.NewProgressBar("p")
	p.Value = 0.5
	smokeTest(t, "ProgressBar", p)
}

func TestProgressBar_Indeterminate(t *testing.T) {
	p := inputs.NewProgressBar("p")
	p.Indeterminate = true
	for i := 0; i < 5; i++ {
		p.Update()
	}
	smokeTest(t, "ProgressBar/Indeterminate", p)
}

func TestProgressBar_Buffered(t *testing.T) {
	p := inputs.NewProgressBar("p")
	p.Buffered = true
	p.Value = 0.3
	p.ValueBuffer = 0.6
	smokeTest(t, "ProgressBar/Buffered", p)
}

func TestCircularProgress_Smoke(t *testing.T) {
	c := inputs.NewCircularProgress("c")
	c.Value = 0.4
	smokeTest(t, "CircularProgress", c)
}

func TestCircularProgress_Indeterminate(t *testing.T) {
	c := inputs.NewCircularProgress("c")
	c.Indeterminate = true
	for i := 0; i < 5; i++ {
		c.Update()
	}
	smokeTest(t, "CircularProgress/Indeterminate", c)
}

func TestSlider_Smoke(t *testing.T) {
	s := inputs.NewSlider("s")
	s.Min = 0
	s.Max = 10
	s.SetValue(3)
	smokeTest(t, "Slider", s)
}

func TestTabView_SelectFiresOnChange(t *testing.T) {
	tv := inputs.NewTabView("tv")
	tv.AddTab("a", inputs.NewLabel("la", "A"))
	tv.AddTab("b", inputs.NewLabel("lb", "B"))
	called := -1
	tv.SubscribeTabChanged(func(i int) { called = i })
	tv.Select(1)
	if called != 1 {
		t.Fatalf("SubscribeTabChanged should fire with 1, got %d", called)
	}
	if tv.Active() != 1 {
		t.Fatalf("Active should be 1, got %d", tv.Active())
	}
}

func TestTabView_StackHoldsActivePage(t *testing.T) {
	tv := inputs.NewTabView("tv")
	a := inputs.NewLabel("la", "A")
	b := inputs.NewLabel("lb", "B")
	tv.AddTab("a", a)
	tv.AddTab("b", b)
	kids := tv.Children()
	// Tab buttons + the integrated stack = 3 entries.
	if len(kids) != 3 {
		t.Fatalf("expected 3 children (2 tab buttons + stack), got %d", len(kids))
	}
	stack, ok := kids[2].(*inputs.StackedWidget)
	if !ok {
		t.Fatalf("expected stacked widget at index 2, got %T", kids[2])
	}
	if stack.ActivePage() != core.Widget(a) {
		t.Fatalf("expected stack active page = a, got %v", stack.ActivePage())
	}
	tv.Select(1)
	if stack.ActivePage() != core.Widget(b) {
		t.Fatalf("expected stack active page = b after Select(1), got %v", stack.ActivePage())
	}
}

func TestTabView_StackChangePropagatesToStrip(t *testing.T) {
	tv := inputs.NewTabView("tv")
	tv.AddTab("a", inputs.NewLabel("la", "A"))
	tv.AddTab("b", inputs.NewLabel("lb", "B"))
	called := -1
	tv.SubscribeTabChanged(func(i int) { called = i })
	tv.Stack().Select(1)
	if called != 1 {
		t.Fatalf("driving the stack directly should propagate to SubscribeTabChanged, got %d", called)
	}
	if !tv.HeaderButton(1).Checked() {
		t.Fatalf("strip button #1 should be checked after stack switch")
	}
	if tv.HeaderButton(0).Checked() {
		t.Fatalf("strip button #0 should be unchecked after stack switch")
	}
}

func TestSplitter_RatioClampedAndChildrenLaidOut(t *testing.T) {
	s := inputs.NewSplitter("s", inputs.SplitterVertical)
	left := inputs.NewLabel("l", "left")
	right := inputs.NewLabel("r", "right")
	s.SetChildren(left, right)
	s.Ratio = 0.3
	s.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	if left.Bounds().W <= 0 || right.Bounds().W <= 0 {
		t.Fatalf("both children should have positive width, got L=%v R=%v", left.Bounds(), right.Bounds())
	}
	if left.Bounds().W >= right.Bounds().W {
		t.Fatalf("left should be narrower at ratio=0.3, got L=%d R=%d", left.Bounds().W, right.Bounds().W)
	}
}

func TestMenu_ShowHide(t *testing.T) {
	m := inputs.NewMenu("m", []menus.MenuItem{{Label: "X"}, {Label: "Y"}})
	m.Show(render.Point{X: 10, Y: 10})
	if !m.IsOpen() {
		t.Fatalf("menu should be open after Show")
	}
	m.Hide()
	if m.IsOpen() {
		t.Fatalf("menu should not be open after Hide")
	}
}

func TestDialog_VisibilityToggles(t *testing.T) {
	d := dialogs.NewDialog("d")
	d.SetContent(inputs.NewLabel("body", "hi"))
	d.Show(400, 300)
	if !d.IsOpen() {
		t.Fatalf("dialog should be open after Show")
	}
	dismissed := false
	d.SubscribeDismissed(func() { dismissed = true })
	d.Close()
	if !dismissed {
		t.Fatalf("OnDismiss should fire")
	}
	if d.IsOpen() {
		t.Fatalf("dialog should not be open after Close")
	}
}

func TestContainerScroll_WheelScrolls(t *testing.T) {
	sa := inputs.NewContainer("sa")
	sa.OverflowY = inputs.OverflowAuto
	tall := core.NewBaseWidget("tall")
	tall.SetMinSize(100, 1000)
	sa.AddChild(tall)
	sa.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 100})
	sa.OnWheel(&core.WheelEvent{DY: -5})
	if _, y := sa.ScrollOffset(); y <= 0 {
		t.Fatalf("expected positive offset after wheel scroll, got %d", y)
	}
}

func TestList_SelectionUpdates(t *testing.T) {
	lv := inputs.NewList("lv")
	lv.SetSource(&inputs.SliceSource[inputs.Row]{Items: []inputs.Row{
		{Key: "a", Label: "a"},
		{Key: "b", Label: "b"},
		{Key: "c", Label: "c"},
	}, Key: func(r inputs.Row) inputs.RowKey {
		return r.Key
	}, Row: func(r inputs.Row) inputs.Row {
		return r
	}})
	rh := lv.RowHeightPx()
	lv.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 3 * rh})
	var called *inputs.TreeNode
	lv.SubscribeSelectionChanged(func(n *inputs.TreeNode) { called = n })
	// Click the middle of row 1 (b).
	lv.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: rh + rh/2}})
	if called == nil || called.Label != "b" {
		t.Fatalf("expected select(b), got %v", called)
	}
	if !lv.IsSelected(called) {
		t.Fatalf("Selected[b] should be true")
	}
}

func TestTree_FlattenAndExpand(t *testing.T) {
	tv := inputs.NewTree("tv")
	kids := map[inputs.RowKey][]inputs.Row{"b": []inputs.Row{
		{Key: "b1", Label: "b1"},
	}}
	tv.SetSource(&inputs.SliceSource[inputs.Row]{Items: []inputs.Row{
		{Key: "a", Label: "a"},
		{Key: "b", Label: "b", HasKids: true},
	}, Key: func(r inputs.Row) inputs.RowKey {
		return r.Key
	}, Row: func(r inputs.Row) inputs.Row {
		return r
	}, Kids: func(r inputs.Row) []inputs.Row {
		return kids[r.Key]
	}})
	if got := len(tv.VisibleNodes()); got != 2 {
		t.Fatalf("expected 2 visible rows (a, b), got %d", got)
	}
	for _, n := range tv.VisibleNodes() {
		if tv.RowKeyOf(n) == "b" {
			tv.ToggleExpand(n)
		}
	}
	if got := len(tv.VisibleNodes()); got != 3 {
		t.Fatalf("expected 3 visible rows after expanding b, got %d", got)
	}
}

func TestStackedWidget_SelectFiresOnChangeAndSwapsActivePage(t *testing.T) {
	sw := inputs.NewStackedWidget("sw")
	a := inputs.NewLabel("a", "A")
	b := inputs.NewLabel("b", "B")
	sw.AddPage(a)
	sw.AddPage(b)
	if sw.ActivePage() != core.Widget(a) {
		t.Fatalf("expected first page active by default, got %v", sw.ActivePage())
	}
	called := -1
	sw.SubscribePageChanged(func(i int) { called = i })
	sw.Select(1)
	if called != 1 {
		t.Fatalf("OnChange should fire with 1, got %d", called)
	}
	if sw.ActivePage() != core.Widget(b) {
		t.Fatalf("expected second page active after Select(1)")
	}
}

func TestStackedWidget_OnlyActivePageInChildren(t *testing.T) {
	sw := inputs.NewStackedWidget("sw")
	a := inputs.NewLabel("a", "A")
	b := inputs.NewLabel("b", "B")
	sw.AddPage(a)
	sw.AddPage(b)
	kids := sw.Children()
	if len(kids) != 1 {
		t.Fatalf("expected exactly one visible child, got %d", len(kids))
	}
	if kids[0] != core.Widget(a) {
		t.Fatalf("expected first page in Children, got %v", kids[0])
	}
}

func TestStackedWidget_LayoutSizesActivePageOnSelect(t *testing.T) {
	sw := inputs.NewStackedWidget("sw")
	a := inputs.NewLabel("a", "A")
	b := inputs.NewLabel("b", "B")
	sw.AddPage(a)
	sw.AddPage(b)
	sw.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	if a.Bounds().W == 0 {
		t.Fatalf("expected initial active page to be laid out")
	}
	sw.Select(1)
	if b.Bounds().W == 0 {
		t.Fatalf("expected newly-active page to be laid out after Select")
	}
}

func TestStackedWidget_MeasureReturnsMaxAcrossPages(t *testing.T) {
	sw := inputs.NewStackedWidget("sw")
	a := inputs.NewLabel("a", "A")
	a.SetMinSize(50, 20)
	b := inputs.NewLabel("b", "B")
	b.SetMinSize(150, 60)
	sw.AddPage(a)
	sw.AddPage(b)
	sz := sw.Measure(render.Constraints{MaxW: 500, MaxH: 500})
	if sz.W < 150 {
		t.Fatalf("expected max page width (150), got %d", sz.W)
	}
	if sz.H < 60 {
		t.Fatalf("expected max page height (60), got %d", sz.H)
	}
}

func TestStackedWidget_RemovePageClampsActive(t *testing.T) {
	sw := inputs.NewStackedWidget("sw")
	a := inputs.NewLabel("a", "A")
	b := inputs.NewLabel("b", "B")
	sw.AddPage(a)
	sw.AddPage(b)
	sw.Select(1)
	sw.RemovePage(1)
	if sw.Count() != 1 {
		t.Fatalf("expected 1 page after RemovePage, got %d", sw.Count())
	}
	if sw.Active != 0 {
		t.Fatalf("expected Active clamped to 0, got %d", sw.Active)
	}
}

func TestAccordion_TogglesBodyVisibility(t *testing.T) {
	c := inputs.NewAccordion("c", "Section")
	body := inputs.NewLabel("body", "hidden me")
	body.SetMinSize(40, 20)
	c.SetBody(body)
	if !c.Expanded {
		t.Fatalf("expected expanded by default")
	}
	if len(c.Children()) != 2 {
		t.Fatalf("expected header + body when expanded, got %d", len(c.Children()))
	}
	c.Toggle()
	if c.Expanded {
		t.Fatalf("expected collapsed after Toggle")
	}
	// Run the collapse animation to completion (MotionDurationShort frames
	// at default; over-running by a wide margin is safe — Update clamps).
	for i := 0; i < 120; i++ {
		c.Update()
	}
	if len(c.Children()) != 1 {
		t.Fatalf("expected just header once collapse animation finishes, got %d", len(c.Children()))
	}
}

func TestAccordion_ToggleFiresOnToggleCallback(t *testing.T) {
	c := inputs.NewAccordion("c", "Section")
	got := -1
	c.SubscribeToggled(func(expanded bool) {
		if expanded {
			got = 1
		} else {
			got = 0
		}
	})
	c.Toggle()
	if got != 0 {
		t.Fatalf("expected OnToggle(false) on first toggle, got %d", got)
	}
	c.Toggle()
	if got != 1 {
		t.Fatalf("expected OnToggle(true) on second toggle, got %d", got)
	}
}

func TestAccordion_HeaderClickToggles(t *testing.T) {
	c := inputs.NewAccordion("c", "Section")
	if !c.Expanded {
		t.Fatalf("expected expanded by default")
	}
	c.Header().OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if c.Expanded {
		t.Fatalf("expected collapsed after header left-click")
	}
}

func TestAccordion_MeasureExcludesBodyWhenCollapsed(t *testing.T) {
	c := inputs.NewAccordion("c", "Section")
	body := inputs.NewLabel("body", "x")
	body.SetMinSize(120, 200)
	c.SetBody(body)
	expanded := c.Measure(render.Constraints{MaxW: 500, MaxH: 500})
	c.Toggle()
	collapsed := c.Measure(render.Constraints{MaxW: 500, MaxH: 500})
	if collapsed.H >= expanded.H {
		t.Fatalf("collapsed height (%d) should be less than expanded (%d)", collapsed.H, expanded.H)
	}
}

func TestStackedWidget_Smoke(t *testing.T) {
	sw := inputs.NewStackedWidget("sw")
	sw.AddPage(inputs.NewLabel("p1", "page one"))
	sw.AddPage(inputs.NewLabel("p2", "page two"))
	smokeTest(t, "StackedWidget", sw)
}

func TestAccordion_Smoke(t *testing.T) {
	c := inputs.NewAccordion("c", "Section")
	c.SetBody(inputs.NewLabel("b", "body"))
	smokeTest(t, "Accordion", c)
}

func TestToolTip_HoverDelayShowsPopup(t *testing.T) {
	parent := core.NewBaseWidget("parent")
	parent.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
	tt := inputs.AttachToolTip(parent, "info")
	tt.HoverDelay = 3
	parent.OnHover(&core.HoverEvent{Entered: true, Pos: render.Point{X: 10, Y: 10}})
	if tt.Visible() {
		t.Fatalf("tooltip should not be visible immediately")
	}
	for i := 0; i < tt.HoverDelay; i++ {
		tt.Update()
	}
	if !tt.Visible() {
		t.Fatalf("tooltip should be visible after hover delay")
	}
	parent.OnHover(&core.HoverEvent{Entered: false, Pos: render.Point{X: 60, Y: 60}})
	if tt.Visible() {
		t.Fatalf("tooltip should hide on hover-leave")
	}
}
