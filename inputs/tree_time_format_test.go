package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/timefmt"
)

var treeTestEST = time.FixedZone("EST", -5*3600)

// fixTreeNow pins the Tree's clock so adaptive time cells render
// deterministically. Must run before any cell is built — cells cache
// their display text at build time.
func fixTreeNow(t *testing.T, now time.Time) {
	t.Helper()
	t.Cleanup(clock.Set(clock.Fixed(now)))
}

func treeTimeNow() time.Time {
	return time.Date(2026, time.November, 14, 15, 4, 5, 0, treeTestEST)
}

// timeCellText builds the (node, col) default cell and reads its Label text.
func timeCellText(t *testing.T, tt *Tree, node *TreeNode, col int) string {
	t.Helper()
	w := tt.cellFor(node, col)
	lbl, ok := w.(*Label)
	if !ok {
		t.Fatalf("cellFor(%v, %d) = %T; want *Label", node, col, w)
	}
	return lbl.Text
}

// TestTree_TimeCellAutoNoCellType: a createdAt column with no CellType
// holding an RFC 3339 string shows the Auto form, not raw ISO.
func TestTree_TimeCellAutoNoCellType(t *testing.T) {
	tt := NewTree("timeauto")
	fixTreeNow(t, treeTimeNow())
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "createdAt"}})
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		{Label: "a", Texts: []string{"", "2026-11-12T15:04:05-05:00"}},
		{Label: "b", Texts: []string{"", "2026-11-14T15:04:05.123456Z"}},
	}})
	tt.Refresh()

	rows := tt.VisibleNodes()
	if len(rows) != 2 {
		t.Fatalf("visible rows = %d; want 2", len(rows))
	}
	// EST instant, same year: "Nov 12, 3:04 PM".
	if got, want := timeCellText(t, tt, rows[0], 1), "Nov 12, 3:04 PM"; got != want {
		t.Errorf("Auto cell = %q; want %q", got, want)
	}
	// Omni-form UTC instant (fractional seconds): 10:04 AM EST, today.
	if got, want := timeCellText(t, tt, rows[1], 1), "10:04 AM"; got != want {
		t.Errorf("Auto cell (omni form) = %q; want %q", got, want)
	}
}

// TestTree_TimeCellAutoRecordTime: a time.Time in a field-keyed Record
// shows the Auto form; a date-only string shows the date-only form.
func TestTree_TimeCellAutoRecordTime(t *testing.T) {
	tt := NewTree("timerecord")
	fixTreeNow(t, treeTimeNow())
	tt.SetColumns([]TreeColumn{{Title: "Name", Field: "name"}, {Title: "createdAt", Field: "createdAt"}})
	moment := time.Date(2026, time.November, 12, 15, 4, 0, 0, treeTestEST)
	src := &SliceSource[int]{
		Items: []int{0, 1},
		Key:   func(i int) RowKey { return RowKey([]string{"a", "b"}[i]) },
		Row: func(i int) Row {
			rec := map[string]any{"name": "moment", "createdAt": moment}
			if i == 1 {
				rec = map[string]any{"name": "day", "createdAt": "2026-11-12"}
			}
			return Row{Key: RowKey([]string{"a", "b"}[i]), Record: rec}
		},
	}
	tt.SetSource(src)

	rows := tt.VisibleNodes()
	if len(rows) != 2 {
		t.Fatalf("visible rows = %d; want 2", len(rows))
	}
	if got, want := timeCellText(t, tt, rows[0], 1), "Nov 12, 3:04 PM"; got != want {
		t.Errorf("Auto cell (Record time.Time) = %q; want %q", got, want)
	}
	if got, want := timeCellText(t, tt, rows[1], 1), "Nov 12"; got != want {
		t.Errorf("Auto cell (Record date-only) = %q; want %q", got, want)
	}
}

// TestTree_TimeCellEditableFormatsWithRawEditValue: the same column in an
// Editor-driven or GridEdit Tree shows the Auto form like a read-only tree —
// only Designer cells stay raw. The raw ISO string rides along as the
// label's edit value so edits and commits still see the real text.
func TestTree_TimeCellEditableFormatsWithRawEditValue(t *testing.T) {
	raw := "2026-11-12T15:04:05-05:00"
	for _, mode := range []struct {
		name  string
		apply func(tt *Tree)
	}{
		{"editable", func(tt *Tree) {
			tt.SetColumns([]TreeColumn{
				{Title: "Name", Editor: CellEditor{Kind: EditText}},
				{Title: "createdAt", Editor: CellEditor{Kind: EditText}},
			})
		}},
		{"gridedit", func(tt *Tree) { tt.GridEdit = true }},
	} {
		tt := NewTree("timeraw-" + mode.name)
		fixTreeNow(t, treeTimeNow())
		tt.HideRoot = true
		tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "createdAt"}})
		mode.apply(tt)
		tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
			{Label: "a", Texts: []string{"", raw}},
		}})
		tt.Refresh()
		rows := tt.VisibleNodes()
		if len(rows) != 1 {
			t.Fatalf("%s: visible rows = %d; want 1", mode.name, len(rows))
		}
		lbl, ok := tt.cellFor(rows[0], 1).(*Label)
		if !ok {
			t.Fatalf("%s: cell type = %T; want *Label", mode.name, tt.cellFor(rows[0], 1))
		}
		if lbl.Text != "Nov 12, 3:04 PM" {
			t.Errorf("%s: cell = %q; want Auto form %q", mode.name, lbl.Text, "Nov 12, 3:04 PM")
		}
		if !lbl.HasEditValue() || lbl.EditValue() != raw {
			t.Errorf("%s: edit value = %q; want raw %q", mode.name, lbl.EditValue(), raw)
		}
	}
}

// TestTree_TimeCellSortFilterUseRaw: sorting and a contains filter
// still compare the raw value, not the Auto form.
func TestTree_TimeCellSortFilterUseRaw(t *testing.T) {
	build := func() *Tree {
		tt := NewTree("timesort")
		fixTreeNow(t, treeTimeNow())
		tt.HideRoot = true
		tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "createdAt"}})
		tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
			{Label: "later", Texts: []string{"", "2026-11-13T15:04:05Z"}},
			{Label: "earlier", Texts: []string{"", "2026-11-12T15:04:05Z"}},
		}})
		tt.Refresh()
		return tt
	}

	// Sorting by the timestamp column orders by the raw ISO value:
	// "earlier" first even though both render as "Nov 1x, …".
	tt := build()
	tt.toggleSort(1)
	rows := tt.VisibleNodes()
	if len(rows) != 2 || rows[0].Label != "earlier" || rows[1].Label != "later" {
		t.Fatalf("sorted rows = %v; want [earlier later]", timeRowLabels(rows))
	}
	if got := timeCellText(t, tt, rows[0], 1); got == "2026-11-12T15:04:05Z" {
		t.Fatalf("sorted cell shows raw %q; want the Auto form", got)
	}

	// A contains filter for "2026" matches the raw ISO of both rows.
	// Neither Auto form ("Nov 12, 10:04 AM" / "Nov 13, 10:04 AM")
	// contains "2026", so matching rows proves raw comparison.
	tt = build()
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "2026"})
	rows = tt.VisibleNodes()
	if len(rows) != 2 {
		t.Fatalf("contains %q matches %d rows; want 2 (raw comparison)", "2026", len(rows))
	}
}

func timeRowLabels(rows []*TreeNode) []string {
	out := make([]string, len(rows))
	for i, n := range rows {
		out[i] = n.Label
	}
	return out
}

// TestTree_TimeCellExplicitTypesLocal: CellType date/datetime render
// in local time — a UTC instant that is a different local day reads
// under the local day.
func TestTree_TimeCellExplicitTypesLocal(t *testing.T) {
	// 02:00Z Nov 14 is 21:00 Nov 13 in EST.
	now := time.Date(2026, time.November, 13, 22, 0, 0, 0, treeTestEST)
	tt := NewTree("timelocal")
	fixTreeNow(t, now)
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name"},
		{Title: "Day", CellType: "date"},
		{Title: "Moment", CellType: "datetime"},
	})
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		{Label: "a", Texts: []string{"", "2026-11-14T02:00:00Z", "2026-11-14T02:00:00Z"}},
		{Label: "b", Texts: []string{"", "2026-11-14", "2026-11-14"}},
	}})
	tt.Refresh()

	rows := tt.VisibleNodes()
	if len(rows) != 2 {
		t.Fatalf("visible rows = %d; want 2", len(rows))
	}
	if got, want := timeCellText(t, tt, rows[0], 1), "Nov 13, 2026"; got != want {
		t.Errorf("date cell (UTC instant) = %q; want %q (local day)", got, want)
	}
	if got, want := timeCellText(t, tt, rows[0], 2), "Nov 13, 2026 9:00 PM"; got != want {
		t.Errorf("datetime cell (UTC instant) = %q; want %q (local)", got, want)
	}
	// Date-only values do not shift: Nov 14 stays Nov 14.
	if got, want := timeCellText(t, tt, rows[1], 1), "Nov 14, 2026"; got != want {
		t.Errorf("date cell (date-only) = %q; want %q", got, want)
	}
	// A date-only value under CellType datetime shows the date alone —
	// there is no time of day to show, and midnight would be a lie.
	if got, want := timeCellText(t, tt, rows[1], 2), "Nov 14, 2026"; got != want {
		t.Errorf("datetime cell (date-only) = %q; want %q", got, want)
	}
}

// TestTree_TimeCellClock24: a Clock24 locale renders the 24-hour clock
// in the Auto and datetime forms.
func TestTree_TimeCellClock24(t *testing.T) {
	saved := timefmt.ActiveLocale()
	defer timefmt.SetActiveLocale(saved)
	loc := timefmt.LocaleEnglishUS
	loc.Clock24 = true
	timefmt.SetActiveLocale(loc)

	tt := NewTree("timeclock24")
	fixTreeNow(t, treeTimeNow())
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Moment", CellType: "datetime"}})
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		{Label: "a", Texts: []string{"", "2026-11-12T15:04:05-05:00"}},
	}})
	tt.Refresh()

	rows := tt.VisibleNodes()
	if len(rows) != 1 {
		t.Fatalf("visible rows = %d; want 1", len(rows))
	}
	if got, want := timeCellText(t, tt, rows[0], 1), "Nov 12, 2026 15:04"; got != want {
		t.Errorf("datetime cell (Clock24) = %q; want %q", got, want)
	}
}
