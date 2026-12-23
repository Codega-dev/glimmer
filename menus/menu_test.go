package menus_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/menus"
)

// The package is the MenuItem data type and nothing else: the Menu and
// MenuBar widgets live in inputs, and so does everything that happens when a
// menu opens (shortcut text, action resolution, submenu placement). What this
// test pins is the struct: its zero value and what each field means as
// documented, so a field renamed or re-documented has to change here too.

func TestMenuItem_ZeroValue(t *testing.T) {
	// The zero MenuItem is a plain row with no icon, no detail, no avatar, no
	// action and no submenu — the shape every literal row starts from.
	var item menus.MenuItem
	if item.Label != "" {
		t.Errorf("zero Label: got %q, want empty", item.Label)
	}
	if item.OnClick != nil {
		t.Error("zero OnClick: got a callback, want nil")
	}
	if item.Disabled {
		t.Errorf("zero Disabled: got true, want false (a row is enabled until stated)")
	}
	if item.IconName != "" {
		t.Errorf("zero IconName: got %q, want empty (no leading icon)", item.IconName)
	}
	if item.Detail != "" {
		t.Errorf("zero Detail: got %q, want empty (no second line)", item.Detail)
	}
	if item.Initials != "" {
		t.Errorf("zero Initials: got %q, want empty (no avatar)", item.Initials)
	}
	if item.ActionID != "" {
		t.Errorf("zero ActionID: got %q, want empty (a plain literal row, not an action row)", item.ActionID)
	}
	if item.Items != nil {
		t.Errorf("zero Items: got %v, want nil (not a submenu row)", item.Items)
	}
	if len(item.Items) != 0 {
		t.Errorf("zero Items: got %d entries, want 0", len(item.Items))
	}
}

func TestMenuItem_FieldsMeanWhatTheDocSays(t *testing.T) {
	clicks := 0
	item := menus.MenuItem{
		Label:    "Duplicate",
		OnClick:  func() { clicks++ },
		Disabled: false, // greyed out and skips OnClick on selection
		IconName: "content_copy",
		Detail:   "Ctrl+D",
		Initials: "AB",
		ActionID: "",
	}

	if item.Label != "Duplicate" {
		t.Errorf("Label: got %q, want the row's text", item.Label)
	}
	if item.OnClick == nil {
		t.Fatalf("OnClick: got nil, want the row's callback")
	}
	item.OnClick()
	if clicks != 1 {
		t.Errorf("OnClick ran %d times, want 1", clicks)
	}
	if item.Disabled {
		t.Errorf("Disabled: got true, want false")
	}
	if item.IconName != "content_copy" {
		t.Errorf("IconName: got %q, want the leading icon's name", item.IconName)
	}
	if item.Detail != "Ctrl+D" {
		t.Errorf("Detail: got %q, want the quiet second line", item.Detail)
	}
	if item.Initials != "AB" {
		t.Errorf("Initials: got %q, want the leading avatar's initials", item.Initials)
	}
	if item.ActionID != "" {
		t.Errorf("ActionID: got %q, want empty for a literal row", item.ActionID)
	}
}

func TestMenuItem_SubmenuRows(t *testing.T) {
	// A non-empty Items list makes the row a submenu row: picking it opens a
	// second menu beside the parent, so its OnClick and ActionID are ignored
	// and a Disabled submenu row never opens.
	child := menus.MenuItem{Label: "Left", OnClick: func() {}}
	grandchild := menus.MenuItem{Label: "Rotate", ActionID: "view.rotate"}
	parent := menus.MenuItem{
		Label:  "Transform",
		Items:  []menus.MenuItem{child, grandchild},
		Detail: "submenu",
	}

	if len(parent.Items) != 2 {
		t.Fatalf("Items: got %d entries, want 2", len(parent.Items))
	}
	if parent.Items[0].Label != "Left" || parent.Items[1].Label != "Rotate" {
		t.Errorf("Items: got [%q %q], want the submenu rows in order", parent.Items[0].Label, parent.Items[1].Label)
	}
	// Submenu rows nest: the child of a submenu row is itself a row of the
	// same type, resolved recursively.
	if parent.Items[1].ActionID != "view.rotate" {
		t.Errorf("nested row ActionID: got %q, want the action the row names", parent.Items[1].ActionID)
	}

	// A disabled submenu row is still a row with children; the "never opens"
	// rule is the Menu widget's to apply at open time.
	disabled := menus.MenuItem{Label: "Transform", Disabled: true, Items: []menus.MenuItem{child}}
	if !disabled.Disabled || len(disabled.Items) != 1 {
		t.Errorf("disabled submenu row: got Disabled=%v Items=%d, want true and 1", disabled.Disabled, len(disabled.Items))
	}
}

func TestMenuItem_SeparatorIsAnEmptyLabel(t *testing.T) {
	// An empty Label renders as a separator; a separator carries no callback
	// and no submenu, which is exactly the zero value's shape.
	sep := menus.MenuItem{}
	if sep.Label != "" {
		t.Errorf("separator Label: got %q, want empty", sep.Label)
	}
	if sep.OnClick != nil || sep.Items != nil {
		t.Error("separator: got a callback or submenu rows, want neither")
	}

	// A row with a label is not a separator, even when it is disabled.
	row := menus.MenuItem{Label: "Paste", Disabled: true}
	if row.Label == "" {
		t.Errorf("a disabled labelled row must not read as a separator")
	}
}

func TestMenuItem_RowSliceKeepsOrder(t *testing.T) {
	// Menus are populated as slices of rows; the order a widget populates is
	// the order the menu shows.
	rows := []menus.MenuItem{
		{Label: "New"},
		{Label: ""}, // separator
		{Label: "Open", ActionID: "file.open"},
		{Label: "More", Items: []menus.MenuItem{{Label: "Nested"}}},
	}
	if len(rows) != 4 {
		t.Fatalf("rows: got %d, want 4", len(rows))
	}
	want := []string{"New", "", "Open", "More"}
	for i, w := range want {
		if rows[i].Label != w {
			t.Errorf("row %d: got %q, want %q", i, rows[i].Label, w)
		}
	}
	if rows[3].Items[0].Label != "Nested" {
		t.Errorf("nested row: got %q, want %q", rows[3].Items[0].Label, "Nested")
	}
}
