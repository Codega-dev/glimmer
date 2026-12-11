package inputs

import (
	"testing"
)

// rowFieldTree builds a two-column Tree with field-bound columns over two
// hand-appended rows. Selection and activation run headless through the
// same methods gestures call.
func rowFieldTree() (*Tree, *TreeNode, *TreeNode) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{
		{Title: "Plugin", Field: "name"},
		{Title: "Version", Field: "version"},
	})
	a := &TreeNode{Label: "git", Record: map[string]any{"name": "git", "version": "1.0"}}
	b := &TreeNode{Label: "wiki", Record: map[string]any{"name": "wiki", "version": "2.0"}}
	tt.AppendRow(a)
	tt.AppendRow(b)
	return tt, a, b
}

// SelectedRowField reads the selected row's column display text: the same
// reading the funnel's predicate matcher uses, so what a filter compares
// is what the table shows.
func TestSelectedRowFieldReadsColumn(t *testing.T) {
	installCardTheme(t)
	tt, a, _ := rowFieldTree()
	if got := tt.SelectedRowField("name"); got != "" {
		t.Fatalf("unselected field = %q, want empty", got)
	}
	tt.Select(a)
	if got := tt.SelectedRowField("name"); got != "git" {
		t.Errorf("selected name = %q, want git", got)
	}
	if got := tt.SelectedRowField("version"); got != "1.0" {
		t.Errorf("selected version = %q, want 1.0", got)
	}
	if got := tt.SelectedRowField("nope"); got != "" {
		t.Errorf("unknown column = %q, want empty", got)
	}
	if got := tt.SelectedRowField(""); got != "" {
		t.Errorf("blank column = %q, want empty", got)
	}
}

// Without a field-bound column the row's own record is read instead:
// source-fed rows mirror their values there whether or not a column binds
// them (Tree1's designed columns are Title-only).
func TestSelectedRowFieldFallsBackToRecord(t *testing.T) {
	installCardTheme(t)
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Plugin"}, {Title: "Version"}})
	a := &TreeNode{Label: "git", Record: map[string]any{"name": "git", "version": "1.0"}}
	tt.AppendRow(a)
	tt.Select(a)
	if got := tt.SelectedRowField("name"); got != "git" {
		t.Errorf("unbound selected name = %q, want git from the record", got)
	}
	if got := tt.SelectedRowField("missing"); got != "" {
		t.Errorf("absent field = %q, want empty", got)
	}
}

// ActivatedRowField follows explicit opens, not selection: arrowing to a
// different row leaves the activated row where the double-click left it.
func TestActivatedRowFieldFollowsActivation(t *testing.T) {
	installCardTheme(t)
	tt, a, b := rowFieldTree()
	if got := tt.ActivatedRowField("name"); got != "" {
		t.Fatalf("unactivated field = %q, want empty", got)
	}
	tt.activate(a)
	if got := tt.ActivatedRowField("name"); got != "git" {
		t.Fatalf("activated name = %q, want git", got)
	}
	tt.Select(b)
	if got := tt.ActivatedRowField("name"); got != "git" {
		t.Errorf("activated name after selecting another row = %q, want git kept", got)
	}
	if got := tt.SelectedRowField("name"); got != "wiki" {
		t.Errorf("selected name = %q, want wiki", got)
	}
}

// ActionRowField reads the row whose action button fired.
func TestActionRowFieldReadsActionRow(t *testing.T) {
	installCardTheme(t)
	tt, _, b := rowFieldTree()
	if got := tt.ActionRowField("name"); got != "" {
		t.Fatalf("no-action field = %q, want empty", got)
	}
	tt.FireRowAction(0, b)
	if got := tt.ActionRowField("name"); got != "wiki" {
		t.Errorf("action name = %q, want wiki", got)
	}
}
