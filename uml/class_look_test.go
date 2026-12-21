package uml_test

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
	"github.com/ricochet2200/glimmer/uml"
)

func figure(t *testing.T) *uml.Diagram {
	t.Helper()
	ensureTheme()
	d := uml.NewDiagram("d")
	if err := catalog.ApplyVariant(d, "Diagram", "Figure"); err != nil {
		t.Fatal(err)
	}
	return d
}

func labelsIn(w core.Widget) []*inputs.Label {
	var out []*inputs.Label
	if l, ok := w.(*inputs.Label); ok {
		out = append(out, l)
	}
	for _, c := range w.Children() {
		out = append(out, labelsIn(c)...)
	}
	return out
}

// TestClassLook_ColoursAFigureClass: Look's fill, outline, outline width and ink
// are the box's and every row's; a zero Look leaves the theme's.
func TestClassLook_ColoursAFigureClass(t *testing.T) {
	d := figure(t)
	w := theme.DimValue{Literal: 3}
	look := uml.ClassLook{
		Fill: theme.LiteralColor(color.RGBA{R: 1, G: 2, B: 3, A: 255}), Outline: theme.LiteralColor(color.RGBA{R: 4, G: 5, B: 6, A: 255}),
		Ink: theme.LiteralColor(color.RGBA{R: 7, G: 8, B: 9, A: 255}), OutlineWidth: &w,
	}
	_ = d.AddClass(uml.ClassNode{NodeID: "S", Name: "S", Stereotype: "«x»", Fields: []uml.Field{{Name: "f"}}, Methods: []uml.Method{{Name: "m"}}, Look: look})
	_ = d.AddClass(uml.ClassNode{NodeID: "P", Name: "P", Fields: []uml.Field{{Name: "f"}}})
	box := d.Graph().Node("S").Widget.(*inputs.Container)
	if box.Fill != look.Fill || box.BorderColor != look.Outline || box.BorderWidth != w {
		t.Errorf("box fill %v outline %v width %v", box.Fill, box.BorderColor, box.BorderWidth)
	}
	ls := labelsIn(box)
	if len(ls) < 4 {
		t.Fatalf("%d labels", len(ls))
	}
	for _, l := range ls {
		if l.Style() == nil || l.Style().TextColor == nil || *l.Style().TextColor != look.Ink.Literal {
			t.Errorf("%q has ink %v, want the Look's", l.Text, l.Style())
		}
	}
	// A zero Look is the card as built.
	plain := d.Graph().Node("P").Widget.(*inputs.Container)
	tk := theme.Active().Tokens
	if plain.BorderWidth.Literal != 1 || plain.BorderColor.Resolve(tk) != tk.Outline || plain.EffectiveFill() != tk.SurfaceHigh {
		t.Errorf("an unstyled class changed: width %v", plain.BorderWidth)
	}
	for _, l := range labelsIn(plain) {
		if l.Style() != nil && l.Style().TextColor != nil {
			t.Errorf("%q took an ink with no Look", l.Text)
		}
	}
}

// TestClassLook_EditableDiagramIgnoresIt: an editable diagram draws the card as
// it always has, whatever Look says.
func TestClassLook_EditableDiagramIgnoresIt(t *testing.T) {
	ensureTheme()
	d := uml.NewDiagram("d")
	w := theme.DimValue{Literal: 5}
	ink := color.RGBA{R: 9, G: 9, B: 9, A: 255}
	_ = d.AddClass(uml.ClassNode{NodeID: "S", Name: "S", Look: uml.ClassLook{Fill: theme.LiteralColor(color.RGBA{R: 9, A: 255}), Ink: theme.LiteralColor(ink), OutlineWidth: &w}})
	box := d.Graph().Node("S").Widget
	for _, l := range labelsIn(box) {
		if l.Style() != nil && l.Style().TextColor != nil && *l.Style().TextColor == ink {
			t.Errorf("%q took the Look's ink", l.Text)
		}
	}
	if c, ok := box.(*inputs.Container); ok && (!c.Fill.IsZero() || c.BorderWidth == w) {
		t.Errorf("an editable class took the Look: fill %v width %v", c.Fill, c.BorderWidth)
	}
}

// TestFigureStereotype_OneLineEach: a stereotype with several lines stacks
// them, each in its own label, above the name.
func TestFigureStereotype_OneLineEach(t *testing.T) {
	d := figure(t)
	_ = d.AddClass(uml.ClassNode{NodeID: "C", Name: "C", Stereotype: "«a»\n«b»"})
	var got []string
	for _, l := range labelsIn(d.Graph().Node("C").Widget) {
		got = append(got, l.Text)
	}
	if len(got) != 3 || got[0] != "«a»" || got[1] != "«b»" || got[2] != "C" {
		t.Errorf("labels %q, want «a», «b», C", got)
	}
}

// TestAddPackage_NestsUnderATenant: a package with a TenantID sits inside that
// package, which must come first.
func TestAddPackage_NestsUnderATenant(t *testing.T) {
	d := figure(t)
	if err := d.AddPackage(uml.Package{NodeID: "outer", Name: "outer"}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddPackage(uml.Package{NodeID: "inner", Name: "inner", TenantID: "outer"}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddClass(uml.ClassNode{NodeID: "C", Name: "C", TenantID: "inner"}); err != nil {
		t.Fatal(err)
	}
	g := d.Graph()
	if g.Node("inner").ParentID != "outer" || g.Node("C").ParentID != "inner" {
		t.Errorf("parents: inner %q, C %q", g.Node("inner").ParentID, g.Node("C").ParentID)
	}
	if err := d.AddPackage(uml.Package{NodeID: "x", Name: "x", TenantID: "missing"}); err == nil {
		t.Error("a package in a package that does not exist was accepted")
	}
	d.Arrange(graphs.ArrangeTB)
	d.Measure(render.Constraints{MaxW: 600})
}

// TestFigureTooltip_WithoutAHref: a Tooltip with no Href shows the tooltip with
// no pointer and no click.
func TestFigureTooltip_WithoutAHref(t *testing.T) {
	d := figure(t)
	_ = d.AddClass(uml.ClassNode{NodeID: "C", Name: "C", Tooltip: "About C"})
	var got []string
	d.SubscribeLinkFollowed(func(h string) { got = append(got, h) })
	w := d.Graph().Node("C").Widget
	var tip *inputs.ToolTip
	var walk func(core.Widget)
	walk = func(x core.Widget) {
		if tt, ok := x.(*inputs.ToolTip); ok {
			tip = tt
		}
		for _, c := range x.Children() {
			walk(c)
		}
	}
	walk(w)
	if tip == nil || tip.Text != "About C" {
		t.Fatalf("tooltip %+v", tip)
	}
	var shape core.CursorShape
	core.CursorSetter = func(s core.CursorShape) { shape = s }
	t.Cleanup(func() { core.CursorSetter = nil })
	shape = core.CursorShapeText
	w.Base().OnHover(&core.HoverEvent{Entered: true})
	if shape != core.CursorShapeText {
		t.Errorf("the cursor became %v over a class with no link", shape)
	}
	w.Base().OnClick(&core.MouseEvent{})
	if len(got) != 0 {
		t.Errorf("a click published %v", got)
	}
}

// laneGap is the gap, in pixels, between the right edge of a and the left edge
// of b in a left-to-right diagram laid out by arrange.
func arranged(t *testing.T, build func(d *uml.Diagram), arrange func(d *uml.Diagram), dir graphs.ArrangeDirection) *uml.Diagram {
	t.Helper()
	theme.SetTheme(themes.Light())
	d := figure(t)
	build(d)
	arrange(d)
	d.Measure(render.Constraints{MaxW: 4000})
	d.Layout(render.Rect{W: 4000, H: 4000})
	return d
}

func rectOf(d *uml.Diagram, id string) render.Rect {
	n := d.Graph().Node(id)
	sz := n.Widget.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
	p := d.Graph().NodePositions()[id]
	return render.Rect{X: p.X, Y: p.Y, W: sz.W, H: sz.H}
}

// TestArrangeCompact_PacksUnconnectedPartsCloser: parts no relation joins are a
// layer apart, where Arrange keeps them the layout's wide gap apart.
func TestArrangeCompact_PacksUnconnectedPartsCloser(t *testing.T) {
	build := func(d *uml.Diagram) {
		for _, id := range []string{"A", "B", "C"} {
			_ = d.AddClass(uml.ClassNode{NodeID: id, Name: id})
		}
	}
	wide := arranged(t, build, func(d *uml.Diagram) { d.Arrange(graphs.ArrangeTB) }, graphs.ArrangeTB)
	close := arranged(t, build, func(d *uml.Diagram) { d.ArrangeCompact(graphs.ArrangeTB) }, graphs.ArrangeTB)
	gap := func(d *uml.Diagram) int { return rectOf(d, "B").Y - rectOf(d, "A").Bottom() }
	if gap(close) >= gap(wide) || gap(close) <= 0 {
		t.Errorf("gap between unconnected classes: compact %d, default %d", gap(close), gap(wide))
	}
	if want := theme.Active().Tokens.Space(12); gap(close) < want {
		t.Errorf("compact gap %d is below twelve grid units (%d)", gap(close), want)
	}
}

// TestArrange_RoomForALoop: a class with a loop and its label has room beside
// it for both (the label sits beside the loop's outer leg), so its neighbour in
// the layer is clear of the label.
func TestArrange_RoomForALoop(t *testing.T) {
	build := func(d *uml.Diagram) {
		_ = d.AddClass(uml.ClassNode{NodeID: "A", Name: "A"})
		_ = d.AddClass(uml.ClassNode{NodeID: "B", Name: "B"})
		_ = d.AddClass(uml.ClassNode{NodeID: "R", Name: "R"})
		_ = d.AddRelation(uml.Relation{From: "R", To: "A"})
		_ = d.AddRelation(uml.Relation{From: "R", To: "B"})
		_ = d.AddRelation(uml.Relation{From: "A", To: "A", Label: "a long loop label", ToEnd: uml.EndArrow})
	}
	d := arranged(t, build, func(d *uml.Diagram) { d.Arrange(graphs.ArrangeTB) }, graphs.ArrangeTB)
	a, b := rectOf(d, "A"), rectOf(d, "B")
	if a.X > b.X {
		a, b = b, a
	}
	need := graphs.SelfLoopReach + render.MeasureUITextWidth("a long loop label")
	if gap := b.X - a.Right(); gap < need {
		t.Errorf("%d px between A and its neighbour; the loop and half its label need %d", gap, need)
	}
}

// TestArrange_ALaneForEveryLine: the gap between layers holds a lane for each
// line of the busiest class, so the router never has to run one through a box.
func TestArrange_ALaneForEveryLine(t *testing.T) {
	build := func(d *uml.Diagram) {
		for _, id := range []string{"H", "a", "b", "c", "d", "e", "f"} {
			_ = d.AddClass(uml.ClassNode{NodeID: id, Name: id})
		}
		for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
			_ = d.AddRelation(uml.Relation{From: "H", To: id})
		}
	}
	d := arranged(t, build, func(d *uml.Diagram) { d.Arrange(graphs.ArrangeLR) }, graphs.ArrangeLR)
	h, a := rectOf(d, "H"), rectOf(d, "a")
	lanes := 7 * theme.Active().Tokens.Space(4)
	if gap := a.X - h.Right(); gap < lanes {
		t.Errorf("gap %d between the layers, six lines need %d", gap, lanes)
	}
}
