package testutil

import (
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// These tests script real input against parts a widget hands out through
// Children(). The dispatcher drops focus, each frame, from a focused widget
// whose parent chain does not reach the root, and bubbles a press up that
// chain, so a part without its parent link loses focus one frame after it gains
// it and a press on it never reaches the field that owns it.

const linkHostW, linkHostH = 400, 400

// linkHost stacks a button, w and a button in a column, laid out twice so
// parts built during layout (a chip strip) exist before the script reads
// their bounds.
func linkHost(t *testing.T, w core.Widget) (host *inputs.Container, before, after *inputs.Button) {
	t.Helper()
	host = inputs.NewContainer("link-host")
	host.SetVariant(theme.ContainerPlain)
	host.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	before = inputs.NewButton("link-before", "Before")
	after = inputs.NewButton("link-after", "After")
	host.AddChild(before)
	host.AddChild(w)
	host.AddChild(after)
	for i := 0; i < 2; i++ {
		_ = host.Measure(render.Constraints{MaxW: linkHostW, MaxH: linkHostH})
		host.Layout(render.Rect{W: linkHostW, H: linkHostH})
	}
	return host, before, after
}

func centre(w core.Widget) (int, int) {
	b := w.Bounds()
	return b.X + b.W/2, b.Y + b.H/2
}

// clickEntryThenType clicks at (x, y), waits three frames, types "7" and
// returns the widget holding focus at the end.
func clickEntryThenType(t *testing.T, host core.Widget, x, y int) core.Widget {
	t.Helper()
	d, si := newGestureDispatcher(t)
	steps := clickAt(x, y)
	steps = append(steps,
		Step{Kind: GestureWait, Frames: 3},
		Step{Kind: GestureType, Text: "7"},
	)
	for _, p := range RunGesture(t, host, linkHostW, linkHostH, Gesture{Steps: steps}, nil, d, si) {
		t.Error(p)
	}
	return d.Focused()
}

func TestGesture_TextInputLeadingIconClickKeepsCaretInText(t *testing.T) {
	ti := inputs.NewTextInput("lead")
	ti.SetLeadingIcon(theme.IconSearch)
	host, _, _ := linkHost(t, ti)
	x, y := centre(ti.StartAdornment)
	focused := clickEntryThenType(t, host, x, y)
	if focused != core.Widget(ti) {
		t.Fatalf("focus three frames after a click on the leading icon = %v, want the field's text entry", focused)
	}
	if !strings.Contains(ti.Text(), "7") {
		t.Fatalf("typed character did not arrive in the text: %q", ti.Text())
	}
}

func TestGesture_TextInputTrailingIconClickKeepsCaretInText(t *testing.T) {
	ti := inputs.NewTextInput("trail")
	ti.SetTrailingIcon(theme.IconSearch)
	host, _, _ := linkHost(t, ti)
	x, y := centre(ti.EndAdornment)
	focused := clickEntryThenType(t, host, x, y)
	if focused != core.Widget(ti) {
		t.Fatalf("focus three frames after a click on the trailing icon = %v, want the field's text entry", focused)
	}
	if !strings.Contains(ti.Text(), "7") {
		t.Fatalf("typed character did not arrive in the text: %q", ti.Text())
	}
}

func TestGesture_NumberInputUnitSuffixClickKeepsCaretInText(t *testing.T) {
	n := inputs.NewNumberInput("unit")
	n.SetSuffix("kg")
	host, _, _ := linkHost(t, n)
	in := n.Input()
	x, y := centre(in.EndAdornment)
	focused := clickEntryThenType(t, host, x, y)
	if focused != core.Widget(in) {
		t.Fatalf("focus three frames after a click on the unit suffix = %v, want the field's text entry", focused)
	}
	if !strings.Contains(in.Text(), "7") {
		t.Fatalf("typed character did not arrive in the text: %q", in.Text())
	}
}

func TestGesture_NumberInputUnitPrefixClickKeepsCaretInText(t *testing.T) {
	n := inputs.NewNumberInput("pre")
	n.SetPrefix("US$")
	host, _, _ := linkHost(t, n)
	in := n.Input()
	x, y := centre(in.StartAdornment)
	focused := clickEntryThenType(t, host, x, y)
	if focused != core.Widget(in) {
		t.Fatalf("focus three frames after a click on the unit prefix = %v, want the field's text entry", focused)
	}
	if !strings.Contains(in.Text(), "7") {
		t.Fatalf("typed character did not arrive in the text: %q", in.Text())
	}
}

func TestGesture_ColorFieldHashClickKeepsCaretInText(t *testing.T) {
	f := inputs.NewColorField("cf")
	host, _, _ := linkHost(t, f)
	hash := core.FindByID(f, "cf_hash")
	entry, _ := core.FindByID(f, "cf_field").(*inputs.TextInput)
	if hash == nil || entry == nil {
		t.Fatal("ColorField has no cf_hash / cf_field part")
	}
	x, y := centre(hash)
	focused := clickEntryThenType(t, host, x, y)
	if focused != core.Widget(entry) {
		t.Fatalf("focus three frames after a click on the # area = %v, want the field's text entry", focused)
	}
	if !strings.Contains(strings.ToLower(entry.Text()), "7") {
		t.Fatalf("typed character did not arrive in the text: %q", entry.Text())
	}
}

// insideOf reports whether w is anc or has it in its parent chain. It compares
// the embedded BaseWidget, since a child's parent may be the owner's base.
func insideOf(w, anc core.Widget) bool {
	for ; w != nil; w = w.Parent() {
		if w.Base() == anc.Base() {
			return true
		}
	}
	return false
}

func TestGesture_NumberInputSpinnerPressLeavesFocusInside(t *testing.T) {
	n := inputs.NewNumberInput("spin")
	n.SetSpinnerStyle(inputs.NumberInputAdornment)
	n.SetValue(5)
	host, _, _ := linkHost(t, n)
	sp := n.Input().EndAdornment
	if sp == nil {
		t.Fatal("no spinner adornment")
	}
	b := sp.Bounds()
	x, y := b.X+b.W/2, b.Y+b.H/4 // the upper half: +
	d, si := newGestureDispatcher(t)
	steps := append(clickAt(x, y), Step{Kind: GestureWait, Frames: 3})
	for _, p := range RunGesture(t, host, linkHostW, linkHostH, Gesture{Steps: steps}, nil, d, si) {
		t.Error(p)
	}
	if got := n.Value(); got <= 5 {
		t.Fatalf("value after pressing +: %v, want it above 5", got)
	}
	if f := d.Focused(); f == nil || !insideOf(f, n) {
		t.Fatalf("focus three frames after pressing +: %v (%T), want a widget inside the NumberInput", idOf(f), f)
	}
}

func TestGesture_ComboBoxLeadingChipPressOpensList(t *testing.T) {
	cb := inputs.NewComboBox("cb", []string{"Apple", "Banana", "Cherry"})
	cb.Multiple = true
	cb.ChipDisplay = true
	cb.SetSelected(0, true)
	cb.SetSelected(1, true)
	host, _, _ := linkHost(t, cb)
	adorn := cb.Trigger().StartAdornment
	if adorn == nil {
		t.Fatal("a multi-select ComboBox with chip display has no chip strip")
	}
	b := adorn.Bounds()
	x, y := b.X+8, b.Y+b.H/2 // on the first chip, clear of its remove mark
	d, si := newGestureDispatcher(t)
	steps := append(clickAt(x, y), Step{Kind: GestureWait, Frames: 3})
	for _, p := range RunGesture(t, host, linkHostW, linkHostH, Gesture{Steps: steps}, nil, d, si) {
		t.Error(p)
	}
	if !cb.Expanded() {
		t.Fatal("a press on the leading chip left the list closed")
	}
}

// filteredTreeHost builds a Tree with one filtered column between two buttons.
func filteredTreeHost(t *testing.T) (host *inputs.Container, before, after *inputs.Button, tree *inputs.Tree) {
	t.Helper()
	tree = inputs.NewTree("ft")
	tree.SetColumns([]inputs.TreeColumn{{Title: "Name"}, {Title: "State"}})
	tree.HideRoot = true
	tree.SuppressHierarchy = true
	tree.ShowFilter = true
	items := make([]inputs.Row, 0, 4)
	for i := 0; i < 4; i++ {
		items = append(items, inputs.Row{
			Key:   inputs.RowKey("row" + strconv.Itoa(i)),
			Label: "row" + strconv.Itoa(i),
			Texts: []string{"row" + strconv.Itoa(i), "open"},
		})
	}
	tree.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: items,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	tree.SetColumnFilter(0, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "row"})
	host, before, after = linkHost(t, tree)
	return host, before, after, tree
}

// TestGesture_TabTrailThroughFilteredTree: Tab from the button before a
// filtered Tree reaches the Tree, then the filter bar's buttons, then the
// button after it. The bar had no parent link, so its buttons were unreachable
// and the trail went from the Tree straight back to the first control.
func TestGesture_TabTrailThroughFilteredTree(t *testing.T) {
	host, before, after, tree := filteredTreeHost(t)
	d, si := newGestureDispatcher(t)
	d.SetFocus(before)

	var trail []core.Widget
	observe := func(Frame) {
		f := d.Focused()
		if f != nil && (len(trail) == 0 || trail[len(trail)-1] != f) {
			trail = append(trail, f)
		}
	}
	var steps []Step
	for i := 0; i < 6; i++ {
		steps = append(steps,
			Step{Kind: GestureKey, Key: core.KeyTab},
			Step{Kind: GestureKeyUp, Key: core.KeyTab},
			Step{Kind: GestureWait, Frames: 2},
		)
	}
	for _, p := range RunGesture(t, host, linkHostW, linkHostH, Gesture{Steps: steps}, observe, d, si) {
		t.Error(p)
	}

	names := make([]string, len(trail))
	for i, w := range trail {
		names[i] = w.ID()
	}
	iTree, iBar, iAfter := -1, -1, -1
	for i, w := range trail {
		switch {
		case w == core.Widget(tree) && iTree < 0:
			iTree = i
		case w == core.Widget(after) && iAfter < 0:
			iAfter = i
		case iBar < 0 && w != core.Widget(tree) && w != core.Widget(after) && w != core.Widget(before) && insideOf(w, tree):
			iBar = i
		}
	}
	if iTree < 0 || iBar < 0 || iAfter < 0 || !(iTree < iBar && iBar < iAfter) {
		t.Fatalf("Tab trail from the first button = %v, want the Tree, then a filter bar button, then the last button", names)
	}
	if first := trail[0]; first != core.Widget(before) && first != core.Widget(tree) {
		t.Fatalf("trail starts at %s, want the first button or the Tree", first.ID())
	}
}

func idOf(w core.Widget) string {
	if w == nil {
		return "nil"
	}
	return w.ID()
}
