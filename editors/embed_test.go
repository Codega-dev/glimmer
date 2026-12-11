package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// fakeEmbedRenderer is a minimal EmbedRenderer used by tests. Reports a
// fixed size and counts Paint invocations so tests can assert on render.
type fakeEmbedRenderer struct {
	kind   string
	size   render.Size
	paints int
}

func (f *fakeEmbedRenderer) Kind() string         { return f.kind }
func (f *fakeEmbedRenderer) Measure() render.Size { return f.size }
func (f *fakeEmbedRenderer) Paint(canvas.Surface, render.Point) {
	f.paints++
}

// fakeInteractiveEmbed is a renderer that also exposes a child widget so
// dispatch tests can verify clicks reach it. Its widget's OnMouseDown
// increments clicks and marks the event handled (the embed-widget
// convention so the editor doesn't also move the caret).
type fakeInteractiveEmbed struct {
	fakeEmbedRenderer
	widget *core.BaseWidget
	clicks int
}

func newFakeInteractiveEmbed(id string, size render.Size) *fakeInteractiveEmbed {
	r := &fakeInteractiveEmbed{
		fakeEmbedRenderer: fakeEmbedRenderer{kind: "test-interactive", size: size},
		widget:            core.NewBaseWidget(id),
	}
	r.widget.OnMouseDown = func(ev *core.MouseEvent) {
		r.clicks++
		ev.Handled = true
	}
	return r
}

func (r *fakeInteractiveEmbed) Widget() core.Widget { return r.widget }

func TestEmbedNode_AtomicCaretSlot(t *testing.T) {
	r := &fakeEmbedRenderer{kind: "image", size: render.Size{W: 32, H: 24}}
	n := NewEmbedNode(r)
	if n.RuneCount() != 1 {
		t.Fatalf("EmbedNode.RuneCount: got %d want 1", n.RuneCount())
	}
	if got := n.Text(); got != embedReplacementChar {
		t.Fatalf("EmbedNode.Text: got %q want %q", got, embedReplacementChar)
	}
	if got := len([]rune(n.Text())); got != 1 {
		t.Fatalf("EmbedNode.Text rune count: got %d want 1", got)
	}
	// SetText is invariant — must remain the replacement char.
	n.SetText("anything else")
	if got := n.Text(); got != embedReplacementChar {
		t.Fatalf("EmbedNode.Text after SetText: got %q want %q", got, embedReplacementChar)
	}
}

func TestEmbedNode_TypeAndKind(t *testing.T) {
	r := &fakeEmbedRenderer{kind: "image"}
	n := NewEmbedNode(r)
	if n.Type() != "embed" {
		t.Fatalf("EmbedNode.Type: got %q want embed", n.Type())
	}
	if n.Kind() != "image" {
		t.Fatalf("EmbedNode.Kind: got %q want image", n.Kind())
	}
	empty := NewEmbedNode(nil)
	if empty.Kind() != "" {
		t.Fatalf("EmbedNode.Kind with nil renderer: got %q want \"\"", empty.Kind())
	}
}

func TestEmbedNode_MeasureDelegates(t *testing.T) {
	r := &fakeEmbedRenderer{kind: "image", size: render.Size{W: 40, H: 28}}
	n := NewEmbedNode(r)
	sz := n.Measure(render.Constraints{}, nil)
	if sz.W != 40 || sz.H != 28 {
		t.Fatalf("EmbedNode.Measure: got %+v want {40 28}", sz)
	}
}

func TestEmbedNode_NilRendererMeasureFallback(t *testing.T) {
	// Must not panic and must report a non-zero slot.
	n := NewEmbedNode(nil)
	sz := n.Measure(render.Constraints{}, nil)
	if sz.W <= 0 || sz.H <= 0 {
		t.Fatalf("nil-renderer Measure should yield a non-zero fallback, got %+v", sz)
	}
}

func TestEmbedNode_Clone_PreservesIDAndRenderer(t *testing.T) {
	r := &fakeEmbedRenderer{kind: "image", size: render.Size{W: 1, H: 1}}
	n := NewEmbedNode(r)
	n.SetAttr("url", "foo.png")

	cl, ok := n.Clone().(*EmbedNode)
	if !ok {
		t.Fatal("Clone should return *EmbedNode")
	}
	if cl.NodeID() != n.NodeID() {
		t.Fatalf("Clone should preserve NodeID: got %s want %s", cl.NodeID(), n.NodeID())
	}
	if cl.Renderer != r {
		t.Fatal("Clone should keep the same Renderer pointer (process-local)")
	}
	if got, _ := cl.Attr("url").(string); got != "foo.png" {
		t.Fatalf("Clone should deep-copy attrs: got %q want foo.png", got)
	}
	if cl.RuneCount() != 1 {
		t.Fatalf("Clone preserves atomic slot: RuneCount=%d", cl.RuneCount())
	}
}

func TestEmbedNode_CloneFresh_NewID(t *testing.T) {
	r := &fakeEmbedRenderer{kind: "image"}
	n := NewEmbedNode(r)

	cl, ok := n.CloneFresh().(*EmbedNode)
	if !ok {
		t.Fatal("CloneFresh should return *EmbedNode")
	}
	if cl.NodeID() == n.NodeID() {
		t.Fatal("CloneFresh should issue a new NodeID")
	}
	if cl.Renderer != r {
		t.Fatal("CloneFresh keeps Renderer pointer")
	}
}

// fakeChrome is a minimal ContainerChrome that just records its calls.
type fakeChrome struct {
	kind    string
	inset   render.Box
	paints  int
	lastRct render.Rect
}

func (f *fakeChrome) Kind() string                          { return f.kind }
func (f *fakeChrome) Inset() render.Box                     { return f.inset }
func (f *fakeChrome) Paint(_ canvas.Surface, b render.Rect) { f.paints++; f.lastRct = b }

func TestContainerNode_TypeAndChromeKind(t *testing.T) {
	c := &fakeChrome{kind: "blockquote", inset: render.Box{Left: 8, Top: 2, Right: 2, Bottom: 2}}
	n := NewContainerNode(c)
	if n.Type() != "container" {
		t.Fatalf("Type: got %q want container", n.Type())
	}
	if n.ChromeKind() != "blockquote" {
		t.Fatalf("ChromeKind: got %q want blockquote", n.ChromeKind())
	}
	if !n.IsBlock() || n.IsLeaf() {
		t.Fatalf("ContainerNode should be block=true leaf=false; block=%v leaf=%v", n.IsBlock(), n.IsLeaf())
	}
}

func TestContainerNode_MeasureAddsInset(t *testing.T) {
	c := &fakeChrome{kind: "k", inset: render.Box{Left: 4, Top: 2, Right: 4, Bottom: 2}}
	n := NewContainerNode(c)
	// Single text-bearing paragraph child.
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("hi"))
	n.AppendChild(p)

	sz := n.Measure(render.Constraints{MaxW: 200}, nil)
	// Inset adds 4+4 horizontally and 2+2 vertically.
	if sz.W < 4+4 || sz.H < 2+2 {
		t.Fatalf("Measure should add inset to children, got %+v", sz)
	}
}

func TestParagraph_MeasureIncludesEmbedWidth(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("ab"))
	p.AppendChild(NewEmbedNode(&fakeEmbedRenderer{kind: "image", size: render.Size{W: 30, H: 10}}))
	p.AppendChild(NewTextRunNode("cd"))

	// Wide enough to fit everything on one line; no SoftWrap.
	sz := p.Measure(render.Constraints{MaxW: 1000}, nil)
	wantW := 2*render.BasicGlyphAdvance + 30 + 2*render.BasicGlyphAdvance
	if sz.W != wantW {
		t.Fatalf("paragraph width with inline embed: got %d want %d", sz.W, wantW)
	}
}

func TestParagraph_LineHeightGrowsForTallEmbed(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("a"))
	p.AppendChild(NewEmbedNode(&fakeEmbedRenderer{
		kind: "image", size: render.Size{W: 16, H: 40}, // taller than BasicTextHeight (13)
	}))

	sz := p.Measure(render.Constraints{MaxW: 1000}, nil)
	if sz.H < 40 {
		t.Fatalf("line height should grow for tall embed: got H=%d want >= 40", sz.H)
	}
}

func TestParagraph_SoftWrapBreaksAroundEmbed(t *testing.T) {
	// Layout: "hello " + 100-px embed. With MaxW just below the combined
	// width, the wrap should put the embed on its own line.
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("hello "))
	p.AppendChild(NewEmbedNode(&fakeEmbedRenderer{kind: "image", size: render.Size{W: 100, H: 10}}))

	helloW := render.MeasureTextWidth("hello") // last whitespace is the break point
	tight := helloW + 10                       // smaller than the embed's 100 → must wrap
	ctx := &RenderCtx{Flavor: MarkdownFlavor{}, MaxW: tight}
	lines := p.wrappedLines(ctx)
	if len(lines) < 2 {
		t.Fatalf("expected wrap to split text and embed onto separate lines, got %d line(s)", len(lines))
	}
}

func TestParagraph_NoEmbedRegression(t *testing.T) {
	// Plain paragraph (no embeds) must measure identically to the
	// pre-refactor behavior: width = MeasureTextWidth, height = one row.
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("hello world"))

	sz := p.Measure(render.Constraints{MaxW: 1000}, nil)
	if sz.W != render.MeasureTextWidth("hello world") {
		t.Fatalf("plain paragraph width: got %d want %d", sz.W, render.MeasureTextWidth("hello world"))
	}
	if sz.H != render.BasicTextHeight {
		t.Fatalf("plain paragraph height: got %d want %d", sz.H, render.BasicTextHeight)
	}
}

func TestEmbed_CaretSkipsAtomically(t *testing.T) {
	// Layout: paragraph with [TextRun("ab"), Embed, TextRun("cd")].
	// NextPosition walking from the start should visit each rune slot in
	// turn — including the embed's single slot — and arrive at the end.
	p := NewParagraphNode()
	t1 := NewTextRunNode("ab")
	embed := NewEmbedNode(&fakeEmbedRenderer{kind: "image", size: render.Size{W: 20, H: 10}})
	t2 := NewTextRunNode("cd")
	p.AppendChild(t1)
	p.AppendChild(embed)
	p.AppendChild(t2)
	doc := NewDocNode()
	doc.AppendChild(p)

	// Walk left-to-right and record (NodeID, Offset) at each step.
	type pair struct {
		id  string
		off int
	}
	want := []pair{
		{t1.NodeID(), 0}, // start of "ab"
		{t1.NodeID(), 1}, // between a and b
		{t1.NodeID(), 2}, // end of "ab"
		{embed.NodeID(), 0},
		{embed.NodeID(), 1},
		{t2.NodeID(), 0},
		{t2.NodeID(), 1},
		{t2.NodeID(), 2},
	}
	pos := FirstPosition(doc)
	for i, w := range want {
		if pos.NodeID != w.id || pos.Offset != w.off {
			t.Fatalf("NextPosition step %d: got {%s,%d} want {%s,%d}",
				i, pos.NodeID, pos.Offset, w.id, w.off)
		}
		pos = NextPosition(doc, pos)
	}

	// And walking back the other way produces the reverse sequence.
	pos = LastPosition(doc)
	for i := len(want) - 1; i >= 0; i-- {
		w := want[i]
		if pos.NodeID != w.id || pos.Offset != w.off {
			t.Fatalf("PrevPosition step %d: got {%s,%d} want {%s,%d}",
				len(want)-1-i, pos.NodeID, pos.Offset, w.id, w.off)
		}
		pos = PrevPosition(doc, pos)
	}
}

func TestEmbed_DeleteRangeOverEmbedRemovesItWhole(t *testing.T) {
	// Build a paragraph [TextRun("a"), Embed, TextRun("b")] by hand and
	// hand it to the editor. The mutation paths reach the OpLog so the
	// doc reference must be kept in sync.
	e := NewEditor("e", PlainTextFlavor{})
	defer e.Close()
	doc := NewDocNode()
	p := NewParagraphNode()
	a := NewTextRunNode("a")
	embed := NewEmbedNode(&fakeEmbedRenderer{kind: "image", size: render.Size{W: 10, H: 10}})
	b := NewTextRunNode("b")
	p.AppendChild(a)
	p.AppendChild(embed)
	p.AppendChild(b)
	doc.AppendChild(p)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}

	// Selection spanning the embed: from end of "a" to start of "b".
	e.Selection = Range{
		Anchor: Position{NodeID: a.NodeID(), Offset: 1},
		Focus:  Position{NodeID: b.NodeID(), Offset: 0},
	}
	e.DeleteRange(e.Selection)

	// The embed should be gone from the doc.
	for _, l := range LeavesInOrder(e.Doc) {
		if l.NodeID() == embed.NodeID() {
			t.Fatal("DeleteRange across an embed should remove it whole")
		}
	}
}

func TestContainerNode_Clone_PreservesIDAndChromeAndChildren(t *testing.T) {
	c := &fakeChrome{kind: "blockquote"}
	n := NewContainerNode(c)
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("x"))
	n.AppendChild(p)

	cl, ok := n.Clone().(*ContainerNode)
	if !ok {
		t.Fatal("Clone should return *ContainerNode")
	}
	if cl.NodeID() != n.NodeID() {
		t.Fatalf("Clone preserves NodeID; got %s want %s", cl.NodeID(), n.NodeID())
	}
	if cl.Chrome != c {
		t.Fatal("Clone keeps the same Chrome pointer (process-local)")
	}
	if len(cl.Children()) != 1 {
		t.Fatalf("Clone copies children; got %d want 1", len(cl.Children()))
	}
	if cl.Children()[0].NodeID() != p.NodeID() {
		t.Fatal("Clone preserves child NodeIDs")
	}
}

// editorWithSingleEmbed builds a one-paragraph doc whose sole content is
// the supplied embed, layouts the editor and triggers a frame so embed
// bounds get populated. The editor is set to present mode (Editable =
// false) so InteractiveEmbed.Widget() is exposed via Children() — edit
// mode swallows the exposure to support embed-selection instead.
// Returns the editor + the embed's NodeID for follow-up assertions.
func editorWithSingleEmbed(t *testing.T, r EmbedRenderer) (*Editor, *EmbedNode) {
	t.Helper()
	e := NewEditor("e", PlainTextFlavor{})
	e.SetEditable(false) // present mode — interactive embeds are live
	doc := NewDocNode()
	p := NewParagraphNode()
	embed := NewEmbedNode(r)
	p.AppendChild(embed)
	doc.AppendChild(p)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 10, Y: 20, W: 400, H: 200})
	img := core.NewOffscreenSurface(400, 200)
	e.Draw(img)
	return e, embed
}

func TestPhase2_EmbedBoundsCapturedAfterDraw(t *testing.T) {
	r := newFakeInteractiveEmbed("btn1", render.Size{W: 40, H: 16})
	e, embed := editorWithSingleEmbed(t, r)

	rect, ok := e.embedBounds[embed.NodeID()]
	if !ok {
		t.Fatalf("embedBounds not populated for %s after Draw", embed.NodeID())
	}
	if rect.W != 40 || rect.H != 16 {
		t.Fatalf("embed bounds size: got %+v want W=40 H=16", rect)
	}
}

func TestPhase2_InteractiveEmbedAppearsInChildren(t *testing.T) {
	r := newFakeInteractiveEmbed("btn1", render.Size{W: 40, H: 16})
	e, _ := editorWithSingleEmbed(t, r)

	kids := e.Children()
	found := false
	for _, w := range kids {
		if w == r.widget {
			found = true
		}
	}
	if !found {
		t.Fatal("Editor.Children() should include the interactive embed widget")
	}

	// Bounds are absolute (editor.Bounds offset + local rect).
	got := r.widget.Bounds()
	editorBounds := e.Bounds()
	if got.X < editorBounds.X || got.Y < editorBounds.Y {
		t.Fatalf("embed widget bounds %+v should be in absolute coords offset by editor %+v", got, editorBounds)
	}
	if got.W != 40 || got.H != 16 {
		t.Fatalf("embed widget bounds size: got %+v want W=40 H=16", got)
	}
}

func TestPhase2_EditModeClickSelectsEmbed(t *testing.T) {
	// A click on the embed's painted bounds in edit mode fires
	// SubscribeEmbedSelected with the embed's NodeID and does NOT route
	// the click into the embed widget's OnMouseDown.
	r := newFakeInteractiveEmbed("btn1", render.Size{W: 40, H: 16})
	e, embed := editorWithSingleEmbed(t, r)
	e.SetEditable(true)

	var fired []string
	e.SubscribeEmbedSelected(func(id string) { fired = append(fired, id) })

	rect := e.embedBounds[embed.NodeID()]
	abs := render.Point{
		X: e.Bounds().X + rect.X + rect.W/2,
		Y: e.Bounds().Y + rect.Y + rect.H/2,
	}
	e.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: abs})

	if len(fired) != 1 || fired[0] != embed.NodeID() {
		t.Fatalf("embedSelected fires: got %v, want [%q]", fired, embed.NodeID())
	}
	if e.SelectedEmbedID() != embed.NodeID() {
		t.Errorf("SelectedEmbedID: got %q, want %q", e.SelectedEmbedID(), embed.NodeID())
	}
	if r.clicks != 0 {
		t.Errorf("embed widget OnMouseDown ran in edit mode: %d clicks", r.clicks)
	}

	// Click outside the embed clears the selection. Pick a point near the
	// bottom-right of the editor — well away from the embed's top-left
	// position inside the first paragraph.
	outside := render.Point{
		X: e.Bounds().X + e.Bounds().W - 5,
		Y: e.Bounds().Y + e.Bounds().H - 5,
	}
	e.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: outside})
	if e.SelectedEmbedID() != "" {
		t.Errorf("click outside should clear selection, got %q", e.SelectedEmbedID())
	}
	if len(fired) != 2 || fired[1] != "" {
		t.Errorf("embedSelected didn't fire deselect: got %v", fired)
	}
}

func TestPhase2_InteractiveEmbedHiddenInEditMode(t *testing.T) {
	// Edit mode (Editable=true) must NOT expose interactive embed widgets
	// to the dispatcher — clicks in editable mode flow to the editor for
	// embed-selection handling instead of reaching the embedded widget.
	r := newFakeInteractiveEmbed("btn1", render.Size{W: 40, H: 16})
	e, _ := editorWithSingleEmbed(t, r)
	e.SetEditable(true)
	for _, w := range e.Children() {
		if w == r.widget {
			t.Fatal("Editor.Children() in edit mode must not expose the interactive embed widget")
		}
	}
}

func TestPhase2_StaticEmbedNotInChildren(t *testing.T) {
	// A non-interactive renderer (image, badge, divider) must NOT show
	// up in Children() — only InteractiveEmbed implementers do.
	r := &fakeEmbedRenderer{kind: "static", size: render.Size{W: 10, H: 10}}
	e, _ := editorWithSingleEmbed(t, r)
	if len(e.Children()) != 0 {
		t.Fatalf("static embed should not appear in Children, got %d kid(s)", len(e.Children()))
	}
}

func TestPhase2_HitTestFindsInteractiveEmbed(t *testing.T) {
	r := newFakeInteractiveEmbed("btn1", render.Size{W: 40, H: 16})
	e, _ := editorWithSingleEmbed(t, r)

	// Force Children() so the widget's bounds are synced.
	_ = e.Children()
	center := render.Point{
		X: r.widget.Bounds().X + r.widget.Bounds().W/2,
		Y: r.widget.Bounds().Y + r.widget.Bounds().H/2,
	}
	hit := dispatch.HitTest(e, center)
	if hit != r.widget {
		t.Fatalf("HitTest center of interactive embed: got %v want %v", hit, r.widget)
	}
}

func TestPhase2_WireEmbedEsc_ReturnsFocusToEditor(t *testing.T) {
	// Install a real dispatcher so SetFocus actually moves focus.
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)

	r := newFakeInteractiveEmbed("btn1", render.Size{W: 40, H: 16})
	r.widget.Focusable = true
	e, _ := editorWithSingleEmbed(t, r)
	// Sync embed widget into Children so it has a parent.
	_ = e.Children()
	WireEmbedEsc(r.widget, e)

	// Start with focus on the embed widget.
	d.SetFocus(r.widget)
	if got := dispatch.Focused(); got != r.widget {
		t.Fatalf("precondition: focus should be on embed widget, got %v", got)
	}

	// Press Esc on the embed widget. The wired handler should call
	// AcceptFocus, moving focus to the editor.
	r.widget.OnKeyDown(&core.KeyEvent{Key: core.KeyEscape})
	if got := dispatch.Focused(); got != core.Widget(e) {
		t.Fatalf("after Esc on embed: focus should be on editor, got %v", got)
	}
}

func TestPhase2_WireEmbedEsc_PreservesExistingKeyDown(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)

	r := newFakeInteractiveEmbed("btn1", render.Size{W: 40, H: 16})
	r.widget.Focusable = true
	e, _ := editorWithSingleEmbed(t, r)
	_ = e.Children()

	otherKeys := 0
	r.widget.OnKeyDown = func(ev *core.KeyEvent) { otherKeys++ }
	WireEmbedEsc(r.widget, e)

	// Non-Esc keys should still reach the pre-existing handler.
	r.widget.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if otherKeys != 1 {
		t.Fatalf("non-Esc key: pre-existing handler should still fire, got count=%d", otherKeys)
	}
	// Esc should NOT reach the pre-existing handler.
	r.widget.OnKeyDown(&core.KeyEvent{Key: core.KeyEscape})
	if otherKeys != 1 {
		t.Fatalf("Esc: pre-existing handler should be skipped, got count=%d", otherKeys)
	}
}

func TestPhase2_EmbedBoundsClearedWhenEmbedRemoved(t *testing.T) {
	// Remove the embed and redraw — the stale entry should be evicted.
	r := newFakeInteractiveEmbed("btn1", render.Size{W: 40, H: 16})
	e, embed := editorWithSingleEmbed(t, r)
	if _, ok := e.embedBounds[embed.NodeID()]; !ok {
		t.Fatal("precondition: bounds should be populated")
	}
	// Empty the document.
	e.Doc = NewDocNode()
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(e.Doc)
	}
	e.invalidateLayout()
	e.Layout(render.Rect{X: 10, Y: 20, W: 400, H: 200})
	img := core.NewOffscreenSurface(400, 200)
	e.Draw(img)
	if _, ok := e.embedBounds[embed.NodeID()]; ok {
		t.Fatal("embedBounds should be cleared when the embed leaves the doc")
	}
	if len(e.Children()) != 0 {
		t.Fatal("Children() should be empty after embed removal")
	}
}
