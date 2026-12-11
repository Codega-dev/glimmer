package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// layoutTestTheme stages a minimal theme so headless layout has geometry.
func layoutTestTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// settleLayout runs one full pass so construction dirt is gone, then clears
// the flag by hand: a settled widget must stay clean across further
// identical passes, which is exactly what per-frame host layouts do.
// (Clearing by hand stands in for a Draw pass — these assertions are about
// what Layout dirties, not Draw.)
func settleLayout(t *testing.T, w interface {
	core.Widget
	NeedsRepaint() bool
}, r render.Rect) {
	t.Helper()
	w.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	w.Layout(r)
	core.ClearSubtreeRepaint(w)
}

// A steady-state Layout must not dirty: hosts re-run child Layout on every
// frame, so an unconditional Repaint there re-rasterises the whole tree at
// the frame rate (the idle-GPU repro: ~600 re-rasters per 10s window traced
// to ComboBox.Layout and Alert.Layout; Alert's case now covers Notice and
// NotificationList, which replaced it).
func TestLayoutIsIdempotentWhenNothingChanged(t *testing.T) {
	layoutTestTheme(t)
	r := render.Rect{X: 0, Y: 0, W: 200, H: 60}

	cb := NewComboBox("cb", []string{"a", "b"})
	settleLayout(t, cb, r)
	cb.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	cb.Layout(r)
	if cb.NeedsRepaint() {
		t.Error("steady-state ComboBox.Layout dirtied the widget — layout must be side-effect free")
	}

	// Alert is retired (Plan 90): its single message is a Notice, usually
	// inside a Stack NotificationList. Both must settle.
	no := NewNotice("no", "body")
	settleLayout(t, no, r)
	no.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	no.Layout(r)
	if no.NeedsRepaint() {
		t.Error("steady-state Notice.Layout dirtied the widget — layout must be side-effect free")
	}

	nl := NewNotificationList("nl")
	nl.SetLayout(NotificationListLayoutStack)
	nl.MaxVisible = 1
	nl.AddNotice(NewNotice("nl-notice", "body"))
	settleLayout(t, nl, r)
	nl.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	nl.Layout(r)
	if nl.NeedsRepaint() {
		t.Error("steady-state NotificationList.Layout dirtied the widget — layout must be side-effect free")
	}

	ti := NewTextInput("ti")
	settleLayout(t, ti, r)
	ti.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	ti.Layout(r)
	if ti.NeedsRepaint() {
		t.Error("steady-state TextInput.Layout dirtied the widget — layout must be side-effect free")
	}

	btn := NewButton("btn", "OK")
	settleLayout(t, btn, r)
	btn.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	btn.Layout(r)
	if btn.NeedsRepaint() {
		t.Error("steady-state Button.Layout dirtied the widget — layout must be side-effect free")
	}

	acc := NewAccordion("acc", "Section")
	acc.AddChild(NewLabel("acc-body", "body"))
	settleLayout(t, acc, r)
	acc.Layout(r)
	if acc.NeedsRepaint() {
		t.Error("steady-state Accordion.Layout dirtied the widget — layout must be side-effect free")
	}

	sp := NewSplitter("sp", SplitterVertical)
	sp.First = NewLabel("sp-a", "a")
	sp.Second = NewLabel("sp-b", "b")
	settleLayout(t, sp, r)
	sp.Layout(r)
	if sp.NeedsRepaint() {
		t.Error("steady-state Splitter.Layout dirtied the widget — layout must be side-effect free")
	}

	sw := NewStackedWidget("sw")
	sw.AddPage(NewLabel("sw-0", "zero"))
	sw.AddPage(NewLabel("sw-1", "one"))
	settleLayout(t, sw, r)
	sw.Layout(r)
	if sw.NeedsRepaint() {
		t.Error("steady-state StackedWidget.Layout dirtied the widget — layout must be side-effect free")
	}

	tv := NewTabView("tv")
	tv.AddTab("one", NewLabel("tv-0", "zero"))
	tv.AddTab("two", NewLabel("tv-1", "one"))
	settleLayout(t, tv, r)
	tv.Layout(r)
	if tv.NeedsRepaint() {
		t.Error("steady-state TabView.Layout dirtied the widget — layout must be side-effect free")
	}

	tr := NewTree("tr")
	tr.SetColumns([]TreeColumn{{Title: "Name"}})
	settleLayout(t, tr, r)
	tr.Layout(r)
	if tr.NeedsRepaint() {
		t.Error("steady-state Tree.Layout dirtied the widget — layout must be side-effect free")
	}

	// A Tree with per-row Checkbox selection (the Tickets page) lays a
	// SelectableList out for every row on every frame; each must settle, or
	// the whole window re-rasterises at the frame rate (Repaint bubbles to
	// the root).
	cbt := NewTree("cbt")
	cbt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Type"}})
	cbt.SuppressHierarchy = true
	cbt.HideRoot = true
	cbt.OverflowY = OverflowAuto
	cbt.Selection = SelectionMulti
	cbt.SelectionStyle = SelectionCheckbox
	root := &TreeNode{Label: "root"}
	for _, l := range []string{"a", "b", "c"} {
		root.Children = append(root.Children, &TreeNode{Label: l})
	}
	cbt.SetRoot(root)
	settleLayout(t, cbt, r)
	cbt.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	cbt.Layout(r)
	if cbt.NeedsRepaint() {
		t.Error("steady-state Tree.Layout with SelectionCheckbox dirtied the widget — a row Checkbox's Layout must not repaint")
	}

	// SelectionCheckboxOnHover lays every hidden box out too, so a revealed
	// one is already in place; those passes must settle the same way, with
	// and without a hovered row.
	hvt := NewTree("hvt")
	hvt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Type"}})
	hvt.SuppressHierarchy = true
	hvt.HideRoot = true
	hvt.Selection = SelectionMulti
	hvt.SelectionStyle = SelectionCheckboxOnHover
	hvRoot := &TreeNode{Label: "root"}
	for _, l := range []string{"a", "b", "c"} {
		hvRoot.Children = append(hvRoot.Children, &TreeNode{Label: l})
	}
	hvt.SetRoot(hvRoot)
	settleLayout(t, hvt, r)
	hvt.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	hvt.Layout(r)
	if hvt.NeedsRepaint() {
		t.Error("steady-state Tree.Layout with SelectionCheckboxOnHover dirtied the widget")
	}
	hvt.hot = hvRoot.Children[0]
	settleLayout(t, hvt, r)
	hvt.Layout(r)
	if hvt.NeedsRepaint() {
		t.Error("steady-state Tree.Layout with SelectionCheckboxOnHover and a hovered row dirtied the widget")
	}

	for name, w := range map[string]interface {
		core.Widget
		NeedsRepaint() bool
	}{
		"Checkbox": NewCheckbox("cb3", []string{"x"}),
		"Avatar":   NewAvatar("av", "AB"),
		"Backdrop": NewBackdrop("bd"),
		"Skeleton": NewSkeleton("sk"),
		"Drawer":   NewDrawer("dr"),
	} {
		settleLayout(t, w, r)
		w.Layout(r)
		if w.NeedsRepaint() {
			t.Errorf("steady-state %s.Layout dirtied the widget — layout must be side-effect free", name)
		}
	}
}

// Removing Checkbox.Layout's blanket repaint moved the redraw duty onto
// Tree.syncCheckboxState: a selection change must still dirty the row's
// checkbox, and an unchanged sync must not.
func TestTreeCheckboxRepaintsOnSelectionChangeOnly(t *testing.T) {
	layoutTestTheme(t)
	tt := NewTree("sel")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.Selection = SelectionMulti
	tt.SelectionStyle = SelectionCheckbox
	n := &TreeNode{Label: "a"}
	tt.SetRoot(&TreeNode{Label: "root", Children: []*TreeNode{n}})
	cb := tt.selectionCheckboxFor(n)
	core.ClearSubtreeRepaint(cb)
	tt.syncCheckboxState(cb, n)
	if cb.NeedsRepaint() {
		t.Error("an unchanged checkbox sync dirtied the checkbox")
	}
	tt.selected[n] = true
	tt.syncCheckboxState(cb, n)
	if !cb.NeedsRepaint() {
		t.Error("selecting a row did not dirty its checkbox — it would draw stale")
	}
}

// Adornment flips still repaint: idempotence must not swallow a real
// chrome change (chip strip appearing/disappearing, float label, seam).
func TestComboBoxAdornmentsRepaintOnChangeOnly(t *testing.T) {
	layoutTestTheme(t)
	cb := NewComboBox("cb2", []string{"a", "b"})
	cb.Multiple = true
	cb.ChipDisplay = true
	cb.SetSelected(0, true)
	if changed := cb.syncAdornments(); !changed {
		t.Fatal("enabling chips+float label reported no change")
	}
	if changed := cb.syncAdornments(); changed {
		t.Fatal("steady-state syncAdornments reported a change")
	}
}
