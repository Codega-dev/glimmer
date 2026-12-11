package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestTree_BeginColumnRename_GatedByHook(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 60}})
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.BeginColumnRename(0)
	if tt.IsEditingColumn(0) {
		t.Errorf("IsEditingColumn(0) true with no OnColumnRename hook set")
	}
}

func TestTree_RenameFlow_CommitFires(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Old", Sizing: ColumnFixed, Width: 60}})
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	var gotCol int
	var gotTitle string
	gotCount := 0
	tt.SubscribeDesignerColumnRename(func(ev DesignerColumnRenameEvent) {
		col, title := ev.Col, ev.Title
		gotCol, gotTitle = col, title
		gotCount++
	})

	tt.BeginColumnRename(0)
	if !tt.IsEditingColumn(0) {
		t.Fatalf("IsEditingColumn(0) false after BeginColumnRename")
	}

	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	tt.OnTextInput('X')
	if got := string(tt.editBuf); got != "OldX" {
		t.Errorf("after typing 'X' (cursor at end): buf = %q, want %q", got, "OldX")
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})

	if tt.IsEditingColumn(0) {
		t.Errorf("IsEditingColumn(0) true after Enter")
	}
	if tt.Columns()[0].Title != "OldX" {
		t.Errorf("Columns[0].Title = %q after commit, want %q", tt.Columns()[0].Title, "OldX")
	}
	if gotCount != 1 || gotCol != 0 || gotTitle != "OldX" {
		t.Errorf("OnColumnRename: count=%d col=%d title=%q, want 1/0/%q",
			gotCount, gotCol, gotTitle, "OldX")
	}
}

func TestTree_RenameFlow_SelectAllReplacesOnType(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Old", Sizing: ColumnFixed, Width: 60}})
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	got := ""
	tt.SubscribeDesignerColumnRename(func(ev DesignerColumnRenameEvent) { got = ev.Title })

	tt.BeginColumnRename(0)
	if !tt.selectAll {
		t.Fatalf("selectAll false after BeginColumnRename; want true")
	}
	tt.OnTextInput('Z')
	if string(tt.editBuf) != "Z" {
		t.Errorf("after 'Z' in select-all: buf = %q, want %q", string(tt.editBuf), "Z")
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if got != "Z" {
		t.Errorf("OnColumnRename published %q after Z+Enter, want %q", got, "Z")
	}
}

func TestTree_RenameFlow_SwitchColumnsMidEdit(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 60}, {Title: "B", Sizing: ColumnFixed, Width: 60}})
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	commits := []string{}
	tt.SubscribeDesignerColumnRename(func(ev DesignerColumnRenameEvent) { commits = append(commits, ev.Title) })

	tt.BeginColumnRename(0)
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	tt.OnTextInput('!')

	tt.BeginColumnRename(1)
	if !tt.IsEditingColumn(1) {
		t.Fatalf("IsEditingColumn(1) false after mid-edit switch; editCol=%d", tt.editCol)
	}
	if tt.Columns()[0].Title != "A!" {
		t.Errorf("Columns[0].Title after mid-edit switch = %q, want %q (committed)",
			tt.Columns()[0].Title, "A!")
	}
	if len(commits) != 1 || commits[0] != "A!" {
		t.Errorf("commits after switch = %v, want [\"A!\"]", commits)
	}
}

func TestTree_RenameFlow_CancelReverts(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Keep", Sizing: ColumnFixed, Width: 60}})
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	gotCount := 0
	tt.SubscribeDesignerColumnRename(func(DesignerColumnRenameEvent) { gotCount++ })

	tt.BeginColumnRename(0)
	tt.OnTextInput('!')
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEscape})

	if tt.IsEditingColumn(0) {
		t.Errorf("IsEditingColumn(0) true after Escape")
	}
	if tt.Columns()[0].Title != "Keep" {
		t.Errorf("Columns[0].Title = %q after cancel, want %q (unchanged)",
			tt.Columns()[0].Title, "Keep")
	}
	if gotCount != 0 {
		t.Errorf("OnColumnRename fired %d times after Escape, want 0", gotCount)
	}
}

func TestTree_RenameFlow_BlurCommits(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Old", Sizing: ColumnFixed, Width: 60}})
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	got := ""
	tt.SubscribeDesignerColumnRename(func(ev DesignerColumnRenameEvent) { got = ev.Title })

	tt.BeginColumnRename(0)

	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	tt.OnTextInput('!')
	tt.OnFocus(&core.FocusEvent{Gained: false})

	if tt.IsEditingColumn(0) {
		t.Errorf("IsEditingColumn(0) true after blur")
	}
	if tt.Columns()[0].Title != "Old!" {
		t.Errorf("Columns[0].Title after blur commit = %q, want %q",
			tt.Columns()[0].Title, "Old!")
	}
	if got != "Old!" {
		t.Errorf("OnColumnRename published %q on blur, want %q", got, "Old!")
	}
}

func TestTree_RenameFlow_HeaderDoubleClickFires(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 60}, {Title: "B", Sizing: ColumnFixed, Width: 60}})
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	tt.SubscribeDesignerColumnRename(func(DesignerColumnRenameEvent) {})

	tt.OnDoubleClick(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: 80, Y: tt.Bounds().Y + tt.headerH()/2},
	})
	if !tt.IsEditingColumn(1) {
		t.Errorf("IsEditingColumn(1) false after header double-click on col 1; got editCol=%d", tt.editCol)
	}
}

func TestTree_RenameFlow_KeyboardOps(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "abcd", Sizing: ColumnFixed, Width: 60}})
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	tt.SubscribeDesignerColumnRename(func(DesignerColumnRenameEvent) {})

	tt.BeginColumnRename(0)

	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
	if got := string(tt.editBuf); got != "abc" {
		t.Errorf("after Backspace: buf = %q, want %q", got, "abc")
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyHome})
	if tt.editCursor != 0 {
		t.Errorf("after Home: cursor = %d, want 0", tt.editCursor)
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyDelete})
	if got := string(tt.editBuf); got != "bc" {
		t.Errorf("after Delete from start: buf = %q, want %q", got, "bc")
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	if tt.editCursor != 1 {
		t.Errorf("after ArrowRight: cursor = %d, want 1", tt.editCursor)
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	if tt.editCursor != 2 {
		t.Errorf("after End: cursor = %d, want 2", tt.editCursor)
	}
}
