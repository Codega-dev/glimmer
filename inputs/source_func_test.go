package inputs

import (
	"errors"
	"testing"
)

type funcItem struct {
	name string
	kids []funcItem
}

func funcTestSource(items []funcItem) *FuncSource[funcItem] {
	return &FuncSource[funcItem]{
		Fetch: func(parent RowKey) ([]funcItem, error) {
			if parent == "" {
				return items, nil
			}
			for _, it := range items {
				if RowKey(it.name) == parent {
					return it.kids, nil
				}
			}
			return nil, nil
		},
		Key: func(it funcItem) RowKey { return RowKey(it.name) },
		Row: func(it funcItem) Row { return Row{Key: RowKey(it.name), Label: it.name} },
	}
}

func funcTestPage(t *testing.T, s *FuncSource[funcItem], parent string, offset, limit int) Page {
	t.Helper()
	var got Page
	var gotErr error
	s.Page(RowKey(parent), offset, limit, func(p Page, err error) {
		got, gotErr = p, err
	})
	if gotErr != nil {
		t.Fatalf("Page(%q) error: %v", parent, gotErr)
	}
	return got
}

func TestFuncSource_PagesAllAndWindows(t *testing.T) {
	s := funcTestSource([]funcItem{{name: "a"}, {name: "b"}, {name: "c"}})
	p := funcTestPage(t, s, "", 0, 0)
	if p.Total != 3 || len(p.Items) != 3 {
		t.Fatalf("full page = total %d items %d, want 3/3", p.Total, len(p.Items))
	}
	p = funcTestPage(t, s, "", 1, 1)
	if p.Total != 3 || len(p.Items) != 1 || p.Items[0].Label != "b" {
		t.Fatalf("windowed page = %+v, want total 3 with [b]", p)
	}
}

func TestFuncSource_HierarchyByParent(t *testing.T) {
	s := funcTestSource([]funcItem{{name: "root", kids: []funcItem{{name: "leaf"}}}})
	p := funcTestPage(t, s, "root", 0, 0)
	if len(p.Items) != 1 || p.Items[0].Label != "leaf" {
		t.Fatalf("child page = %+v, want [leaf]", p)
	}
	p = funcTestPage(t, s, "missing", 0, 0)
	if p.Total != 0 || len(p.Items) != 0 {
		t.Fatalf("unknown parent page = %+v, want empty", p)
	}
}

func TestFuncSource_NilFetchAndErrorAreEmpty(t *testing.T) {
	s := &FuncSource[funcItem]{}
	p := funcTestPage(t, s, "", 0, 0)
	if p.Total != 0 {
		t.Errorf("nil-Fetch page total = %d, want 0", p.Total)
	}
	wantErr := errors.New("boom")
	s.Fetch = func(RowKey) ([]funcItem, error) { return nil, wantErr }
	var gotErr error
	s.Page("", 0, 0, func(_ Page, err error) { gotErr = err })
	if gotErr != wantErr {
		t.Errorf("Fetch error = %v, want %v", gotErr, wantErr)
	}
}

func TestFuncSource_ReloadBroadcasts(t *testing.T) {
	s := funcTestSource(nil)
	reloads := 0
	s.Changes().Subscribe(func(c Change) {
		if c.Kind == ChangeReload {
			reloads++
		}
	})
	s.Reload()
	if reloads != 1 {
		t.Errorf("Reload broadcasts = %d, want 1", reloads)
	}
}

func TestFuncSource_SatisfiesDataSource(t *testing.T) {
	var _ DataSource = (*FuncSource[funcItem])(nil)
}

// TestTree_FuncSourceDrivesRows proves the adapter end to end: a Tree bound
// to a FuncSource pages through fetched rows, and Reload re-invokes Fetch
// so new data appears without rebinding.
func TestTree_FuncSourceDrivesRows(t *testing.T) {
	items := []string{"a", "b"}
	src := &FuncSource[string]{
		Fetch: func(RowKey) ([]string, error) { return items, nil },
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}
	tt := NewTree("func-tree")
	tt.SetSource(src)
	if got := len(tt.VisibleNodes()); got != 2 {
		t.Fatalf("visible after SetSource: got %d want 2", got)
	}
	items = append(items, "c")
	src.Reload()
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("visible after Reload: got %d want 3", got)
	}
	if tt.VisibleNodes()[2].Label != "c" {
		t.Errorf("third row label = %q, want c", tt.VisibleNodes()[2].Label)
	}
}
