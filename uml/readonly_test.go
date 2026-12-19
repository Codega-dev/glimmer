package uml

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// figureDiagram is a small read-only class diagram: two classes, one with
// methods and a link, a note tied to one, and a relation between them.
func figureDiagram(t *testing.T) *Diagram {
	t.Helper()
	d := NewDiagram("fig")
	if err := catalog.ApplyVariant(d, "Diagram", "Figure"); err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(d.AddClass(ClassNode{
		NodeID: "A", Name: "Animal", Href: "#animal", Tooltip: "Go to Animal",
		Fields:  []Field{{Name: "name", Type: "string"}},
		Methods: []Method{{Name: "feed", ReturnType: "error"}},
	}))
	must(d.AddClass(ClassNode{NodeID: "B", Name: "Dog", Methods: []Method{{Name: "bark"}}}))
	must(d.AddNote(Note{NodeID: "N", Text: "a note"}))
	must(d.AddNoteLink("N", "A"))
	must(d.AddRelation(Relation{From: "B", To: "A", ToEnd: EndInheritance}))
	g := d.Graph()
	for id, xy := range map[string][2]int{"A": {0, 0}, "B": {0, 200}, "N": {300, 0}} {
		g.Node(id).X, g.Node(id).Y = xy[0], xy[1]
	}
	return d
}

// find returns the first widget under w whose id is id, or nil.
func find(w core.Widget, id string) core.Widget {
	if w.Base().ID() == id {
		return w
	}
	for _, ch := range w.Children() {
		if f := find(ch, id); f != nil {
			return f
		}
	}
	return nil
}

func count[T any](w core.Widget) int {
	n := 0
	if _, ok := w.(T); ok {
		n++
	}
	for _, ch := range w.Children() {
		n += count[T](ch)
	}
	return n
}

func hasChild(d *Diagram, w core.Widget) bool {
	for _, ch := range d.Children() {
		if ch == w {
			return true
		}
	}
	return false
}

func TestFigureVariantPinsReadOnly(t *testing.T) {
	d := NewDiagram("d")
	if err := catalog.ApplyVariant(d, "Diagram", "Figure"); err != nil {
		t.Fatal(err)
	}
	g := d.Graph()
	if !d.ReadOnly || !g.ReadOnly || !g.FitWidth || d.ShowGrid || g.EdgeLabelsOnHover || g.Focusable {
		t.Fatalf("Figure: diagram ReadOnly=%v graph ReadOnly=%v FitWidth=%v ShowGrid=%v LabelsOnHover=%v Focusable=%v",
			d.ReadOnly, g.ReadOnly, g.FitWidth, d.ShowGrid, g.EdgeLabelsOnHover, g.Focusable)
	}
	if hasChild(d, d.FAB()) {
		t.Error("a read-only diagram keeps the add button in its tree")
	}
}

func TestReadOnly_ToggleRestoresTheEditableDiagram(t *testing.T) {
	d := NewDiagram("d")
	_ = d.AddClass(ClassNode{NodeID: "A", Name: "A", Methods: []Method{{Name: "m"}}})
	panel := inputs.NewLabel("panel", "legend")
	d.SetPanel(panel)
	wantW, wantH := defaultClassSize(*d.Class("A"))

	d.SetReadOnly(true)
	if n := d.Graph().Node("A"); n.W != 0 || n.H != 0 {
		t.Errorf("read-only class declares %dx%d, want its measured size (0x0)", n.W, n.H)
	}
	d.SetReadOnly(false)
	if !hasChild(d, d.FAB()) || !hasChild(d, panel) {
		t.Fatal("editable diagram lost its FAB or panel")
	}
	kids := d.Children()
	if kids[len(kids)-1] != panel {
		t.Error("the panel must stay the last child, so it draws above the FAB")
	}
	if n := d.Graph().Node("A"); n.W != wantW || n.H != wantH {
		t.Errorf("editable class is %dx%d, want %dx%d", n.W, n.H, wantW, wantH)
	}
	if g := d.Graph(); g.ReadOnly || g.FitWidth || !g.Focusable {
		t.Errorf("graph kept figure state: ReadOnly=%v FitWidth=%v Focusable=%v", g.ReadOnly, g.FitWidth, g.Focusable)
	}
	if count[*inputs.Accordion](d.Graph().Node("A").Widget) != 1 {
		t.Error("editable class lost its collapsed methods section")
	}
}

func TestReadOnly_MethodsExpandedWhicheverOrder(t *testing.T) {
	// Classes added before the mode switches, and after.
	before := NewDiagram("b")
	_ = before.AddClass(ClassNode{NodeID: "A", Name: "A", Methods: []Method{{Name: "m"}}})
	before.SetReadOnly(true)
	after := NewDiagram("a")
	after.SetReadOnly(true)
	_ = after.AddClass(ClassNode{NodeID: "A", Name: "A", Methods: []Method{{Name: "m"}}})
	for name, d := range map[string]*Diagram{"before": before, "after": after} {
		w := d.Graph().Node("A").Widget
		if count[*inputs.Accordion](w) != 0 {
			t.Errorf("%s: a read-only class has an accordion", name)
		}
		if find(w, "uml_A_method_0") == nil {
			t.Errorf("%s: the method row is not in the tree", name)
		}
	}
	// A compartment with nothing in it is not drawn.
	e := NewDiagram("e")
	e.SetReadOnly(true)
	_ = e.AddClass(ClassNode{NodeID: "E", Name: "Empty"})
	if count[*inputs.Separator](e.Graph().Node("E").Widget) != 0 {
		t.Error("an empty class draws empty compartments")
	}
}

func TestReadOnly_AcceptsNoDrop(t *testing.T) {
	d := figureDiagram(t)
	d.RegisterNodeKind(NodeKind{Mime: "x", Label: "X", Factory: func(id string) *graphs.GraphNode {
		return &graphs.GraphNode{NodeID: id}
	}})
	if got := d.AcceptedTypes(); len(got) != 0 {
		t.Errorf("AcceptedTypes = %v, want none", got)
	}
	d.Layout(render.Rect{W: 600, H: 400})
	ev := &core.DragEvent{PayloadType: "x", Pos: render.Point{X: 50, Y: 50}, Accept: true}
	d.OnDragOver(ev)
	if ev.Accept {
		t.Error("OnDragOver accepts a drag")
	}
	n := len(d.Graph().Nodes())
	if d.OnDrop(&core.DropEvent{PayloadType: "x", Pos: render.Point{X: 50, Y: 50}}) || len(d.Graph().Nodes()) != n {
		t.Error("OnDrop added a node")
	}
	// Editable again: the same kind is accepted.
	d.SetReadOnly(false)
	if got := d.AcceptedTypes(); len(got) != 1 {
		t.Errorf("editable AcceptedTypes = %v, want [x]", got)
	}
}

// scripted installs a dispatcher and script input for one test.
func scripted(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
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

// centreOf is the screen point at the middle of a class's widget, after a
// layout.
func centreOf(d *Diagram, id string) (int, int) {
	n := d.Graph().Node(id)
	sz := n.Widget.Bounds()
	p := d.Graph().WorldToScreen(render.Point{X: n.X + sz.W/2, Y: n.Y + sz.H/2})
	return p.X, p.Y
}

func TestReadOnly_NoDragNoSelectNoDeleteNoZoom(t *testing.T) {
	d := figureDiagram(t)
	g := d.Graph()
	moves, selections := 0, 0
	g.SubscribeNodeMoved(func(graphs.NodeMoveEvent) { moves++ })
	g.SubscribeSelectionChanged(func([]string) { selections++ })

	disp, si := scripted(t)
	const w, h = 700, 500
	d.Measure(render.Constraints{MaxW: w})
	d.Layout(render.Rect{W: w, H: h})
	x, y := centreOf(d, "B")
	zoom := g.Zoom
	before := [2]int{g.Node("B").X, g.Node("B").Y}
	problems := testutil.RunGesture(t, d, w, h, testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureMove, X: x, Y: y},
		{Kind: testutil.GesturePress, X: x, Y: y},
		{Kind: testutil.GestureMove, X: x + 80, Y: y + 40},
		{Kind: testutil.GestureMove, X: x + 120, Y: y + 60},
		{Kind: testutil.GestureRelease, X: x + 120, Y: y + 60},
		{Kind: testutil.GestureWheel, X: x, Y: y, DY: 3},
		{Kind: testutil.GestureKey, Key: core.KeyDelete},
	}}, nil, disp, si)
	for _, p := range problems {
		t.Error(p)
	}
	if after := [2]int{g.Node("B").X, g.Node("B").Y}; after != before {
		t.Errorf("class moved from %v to %v", before, after)
	}
	if moves != 0 || selections != 0 || len(g.SelectedIDs()) != 0 {
		t.Errorf("moves=%d selections=%d selected=%v", moves, selections, g.SelectedIDs())
	}
	if g.Zoom != zoom {
		t.Errorf("the wheel zoomed the figure: %v -> %v", zoom, g.Zoom)
	}
	if len(g.Nodes()) != 3 || len(g.Edges()) != 2 {
		t.Errorf("the model changed: %d nodes, %d edges", len(g.Nodes()), len(g.Edges()))
	}
	if d.graph.CanScroll(render.Point{X: 10, Y: 10}, 0, 5) {
		t.Error("a figure must leave vertical scrolling to the page")
	}
}

func TestReadOnly_BottomRightCornerIsNotAButton(t *testing.T) {
	d := figureDiagram(t)
	const w, h = 700, 500
	d.Measure(render.Constraints{MaxW: w})
	d.Layout(render.Rect{W: w, H: h})
	// Where the FAB sits in an editable diagram.
	hit := dispatch.HitTest(d, render.Point{X: w - fabMargin - 10, Y: h - fabMargin - 10})
	for p := core.Widget(hit); p != nil; p = p.Parent() {
		if p == core.Widget(d.FAB()) {
			t.Fatal("a click at the FAB's corner reaches the add button")
		}
	}
}

func TestReadOnly_LinkedClassFollowsItsHref(t *testing.T) {
	d := figureDiagram(t)
	var got []string
	d.SubscribeLinkFollowed(func(h string) { got = append(got, h) })
	disp, si := scripted(t)
	const w, h = 700, 500
	d.Measure(render.Constraints{MaxW: w})
	d.Layout(render.Rect{W: w, H: h})
	click := func(id string) {
		x, y := centreOf(d, id)
		testutil.RunGesture(t, d, w, h, testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureMove, X: x, Y: y},
			{Kind: testutil.GesturePress, X: x, Y: y},
			{Kind: testutil.GestureRelease, X: x, Y: y},
		}}, nil, disp, si)
	}
	click("A")
	if len(got) != 1 || got[0] != "#animal" {
		t.Fatalf("clicking the linked class published %v, want [#animal]", got)
	}
	click("B")
	if len(got) != 1 {
		t.Errorf("a class with no href published %v", got)
	}
	if _, ok := d.Graph().Node("A").Widget.(*linkedClass); !ok {
		t.Error("a linked class is not wrapped")
	}
	// An editable diagram draws the same class unwrapped: a click selects.
	d.SetReadOnly(false)
	if _, ok := d.Graph().Node("A").Widget.(*linkedClass); ok {
		t.Error("an editable class is wrapped as a link")
	}
}

func TestReadOnly_FitsTheWidthItIsGiven(t *testing.T) {
	d := figureDiagram(t)
	wide := d.Measure(render.Constraints{MaxW: 2000})
	narrow := d.Measure(render.Constraints{MaxW: 200})
	if narrow.W > 200 || narrow.W >= wide.W {
		t.Errorf("measure at 200 = %v, at 2000 = %v: want a figure that fits the width", narrow, wide)
	}
	if wide.H <= 0 {
		t.Errorf("a figure has no height: %v", wide)
	}
	// The editable diagram keeps its fixed natural size.
	e := NewDiagram("e")
	if sz := e.Measure(render.Constraints{MaxW: 2000}); sz.W != 400 || sz.H != 300 {
		t.Errorf("editable Measure = %v, want 400x300", sz)
	}
}

func TestClassifiers_ItalicAbstractUnderlinedStatic(t *testing.T) {
	d := NewDiagram("d")
	_ = d.AddClass(ClassNode{
		NodeID: "C", Name: "C",
		Fields: []Field{
			{Name: "plain"},
			{Name: "abs", Classifier: ClassifierAbstract},
			{Name: "stat", Classifier: ClassifierStatic},
		},
		Methods: []Method{{Name: "m", Classifier: ClassifierStatic}, {Name: "n", Classifier: ClassifierAbstract}},
	})
	w := d.Graph().Node("C").Widget
	label := func(id string) *inputs.Label {
		l, ok := find(w, id).(*inputs.Label)
		if !ok {
			t.Fatalf("no label %q", id)
		}
		return l
	}
	if a := label("uml_C_field_0").TextAttr; a != nil && (a.Italic || a.Underline) {
		t.Errorf("plain field is styled: %+v", a)
	}
	if a := label("uml_C_field_1").TextAttr; a == nil || !a.Italic || a.Underline {
		t.Errorf("abstract field attr = %+v, want italic only", a)
	}
	if a := label("uml_C_field_2").TextAttr; a == nil || !a.Underline || a.Italic {
		t.Errorf("static field attr = %+v, want underline only", a)
	}
	// Methods sit in a collapsed accordion here; their labels are still built.
	if a := label("uml_C_method_0").TextAttr; a == nil || !a.Underline {
		t.Errorf("static method attr = %+v", a)
	}
	if a := label("uml_C_method_1").TextAttr; a == nil || !a.Italic {
		t.Errorf("abstract method attr = %+v", a)
	}
	// The text is unchanged: the style carries the modifier.
	if got := label("uml_C_field_1").Text; got != "+ abs" {
		t.Errorf("abstract field text = %q", got)
	}
}

func TestFormat_NoVisibilityAndVerbatimMethod(t *testing.T) {
	if got := FormatField(Field{Visibility: VisNone, Name: "int age"}); got != "int age" {
		t.Errorf("VisNone field = %q", got)
	}
	if got := FormatMethod(Method{Visibility: VisNone, Text: "eat(food) String"}); got != "eat(food) String" {
		t.Errorf("VisNone verbatim method = %q", got)
	}
	if got := FormatMethod(Method{Visibility: VisPublic, Name: "ignored", Text: "run()"}); got != "+ run()" {
		t.Errorf("verbatim method = %q, want the text after the mark", got)
	}
	// The zero value is still public, so existing callers do not change.
	if got := FormatField(Field{Name: "x"}); got != "+ x" {
		t.Errorf("zero Visibility field = %q", got)
	}
}

func TestAddRelation_MapsEveryEndAndLabel(t *testing.T) {
	d := NewDiagram("d")
	_ = d.AddClass(ClassNode{NodeID: "A", Name: "A"})
	_ = d.AddClass(ClassNode{NodeID: "B", Name: "B"})
	cases := []struct {
		end  End
		want graphs.EdgeMarker
	}{
		{EndNone, graphs.MarkerNone}, {EndArrow, graphs.MarkerOpenArrow},
		{EndInheritance, graphs.MarkerOpenTriangle}, {EndComposition, graphs.MarkerFilledDiamond},
		{EndAggregation, graphs.MarkerOpenDiamond}, {EndLollipop, graphs.MarkerLollipop},
	}
	for _, c := range cases {
		if got := markerFor(c.end); got != c.want {
			t.Errorf("end %d -> marker %d, want %d", c.end, got, c.want)
		}
	}
	err := d.AddRelation(Relation{
		From: "A", To: "B", FromEnd: EndComposition, ToEnd: EndArrow, Dashed: true,
		Label: "owns", FromCardinality: "1", ToCardinality: "0..*",
	})
	if err != nil {
		t.Fatal(err)
	}
	e := d.Graph().Edges()[0]
	if e.SourceMarker != graphs.MarkerFilledDiamond || e.TargetMarker != graphs.MarkerOpenArrow ||
		e.Line != graphs.LineDashed || e.Label != "owns" || e.SourceLabel != "1" || e.TargetLabel != "0..*" ||
		e.LabelPlacement != graphs.LabelOnLine {
		t.Errorf("edge = %+v", e)
	}
	if err := d.AddRelation(Relation{From: "A", To: "nope"}); err == nil {
		t.Error("a relation to an unknown class succeeded")
	}
	if len(d.Graph().Edges()) != 1 {
		t.Error("a failed relation added an edge")
	}
}

func TestAddNote_RegistersAndLinks(t *testing.T) {
	d := NewDiagram("d")
	_ = d.AddClass(ClassNode{NodeID: "A", Name: "A"})
	if err := d.AddNote(Note{NodeID: "N", Text: "one\ntwo"}); err != nil {
		t.Fatal(err)
	}
	if d.Note("N") == nil || d.Graph().Node("N") == nil {
		t.Fatal("note not registered")
	}
	if d.AddNote(Note{NodeID: "N"}) == nil || d.AddNote(Note{}) == nil || d.AddNote(Note{NodeID: "M", TenantID: "ghost"}) == nil {
		t.Error("a duplicate, empty or orphan note was accepted")
	}
	if d.Note("M") != nil {
		t.Error("a rejected note stayed registered")
	}
	if err := d.AddNoteLink("N", "A"); err != nil {
		t.Fatal(err)
	}
	e := d.Graph().Edges()[0]
	if e.Line != graphs.LineDashed || e.SourceMarker != graphs.MarkerNone || e.TargetMarker != graphs.MarkerNone {
		t.Errorf("note link = %+v, want a bare dashed line", e)
	}
}

func TestFigure_DrawsEveryElement(t *testing.T) {
	d := figureDiagram(t)
	const w = 700
	sz := d.Measure(render.Constraints{MaxW: w})
	d.Layout(render.Rect{W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	d.Draw(surf)
	img := surf.Image()
	first := img.Pix[0:4]
	varied := false
	for i := 4; i+4 <= len(img.Pix); i += 4 {
		if img.Pix[i] != first[0] || img.Pix[i+1] != first[1] || img.Pix[i+2] != first[2] || img.Pix[i+3] != first[3] {
			varied = true
			break
		}
	}
	if !varied {
		t.Error("the figure drew nothing")
	}
}

func TestCard_StereotypeIsALineAboveTheName(t *testing.T) {
	w := Card{NodeID: "s", Header: "Payable", Stereotype: "<<interface>>"}.Build()
	st, ok := core.FindByID(w, "uml_card_s_hdr_text_stereotype").(*inputs.Label)
	if !ok || st.Text != "<<interface>>" {
		t.Fatalf("stereotype label = %v", core.FindByID(w, "uml_card_s_hdr_text_stereotype"))
	}
	name, ok := core.FindByID(w, "uml_card_s_hdr_text").(*inputs.Label)
	if !ok || name.Text != "Payable" {
		t.Fatalf("name label = %v", core.FindByID(w, "uml_card_s_hdr_text"))
	}
	if st.Bounds().Y >= name.Bounds().Y && w.Measure(render.Constraints{}).H > 0 {
		w.Layout(render.Rect{W: 200, H: w.Measure(render.Constraints{MaxW: 200}).H})
	}
	if st.Bounds().Y >= name.Bounds().Y {
		t.Errorf("stereotype at y=%d is not above the name at y=%d", st.Bounds().Y, name.Bounds().Y)
	}
	// A card with none keeps the single-label header.
	plain := Card{NodeID: "p", Header: "P"}.Build()
	if core.FindByID(plain, "uml_card_p_hdr_text") != nil {
		t.Error("a card with no stereotype changed its header")
	}
}

// TestFigureClassNameCentredMembersAligned: the stereotype and the name are
// centred on the class, the member rows start at the same x as one another,
// and the padding on the left, right and top is the same.
func TestFigureClassNameCentredMembersAligned(t *testing.T) {
	d := NewDiagram("d")
	d.SetReadOnly(true)
	_ = d.AddClass(ClassNode{NodeID: "C", Name: "Name", Stereotype: "<<interface>>",
		Fields:  []Field{{Name: "a", Type: "int"}, {Name: "bb", Type: "string"}},
		Methods: []Method{{Name: "run", ReturnType: "error"}}})
	d.Measure(render.Constraints{MaxW: 800})
	d.Layout(render.Rect{W: 600, H: 400})
	card := d.Graph().Node("C").Widget
	sz := card.Measure(render.Constraints{MaxW: 1024})
	card.Layout(render.Rect{W: sz.W, H: sz.H})
	lbl := func(id string) *inputs.Label { return core.FindByID(card, id).(*inputs.Label) }
	name, st := lbl("uml_card_C_hdr_text"), lbl("uml_card_C_hdr_text_stereotype")
	if name.Align != inputs.TextAlignCenter || st.Align != inputs.TextAlignCenter {
		t.Fatalf("name align %v, stereotype align %v, want centred", name.Align, st.Align)
	}
	// A centred label spans the card's content width, so it is centred on it.
	cb := card.Bounds()
	for _, l := range []*inputs.Label{name, st} {
		b := l.Bounds()
		if left, right := b.X-cb.X, cb.Right()-b.Right(); left != right {
			t.Errorf("%s spans %d from the left and %d from the right", l.Base().ID(), left, right)
		}
	}
	rows := []*inputs.Label{lbl("uml_C_field_0"), lbl("uml_C_field_1"), lbl("uml_C_method_0")}
	for _, r := range rows[1:] {
		if r.Bounds().X != rows[0].Bounds().X {
			t.Errorf("rows start at x=%d and x=%d", rows[0].Bounds().X, r.Bounds().X)
		}
	}
	pad := rows[0].Bounds().X - cb.X
	if pad <= 0 {
		t.Fatalf("members start %d from the card's edge", pad)
	}
	if right := cb.Right() - name.Bounds().Right(); right != pad {
		t.Errorf("left padding %d, right padding %d", pad, right)
	}
	if top := st.Bounds().Y - cb.Y; top != pad {
		t.Errorf("top padding %d, side padding %d: want the same on every side", top, pad)
	}
	last := rows[len(rows)-1].Bounds()
	if bottom := cb.Bottom() - last.Bottom(); bottom != pad {
		t.Errorf("bottom padding %d, side padding %d", bottom, pad)
	}
}

// TestFigurePackageTitleIsPlainText: a package's title is a plain label with
// the Graph's frame as the only chrome, not a filled box.
func TestFigurePackageTitleIsPlainText(t *testing.T) {
	d := NewDiagram("d")
	d.SetReadOnly(true)
	_ = d.AddPackage(Package{NodeID: "p", Name: "billing"})
	w := d.Graph().Node("p").Widget
	if _, ok := w.(*inputs.Label); !ok {
		t.Fatalf("figure package title is %T, want a plain Label", w)
	}
	if !d.Graph().Node("p").ZBack {
		t.Error("a figure package is not a background frame")
	}
	d.SetReadOnly(false)
	if _, ok := d.Graph().Node("p").Widget.(*inputs.Label); ok {
		t.Error("an editable package lost its strip")
	}
}
