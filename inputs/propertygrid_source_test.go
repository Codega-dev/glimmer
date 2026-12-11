package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/data"
)

func TestPropertySliceSourcePagesByParent(t *testing.T) {
	src := NewPropertySliceSource(
		PropertyRow{Key: "f:Text", HasKids: true},
		PropertyRow{Key: "a"},
		PropertyRow{Key: "b"},
	)
	src.SetKids("f:Text", []PropertyRow{
		{Key: "f:Text/1"},
		{Key: "f:Text/2"},
	})

	doneRan := false
	var page data.Page[PropertyRow]
	src.Page("", 0, 0, func(p data.Page[PropertyRow], err error) {
		page = p
		doneRan = true
	})
	if !doneRan {
		t.Fatal("done did not run before Page returned")
	}
	if len(page.Items) != 3 || page.Total != 3 {
		t.Fatalf("top page = %d items, total %d; want 3/3", len(page.Items), page.Total)
	}

	doneRan = false
	page = data.Page[PropertyRow]{}
	src.Page("f:Text", 0, 0, func(p data.Page[PropertyRow], err error) {
		page = p
		doneRan = true
	})
	if !doneRan {
		t.Fatal("done did not run before Page returned")
	}
	if len(page.Items) != 2 || page.Total != 2 {
		t.Fatalf("kids page = %d items, total %d; want 2/2", len(page.Items), page.Total)
	}

	doneRan = false
	page = data.Page[PropertyRow]{}
	src.Page("f:Text", 1, 1, func(p data.Page[PropertyRow], err error) {
		page = p
		doneRan = true
	})
	if !doneRan {
		t.Fatal("done did not run before Page returned")
	}
	if len(page.Items) != 1 || page.Total != 2 {
		t.Fatalf("windowed page = %d items, total %d; want 1/2", len(page.Items), page.Total)
	}
	if page.Items[0].Key != "f:Text/2" {
		t.Fatalf("windowed item key = %q, want f:Text/2", page.Items[0].Key)
	}

	doneRan = false
	page = data.Page[PropertyRow]{}
	src.Page("nope", 0, 0, func(p data.Page[PropertyRow], err error) {
		page = p
		doneRan = true
	})
	if !doneRan {
		t.Fatal("done did not run before Page returned")
	}
	if len(page.Items) != 0 || page.Total != 0 {
		t.Fatalf("unknown parent page = %d items, total %d; want 0/0", len(page.Items), page.Total)
	}
}

func TestPropertySliceSourcePublishesReload(t *testing.T) {
	src := NewPropertySliceSource()
	count := 0
	unsub := src.Changes().Subscribe(func(ch data.Change[PropertyRow]) {
		if ch.Kind == data.ChangeReload {
			count++
		}
	})
	defer unsub()

	src.SetRows([]PropertyRow{{Key: "a"}})
	src.SetKids("p", []PropertyRow{{Key: "k"}})
	src.SetKids("p", nil)

	if count != 3 {
		t.Fatalf("reload count = %d, want 3", count)
	}

	var page data.Page[PropertyRow]
	src.Page("p", 0, 0, func(p data.Page[PropertyRow], err error) {
		page = p
	})
	if len(page.Items) != 0 || page.Total != 0 {
		t.Fatalf("after delete parent pages %d items, total %d; want 0/0", len(page.Items), page.Total)
	}
}

func TestPropertySliceSourceCopiesRows(t *testing.T) {
	rows := []PropertyRow{{Key: "a", Label: "orig"}}
	src := NewPropertySliceSource()
	src.SetRows(rows)
	rows[0].Label = "mutated"

	var page data.Page[PropertyRow]
	src.Page("", 0, 0, func(p data.Page[PropertyRow], err error) {
		page = p
	})
	if len(page.Items) != 1 {
		t.Fatalf("page items = %d, want 1", len(page.Items))
	}
	if page.Items[0].Label != "orig" {
		t.Fatalf("label = %q, want orig", page.Items[0].Label)
	}
}
