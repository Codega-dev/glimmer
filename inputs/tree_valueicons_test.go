package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// valueIconKindEntries is the shared Kind-column mapping used across tests.
func valueIconKindEntries() []ValueIcon {
	return []ValueIcon{
		{Value: "page", Icon: theme.IconFile},
		{Value: "widget", Icon: "extension"},
		{Value: "card", Icon: "label"},
	}
}

// valueIconFieldTree builds a field-keyed source-mode Tree over recs with a
// single mapped column.
func valueIconFieldTree(t *testing.T, col TreeColumn, recs ...map[string]any) *Tree {
	t.Helper()
	tt := NewTree("vi")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Field: "name", Sizing: ColumnFixed, Width: 100},
		col,
	})
	items := make([]Row, 0, len(recs))
	for i, rec := range recs {
		name, _ := rec["name"].(string)
		items = append(items, Row{
			Key:    RowKey(name + string(rune('0'+i))),
			Label:  name,
			Record: rec,
		})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Refresh()
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 260, H: 200})
	tt.Layout(tt.Bounds())
	return tt
}

// valueIconTipOf returns the ToolTip hosted under lbl, or nil.
func valueIconTipOf(lbl *Label) *ToolTip {
	for _, ch := range lbl.Children() {
		if tip, ok := ch.(*ToolTip); ok {
			return tip
		}
	}
	return nil
}

// checkValueIconCell asserts lbl is the icon-only cell for value/icon.
func checkValueIconCell(t *testing.T, lbl *Label, value, icon string) {
	t.Helper()
	if lbl.Text != "" {
		t.Errorf("icon cell Text = %q, want empty", lbl.Text)
	}
	if lbl.IconName != icon {
		t.Errorf("icon cell IconName = %q, want %q", lbl.IconName, icon)
	}
	if want := theme.Active().Tokens.Space(theme.IconUnitSm); lbl.IconSize != want {
		t.Errorf("icon cell IconSize = %d, want %d", lbl.IconSize, want)
	}
	if lbl.Selectable {
		t.Error("icon cell must not be selectable")
	}
	if lbl.Focusable {
		t.Error("icon cell must not be focusable")
	}
	if lbl.Editable {
		t.Error("icon cell must not be editable")
	}
	tip := valueIconTipOf(lbl)
	if tip == nil {
		t.Fatalf("icon cell for %q hosts no tooltip", value)
	}
	if tip.Text != value {
		t.Errorf("tooltip text = %q, want the value %q", tip.Text, value)
	}
	n := 0
	for _, ch := range lbl.Children() {
		if _, ok := ch.(*ToolTip); ok {
			n++
		}
	}
	if n != 1 {
		t.Errorf("icon cell hosts %d tooltips, want 1", n)
	}
}

func TestTree_ValueIconsBasic(t *testing.T) {
	cellTemplateTheme(t)
	tt := valueIconFieldTree(t,
		TreeColumn{Title: "Kind", Field: "kind", Sizing: ColumnFixed, Width: 120, ValueIcons: valueIconKindEntries()},
		map[string]any{"name": "a", "kind": "page"},
		map[string]any{"name": "b", "kind": "widget"},
		map[string]any{"name": "c", "kind": "card"},
	)
	rows := tt.VisibleNodes()
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(rows))
	}
	want := []struct{ value, icon string }{
		{"page", theme.IconFile},
		{"widget", "extension"},
		{"card", "label"},
	}
	for i, n := range rows {
		lbl, ok := tt.cellFor(n, 1).(*Label)
		if !ok {
			t.Fatalf("row %d cell = %T, want *Label", i, tt.cellFor(n, 1))
		}
		checkValueIconCell(t, lbl, want[i].value, want[i].icon)
	}
}

func TestTree_ValueIconsMatchIgnoresCase(t *testing.T) {
	cellTemplateTheme(t)
	tt := valueIconFieldTree(t,
		TreeColumn{Title: "Kind", Field: "kind", Sizing: ColumnFixed, Width: 120, ValueIcons: valueIconKindEntries()},
		map[string]any{"name": "a", "kind": "PAGE"},
		map[string]any{"name": "b", "kind": "  Widget  "},
	)
	rows := tt.VisibleNodes()
	lbl0, ok := tt.cellFor(rows[0], 1).(*Label)
	if !ok {
		t.Fatalf("row 0 cell = %T, want *Label", tt.cellFor(rows[0], 1))
	}
	checkValueIconCell(t, lbl0, "PAGE", theme.IconFile)
	lbl1, ok := tt.cellFor(rows[1], 1).(*Label)
	if !ok {
		t.Fatalf("row 1 cell = %T, want *Label", tt.cellFor(rows[1], 1))
	}
	checkValueIconCell(t, lbl1, "  Widget  ", "extension")
}

func TestTree_ValueIconsBeatBoolDerivation(t *testing.T) {
	cellTemplateTheme(t)
	tt := valueIconFieldTree(t,
		TreeColumn{Title: "On", Field: "on", Sizing: ColumnFixed, Width: 120, ValueIcons: []ValueIcon{
			{Value: "true", Icon: theme.IconCheckCircle},
			{Value: "false", Icon: theme.IconRemove},
		}},
		map[string]any{"name": "a", "on": true},
		map[string]any{"name": "b", "on": false},
	)
	rows := tt.VisibleNodes()
	lbl0, ok := tt.cellFor(rows[0], 1).(*Label)
	if !ok {
		t.Fatalf("bool true cell = %T, want icon *Label, not a Checkbox", tt.cellFor(rows[0], 1))
	}
	checkValueIconCell(t, lbl0, "true", theme.IconCheckCircle)
	lbl1, ok := tt.cellFor(rows[1], 1).(*Label)
	if !ok {
		t.Fatalf("bool false cell = %T, want icon *Label, not a Checkbox", tt.cellFor(rows[1], 1))
	}
	checkValueIconCell(t, lbl1, "false", theme.IconRemove)
}

func TestTree_ValueIconsFallbacks(t *testing.T) {
	cellTemplateTheme(t)
	build := func(icons []ValueIcon) *Tree {
		return valueIconFieldTree(t,
			TreeColumn{Title: "Kind", Field: "kind", Sizing: ColumnFixed, Width: 120, ValueIcons: icons},
			map[string]any{"name": "a", "kind": "page"},
			map[string]any{"name": "b", "kind": "other"},
		)
	}
	plain := build(nil)

	// A value with no entry gives today's cell.
	noEntry := build([]ValueIcon{{Value: "page", Icon: theme.IconFile}})
	rows, plainRows := noEntry.VisibleNodes(), plain.VisibleNodes()
	got := noEntry.cellFor(rows[1], 1)
	want := plain.cellFor(plainRows[1], 1)
	if fmt.Sprintf("%T", got) != fmt.Sprintf("%T", want) {
		t.Errorf("no-entry cell = %T, want today's %T", got, want)
	}
	if lbl, ok := got.(*Label); !ok || lbl.Text != "other" || lbl.IconName != "" {
		t.Errorf("no-entry cell = %T text/icon, want plain text %q", got, "other")
	}

	// An entry with an empty Icon falls back to text.
	emptyIcon := build([]ValueIcon{{Value: "page", Icon: ""}})
	got = emptyIcon.cellFor(emptyIcon.VisibleNodes()[0], 1)
	want = plain.cellFor(plainRows[0], 1)
	if fmt.Sprintf("%T", got) != fmt.Sprintf("%T", want) {
		t.Errorf("empty-icon cell = %T, want today's %T", got, want)
	}
	if lbl, ok := got.(*Label); !ok || lbl.Text != "page" || lbl.IconName != "" {
		t.Errorf("empty-icon cell renders an icon; want plain text %q", "page")
	}

	// An icon name the theme does not know still builds an icon cell: the
	// Label carries the unknown IconName and paints the missing-icon glyph.
	unknown := build([]ValueIcon{{Value: "page", Icon: "no_such_icon_xyz"}})
	got = unknown.cellFor(unknown.VisibleNodes()[0], 1)
	lbl, ok := got.(*Label)
	if !ok {
		t.Fatalf("unknown-icon cell = %T, want *Label", got)
	}
	checkValueIconCell(t, lbl, "page", "no_such_icon_xyz")
	lbl.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 24})
	s := canvas.NewCPUSurface(40, 24)
	lbl.Draw(s)
	ink := 0
	img := s.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y).A > 0 {
				ink++
			}
		}
	}
	if ink == 0 {
		t.Error("unknown-icon cell painted no ink, want the missing-icon glyph")
	}
}

func TestTree_ValueIconsBeatSourceCell(t *testing.T) {
	cellTemplateTheme(t)
	tt := NewTree("visrc")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Field: "name", Sizing: ColumnFixed, Width: 100},
		{Title: "Kind", Field: "kind", Sizing: ColumnFixed, Width: 120, ValueIcons: valueIconKindEntries()},
	})
	mk := func(name, kind string) Row {
		return Row{
			Key:    RowKey(name),
			Label:  name,
			Texts:  []string{name, kind},
			Record: map[string]any{"name": name, "kind": kind},
			Cells: []core.Widget{
				NewLabel(name + "-n", name),
				NewLabel(name+"-k", kind),
			},
		}
	}
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{mk("a", "page"), mk("b", "other")},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Refresh()
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 260, H: 200})
	tt.Layout(tt.Bounds())

	rows := tt.VisibleNodes()
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	lbl, ok := tt.cellFor(rows[0], 1).(*Label)
	if !ok {
		t.Fatalf("matching cell = %T, want icon *Label", tt.cellFor(rows[0], 1))
	}
	checkValueIconCell(t, lbl, "page", theme.IconFile)
	if tt.usesNodeCell(rows[0], 1) {
		t.Error("matching value must not use the source's cell")
	}
	got := tt.cellFor(rows[1], 1)
	if got != rows[1].Cells[1] {
		t.Errorf("non-matching cell should be the source's own widget")
	}
	if !tt.usesNodeCell(rows[1], 1) {
		t.Error("non-matching value must keep using the source's cell")
	}
}

func TestTree_ValueIconsLoseToTemplateAndCellFor(t *testing.T) {
	cellTemplateTheme(t)
	tt := templateTree(t, &CellTemplate{Widget: "ProgressBar", Props: map[string]string{"Value": "pct"}},
		map[string]any{"name": "alpha", "pct": 0.5},
	)
	cols := tt.Columns()
	cols[1].ValueIcons = []ValueIcon{{Value: "0.5", Icon: theme.IconFile}}
	tt.SetColumns(cols)
	tt.invalidateCellCache()
	tt.Refresh()
	if _, isBar := tt.cellFor(tt.VisibleNodes()[0], 1).(*ProgressBar); !isBar {
		t.Fatalf("cell = %T, want *ProgressBar (template still wins)", tt.cellFor(tt.VisibleNodes()[0], 1))
	}
	// An authored CellFor still wins over value icons. Use a Cells-free tree
	// so the source's own cell (which outranks CellFor, as today) is out of
	// the picture and the contest is CellFor versus the value icon.
	plain := valueIconFieldTree(t,
		TreeColumn{Title: "Kind", Field: "kind", Sizing: ColumnFixed, Width: 120, ValueIcons: valueIconKindEntries()},
		map[string]any{"name": "a", "kind": "page"},
	)
	plain.CellFor = func(n *TreeNode, col int) core.Widget { return NewLabel("custom", "authored") }
	plain.invalidateCellCache()
	plain.Refresh()
	lbl, ok := plain.cellFor(plain.VisibleNodes()[0], 1).(*Label)
	if !ok || lbl.Text != "authored" {
		t.Fatalf("cell = %T, want the authored Label (CellFor still wins)", plain.cellFor(plain.VisibleNodes()[0], 1))
	}
}

func valueIconSortTree(withIcons bool) *Tree {
	cols := []TreeColumn{{Title: "Name"}, {Title: "Kind"}}
	if withIcons {
		cols[1].ValueIcons = valueIconKindEntries()
	}
	tt := NewTree("visort")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns(cols)
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		{Label: "b", Texts: []string{"", "widget"}},
		{Label: "a", Texts: []string{"", "page"}},
		{Label: "c", Texts: []string{"", "card"}},
	}})
	tt.Refresh()
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 260, H: 200})
	tt.Layout(tt.Bounds())
	return tt
}

func valueIconLabels(tt *Tree) []string {
	out := []string{}
	for _, n := range tt.VisibleNodes() {
		out = append(out, n.Label)
	}
	return out
}

func TestTree_ValueIconsSortFilterCopyUnchanged(t *testing.T) {
	cellTemplateTheme(t)
	// Sorting reads the value, not the widget.
	a, b := valueIconSortTree(false), valueIconSortTree(true)
	a.toggleSort(1)
	b.toggleSort(1)
	la, lb := valueIconLabels(a), valueIconLabels(b)
	if fmt.Sprintf("%v", la) != fmt.Sprintf("%v", lb) {
		t.Fatalf("sorted order with icons = %v, without = %v; want identical", lb, la)
	}
	if fmt.Sprintf("%v", lb) != "[c a b]" {
		t.Errorf("sorted order = %v, want [c a b] (card < page < widget)", lb)
	}

	// An "is" filter matches the same rows with and without icons.
	a, b = valueIconSortTree(false), valueIconSortTree(true)
	a.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "PAGE"})
	b.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "PAGE"})
	la, lb = valueIconLabels(a), valueIconLabels(b)
	if fmt.Sprintf("%v", la) != fmt.Sprintf("%v", lb) {
		t.Fatalf("filtered rows with icons = %v, without = %v; want identical", lb, la)
	}
	if len(lb) != 1 || lb[0] != "a" {
		t.Errorf("filtered rows = %v, want [a]", lb)
	}

	// Copying reads the value, not the icon.
	a, b = valueIconSortTree(false), valueIconSortTree(true)
	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	defer clipboard.SetClipboardAPI(nil)
	a.Selection = SelectionMulti
	b.Selection = SelectionMulti
	for _, n := range a.VisibleNodes() {
		a.Select(n)
	}
	for _, n := range b.VisibleNodes() {
		b.Select(n)
	}
	a.copySelectionToClipboard()
	ca, _ := stub.Get()
	b.copySelectionToClipboard()
	cb, _ := stub.Get()
	if ca != cb {
		t.Fatalf("copied text with icons = %q, without = %q; want identical", cb, ca)
	}
	want := "b\twidget\na\tpage\nc\tcard"
	if cb != want {
		t.Errorf("copied text = %q, want %q", cb, want)
	}
}

func TestTree_ValueIconsRowHeightUnchanged(t *testing.T) {
	cellTemplateTheme(t)
	a, b := valueIconSortTree(false), valueIconSortTree(true)
	if len(a.VisibleNodes()) != len(b.VisibleNodes()) {
		t.Fatalf("row counts differ: %d vs %d", len(a.VisibleNodes()), len(b.VisibleNodes()))
	}
	for i := range a.VisibleNodes() {
		if ha, hb := a.rowHOf(i), b.rowHOf(i); ha != hb {
			t.Errorf("row %d height with icons = %d, without = %d; want equal", i, hb, ha)
		}
	}
	if ha, hb := a.TotalRowsHeight(), b.TotalRowsHeight(); ha != hb {
		t.Errorf("TotalRowsHeight with icons = %d, without = %d; want equal", hb, ha)
	}
}

func TestTree_ValueIconsPreviewUsesValues(t *testing.T) {
	cellTemplateTheme(t)
	tt := NewTree("viprev")
	tt.SetColumns([]TreeColumn{
		{Title: "Name"},
		{Title: "Kind", ValueIcons: []ValueIcon{
			{Value: "page", Icon: theme.IconFile},
			{Value: "widget", Icon: "extension"},
		}},
	})
	tt.Preview()
	rows := tt.VisibleNodes()
	if len(rows) != 3 {
		t.Fatalf("preview rows = %d, want 3", len(rows))
	}
	want := []string{"page", "widget", "page"}
	for i, n := range rows {
		if got := tt.cellDisplayText(n, 1); got != want[i] {
			t.Errorf("preview row %d col1 = %q, want %q", i, got, want[i])
		}
	}
}

func TestTree_ValueIconsHoverShowsTooltip(t *testing.T) {
	cellTemplateTheme(t)
	tt := valueIconFieldTree(t,
		TreeColumn{Title: "Kind", Field: "kind", Sizing: ColumnFixed, Width: 120, ValueIcons: valueIconKindEntries()},
		map[string]any{"name": "a", "kind": "page"},
	)
	lbl, ok := tt.cellFor(tt.VisibleNodes()[0], 1).(*Label)
	if !ok {
		t.Fatalf("cell = %T, want *Label", tt.cellFor(tt.VisibleNodes()[0], 1))
	}
	tip := valueIconTipOf(lbl)
	if tip == nil {
		t.Fatal("icon cell hosts no tooltip")
	}
	tip.HoverDelay = 1
	lbl.OnHover(&core.HoverEvent{Entered: true})
	tip.Update()
	if !tip.Visible() {
		t.Fatal("icon cell tooltip should be visible after hover")
	}
	if tip.Text != "page" {
		t.Errorf("tooltip text = %q, want %q", tip.Text, "page")
	}
}

// An entry's Label is the hover text in place of the stored value, and the
// cell floors its width at the icon so a squeezed column keeps it whole.
func TestTree_ValueIconsLabelAndMinWidth(t *testing.T) {
	cellTemplateTheme(t)
	tt := valueIconFieldTree(t,
		TreeColumn{Title: "Kind", Field: "kind", Sizing: ColumnContent, ValueIcons: []ValueIcon{
			{Value: "requirements", Icon: "label", Label: "Requirement"},
			{Value: "page", Icon: theme.IconFile},
		}},
		map[string]any{"name": "a", "kind": "requirements"},
		map[string]any{"name": "b", "kind": "page"},
	)
	rows := tt.VisibleNodes()
	want := []string{"Requirement", "page"}
	for i, n := range rows {
		lbl, ok := tt.cellFor(n, 1).(*Label)
		if !ok {
			t.Fatalf("row %d cell = %T, want *Label", i, tt.cellFor(n, 1))
		}
		if tip := valueIconTipOf(lbl); tip == nil || tip.Text != want[i] {
			t.Errorf("row %d tooltip = %v, want %q", i, tip, want[i])
		}
		if min := lbl.Base().Hints.Min.W; min < lbl.IconSize {
			t.Errorf("row %d icon cell min width %d, want at least the icon's %d", i, min, lbl.IconSize)
		}
	}
}
