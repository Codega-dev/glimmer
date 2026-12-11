package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// dropRuleRow drives the editor's row-drop handler directly and reports
// whether it accepted the drop.
func dropRuleRow(ed *RuleEditor, ev RowDropEvent) bool {
	ed.ruleOnRowDrop(&ev)
	return ev.Accepted
}

func ruleTestSchema() predicate.Schema {
	return predicate.SliceSchema([]predicate.Field{
		{Ref: "ticket.status", Label: "Status", Kind: predicate.KindChoice, Options: []predicate.Option{{Value: "open", Label: "Open"}, {Value: "review", Label: "Review"}}},
		{Ref: "amount", Label: "Amount", Kind: predicate.KindNumber},
		{Ref: "title", Label: "Title", Kind: predicate.KindText},
	})
}

func TestRuleEditorSummaryUsesStatementVoice(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", ruleTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"}).SetVariant(RuleCollapsed)
	if got := ed.Summary(); got == "" {
		t.Fatal("Summary must render")
	}
}

func TestRuleEditorInlineDensityFootprint(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", ruleTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "auth"}).SetVariant(RuleInline)
	if !ed.Complete() {
		t.Error("single leaf must be complete")
	}
	if ed.AcceptsChildren() {
		t.Error("RuleEditor must refuse arbitrary children")
	}
	size := ed.Measure(render.Constraints{MaxW: 400})
	if size.H <= 0 {
		t.Errorf("Inline editor measured zero height %+v", size)
	}
}

func TestRuleEditorPanelMeasures(t *testing.T) {
	installCardTheme(t)
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "title", Val: "a"},
		{Op: predicate.OpGt, Ref: "amount", Val: "3"},
	}}
	ed := NewRuleEditor("re", ruleTestSchema(), n)
	size := ed.Measure(render.Constraints{MaxW: 400})
	if size.H <= 0 {
		t.Errorf("Panel editor measured zero height %+v", size)
	}
}

func TestRuleEditorExprAndChipsAgree(t *testing.T) {
	installCardTheme(t)
	schema := ruleTestSchema()
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"},
		{Op: predicate.OpGt, Ref: "amount", Val: "3"},
	}}
	ed := NewRuleEditor("re", schema, n)
	text := predicate.FormatExpr(ed.Node())
	back, errs := predicate.ParseExpr(text, schema)
	if len(errs) > 0 {
		t.Fatalf("expr %q errs %v", text, errs)
	}
	if predicate.FormatExpr(back) != text {
		t.Errorf("round trip %q -> %q", text, predicate.FormatExpr(back))
	}
}

func TestRuleEditorNoneCombinator(t *testing.T) {
	installCardTheme(t)
	n := predicate.None([]predicate.Node{{Op: predicate.OpEq, Ref: "title", Val: "a"}})
	ed := NewRuleEditor("re", ruleTestSchema(), n)
	if got := ed.Node(); got.Op != predicate.OpNot {
		t.Errorf("None must persist as not(or), got %q", got.Op)
	}
}

// ruleEditorCombos collects the editor's ComboBoxes in layout order:
// field picker, operator picker, then the value picker (when the value
// is a combo). Tests drive picks through these instead of internals.
func ruleEditorCombos(e *RuleEditor) []*ComboBox {
	drawForTest(e, 400)
	var out []*ComboBox
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if cb, ok := w.(*ComboBox); ok {
			out = append(out, cb)
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(e)
	return out
}

// ruleEditorTexts collects TextInputs under the editor (value or message
// fields). ComboBox triggers are skipped: only direct TextInput children
// of rows count — ComboBox internals are opaque to this walk.
func ruleEditorTexts(e *RuleEditor) []*TextInput {
	drawForTest(e, 400)
	var out []*TextInput
	var walk func(w core.Widget, insideCombo bool)
	walk = func(w core.Widget, insideCombo bool) {
		if _, ok := w.(*ComboBox); ok {
			insideCombo = true
		}
		if ti, ok := w.(*TextInput); ok && !insideCombo {
			out = append(out, ti)
		}
		for _, ch := range w.Children() {
			walk(ch, insideCombo)
		}
	}
	walk(e, false)
	return out
}

// TestRuleEditorRefusesArbitraryChildren pins the child-host contract:
// the editor's children mirror the model, so it implements
// ChildAcceptor reporting false and must NOT implement ChildHost (a
// partial AddChild override would swallow designer children).
func TestRuleEditorRefusesArbitraryChildren(t *testing.T) {
	installCardTheme(t)
	var w core.Widget = NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpEq})
	if _, ok := w.(core.ChildHost); ok {
		t.Error("RuleEditor must not implement ChildHost")
	}
	ca, ok := w.(core.ChildAcceptor)
	if !ok {
		t.Fatal("RuleEditor must implement ChildAcceptor")
	}
	if ca.AcceptsChildren() {
		t.Error("RuleEditor must refuse arbitrary children")
	}
}

func layoutRuleEditor(ed *RuleEditor, w int) {
	ed.Measure(render.Constraints{MaxW: w})
	h := ed.Measure(render.Constraints{MaxW: w}).H
	ed.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	// Cells build on draw, not layout: paint once so subtree walks find
	// live editors, like the per-frame app does.
	ed.Draw(canvas.NewCPUSurface(w, h))
}

// frameRuleEditor re-runs measure, layout, and draw: one frame. Drop gaps
// shift row geometry, so gesture tests re-frame between moves.
func frameRuleEditor(ed *RuleEditor, w int) {
	layoutRuleEditor(ed, w)
}

// drawForTest paints a widget to a throwaway CPU surface so lazily built
// content (Tree cells build on draw, not layout) exists for subtree
// walks — mirroring the per-frame app.
func drawForTest(w core.Widget, width int) {
	w.Measure(render.Constraints{MaxW: width})
	h := w.Measure(render.Constraints{MaxW: width}).H
	w.Layout(render.Rect{X: 0, Y: 0, W: width, H: h})
	w.Draw(canvas.NewCPUSurface(width, h))
}

func ruleTreeOf(ed *RuleEditor) *Tree {
	for _, ch := range ed.Children() {
		if tt, ok := ch.(*Tree); ok {
			return tt
		}
	}
	return nil
}

// pressRow simulates the dispatcher press on a visible row like Tree's
// own gesture tests: the Tree stashes the row, then the controller arms
// the Tree as the source. Returns the press point.
func pressRow(t *testing.T, ctl *dnd.DragController, tt *Tree, row int) render.Point {
	t.Helper()
	pt := render.Point{X: tt.Bounds().X + 4, Y: tt.bodyTop() + tt.rowYOf(row) + tt.rowHOf(row)/2}
	tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pt})
	ctl.OnMouseDown(tt, pt)
	return pt
}

// dropPointBelow returns a point in the lower half of a visible row (an
// After zone) at content X: rows paint full-width but hit-testing only
// matches laid-out content, so gutter X can miss.
func dropPointBelow(t *testing.T, tt *Tree, row int) render.Point {
	t.Helper()
	return render.Point{X: tt.Bounds().X + 150, Y: tt.bodyTop() + tt.rowYOf(row) + tt.rowHOf(row) - 3}
}

// comboCenters returns the centers of the editor's ComboBoxes in layout
// order (field, operator, value per leaf). Widget bounds share one frame,
// unlike mixed row-geometry math.
func comboCenters(ed *RuleEditor) []render.Point {
	var out []render.Point
	for _, cb := range ruleEditorCombos(ed) {
		b := cb.Bounds()
		out = append(out, render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	}
	return out
}

// rowByRef finds the first visible leaf row with the given ref.
func rowByRef(tt *Tree, ref string) *TreeNode {
	for _, n := range tt.VisibleNodes() {
		if n.Record[ruleRowKindKey] == "ruleLeaf" {
			if leaf, _ := n.Record[ruleRowLeafKey].(*predicate.Node); leaf != nil && leaf.Ref == ref {
				return n
			}
		}
	}
	return nil
}

// rowIndexOfVisible returns the visible index of row, or -1.
func rowIndexOfVisible(tt *Tree, row *TreeNode) int {
	for i, n := range tt.VisibleNodes() {
		if n == row {
			return i
		}
	}
	return -1
}

// headerGroups returns the visible group-header rows in order.
func headerGroups(tt *Tree) []*TreeNode {
	var out []*TreeNode
	for _, n := range tt.VisibleNodes() {
		if n.Record[ruleRowKindKey] == "ruleGroup" {
			out = append(out, n)
		}
	}
	return out
}

// TestRuleEditorTreeReorderViaController pins the full gesture path on
// Tree machinery: press, threshold cross, native gap, release. Visible
// rows are [header, a, b]; dragging a below b reorders Args and fires.
func TestRuleEditorTreeReorderViaController(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
		{Op: predicate.OpEq, Ref: "b", Val: "2"},
	}})
	layoutRuleEditor(ed, 400)
	tt := ruleTreeOf(ed)
	if tt == nil {
		t.Fatal("panel editor must own a Tree")
	}
	fires := 0
	ed.SubscribeChanged(func(predicate.Node) { fires++ })
	ctl := dnd.NewController()
	pressRow(t, ctl, tt, 1)
	mid := dropPointBelow(t, tt, 1)
	ctl.OnMouseMove(ed, mid, time.Now())
	if !ctl.Active() {
		t.Fatal("drag should be active past the threshold")
	}
	if tt.dropGapRow < 0 {
		t.Error("native gap indicator should arm mid-gesture")
	}
	frameRuleEditor(ed, 400)
	end := dropPointBelow(t, tt, 2)
	ctl.OnMouseMove(ed, end, time.Now())
	if !ctl.OnMouseUp(end, time.Now()) {
		t.Fatal("release must consume the drop")
	}
	got := ed.Node()
	if len(got.Args) != 2 || got.Args[0].Ref != "b" || got.Args[1].Ref != "a" {
		t.Errorf("order = %+v, want [b a]", got.Args)
	}
	if fires != 1 {
		t.Errorf("fires = %d, want 1", fires)
	}
}

// TestRuleEditorTreeNoOpInPlace pins that dropping a leaf before itself
// accepts with no model change and no event.
func TestRuleEditorTreeNoOpInPlace(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
		{Op: predicate.OpEq, Ref: "b", Val: "2"},
	}})
	layoutRuleEditor(ed, 400)
	tt := ruleTreeOf(ed)
	row := rowByRef(tt, "a")
	if row == nil {
		t.Fatal("leaf row a missing")
	}
	fires := 0
	ed.SubscribeChanged(func(predicate.Node) { fires++ })
	if !dropRuleRow(ed, RowDropEvent{PayloadType: ed.mime, Payload: row, Target: row, Zone: RowDropBefore}) {
		t.Fatal("in-place drop must accept")
	}
	if got := ed.Node(); got.Args[0].Ref != "a" || got.Args[1].Ref != "b" {
		t.Errorf("order changed = %+v", got.Args)
	}
	if fires != 0 {
		t.Errorf("fires = %d, want 0", fires)
	}
}

// TestRuleEditorTreeNestedMoveAndReplant pins cross-level moves: b leaves
// its group for the root end, and the emptied group replants a blank.
func TestRuleEditorTreeNestedMoveAndReplant(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
		{Op: predicate.OpOr, Args: []predicate.Node{
			{Op: predicate.OpEq, Ref: "b", Val: "2"},
		}},
	}})
	layoutRuleEditor(ed, 400)
	tt := ruleTreeOf(ed)
	row := rowByRef(tt, "b")
	if row == nil {
		t.Fatal("leaf row b missing")
	}
	fires := 0
	ed.SubscribeChanged(func(predicate.Node) { fires++ })
	// Drop past the end (nil target appends to the root group).
	if !dropRuleRow(ed, RowDropEvent{PayloadType: ed.mime, Payload: row, Target: nil, Zone: RowDropAfter}) {
		t.Fatal("drop must accept")
	}
	got := ed.Node()
	if len(got.Args) != 3 || got.Args[0].Ref != "a" || got.Args[1].Op != predicate.OpOr || got.Args[2].Ref != "b" {
		t.Fatalf("root = %+v, want [a or-group b]", got.Args)
	}
	inner := got.Args[1].Args
	if len(inner) != 1 || inner[0].Op != predicate.OpEq || inner[0].Ref != "" {
		t.Errorf("emptied group = %+v, want one blank leaf", inner)
	}
	if fires != 1 {
		t.Errorf("fires = %d, want 1", fires)
	}
}

// TestRuleEditorTreeIntoLeafMapsAfter pins that dropping onto a leaf
// makes it the next sibling (leaves cannot parent).
func TestRuleEditorTreeIntoLeafMapsAfter(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
		{Op: predicate.OpEq, Ref: "b", Val: "2"},
	}})
	layoutRuleEditor(ed, 400)
	tt := ruleTreeOf(ed)
	rowA, rowB := rowByRef(tt, "a"), rowByRef(tt, "b")
	if rowA == nil || rowB == nil {
		t.Fatal("leaf rows missing")
	}
	if !dropRuleRow(ed, RowDropEvent{PayloadType: ed.mime, Payload: rowA, Target: rowB, Zone: RowDropInto}) {
		t.Fatal("drop must accept")
	}
	if got := ed.Node(); got.Args[0].Ref != "b" || got.Args[1].Ref != "a" {
		t.Errorf("order = %+v, want [b a]", got.Args)
	}
}

// TestRuleEditorTreeCrossEditorRejected pins payload scoping: a row from
// another editor never lands, even handed to the handler directly.
func TestRuleEditorTreeCrossEditorRejected(t *testing.T) {
	installCardTheme(t)
	mk := func() *RuleEditor {
		return NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
			{Op: predicate.OpEq, Ref: "a", Val: "1"},
			{Op: predicate.OpEq, Ref: "b", Val: "2"},
		}})
	}
	a, b := mk(), mk()
	layoutRuleEditor(a, 400)
	layoutRuleEditor(b, 400)
	foreign := rowByRef(ruleTreeOf(a), "a")
	target := rowByRef(ruleTreeOf(b), "b")
	if foreign == nil || target == nil {
		t.Fatal("premise rows missing")
	}
	if dropRuleRow(b, RowDropEvent{PayloadType: "other-mime", Payload: foreign, Target: target, Zone: RowDropAfter}) {
		t.Error("foreign payload must be rejected")
	}
	// Same mime family but a foreign tree: the row is not live here.
	if dropRuleRow(b, RowDropEvent{PayloadType: b.mime, Payload: foreign, Target: target, Zone: RowDropAfter}) {
		t.Error("row from another editor must be rejected")
	}
	for _, ed := range []*RuleEditor{a, b} {
		if got := ed.Node(); len(got.Args) != 2 || got.Args[0].Ref != "a" {
			t.Errorf("model changed = %+v", got.Args)
		}
	}
}

// TestRuleEditorTreeStaleRejected pins index safety: rows replaced by a
// reseed never resolve, so the drop dies with models untouched.
func TestRuleEditorTreeStaleRejected(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
		{Op: predicate.OpEq, Ref: "b", Val: "2"},
	}})
	layoutRuleEditor(ed, 400)
	stale := rowByRef(ruleTreeOf(ed), "b")
	if stale == nil {
		t.Fatal("premise row missing")
	}
	ed.SetNode(predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "x", Val: "9"},
	}})
	layoutRuleEditor(ed, 400)
	target := rowByRef(ruleTreeOf(ed), "x")
	if dropRuleRow(ed, RowDropEvent{PayloadType: ed.mime, Payload: stale, Target: target, Zone: RowDropAfter}) {
		t.Error("stale row must be rejected after reseed")
	}
	if got := ed.Node(); len(got.Args) != 1 || got.Args[0].Ref != "x" {
		t.Errorf("model changed = %+v", got.Args)
	}
}

// TestRuleEditorCombinatorSwitchFlattensSameOp: switching a nested group
// onto its parent's combinator splices its leaves up instead of stacking
// a redundant second pill for one flat list.
func TestRuleEditorCombinatorSwitchFlattensSameOp(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
		{Op: predicate.OpOr, Args: []predicate.Node{
			{Op: predicate.OpEq, Ref: "b", Val: "2"},
			{Op: predicate.OpEq, Ref: "c", Val: "3"},
		}},
	}})
	ed.applyCombinator(&ed.model.Args[1], "All")
	got := ed.Node()
	if got.Op != predicate.OpAnd || len(got.Args) != 3 {
		t.Fatalf("after switch: %+v, want flat and with 3 leaves", got.Args)
	}
	for i, want := range []string{"a", "b", "c"} {
		if got.Args[i].Ref != want {
			t.Errorf("leaf %d = %+v, want ref %s", i, got.Args[i], want)
		}
	}
}

// TestRuleEditorSetNodeFlattensSameOp: a loaded same-op nesting opens flat —
// back-to-back combinators for one list are invalid, however stored.
func TestRuleEditorSetNodeFlattensSameOp(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpEq})
	ed.SetNode(predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpAnd, Args: []predicate.Node{
			{Op: predicate.OpEq, Ref: "a", Val: "1"},
		}},
		{Op: predicate.OpEq, Ref: "b", Val: "2"},
	}})
	got := ed.Node()
	if got.Op != predicate.OpAnd || len(got.Args) != 2 {
		t.Fatalf("after load: %+v, want flat and with 2 leaves", got.Args)
	}
}

// the All/Any/None switch reflecting the model, and switching rewrites it.
func TestRuleEditorHeaderCombinator(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
		{Op: predicate.OpEq, Ref: "b", Val: "2"},
	}})
	layoutRuleEditor(ed, 400)
	tt := ruleTreeOf(ed)
	headers := headerGroups(tt)
	if len(headers) != 1 {
		t.Fatalf("want 1 group header, got %d", len(headers))
	}
	var tg *ButtonGroup
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if tg != nil {
			return
		}
		if g, ok := w.(*ButtonGroup); ok && g.StyleRole == ruleRoleCombinator {
			tg = g
			return
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(ed)
	if tg == nil {
		t.Fatal("header must host the All/Any/None switch")
	}
	if got := tg.Active(); got != 0 {
		t.Errorf("switch selection = %v, want All", got)
	}
	ed.applyCombinator(&ed.model, "None")
	if _, ok := predicate.AsNone(ed.Node()); !ok {
		t.Error("switching to None must persist as not(or)")
	}
}

// TestRuleCombinatorIsSegmented pins the one-segmented-control contract for
// the group combinator: it is a Small Segmented ButtonGroup; clicking "Any"
// sets the group's combinator; clicking it again leaves "Any" lit. The last
// half is the regression the old exclusive toggle carried: a re-click cleared
// the selection, leaving no segment lit.
func TestRuleCombinatorIsSegmented(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
		{Op: predicate.OpEq, Ref: "b", Val: "2"},
	}})
	layoutRuleEditor(ed, 400)
	tgs := roleWidgets(ed, "rule-combinator")
	if len(tgs) != 1 {
		t.Fatalf("rule-combinator widgets = %d, want 1", len(tgs))
	}
	tg, ok := tgs[0].(*ButtonGroup)
	if !ok {
		t.Fatalf("rule-combinator is %T, want *ButtonGroup", tgs[0])
	}
	if tg.Look != ButtonGroupSegmented {
		t.Errorf("combinator Look = %v, want Segmented", tg.Look)
	}
	if tg.Size() != theme.ButtonSizeSmall {
		t.Errorf("combinator Size = %v, want Small", tg.Size())
	}
	if got := tg.Active(); got != 0 {
		t.Fatalf("combinator Active() = %d, want 0 (All)", got)
	}

	tg.Button(1).TriggerClick()
	if got := ed.combinatorFor(&ed.model); got != "Any" {
		t.Fatalf("clicking Any left combinator %q, want Any", got)
	}
	if got := tg.Active(); got != 1 {
		t.Fatalf("combinator Active() = %d after clicking Any, want 1", got)
	}
	tg.Button(1).TriggerClick()
	if got := ed.combinatorFor(&ed.model); got != "Any" {
		t.Errorf("re-clicking Any moved combinator to %q, want Any kept", got)
	}
	if got := tg.Active(); got != 1 {
		t.Errorf("combinator Active() = %d after re-click, want 1 (Any stays lit)", got)
	}
}

// TestRuleEditorDeleteRowRemovesLeaf pins the Tree-owned delete path:
// ruleOnDeleteRow splices the leaf out of its group and publishes. The
// resting row carries no delete affordance (the mockup shows none);
// hover/keyboard deletion rides the Tree's Deletable chrome instead of
// a hand-built × in every row.
func TestRuleEditorDeleteRowRemovesLeaf(t *testing.T) {
	installCardTheme(t)
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"},
		{Op: predicate.OpEq, Ref: "amount", Val: "5"},
	}}
	ed := NewRuleEditor("re", ruleTestSchema(), n).SetVariant(RuleFull)
	fires := 0
	ed.SubscribeChanged(func(predicate.Node) { fires++ })
	ed.ruleOnDeleteRow(ed.buildLeafRow(&ed.model.Args[0], &ed.model))
	got := ed.Node()
	if len(got.Args) != 1 || got.Args[0].Ref != "amount" {
		t.Fatalf("after delete: %+v, want the surviving leaf", got.Args)
	}
	if fires != 1 {
		t.Errorf("fires = %d, want 1", fires)
	}
}

// TestRuleEditorDeleteLastReplants pins the emittable-model invariant at
// the delete path: removing the final leaf replants a blank one.
func TestRuleEditorDeleteLastReplants(t *testing.T) {
	installCardTheme(t)
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"},
	}}
	ed := NewRuleEditor("re", ruleTestSchema(), n).SetVariant(RuleFull)
	ed.ruleOnDeleteRow(ed.buildLeafRow(&ed.model.Args[0], &ed.model))
	got := ed.Node()
	if len(got.Args) != 1 || got.Args[0].Op != predicate.OpEq || got.Args[0].Ref != "" {
		t.Errorf("after deleting last: %+v, want one blank leaf", got.Args)
	}
}

func findMessageInput(ed *RuleEditor) *TextInput {
	var out *TextInput
	var walk func(w core.Widget, insideCombo bool)
	walk = func(w core.Widget, insideCombo bool) {
		if _, ok := w.(*ComboBox); ok {
			insideCombo = true
		}
		if ti, ok := w.(*TextInput); ok && !insideCombo && out == nil && ti.Placeholder() == "message if blocked" {
			out = ti
		}
		for _, ch := range w.Children() {
			walk(ch, insideCombo)
		}
	}
	walk(ed, false)
	return out
}

// TestRuleEditorAddButtons pins the Full-density adders in the bar above the
// rows: "Add group" appends a nested opposite-combinator group with a blank
// leaf (never a redundant second copy of the root's own combinator) and
// fires; "Add condition" appends a blank leaf.
func TestRuleEditorAddButtons(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
	}}).SetVariant(RuleFull)
	layoutRuleEditor(ed, 400)
	findLabeledButton := func(label string) *Button { return findPanelButton(ed, label) }
	fires := 0
	ed.SubscribeChanged(func(predicate.Node) { fires++ })
	addGroup := findLabeledButton("Add group")
	if addGroup == nil {
		t.Fatal("no Add group button rendered")
	}
	addGroup.TriggerClick()
	got := ed.Node()
	if got.Op != predicate.OpAnd || len(got.Args) != 2 {
		t.Fatalf("after Add group: %+v, want and with 2 children", got)
	}
	if got.Args[1].Op != predicate.OpOr || len(got.Args[1].Args) != 1 {
		t.Errorf("appended child = %+v, want a nested or-group with a blank leaf", got.Args[1])
	}
	frameRuleEditor(ed, 400)
	addCond := findLabeledButton("Add condition")
	if addCond == nil {
		t.Fatal("no Add condition button rendered")
	}
	addCond.TriggerClick()
	if got := ed.Node(); len(got.Args) != 3 {
		t.Errorf("after Add condition: %+v, want 3 children", got.Args)
	}
	if fires != 2 {
		t.Errorf("fires = %d, want 2", fires)
	}
}

// TestRuleLeafCellHasNoGrip pins that leaf cells carry no drawn grip: the
// Tree owns the drag-handle gutter, and a second handle inside the shell
// doubles the affordance.
func TestRuleLeafCellHasNoGrip(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "ticket.status", Label: "Status", Kind: predicate.KindChoice, Options: []predicate.Option{{Value: "open", Label: "Open"}}},
	})
	ed := NewRuleEditor("re", schema, predicate.Node{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"}).SetVariant(RuleFull)
	cell := ed.leafCell(&ed.model, nil)
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if lbl, ok := w.(*Label); ok && lbl.IconName == theme.IconDragIndicator {
			t.Errorf("leaf cell draws its own grip %q; use the tree gutter", lbl.ID())
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(cell)
}

// TestRuleLeafCellFloor pins the readability floor: a leaf cell reports
// a Min width covering its content, so Tree columns never squeeze
// segments below legibility (ComboBox draws past crushed bounds).
func TestRuleLeafCellFloor(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "ticket.component", Label: "ticket.component", Kind: predicate.KindText},
	})
	leaf := &predicate.Node{Op: predicate.OpEq, Ref: "ticket.component", Val: "unplaceable"}
	ed := NewRuleEditor("re", schema, predicate.Node{Op: predicate.OpEq}).SetVariant(RuleFull)
	cell := ed.leafCell(leaf, &ed.model)
	natural := cell.Measure(render.Constraints{MaxW: 4096}).W
	if got := cell.Base().Hints.Min.W; got < natural {
		t.Errorf("cell floor = %d, content natural = %d", got, natural)
	}
}

// TestRuleTreeContentFitsDeleteSlot: laid out at its own natural width, the
// leaf shell must get its full natural width — the body's delete slot comes
// out of leftover the column shares into, so a Content-sized column (which
// stops at the sentence width) would carve those 28px out of the shell and
// the trailing value would clamp at the shell edge.
func TestRuleTreeContentFitsDeleteSlot(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "title", Label: "Title", Kind: predicate.KindText},
	})
	ed := NewRuleEditor("re", schema, predicate.Node{Op: predicate.OpEq, Ref: "title"})
	w := ed.Measure(render.Constraints{}).W
	layoutRuleEditor(ed, w)
	var val *TextInput
	var shell *SegmentedRow
	var walk func(parent, x core.Widget)
	walk = func(parent, x core.Widget) {
		if ti, ok := x.(*TextInput); ok && ti.Placeholder() == conditionPlaceholderValue {
			val = ti
			if s, ok := parent.(*SegmentedRow); ok {
				shell = s
			}
		}
		for _, ch := range x.Children() {
			walk(x, ch)
		}
	}
	walk(nil, ed)
	if val == nil || shell == nil {
		t.Fatalf("value editor and shell must exist (val=%v shell=%v)", val != nil, shell != nil)
	}
	if got, want := shell.Bounds().W, shell.Hints.Min.W; got < want {
		t.Errorf("shell width = %d, want its natural %d: the delete slot ate content width", got, want)
	}
	if val.Bounds().Right() >= shell.Bounds().Right()-segmentedRowBorder {
		t.Errorf("value right %d reaches the shell edge %d: trailing text clips",
			val.Bounds().Right(), shell.Bounds().Right())
	}
}

// TestRuleLeafCellFloorFollowsCondition pins the floor contract: the floor
// tracks the Condition (the sentence must stay legible), never the message
// field — a long denial must not push the column wider; the message shrinks
// to absorb it instead.
func TestRuleLeafCellFloorFollowsCondition(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "ticket.component", Label: "ticket.component", Kind: predicate.KindText},
	})
	leaf := &predicate.Node{Op: predicate.OpEq, Ref: "ticket.component", Val: "x", Msg: "short"}
	ed := NewRuleEditor("re", schema, predicate.Node{Op: predicate.OpEq}).SetVariant(RuleFull)
	ed.SetAllowMsg(true)
	cell := ed.leafCell(leaf, &ed.model)
	before := cell.Base().Hints.Min.W
	var msg, val *TextInput
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if ti, ok := w.(*TextInput); ok {
			switch ti.Placeholder() {
			case "message if blocked":
				msg = ti
			case conditionPlaceholderValue:
				val = ti
			}
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(cell)
	if msg == nil || val == nil {
		t.Fatalf("message and value fields must exist (msg=%v val=%v)", msg != nil, val != nil)
	}
	msg.SetText("a much longer denial message that exceeds the build width")
	if got := cell.Base().Hints.Min.W; got != before {
		t.Errorf("floor after message typing = %d, want unchanged %d: the message must not move the floor",
			got, before)
	}
	val.SetText("a much longer value that exceeds the build width")
	if got := cell.Base().Hints.Min.W; got <= before {
		t.Errorf("floor after value typing = %d, want growth past %d", got, before)
	}
}

// TestRuleEditorCompactChrome pins the density budget: leaf content must
// start near the row edge (no 80px indent) and rows must sit tight.
func TestRuleEditorCompactChrome(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "ticket.component", Label: "ticket.component", Kind: predicate.KindText},
	})
	ed := NewRuleEditor("re", schema, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpNotEmpty, Ref: "ticket.component"},
		{Op: predicate.OpNotEmpty, Ref: "ticket.component"},
	}})
	layoutRuleEditor(ed, 480)
	var firstX int
	firstX = 1 << 30
	tops := map[int]bool{}
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if _, ok := w.(*ComboBox); ok {
			b := w.Bounds()
			if b.X < firstX {
				firstX = b.X
			}
			tops[b.Y] = true
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(ed)
	if firstX > 72 {
		// Budget covers the tree lead plus the condition's single-shell
		// inset (Anatomy: one leaf, one shell) — not the old per-chip
		// layout, which sat ~5px nearer the edge with no shell.
		t.Errorf("first content X = %d, want the rail near the edge (<= 72)", firstX)
	}
	if len(tops) != 2 {
		t.Fatalf("want 2 leaf rows, got %d tops %v", len(tops), tops)
	}
	lo, hi := 1<<30, 0
	for y := range tops {
		if y < lo {
			lo = y
		}
		if y > hi {
			hi = y
		}
	}
	if hi-lo > 60 {
		t.Errorf("row pitch = %d, want tight rows (<= 60)", hi-lo)
	}
}

// roleWidgets collects subtree widgets tagged with role.
func roleWidgets(root core.Widget, role string) []core.Widget {
	var out []core.Widget
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		for _, ch := range w.Children() {
			if ch.Base().StyleRole == role {
				out = append(out, ch)
			}
			walk(ch)
		}
	}
	walk(root)
	return out
}

// TestRuleEditorFullDescendantsResolve pins that the Full variant's
// descendant rules resolve against the settled registry: every rule
// names a registered child base and real non-data fields. Registration
// cannot check this (init order), so CI does — this is the loud gate.
func TestRuleEditorFullDescendantsResolve(t *testing.T) {
	v, ok := catalog.LookupVariant("RuleEditor", "Full")
	if !ok {
		t.Fatal("Full variant not registered")
	}
	if len(v.Descendants) == 0 {
		t.Fatal("Full variant carries no descendant rules")
	}
	for _, d := range v.Descendants {
		if err := catalog.ResolveDescendantRule("RuleEditor", "Full", d); err != nil {
			t.Errorf("unresolvable descendant rule: %v", err)
		}
	}
}

// TestRuleEditorDescendantRolesCovered pins role discovery: every role
// the base's variants name must be listed in the base's ChildRoles, or
// the designer's role picker cannot offer it. Roles are conditional
// (rule-message needs allowMsg), so coverage — not reachability — is
// the check.
func TestRuleEditorDescendantRolesCovered(t *testing.T) {
	bw, ok := catalog.Get("RuleEditor")
	if !ok {
		t.Fatal("RuleEditor not registered")
	}
	listed := map[string]bool{}
	for _, r := range bw.ChildRoles {
		listed[r.Name] = true
	}
	for _, name := range catalog.Variants("RuleEditor") {
		v, ok := catalog.LookupVariant("RuleEditor", name)
		if !ok {
			continue
		}
		for _, d := range v.Descendants {
			if !listed[d.Role] {
				t.Errorf("variant %q names role %q missing from ChildRoles", name, d.Role)
			}
		}
	}
}

// TestRuleEditorFullVariantStylesChips pins the variant→descendant path
// end to end: applying Full styles generated children through their
// roles, and the styling survives a structural rebuild — the regression
// the DescendantStyler hook exists for (a one-shot application would not
// stick past the next refresh).
func TestRuleEditorFullVariantStylesChips(t *testing.T) {
	installCardTheme(t)
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"},
		{Op: predicate.OpEq, Ref: "amount", Val: "5"},
	}}
	ed := NewRuleEditor("re", ruleTestSchema(), n).SetVariant(RuleFull)
	if err := catalog.ApplyVariant(ed, "RuleEditor", "Full"); err != nil {
		t.Fatalf("ApplyVariant Full: %v", err)
	}
	check := func(stage string) {
		layoutRuleEditor(ed, 500)
		tgs := roleWidgets(ed, "rule-combinator")
		if len(tgs) != 1 {
			t.Fatalf("%s: rule-combinator widgets = %d, want 1", stage, len(tgs))
		}
		tg, ok := tgs[0].(*ButtonGroup)
		if !ok {
			t.Fatalf("%s: rule-combinator is %T, want *ButtonGroup", stage, tgs[0])
		}
		if tg.Look != ButtonGroupSegmented {
			t.Errorf("%s: combinator Look = %v, want Segmented", stage, tg.Look)
		}
		if tg.Size() != theme.ButtonSizeSmall {
			t.Errorf("%s: combinator size = %v, want Small (Full variant rule)", stage, tg.Size())
		}
	}
	check("applied")
	ed.appendCondition()
	check("rebuilt")
}

// TestRuleEditorLeafEditRemeasuresTree: picking a wider field on a leaf
// widens its row after the popover already sized itself. The tree must
// re-measure (scrolling if needed), never squeeze the row into the stale
// narrow column — a fresh "second row" otherwise clips the moment its
// field is picked.
func TestRuleEditorLeafEditRemeasuresTree(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "a", Label: "A", Kind: predicate.KindText},
		{Ref: "much_longer_field", Label: "MuchLongerField", Kind: predicate.KindText},
	})
	ed := NewRuleEditor("re", schema, predicate.Node{Op: predicate.OpEq, Ref: "a", Val: "x"})
	w := ed.Measure(render.Constraints{}).W
	layoutRuleEditor(ed, w)
	tt := ruleTreeOf(ed)
	row := rowByRef(tt, "a")
	if row == nil {
		t.Fatal("leaf row missing")
	}
	cell := tt.cellFor(row, 0)
	cbs := leafCombos(cell)
	if len(cbs) == 0 {
		t.Fatal("no combos in leaf cell")
	}
	for i, o := range cbs[0].Options() {
		if o == "MuchLongerField" {
			cbs[0].commitIndex(i)
		}
	}
	// The edit must drop the tree's measurement caches on the spot: the
	// popover already sized itself, and the next frame lays out from
	// whatever is cached. Stale column widths squeeze the widened row.
	if tt.cellMetricsValid() {
		t.Fatal("leaf edit must drop the tree's measurement caches")
	}
	// The popover keeps its width: re-layout at the same grant, like the
	// production frame after an in-place edit.
	layoutRuleEditor(ed, w)
	for _, n := range tt.VisibleNodes() {
		if n.Record[ruleRowKindKey] != "ruleLeaf" {
			continue
		}
		c := tt.cellFor(n, 0)
		var val *TextInput
		var walk func(x core.Widget)
		walk = func(x core.Widget) {
			if ti, ok := x.(*TextInput); ok && ti.Placeholder() == conditionPlaceholderValue {
				val = ti
			}
			for _, ch := range x.Children() {
				walk(ch)
			}
		}
		walk(c)
		if val == nil {
			continue
		}
		if got, want := val.Bounds().W, val.Hints.Min.W; got < want {
			t.Errorf("value granted %d below its floor %d after widening the row", got, want)
		}
	}
}

// leafCombos collects ComboBoxes under one leaf cell in layout order.
func leafCombos(cell core.Widget) []*ComboBox {
	drawForTest(cell, 400)
	var out []*ComboBox
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if cb, ok := w.(*ComboBox); ok {
			out = append(out, cb)
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(cell)
	return out
}

// TestRuleEditorNoneGroupDropMovesLeaf: leaves drag between groups under
// every combinator, including None (not(any of)), whose children live one
// level down in Arg.Args.
func TestRuleEditorNoneGroupDropMovesLeaf(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.None([]predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
		{Op: predicate.OpEq, Ref: "b", Val: "2"},
	}))
	layoutRuleEditor(ed, 400)
	tt := ruleTreeOf(ed)
	rowB := rowByRef(tt, "b")
	rowA := rowByRef(tt, "a")
	if rowA == nil || rowB == nil {
		t.Fatal("leaf rows missing")
	}
	if !dropRuleRow(ed, RowDropEvent{PayloadType: ed.mime, Payload: rowB, Target: rowA, Zone: RowDropBefore}) {
		t.Fatal("drop inside a None group must accept")
	}
	got, ok := predicate.AsNone(ed.Node())
	if !ok || len(got) != 2 || got[0].Ref != "b" || got[1].Ref != "a" {
		t.Errorf("none args = %+v, want [b a]", got)
	}
}

// TestRuleEditorNoneGroupEmptiedReplantsBlank: dragging the last leaf out
// of a nested None group replants a visible blank leaf there — the group
// must keep its invariant, not fork an invisible child list.
func TestRuleEditorNoneGroupEmptiedReplantsBlank(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		predicate.None([]predicate.Node{
			{Op: predicate.OpEq, Ref: "a", Val: "1"},
		}),
		{Op: predicate.OpEq, Ref: "c", Val: "3"},
	}})
	layoutRuleEditor(ed, 400)
	tt := ruleTreeOf(ed)
	rowA := rowByRef(tt, "a")
	rowC := rowByRef(tt, "c")
	if rowA == nil || rowC == nil {
		t.Fatal("leaf rows missing")
	}
	if !dropRuleRow(ed, RowDropEvent{PayloadType: ed.mime, Payload: rowA, Target: rowC, Zone: RowDropAfter}) {
		t.Fatal("drop must accept")
	}
	got := ed.Node()
	if len(got.Args) != 3 {
		t.Fatalf("root = %+v, want [none c a]", got.Args)
	}
	inner, ok := predicate.AsNone(got.Args[0])
	if !ok || len(inner) != 1 || inner[0].Op != predicate.OpEq || inner[0].Ref != "" {
		t.Errorf("emptied none group = %+v, want one blank leaf", got.Args[0])
	}
	if got.Args[1].Ref != "c" || got.Args[2].Ref != "a" {
		t.Errorf("root order = %+v, want [none c a]", got.Args)
	}
}

// TestRuleEditorHeaderIntoAppendsToGroup: dropping onto a nested group
// header appends to that group (exercises the Into-header slot path).
// The fixture nests Any in All: mixed nesting is meaningful and survives
// normalization, while same-operator nesting would flatten on load.
func TestRuleEditorHeaderIntoAppendsToGroup(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
		{Op: predicate.OpOr, Args: []predicate.Node{
			{Op: predicate.OpEq, Ref: "b", Val: "2"},
		}},
	}})
	layoutRuleEditor(ed, 400)
	tt := ruleTreeOf(ed)
	rowA := rowByRef(tt, "a")
	var innerHeader *TreeNode
	for _, n := range tt.VisibleNodes() {
		if n.Record[ruleRowKindKey] == "ruleGroup" && n.Record[ruleRowRootKey] == false {
			innerHeader = n
		}
	}
	if rowA == nil || innerHeader == nil {
		t.Fatal("premise rows missing")
	}
	if !dropRuleRow(ed, RowDropEvent{PayloadType: ed.mime, Payload: rowA, Target: innerHeader, Zone: RowDropInto}) {
		t.Fatal("drop into nested header must accept")
	}
	got := ed.Node()
	if len(got.Args) != 1 || got.Args[0].Op != predicate.OpOr || len(got.Args[0].Args) != 2 {
		t.Fatalf("root = %+v, want [or[b a]]", got.Args)
	}
	if got.Args[0].Args[0].Ref != "b" || got.Args[0].Args[1].Ref != "a" {
		t.Errorf("inner = %+v, want [b a]", got.Args[0].Args)
	}
}

// TestRuleEditorDeleteSoleLeafReplantsBlank: deleting the only leaf of a
// group replants a blank so the model stays emittable, never empty.
func TestRuleEditorDeleteSoleLeafReplantsBlank(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "a", Val: "1"},
	}})
	layoutRuleEditor(ed, 400)
	tt := ruleTreeOf(ed)
	row := rowByRef(tt, "a")
	if row == nil {
		t.Fatal("leaf row missing")
	}
	ed.ruleOnDeleteRow(row)
	got := ed.Node()
	if len(got.Args) != 1 || got.Args[0].Op != predicate.OpEq || got.Args[0].Ref != "" {
		t.Errorf("after delete = %+v, want one blank leaf", got.Args)
	}
}

// TestNestedRuleEmptiedNoneClearsColumn: a None whose inner emptied out
// matches everything, so committing it clears the column like a blank.
func TestNestedRuleEmptiedNoneClearsColumn(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	src := &SliceSource[Row]{Items: []Row{
		{Key: "apple", Label: "apple", Texts: []string{"apple"}},
	}, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }}
	tt.SetSource(src)
	tt.SetColumnRule(0, predicate.None([]predicate.Node{
		{Op: predicate.OpContains, Ref: "Name", Val: ""},
	}))
	if cols := tt.RuleColumns(); len(cols) != 0 {
		t.Errorf("RuleColumns = %v, want none (emptied None clears)", cols)
	}
	if n := len(tt.VisibleNodes()); n != 1 {
		t.Errorf("visible = %d, want 1 (no filter)", n)
	}
}

// TestNestedRuleEmptyLeafFiltersByFilledLeaves: a cleared value box is
// not a filter. Committing a group with an empty leaf filters by the
// leaves that are filled in — it must never blank the table.
func TestNestedRuleEmptyLeafFiltersByFilledLeaves(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	src := &SliceSource[Row]{Items: []Row{
		{Key: "apple", Label: "apple", Texts: []string{"apple"}},
		{Key: "banana", Label: "banana", Texts: []string{"banana"}},
	}, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }}
	tt.SetSource(src)
	tt.SetColumnRule(0, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpContains, Ref: "Name", Val: ""},
		{Op: predicate.OpEq, Ref: "Name", Val: "apple"},
	}})
	got := tt.VisibleNodes()
	if len(got) != 1 || got[0].Label != "apple" {
		t.Errorf("visible = %v, want only apple (empty leaf pruned)", labelsOf(got))
	}
}

// TestRuleEditorGripGapMatchesRowGap pins the editor's one spacing rhythm on
// the Full gate board: the gap from the drag grip to a row's content equals
// the gap from one row's content to the next. The row gap is the reference;
// the grip side follows it (the grip paints flush with its gutter's trailing
// edge, and the tree's cell inset is GapMult).
func TestRuleEditorGripGapMatchesRowGap(t *testing.T) {
	installCardTheme(t)
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "title", Val: "a"},
		{Op: predicate.OpOr, Args: []predicate.Node{
			{Op: predicate.OpEq, Ref: "title", Val: "b"},
			{Op: predicate.OpGt, Ref: "amount", Val: "3"},
		}},
	}}
	ed := NewRuleEditor("re", ruleTestSchema(), n).SetVariant(RuleFull)
	nat := ed.Measure(render.Constraints{})
	for pass := 0; pass < 3; pass++ {
		ed.Layout(render.Rect{W: nat.W, H: nat.H})
	}
	ed.Draw(canvas.NewCPUSurface(nat.W, nat.H))
	tt := ed.tree
	// content returns a row's visible content: the cell's first child (the
	// combinator group or the Condition). It is laid out across the row's
	// full height but paints at its natural height, so the line gap a
	// reader sees is the row pitch minus that natural height.
	content := func(row int) core.Widget {
		cell := tt.cellFor(tt.visible[row], 0)
		if cell == nil || len(cell.Children()) == 0 {
			t.Fatalf("row %d has no content", row)
		}
		return cell.Children()[0]
	}
	if len(tt.visible) < 2 {
		t.Fatalf("want at least 2 rows, got %d", len(tt.visible))
	}
	want := theme.Active().Tokens.Space(ed.GapMult)
	header := content(0)
	headerH := header.Measure(render.Constraints{MaxW: 4096}).H
	if rowGap := tt.rowYOf(1) - tt.rowYOf(0) - headerH; rowGap != want {
		t.Errorf("row gap = %d, want Space(GapMult) %d", rowGap, want)
	}
	gripRight := tt.Bounds().X + tt.rowHandleGutter()
	if gripGap := header.Base().Bounds().X - gripRight; gripGap != want {
		t.Errorf("grip→content gap = %d, want the row gap %d", gripGap, want)
	}
}
