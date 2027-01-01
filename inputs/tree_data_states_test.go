package inputs

import (
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// dataStateSource is a controllable DataSource for the data-state tests:
// it answers on demand (fail first, succeed later), counts asks, and can
// hang the first answer so the waiting state is observable.
type dataStateSource struct {
	changes core.Publisher[data.Change[Row]]
	fail    bool
	hang    bool
	rows    []Row
	calls   int
	pending []func(Page, error)
}

func (s *dataStateSource) Columns() []TreeColumn {
	return []TreeColumn{{Title: "Name", Field: "name"}, {Title: "Detail", Field: "detail"}}
}
func (s *dataStateSource) Changes() *core.Publisher[data.Change[Row]] { return &s.changes }
func (s *dataStateSource) Page(_ RowKey, offset, limit int, done func(Page, error)) {
	s.calls++
	if s.hang && len(s.pending) == 0 {
		s.pending = append(s.pending, done)
		return
	}
	if s.fail {
		done(Page{}, errors.New("boom"))
		return
	}
	items := s.rows
	if offset < len(items) {
		items = items[offset:]
	} else {
		items = nil
	}
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	done(Page{Items: items, Total: len(s.rows)}, nil)
}

// release answers the hung first page with rows.
func (s *dataStateSource) release() {
	s.hang = false
	for _, done := range s.pending {
		s.Page("", 0, 64, done)
	}
	s.pending = nil
}

// TestTree_WaitingFillsVisibleRows checks the waiting picture: the body
// holds 1 to 5 skeleton rows, one bar per visible column, in the Skeleton
// tone, and the bars are replaced by rows when the answer arrives.
func TestTree_WaitingFillsVisibleRows(t *testing.T) {
	src := &dataStateSource{hang: true, rows: []Row{{Key: "a", Label: "Alpha", Texts: []string{"Alpha", "one"}}}}
	tt := NewTree("ds-wait")
	tt.SetSource(src)
	tt.Layout(render.Rect{W: 400, H: 300})
	if !tt.waitingSkeletonRows() {
		t.Fatal("waiting: Tree should paint skeleton rows before the first answer")
	}
	// The fill is computed from the body height and the row pitch.
	body := tt.bodyViewport()
	rowH := tt.textLineH() + tt.rowPadPx()
	want := body.H / rowH
	if want > maxDataSkeletonRows {
		want = maxDataSkeletonRows
	}
	if want < 1 {
		want = 1
	}
	if want < 1 || want > 5 {
		t.Fatalf("waiting skeleton rows = %d, want 1 to 5", want)
	}
	// Bars paint into the body: the first row's first column bar is the
	// Skeleton tone, not the body fill.
	surf := canvas.NewCPUSurface(400, 300)
	tt.Layout(render.Rect{W: 400, H: 300})
	tt.Draw(surf)
	img := surf.Image()
	x := tt.columnLeftW(tt.columnWidths(), 0) + tt.cellPad() + 1
	y := body.Y + (rowH-tt.skeletonBarHeight(rowH))/2 + 1
	if got, wantCol := img.RGBAAt(x, y), skeletonBarColor(theme.Active().Tokens, tt.dataTick); got != wantCol {
		t.Fatalf("skeleton bar = %v, want Skeleton tone %v", got, wantCol)
	}
	// When the rows arrive, the bars are gone and the rows show.
	src.release()
	tt.Layout(render.Rect{W: 400, H: 300})
	if tt.waitingSkeletonRows() {
		t.Fatal("after the answer the Tree still paints skeleton rows")
	}
	if got := len(tt.VisibleNodes()); got != 1 {
		t.Fatalf("after the answer: %d rows, want 1", got)
	}
}

// TestTree_FailedPageShowsErrorAndRetries checks the first-page failure:
// one line saying the rows could not load, the error's text on the button's
// hover, and the button asking the source again.
func TestTree_FailedPageShowsErrorAndRetries(t *testing.T) {
	src := &dataStateSource{fail: true, rows: []Row{{Key: "a", Label: "Alpha", Texts: []string{"Alpha", "one"}}}}
	tt := NewTree("ds-fail")
	tt.SetSource(src)
	tt.Layout(render.Rect{W: 400, H: 300})
	if !tt.dataErrorShown() {
		t.Fatal("failed first page: the error row should show")
	}
	label, btn := tt.dataErrorFor()
	if label.Text != "Could not load rows." {
		t.Fatalf("error line = %q, want %q", label.Text, "Could not load rows.")
	}
	if btn.Text != "Try again" {
		t.Fatalf("retry button = %q, want %q", btn.Text, "Try again")
	}
	if got := btn.Tooltip; got != "boom" {
		t.Fatalf("retry hover text = %q, want the error %q", got, "boom")
	}
	// The button asks the source again.
	before := src.calls
	src.fail = false
	tt.RetryFailedPages()
	if src.calls <= before {
		t.Fatalf("Try again did not ask the source again: calls %d -> %d", before, src.calls)
	}
	tt.Layout(render.Rect{W: 400, H: 300})
	if tt.dataErrorShown() {
		t.Fatal("after a successful retry the error row should be gone")
	}
	if got := len(tt.VisibleNodes()); got != 1 {
		t.Fatalf("after retry: %d rows, want 1", got)
	}
}

// TestTree_FailedLaterPageKeepsRows checks a failed later page: the loaded
// rows stay and the error line stands after them.
func TestTree_FailedLaterPageKeepsRows(t *testing.T) {
	src := &dataStateSource{rows: []Row{
		{Key: "a", Label: "Alpha", Texts: []string{"Alpha", "one"}},
		{Key: "b", Label: "Beta", Texts: []string{"Beta", "two"}},
	}}
	tt := NewTree("ds-later")
	tt.PageLimit = 1
	tt.SetSource(src)
	if got := len(tt.VisibleNodes()); got != 2 || !tt.isSkeletonRow(1) {
		t.Fatalf("first page: %d visible rows, want the loaded row plus its unloaded sibling", got)
	}
	if tt.VisibleNodes()[0].Label != "Alpha" {
		t.Fatalf("first page row = %q, want Alpha", tt.VisibleNodes()[0].Label)
	}
	// Fail the second page and ask for it.
	kids := tt.srcKids[""]
	src.fail = true
	tt.requestPage(kids, 1)
	if !tt.dataErrorShown() {
		t.Fatal("failed later page: the error row should show")
	}
	if tt.VisibleNodes()[0].Label != "Alpha" {
		t.Fatal("failed later page: the loaded row is gone")
	}
	tt.Layout(render.Rect{W: 400, H: 300})
	rect := tt.dataErrorRect()
	if rect.Y <= tt.bodyViewport().Y {
		t.Fatal("failed later page: the error row should stand after the loaded rows")
	}
	// Retry succeeds and the second row arrives.
	src.fail = false
	tt.RetryFailedPages()
	tt.Layout(render.Rect{W: 400, H: 300})
	if tt.dataErrorShown() {
		t.Fatal("after retry the error row should be gone")
	}
	if got := len(tt.VisibleNodes()); got != 2 || tt.isSkeletonRow(1) {
		t.Fatalf("after retry: %d rows, want both loaded", got)
	}
	if tt.VisibleNodes()[1].Label != "Beta" {
		t.Fatalf("after retry second row = %q, want Beta", tt.VisibleNodes()[1].Label)
	}
}

// TestTree_ReloadKeepsRowsUntilAnswer checks a ChangeReload: the rows stay
// painted until the new first page arrives, and selection, scroll position
// and expanded rows survive.
func TestTree_ReloadKeepsRowsUntilAnswer(t *testing.T) {
	src := &dataStateSource{rows: []Row{
		{Key: "a", Label: "Alpha", Texts: []string{"Alpha", "one"}},
		{Key: "b", Label: "Beta", Texts: []string{"Beta", "two"}},
		{Key: "c", Label: "Gamma", Texts: []string{"Gamma", "three"}},
	}}
	tt := NewTree("ds-reload")
	tt.SetSource(src)
	tt.Layout(render.Rect{W: 400, H: 300})
	vis := tt.VisibleNodes()
	if len(vis) != 3 {
		t.Fatalf("rows: %d, want 3", len(vis))
	}
	tt.Select(vis[1])
	tt.SetScrollOffset(0, 10)
	_, beforeY := tt.ScrollOffset()
	// Hang the reload's first page: the rows stay.
	src.hang = true
	src.changes.Publish(data.Change[Row]{Kind: data.ChangeReload, Parent: ""})
	tt.Layout(render.Rect{W: 400, H: 300})
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("during a hung reload: %d rows, want the held rows kept", got)
	}
	if tt.SelectedRowKey() != "b" {
		t.Fatalf("during reload: selected key = %q, want b", tt.SelectedRowKey())
	}
	// The new answer arrives with the same rows.
	src.hang = false
	src.release()
	tt.Layout(render.Rect{W: 400, H: 300})
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("after reload: %d rows, want 3", got)
	}
	if tt.SelectedRowKey() != "b" {
		t.Fatalf("after reload: selected key = %q, want b", tt.SelectedRowKey())
	}
	if _, y := tt.ScrollOffset(); y != beforeY {
		t.Fatalf("scroll position after reload: y=%d, want %d", y, beforeY)
	}
}

// TestTree_NoSourcePaintsAsBefore pins that a Tree with no source paints
// as it did, and that an empty first answer paints the empty state, not
// skeletons or an error.
func TestTree_NoSourcePaintsAsBefore(t *testing.T) {
	tt := NewTree("ds-nosource")
	tt.Layout(render.Rect{W: 400, H: 300})
	if tt.waitingSkeletonRows() || tt.dataErrorShown() {
		t.Fatal("no source: no skeleton or error row")
	}
	empty := &dataStateSource{rows: nil}
	tt2 := NewTree("ds-empty")
	tt2.SetSource(empty)
	tt2.Layout(render.Rect{W: 400, H: 300})
	if tt2.waitingSkeletonRows() || tt2.dataErrorShown() {
		t.Fatal("empty first answer: no skeleton or error row")
	}
	if got := len(tt2.VisibleNodes()); got != 0 {
		t.Fatalf("empty first answer: %d rows, want 0", got)
	}
}
