package inputs

import (
	"fmt"
	"testing"
)

func pageLimitItems(n int) []string {
	items := make([]string, n)
	for i := range items {
		items[i] = fmt.Sprintf("r%02d", i)
	}
	return items
}

func pageLimitLabels(tt *Tree) []string {
	var out []string
	for _, n := range tt.VisibleNodes() {
		out = append(out, n.Label)
	}
	return out
}

func TestTree_PageLimitSetAfterSourceTakesEffect(t *testing.T) {
	items := pageLimitItems(21)
	src := &SliceSource[string]{
		Items: items,
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}
	tt := NewTree("tree-pagelimit-after")
	tt.Pagination = PaginationFooter
	tt.SetSource(src)
	tt.PageLimit = 10
	// Footer already speaks the new size while the rows are stale.
	if got := tt.PageLabel(); got != "1–10 of 21" {
		t.Fatalf("PageLabel() before Update = %q, want %q", got, "1–10 of 21")
	}
	if got := len(tt.VisibleNodes()); got != 21 {
		t.Fatalf("setup: visible before Update = %d, want 21 (stale window)", got)
	}
	tt.Update()
	vis := pageLimitLabels(tt)
	if len(vis) != 10 {
		t.Fatalf("visible after Update = %v (%d rows), want 10", vis, len(vis))
	}
	for i := 0; i < 10; i++ {
		if vis[i] != items[i] {
			t.Fatalf("row %d = %q, want %q", i, vis[i], items[i])
		}
	}
	if got := tt.PageLabel(); got != "1–10 of 21" {
		t.Fatalf("PageLabel() = %q, want %q", got, "1–10 of 21")
	}
	if got := tt.PageCount(); got != 3 {
		t.Fatalf("PageCount() = %d, want 3", got)
	}
	if got := tt.Page(); got != 1 {
		t.Fatalf("Page() = %d, want 1", got)
	}
	if tt.pageOffset%10 != 0 {
		t.Fatalf("pageOffset = %d, want multiple of 10", tt.pageOffset)
	}
	if !tt.NextPage() {
		t.Fatal("NextPage should move to page 2")
	}
	vis = pageLimitLabels(tt)
	if len(vis) != 10 || vis[0] != items[10] || vis[9] != items[19] {
		t.Fatalf("page 2 window = %v, want r10..r19", vis)
	}
}

func TestTree_PageLimitBeforeSourceStillWorks(t *testing.T) {
	items := pageLimitItems(21)
	src := &SliceSource[string]{
		Items: items,
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}
	tt := NewTree("tree-pagelimit-before")
	tt.Pagination = PaginationFooter
	tt.PageLimit = 10
	tt.SetSource(src)
	vis := pageLimitLabels(tt)
	if len(vis) != 10 {
		t.Fatalf("visible = %v (%d rows), want 10 with no extra refresh", vis, len(vis))
	}
	for i := 0; i < 10; i++ {
		if vis[i] != items[i] {
			t.Fatalf("row %d = %q, want %q", i, vis[i], items[i])
		}
	}
	if got := tt.PageLabel(); got != "1–10 of 21" {
		t.Fatalf("PageLabel() = %q, want %q", got, "1–10 of 21")
	}
}

func TestTree_PageLimitChangeReturnsToFirstPage(t *testing.T) {
	items := pageLimitItems(21)
	src := &SliceSource[string]{
		Items: items,
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}
	tt := NewTree("tree-pagelimit-first")
	tt.Pagination = PaginationFooter
	tt.PageLimit = 10
	tt.SetSource(src)
	if !tt.NextPage() || tt.Page() != 2 {
		t.Fatalf("setup: Page() = %d, want 2", tt.Page())
	}
	tt.PageLimit = 5
	tt.Update()
	if got := tt.Page(); got != 1 {
		t.Fatalf("Page() = %d, want 1 after shrinking the limit", got)
	}
	vis := pageLimitLabels(tt)
	if len(vis) != 5 {
		t.Fatalf("visible = %v (%d rows), want 5", vis, len(vis))
	}
	for i := 0; i < 5; i++ {
		if vis[i] != items[i] {
			t.Fatalf("row %d = %q, want %q", i, vis[i], items[i])
		}
	}
	if tt.pageOffset%5 != 0 {
		t.Fatalf("pageOffset = %d, want multiple of 5", tt.pageOffset)
	}
}

func TestTree_PageLimitGrowLoadsMoreRows(t *testing.T) {
	items := pageLimitItems(21)
	src := &SliceSource[string]{
		Items: items,
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}
	tt := NewTree("tree-pagelimit-grow")
	tt.Pagination = PaginationFooter
	tt.PageLimit = 5
	tt.SetSource(src)
	if got := len(tt.VisibleNodes()); got != 5 {
		t.Fatalf("setup: visible = %d, want 5", got)
	}
	tt.PageLimit = 50
	tt.Update()
	vis := pageLimitLabels(tt)
	if len(vis) != 21 {
		t.Fatalf("visible after grow = %d rows (%v), want 21", len(vis), vis)
	}
	for i := range items {
		if vis[i] != items[i] {
			t.Fatalf("row %d = %q, want %q", i, vis[i], items[i])
		}
	}
	if got := tt.PageLabel(); got != "1–21 of 21" {
		t.Fatalf("PageLabel() = %q, want %q", got, "1–21 of 21")
	}
}

func TestTree_PageLimitChangeIgnoredWithoutPagination(t *testing.T) {
	items := pageLimitItems(21)
	tt, _ := makeTreeSource(items, nil)
	if got := len(tt.VisibleNodes()); got != 21 {
		t.Fatalf("setup: visible = %d, want 21", got)
	}
	before := len(tt.VisibleNodes())
	tt.PageLimit = 5
	tt.Update()
	if got := len(tt.VisibleNodes()); got != before {
		t.Fatalf("visible after PageLimit change without pagination = %d, want %d", got, before)
	}
	if tt.pageOffset != 0 {
		t.Fatalf("pageOffset = %d, want 0 (unchanged without pagination)", tt.pageOffset)
	}
}
