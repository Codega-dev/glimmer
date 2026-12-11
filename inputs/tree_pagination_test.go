package inputs

import (
	"fmt"
	"testing"
)

func paginationLabels(tt *Tree) []string {
	var out []string
	for _, n := range tt.VisibleNodes() {
		out = append(out, n.Label)
	}
	return out
}

func TestTree_PaginationHiddenByDefault(t *testing.T) {
	items := []string{"a", "b", "c"}
	tt, _ := makeTreeSource(items, nil)
	if tt.paginationH() != 0 {
		t.Fatalf("paginationH() = %d, want 0 when Pagination is Off", tt.paginationH())
	}
	if tt.Page() != 0 || tt.PageCount() != 0 || tt.PageLabel() != "" {
		t.Fatalf("Page()/PageCount()/PageLabel() = %d/%d/%q, want 0/0/\"\"", tt.Page(), tt.PageCount(), tt.PageLabel())
	}
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("visible without pagination: got %d want 3", got)
	}
}

func TestTree_PaginationFooterWindowsRoot(t *testing.T) {
	items := make([]string, 25)
	for i := range items {
		items[i] = string(rune('a'+i/10)) + string(rune('0'+i%10))
	}
	tt, _ := makeTreeSource(items, nil)
	tt.PageLimit = 10
	tt.SetPagination(PaginationFooter)
	if tt.paginationH() <= 0 {
		t.Fatal("paginationH() should reserve a band in Footer mode with a Source")
	}
	if tt.Page() != 1 || tt.PageCount() != 3 {
		t.Fatalf("Page()/PageCount() = %d/%d, want 1/3", tt.Page(), tt.PageCount())
	}
	if got := tt.PageLabel(); got != "1–10 of 25" {
		t.Fatalf("PageLabel() = %q, want %q", got, "1–10 of 25")
	}
	vis := paginationLabels(tt)
	if len(vis) != 10 || vis[0] != items[0] || vis[9] != items[9] {
		t.Fatalf("page 1 window = %v, want items[0:10]", vis)
	}
	if !tt.NextPage() || tt.Page() != 2 {
		t.Fatalf("NextPage failed: page = %d", tt.Page())
	}
	if got := tt.PageLabel(); got != "11–20 of 25" {
		t.Fatalf("PageLabel() = %q, want %q", got, "11–20 of 25")
	}
	vis = paginationLabels(tt)
	if len(vis) != 10 || vis[0] != items[10] {
		t.Fatalf("page 2 window starts %v, want items[10]", vis[:1])
	}
	if !tt.NextPage() || tt.Page() != 3 {
		t.Fatalf("second NextPage failed: page = %d", tt.Page())
	}
	if got := tt.PageLabel(); got != "21–25 of 25" {
		t.Fatalf("PageLabel() = %q, want %q", got, "21–25 of 25")
	}
	if tt.NextPage() {
		t.Fatal("NextPage past the last page should report false")
	}
	if !tt.PrevPage() || tt.Page() != 2 {
		t.Fatalf("PrevPage failed: page = %d", tt.Page())
	}
	tt.SetPage(1)
	if tt.Page() != 1 || tt.canPrevPage() {
		t.Fatal("page 1 should have Previous disabled")
	}
	tt.SetPagination(PaginationOff)
	if tt.paginationH() != 0 {
		t.Fatal("band should collapse when Pagination returns to Off")
	}
	if got := len(tt.VisibleNodes()); got != 25 {
		t.Fatalf("visible without pagination: got %d want 25", got)
	}
}

func TestTree_PaginationCursorLabel(t *testing.T) {
	src := &streamSource{page0: []Row{{Key: "a", Label: "a"}, {Key: "b", Label: "b"}}}
	tt := NewTree("tree-pg-cursor")
	tt.SetSource(src)
	tt.SetPagination(PaginationFooter)
	if got := tt.PageLabel(); got != "1–3" {
		t.Fatalf("PageLabel() = %q, want %q (2 rows + trailing sentinel)", got, "1–3")
	}
	if tt.PageCount() != -1 {
		t.Fatalf("PageCount() = %d, want -1 for cursor sources", tt.PageCount())
	}
}

func TestTree_PaginationResetsOnSetSource(t *testing.T) {
	items := make([]string, 25)
	for i := range items {
		items[i] = string(rune('a' + i))
	}
	tt, _ := makeTreeSource(items, nil)
	tt.PageLimit = 10
	tt.SetPagination(PaginationFooter)
	tt.NextPage()
	if tt.Page() != 2 {
		t.Fatalf("setup: page = %d, want 2", tt.Page())
	}
	tt2, _ := makeTreeSource([]string{"x", "y"}, nil)
	tt.SetSource(tt2.source)
	if tt.Page() != 1 {
		t.Fatalf("Page() after SetSource = %d, want reset to 1", tt.Page())
	}
}

func TestTree_PaginationStaticModeIgnoresFooter(t *testing.T) {
	tt := NewTree("tree-pg-static")
	// pins that static trees ignore the footer;
	// goes away with the static engine.
	tt.SetRoot(&TreeNode{Label: "r", Expanded: true, Children: []*TreeNode{{Label: "x"}}})
	tt.SetPagination(PaginationFooter)
	if tt.paginationH() != 0 {
		t.Fatal("static trees must not reserve a page band (no Source total)")
	}
	if tt.Page() != 0 {
		t.Fatalf("Page() = %d, want 0 without a Source", tt.Page())
	}
}

func TestTree_PageLabelGroupsThousands(t *testing.T) {
	items := make([]string, 1204)
	for i := range items {
		items[i] = fmt.Sprintf("row%04d", i)
	}
	src := &SliceSource[string]{
		Items: items,
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}
	tt := NewTree("tree-pg-thousands")
	tt.Pagination = PaginationFooter
	tt.PageLimit = 20
	tt.SetSource(src)
	if got := tt.PageLabel(); got != "1–20 of 1,204" {
		t.Fatalf("PageLabel() = %q, want %q", got, "1–20 of 1,204")
	}
	tt.SetPage(61)
	if got := tt.PageLabel(); got != "1,201–1,204 of 1,204" {
		t.Fatalf("PageLabel() on the last page = %q, want %q", got, "1,201–1,204 of 1,204")
	}
}
