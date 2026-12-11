package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/data"
)

func TestCommentSliceSourcePagesFilterAndPublishes(t *testing.T) {
	now := time.Date(2026, 1, 7, 12, 0, 0, 0, time.UTC)
	src := NewSampleCommentSource(now)

	fetch := func() []Comment {
		var got []Comment
		src.Page("", 0, 0, func(p data.Page[Comment], err error) { got = p.Items })
		return got
	}
	all := fetch()
	if len(all) != 7 {
		t.Fatalf("sample rows = %d, want 7", len(all))
	}

	var kinds []ChangeKind
	src.Changes().Subscribe(func(c data.Change[Comment]) { kinds = append(kinds, c.Kind) })
	src.SetFilter("Notes")
	if n := len(fetch()); n != 3 {
		t.Errorf("Notes filter served %d rows, want 3", n)
	}
	src.Append(Comment{ID: "x"})
	src.Remove("x")
	if len(kinds) != 3 || kinds[0] != ChangeReload || kinds[1] != ChangeInsert || kinds[2] != ChangeRemove {
		t.Errorf("published %v", kinds)
	}
}
