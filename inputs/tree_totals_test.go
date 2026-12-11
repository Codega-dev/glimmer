package inputs

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
)

// totalsRect0 is the rect the totals tests lay their trees out in.
var totalsRect0 = render.Rect{X: 0, Y: 0, W: 560, H: 420}

// totalsOrderCols are the mock's Item / Qty / Amount columns plus a Status
// column to filter on; Qty and Amount sum.
func totalsOrderCols() []TreeColumn {
	return []TreeColumn{
		{Title: "Item", Field: "item"},
		{Title: "Qty", Field: "qty", Sizing: ColumnContent, Aggregate: AggregateSum},
		{Title: "Amount", Field: "amount", Sizing: ColumnContent, Aggregate: AggregateSum},
		{Title: "Status", Field: "status", Sizing: ColumnContent},
	}
}

// totalsOrderRecords are three order lines: 480.00 / 600.00 / 160.00 over
// quantities 2 / 5 / 1, the last one closed.
func totalsOrderRecords() []map[string]any {
	return []map[string]any{
		{"item": "Office chair", "qty": 2, "amount": "480.00", "status": "open"},
		{"item": "Standing desk", "qty": 5, "amount": "600.00", "status": "open"},
		{"item": "Monitor arm", "qty": 1, "amount": "160.00", "status": "closed"},
	}
}

// staticTotalsTree is a static (SetRoot) flat table over recs with cols and
// the totals row on, laid out at totalsRect0.
func staticTotalsTree(cols []TreeColumn, recs []map[string]any) *Tree {
	tt := NewTree("totals-static")
	tt.SetColumns(cols)
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.ShowTotals = true
	root := &TreeNode{Label: "root", Expanded: true}
	for _, rec := range recs {
		label, _ := rec["item"].(string)
		root.Children = append(root.Children, &TreeNode{Label: label, Record: rec})
	}
	tt.SetRoot(root)
	tt.Layout(totalsRect0)
	return tt
}

// sourceTotalsTree is the same table over a SliceSource.
func sourceTotalsTree(cols []TreeColumn, recs []map[string]any) *Tree {
	rows := make([]Row, len(recs))
	for i, rec := range recs {
		label, _ := rec["item"].(string)
		rows[i] = Row{Key: RowKey(label), Label: label, Record: rec}
	}
	tt := NewTree("totals-source")
	tt.SetColumns(cols)
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.ShowTotals = true
	tt.SetSource(&SliceSource[Row]{
		Items: rows,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(totalsRect0)
	return tt
}

// wantTotal fails unless col's totals value is known and equals want, and
// its band Label shows it.
func wantTotal(t *testing.T, tt *Tree, col int, want string) {
	t.Helper()
	got, ok := tt.totalValue(col)
	if !ok {
		t.Fatalf("column %d total not known, want %q", col, want)
	}
	if got != want {
		t.Fatalf("column %d total = %q, want %q", col, got, want)
	}
	tt.Layout(tt.Bounds())
	if lbl := tt.totals.cells[col]; lbl == nil || lbl.Text != want {
		t.Fatalf("column %d band Label = %v, want text %q", col, lbl, want)
	}
}

func TestTotalsSumStaticRows(t *testing.T) {
	for _, tc := range []struct {
		name string
		make func([]TreeColumn, []map[string]any) *Tree
	}{{"static", staticTotalsTree}, {"source", sourceTotalsTree}} {
		t.Run(tc.name, func(t *testing.T) {
			tt := tc.make(totalsOrderCols(), totalsOrderRecords())
			wantTotal(t, tt, 2, "1240.00")
			wantTotal(t, tt, 1, "8")
			if col := tt.totalsLabelCol(); col != 0 {
				t.Fatalf("totalsLabelCol = %d, want 0 (Item, the first column without an aggregate)", col)
			}
			lbl := tt.totals.label
			if lbl == nil || lbl.Text != "Total" {
				t.Fatalf("totals caption = %v, want \"Total\"", lbl)
			}
			if !tt.totalsColumnRect(0).ContainsRect(lbl.Bounds()) {
				t.Fatalf("caption bounds %+v outside the Item cell %+v", lbl.Bounds(), tt.totalsColumnRect(0))
			}
			if _, ok := tt.totalValue(0); ok {
				t.Fatal("Item has no aggregate, but reports a totals value")
			}
		})
	}
	// A total formats through the column's own formatter: a "number"
	// column shows the integral sum without decimals, like its body cells.
	cols := totalsOrderCols()
	cols[2].CellType = "number"
	tt := staticTotalsTree(cols, totalsOrderRecords())
	wantTotal(t, tt, 2, "1240")
}

func TestTotalsRespectFilters(t *testing.T) {
	for _, tc := range []struct {
		name string
		make func([]TreeColumn, []map[string]any) *Tree
	}{{"static", staticTotalsTree}, {"source", sourceTotalsTree}} {
		t.Run(tc.name, func(t *testing.T) {
			tt := tc.make(totalsOrderCols(), totalsOrderRecords())
			wantTotal(t, tt, 2, "1240.00")
			// Status is "open" excludes the closed Monitor arm (160.00, qty 1).
			tt.SetColumnFilter(3, ColumnFilter{Op: FilterEquals, Value: "open"})
			tt.Layout(totalsRect0)
			if n := len(tt.VisibleNodes()); n != 2 {
				t.Fatalf("visible rows under the filter = %d, want 2", n)
			}
			wantTotal(t, tt, 2, "1080.00")
			wantTotal(t, tt, 1, "7")
			tt.ClearColumnFilter(3)
			tt.Layout(totalsRect0)
			wantTotal(t, tt, 2, "1240.00")
		})
	}
}

func TestTotalsTopLevelOnly(t *testing.T) {
	cols := totalsOrderCols()
	tt := NewTree("totals-nested")
	tt.SetColumns(cols)
	tt.HideRoot = true
	tt.ShowTotals = true
	kit := &TreeNode{Label: "Desk kit", Expanded: true, Record: map[string]any{"item": "Desk kit", "qty": 1, "amount": "900.00"},
		Children: []*TreeNode{
			{Label: "Desk", Record: map[string]any{"item": "Desk", "qty": 1, "amount": "600.00"}},
			{Label: "Chair", Record: map[string]any{"item": "Chair", "qty": 1, "amount": "300.00"}},
		}}
	lamp := &TreeNode{Label: "Lamp", Record: map[string]any{"item": "Lamp", "qty": 2, "amount": "40.00"}}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{kit, lamp}})
	tt.Layout(totalsRect0)
	if n := len(tt.VisibleNodes()); n != 4 {
		t.Fatalf("visible rows = %d, want 4 (the kit's children listed under it)", n)
	}
	// The kit's children are listed but not counted again.
	wantTotal(t, tt, 2, "940.00")
	wantTotal(t, tt, 1, "3")

	// A source-backed hierarchy counts its root level only, too.
	src := &SliceSource[Row]{
		Items: []Row{
			{Key: "kit", Label: "Desk kit", HasKids: true, Record: kit.Record},
			{Key: "lamp", Label: "Lamp", Record: lamp.Record},
		},
		Key: func(r Row) RowKey { return r.Key },
		Row: func(r Row) Row { return r },
		Kids: func(r Row) []Row {
			if r.Key != "kit" {
				return nil
			}
			return []Row{
				{Key: "desk", Label: "Desk", Record: kit.Children[0].Record},
				{Key: "chair", Label: "Chair", Record: kit.Children[1].Record},
			}
		},
	}
	st := NewTree("totals-nested-src")
	st.SetColumns(cols)
	st.ShowTotals = true
	st.SetSource(src)
	expandKey(t, st, "kit")
	st.Layout(totalsRect0)
	if n := len(st.VisibleNodes()); n != 4 {
		t.Fatalf("source visible rows = %d, want 4", n)
	}
	wantTotal(t, st, 2, "940.00")
}

// pagedTotalsSource is a sized source of item rows that can hold its page
// answers until the test releases them, counting every Page call. With
// aggregate set it is also an AggregatingSource, and with filtering a
// FilteringSource (see aggTotalsSource).
type pagedTotalsSource struct {
	rows    []Row
	changes core.Publisher[Change]
	hold    bool
	pending []func()
	pages   int
}

func newPagedTotalsSource(n int) *pagedTotalsSource {
	s := &pagedTotalsSource{}
	for i := 1; i <= n; i++ {
		label := fmt.Sprintf("Item %d", i)
		s.rows = append(s.rows, Row{Key: RowKey(label), Label: label, Record: map[string]any{
			"item": label, "qty": 1, "amount": i,
		}})
	}
	return s
}

func (s *pagedTotalsSource) Columns() []TreeColumn            { return nil }
func (s *pagedTotalsSource) Changes() *core.Publisher[Change] { return &s.changes }
func (s *pagedTotalsSource) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	s.pages++
	answer := func() {
		if parent != "" {
			done(Page{Total: 0}, nil)
			return
		}
		end := offset + limit
		if limit <= 0 || end > len(s.rows) {
			end = len(s.rows)
		}
		if offset > end {
			offset = end
		}
		done(Page{Items: s.rows[offset:end], Total: len(s.rows)}, nil)
	}
	if s.hold {
		s.pending = append(s.pending, answer)
		return
	}
	answer()
}

// release answers the oldest held page; false when none is held.
func (s *pagedTotalsSource) release() bool {
	if len(s.pending) == 0 {
		return false
	}
	answer := s.pending[0]
	s.pending = s.pending[1:]
	answer()
	return true
}

// sumAmounts is the Amount sum over the rows whose label passes keep.
func (s *pagedTotalsSource) sumAmounts(keep func(string) bool) (sum, n int) {
	for _, r := range s.rows {
		if keep(r.Label) {
			sum += r.Record["amount"].(int)
			n++
		}
	}
	return sum, n
}

// itemQtyAmountCols are Item / Qty / Amount with Qty and Amount summed.
func itemQtyAmountCols() []TreeColumn {
	return totalsOrderCols()[:3]
}

func TestTotalsNeverFromPartialPage(t *testing.T) {
	src := newPagedTotalsSource(250)
	src.hold = true
	tt := NewTree("totals-partial")
	tt.SetColumns(itemQtyAmountCols())
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.PageLimit = 50
	tt.ShowTotals = true
	tt.SetSource(src)
	full, _ := src.sumAmounts(func(string) bool { return true })
	want := strconv.Itoa(full)
	surface := canvas.NewCPUSurface(totalsRect0.W, totalsRect0.H)
	placeholders := 0
	frame := func(step int) bool {
		tt.Layout(totalsRect0)
		tt.Draw(surface)
		got, ok := tt.totalValue(2)
		shown := tt.totals.cells[2].Text
		if !ok {
			placeholders++
			if shown != "" {
				t.Fatalf("step %d: placeholder frame shows %q in the band", step, shown)
			}
			return false
		}
		if got != want || shown != want {
			t.Fatalf("step %d: total %q (band %q), want the full-set sum %q — a partial set was reduced", step, got, shown, want)
		}
		return true
	}
	done := false
	for step := 0; step < 100; step++ {
		done = frame(step)
		if !src.release() {
			break
		}
	}
	done = frame(-1)
	if !done {
		t.Fatal("total never became known after every page loaded")
	}
	if placeholders == 0 {
		t.Fatal("no frame showed the placeholder while pages were loading")
	}
	if src.pages != 5 {
		t.Fatalf("Page calls = %d, want 5 (the root level of 250 rows in pages of 50)", src.pages)
	}
	wantTotal(t, tt, 1, "250")
}

// aggTotalsSource is pagedTotalsSource as an AggregatingSource and a
// FilteringSource. It accepts Sum on every column and accepts rules only
// while acceptRules; SetRules publishes the reload the contract requires.
// Its sums are canned: the full set's, or ruledSum while rules apply.
type aggTotalsSource struct {
	*pagedTotalsSource
	acceptRules bool
	rules       map[int]predicate.Node
	ruledSum    int
	aggCalls    map[int]int
}

func (s *aggTotalsSource) SupportsAggregate(col int, agg ColumnAggregate) bool {
	return agg == AggregateSum
}

func (s *aggTotalsSource) Aggregate(col int, agg ColumnAggregate, done func(any, error)) {
	if s.aggCalls == nil {
		s.aggCalls = map[int]int{}
	}
	s.aggCalls[col]++
	if col == 1 {
		done(len(s.rows), nil)
		return
	}
	if len(s.rules) > 0 {
		done(float64(s.ruledSum), nil)
		return
	}
	sum, _ := s.sumAmounts(func(string) bool { return true })
	done(float64(sum), nil)
}

func (s *aggTotalsSource) SupportsRule(col int, rule predicate.Node) bool { return s.acceptRules }

func (s *aggTotalsSource) SetRules(rules map[int]predicate.Node, logic FilterLogic) {
	s.rules = rules
	s.changes.Publish(Change{Kind: ChangeReload})
}

func TestTotalsDelegateToAggregatingSource(t *testing.T) {
	src := &aggTotalsSource{pagedTotalsSource: newPagedTotalsSource(250), acceptRules: true, ruledSum: 4242}
	tt := NewTree("totals-delegated")
	tt.SetColumns(itemQtyAmountCols())
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.PageLimit = 50
	tt.ShowTotals = true
	tt.SetSource(src)
	tt.Layout(totalsRect0)

	if !tt.srcQuery.totalsDelegated || tt.srcQuery.totalsLoad {
		t.Fatalf("delegated / load = %v / %v, want the source to reduce", tt.srcQuery.totalsDelegated, tt.srcQuery.totalsLoad)
	}
	full, _ := src.sumAmounts(func(string) bool { return true })
	wantTotal(t, tt, 2, strconv.Itoa(full))
	wantTotal(t, tt, 1, "250")
	if src.aggCalls[1] != 1 || src.aggCalls[2] != 1 {
		t.Fatalf("Aggregate calls = %v, want one per aggregated column", src.aggCalls)
	}
	if src.pages != 1 {
		t.Fatalf("Page calls = %d, want 1: delegated totals request no remaining pages", src.pages)
	}
	// Refreshing and laying out again never re-asks by itself.
	tt.Refresh()
	tt.Layout(totalsRect0)
	if src.aggCalls[2] != 1 {
		t.Fatalf("Aggregate calls after a refresh = %d, want still 1", src.aggCalls[2])
	}

	// A rule the source accepts: asked once more, with the source's answer
	// under the rule, and still no remaining pages.
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "Item 2"})
	tt.Layout(totalsRect0)
	if !tt.srcQuery.totalsDelegated {
		t.Fatal("a pushed rule must keep the totals delegated")
	}
	if src.aggCalls[1] != 2 || src.aggCalls[2] != 2 {
		t.Fatalf("Aggregate calls after one rules change = %v, want 2 per column", src.aggCalls)
	}
	wantTotal(t, tt, 2, "4242")
	if src.pages != 2 {
		t.Fatalf("Page calls = %d, want 2 (the first page again after the source's reload)", src.pages)
	}

	// A rule the source cannot push filters in memory: the totals fall back
	// to loading the complete root and reducing the matches there.
	src.acceptRules = false
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "Item 1"})
	tt.Layout(totalsRect0)
	if tt.srcQuery.totalsDelegated || !tt.srcQuery.totalsLoad {
		t.Fatalf("delegated / load = %v / %v, want the in-memory fallback", tt.srcQuery.totalsDelegated, tt.srcQuery.totalsLoad)
	}
	if src.aggCalls[2] != 2 {
		t.Fatalf("Aggregate calls = %d after the fallback, want still 2", src.aggCalls[2])
	}
	if src.pages < 2+5 {
		t.Fatalf("Page calls = %d, want the whole root (5 pages) loaded after the fallback", src.pages)
	}
	sum, n := src.sumAmounts(func(label string) bool { return strings.Contains(label, "Item 1") })
	wantTotal(t, tt, 2, strconv.Itoa(sum))
	wantTotal(t, tt, 1, strconv.Itoa(n))
}

func TestTotalsBandGeometry(t *testing.T) {
	src := newPagedTotalsSource(25)
	tt := NewTree("totals-geometry")
	cols := itemQtyAmountCols()
	cols[2].Align = ColumnAlignRight
	tt.SetColumns(cols)
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.PageLimit = 10
	tt.Pagination = PaginationFooter
	tt.SetSource(src)
	tt.Layout(totalsRect0)
	before := tt.bodyViewport()

	tt.ShowTotals = true
	tt.Layout(totalsRect0)
	band := tt.totalsRect()
	if band.H != tt.rowH() || band.W != tt.Bounds().W {
		t.Fatalf("band %+v, want one row (%d) tall across the Tree", band, tt.rowH())
	}
	after := tt.bodyViewport()
	if after.H != before.H-tt.rowH() {
		t.Fatalf("bodyViewport H = %d with totals, %d without: want one row (%d) shorter", after.H, before.H, tt.rowH())
	}
	if after.Bottom() != band.Y {
		t.Fatalf("body ends at %d, band starts at %d: the band sits directly under the body", after.Bottom(), band.Y)
	}
	if pr := tt.paginationRect(); pr.Y != band.Bottom() {
		t.Fatalf("pagination band at %d, totals band ends at %d: want the totals above the page band", pr.Y, band.Bottom())
	}
	// An open insert draft takes the very bottom, under both.
	tt.Insertable, tt.drafting = true, true
	tt.Layout(totalsRect0)
	band = tt.totalsRect()
	pr, fr := tt.paginationRect(), tt.footerRect()
	if band.Bottom() != pr.Y || pr.Bottom() != fr.Y || fr.Bottom() != tt.Bounds().Bottom() {
		t.Fatalf("bands totals %+v / pagination %+v / draft %+v, want stacked bottom-up draft, pagination, totals", band, pr, fr)
	}
	tt.Insertable, tt.drafting = false, false
	tt.Layout(totalsRect0)
	band = tt.totalsRect()

	for col := range cols {
		cr, br := tt.totalsColumnRect(col), tt.columnRectInRow(col, 0)
		if cr.X != br.X || cr.W != br.W || cr.Y != band.Y || cr.H != band.H {
			t.Fatalf("column %d totals cell %+v, body cell %+v: want the body's X and width at the band's Y", col, cr, br)
		}
	}
	first := tt.VisibleNodes()[0]
	// Left-aligned Qty starts where the body's Qty text starts.
	if got, body := tt.totals.cells[1].Bounds().X, tt.cellFor(first, 1).Bounds().X; got != body {
		t.Fatalf("Qty total starts at %d, body text at %d", got, body)
	}
	// Right-aligned Amount ends where the body's Amount text ends.
	if got, body := tt.totals.cells[2].Bounds().Right(), tt.cellFor(first, 2).Bounds().Right(); got != body {
		t.Fatalf("Amount total ends at %d, body text at %d: ColumnAlignRight must be flush", got, body)
	}
	for _, w := range tt.totalsWidgets() {
		if !band.ContainsRect(w.Bounds()) {
			t.Fatalf("totals widget %s at %+v outside the band %+v", w.ID(), w.Bounds(), band)
		}
	}
	// Display-only: never routed to, always owned.
	all := map[core.Widget]bool{}
	for _, w := range tt.AllChildren() {
		all[w] = true
	}
	for _, w := range tt.Children() {
		for _, tw := range tt.totalsWidgets() {
			if w == tw {
				t.Fatalf("totals widget %s is in Children; it is display-only", tw.ID())
			}
		}
	}
	for _, tw := range tt.totalsWidgets() {
		if !all[tw] {
			t.Fatalf("totals widget %s missing from AllChildren", tw.ID())
		}
	}
	// A press on the band is swallowed, so it selects no row beneath it.
	if !tt.paginationPress(render.Point{X: band.X + band.W/2, Y: band.Y + band.H/2}) {
		t.Fatal("a press on the totals band was not swallowed")
	}
}

// statsCols aggregate one score field four ways beside a Name column.
func statsCols() []TreeColumn {
	return []TreeColumn{
		{Title: "Name", Field: "item"},
		{Title: "N", Field: "score", Aggregate: AggregateCount},
		{Title: "Avg", Field: "score", Aggregate: AggregateAverage},
		{Title: "Min", Field: "score", Aggregate: AggregateMin},
		{Title: "Max", Field: "score", Aggregate: AggregateMax},
		{Title: "Sum", Field: "score", Aggregate: AggregateSum},
	}
}

func statsRecords(scores ...any) []map[string]any {
	var recs []map[string]any
	for i, s := range scores {
		rec := map[string]any{"item": fmt.Sprintf("r%d", i)}
		if s != nil {
			rec["score"] = s
		}
		recs = append(recs, rec)
	}
	return recs
}

func TestTotalsCountAverageMinMax(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		scores                        []any
		count, avg, min, max, sumWant string
	}{
		// 4 and 7 are numeric; "x" counts but is skipped; "" and a
		// missing value do not count.
		{"mixed", []any{"4", "", "7", "x", nil}, "3", "5.50", "4", "7", "11"},
		{"exact average", []any{2, 4}, "2", "3", "2", "4", "6"},
		{"decimals", []any{"1.5", "2.25"}, "2", "1.88", "1.50", "2.25", "3.75"},
		{"negative", []any{-3, 5, -1.5}, "3", "0.17", "-3.0", "5.0", "0.5"},
		// No numeric value: Average, Min and Max show empty, Sum zero.
		{"none numeric", []any{"n/a", "", nil}, "1", "", "", "", "0"},
		{"no rows", nil, "0", "", "", "", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := staticTotalsTree(statsCols(), statsRecords(tc.scores...))
			for col, want := range map[int]string{1: tc.count, 2: tc.avg, 3: tc.min, 4: tc.max, 5: tc.sumWant} {
				wantTotal(t, tt, col, want)
			}
			if col := tt.totalsLabelCol(); col != 0 {
				t.Fatalf("totalsLabelCol = %d, want 0", col)
			}
		})
	}
	// Every column aggregating leaves no room for the caption.
	cols := statsCols()[1:]
	tt := staticTotalsTree(cols, statsRecords(1, 2))
	if col := tt.totalsLabelCol(); col != -1 {
		t.Fatalf("totalsLabelCol = %d with every column aggregating, want -1", col)
	}
	// An empty TotalsLabel shows none.
	tt = staticTotalsTree(statsCols(), statsRecords(1))
	tt.TotalsLabel = ""
	if col := tt.totalsLabelCol(); col != -1 {
		t.Fatalf("totalsLabelCol = %d with an empty TotalsLabel, want -1", col)
	}
}

func TestTotalsSkipNonNumeric(t *testing.T) {
	cols := []TreeColumn{
		{Title: "Name", Field: "item"},
		{Title: "Sum", Field: "score", Aggregate: AggregateSum},
		{Title: "Max", Field: "score", Aggregate: AggregateMax},
	}
	// Numeric strings and Go numbers count; text, booleans, blanks and a
	// missing value are skipped.
	tt := staticTotalsTree(cols, statsRecords("10", "n/a", "", nil, true, 2.5, int64(3), " 4 "))
	wantTotal(t, tt, 1, "19.5")
	wantTotal(t, tt, 2, "10.0")
	// Integer values sum to an integer.
	tt = staticTotalsTree(cols, statsRecords(1, "2", uint8(3), "abc"))
	wantTotal(t, tt, 1, "6")
}
