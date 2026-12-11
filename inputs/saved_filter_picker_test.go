package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// findSavedPicker returns the bar's picker, or nil.
func findSavedPicker(b *FilterBar) *savedFilterPicker {
	for _, c := range b.Children() {
		if p, ok := c.(*savedFilterPicker); ok {
			return p
		}
	}
	return nil
}

// findButtonText walks the subtree for a Button carrying text.
func findButtonText(root core.Widget, text string) *Button {
	if b, ok := root.(*Button); ok && b.Label.Text == text {
		return b
	}
	for _, c := range root.Children() {
		if found := findButtonText(c, text); found != nil {
			return found
		}
	}
	return nil
}

// menuLabels lists the labels of non-divider menu rows.
func menuLabels(p *savedFilterPicker) []string {
	var out []string
	for _, it := range p.menuItems() {
		if it.Label == "" {
			continue
		}
		out = append(out, it.Label)
	}
	return out
}

func TestSavedFilter_PickerLabelsAndVisibility(t *testing.T) {
	tt := newSavedFilterTree()
	tt.ShowFilter = true
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	bar := NewFilterBar("bar", tt)
	defer bar.Close()
	p := findSavedPicker(bar)
	if p == nil {
		t.Fatalf("no picker with a store installed")
	}
	assertIconFace := func(when string) {
		t.Helper()
		if p.btn.Variant != theme.ButtonIcon || p.btn.Label.Text != "" ||
			p.btn.Label.IconName != theme.IconBookmark || p.btn.Label.EndIconName != "" {
			t.Errorf("%s: want icon-only face, got variant %v text %q icon %q end %q",
				when, p.btn.Variant, p.btn.Label.Text, p.btn.Label.IconName, p.btn.Label.EndIconName)
		}
	}
	assertIconFace("no active filter")
	if p.save.IsVisible() || p.revert.IsVisible() || p.edited.IsVisible() {
		t.Errorf("edited row visible with no active filter")
	}

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	if got := p.btn.Label.Text; got != "Open" {
		t.Errorf("button = %q, want the active name", got)
	}
	if p.btn.Variant != theme.ButtonText || p.btn.Label.EndIconName == "" {
		t.Errorf("active filter: want labelled face, got variant %v end %q", p.btn.Variant, p.btn.Label.EndIconName)
	}
	if p.save.IsVisible() || p.revert.IsVisible() || p.edited.IsVisible() {
		t.Errorf("edited row visible on a clean filter")
	}

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if got := p.btn.Label.Text; got != "Open •" {
		t.Errorf("button = %q, want the edited dot", got)
	}
	if !p.save.IsVisible() || !p.revert.IsVisible() || !p.edited.IsVisible() {
		t.Errorf("edited row hidden on an edited filter")
	}

	if err := tt.RevertActiveFilter(); err != nil {
		t.Fatalf("revert: %v", err)
	}
	if got := p.btn.Label.Text; got != "Open" {
		t.Errorf("button after revert = %q, want Open", got)
	}
	tt.ClearSavedFilter()
	assertIconFace("after ClearSavedFilter")
}

func TestSavedFilter_PickerMenuContents(t *testing.T) {
	tt := newSavedFilterTree()
	tt.ShowFilter = true
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	bar := NewFilterBar("bar", tt)
	defer bar.Close()
	p := findSavedPicker(bar)
	if p == nil {
		t.Fatalf("no picker with a store installed")
	}

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save open: %v", err)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if err := tt.SaveNewFilter("Blocked", "", false); err != nil {
		t.Fatalf("save blocked: %v", err)
	}
	got := menuLabels(p)
	want := []string{"Blocked", "Open", "All rows (no filter)", "Save as new…", "Edit…", "Make my default", `Delete "Blocked"`}
	if !equalStrings(got, want) {
		t.Errorf("menu = %q, want %q", got, want)
	}
	// The active filter carries the check; nothing is edited.
	for _, it := range p.menuItems() {
		if it.Label == "Blocked" && it.IconName == "" {
			t.Errorf("active filter misses its check")
		}
		if it.Label == "Open" && it.IconName != "" {
			t.Errorf("inactive filter carries a check")
		}
	}

	// Save as new opens the save popover; cancel closes it.
	for _, it := range p.menuItems() {
		if it.Label == "Save as new…" {
			it.OnClick()
		}
	}
	if p.savePop == nil || p.savePanel == nil {
		t.Fatalf("save-as-new does not open the save popover")
	}
	if got := p.savePanel.saves.Text; !strings.HasPrefix(got, "Saves: 1 filter") {
		t.Errorf("saves line = %q, want the query summary", got)
	}
	p.closeSave()

	// Edit the query: Save changes and Revert appear; the active row
	// reads edited.
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	got = menuLabels(p)
	want = []string{"Blocked", "Open", "All rows (no filter)", "Save changes", "Save as new…", "Edit…", "Make my default", "Revert changes", `Delete "Blocked"`}
	if !equalStrings(got, want) {
		t.Errorf("edited menu = %q, want %q", got, want)
	}
	for _, it := range p.menuItems() {
		if it.Label == "Blocked" && it.Detail != "edited" {
			t.Errorf("active edited filter detail = %q, want edited", it.Detail)
		}
	}

	// Applying through the menu switches the visible rows.
	for _, it := range p.menuItems() {
		if it.Label == "Open" {
			it.OnClick()
		}
	}
	if active, _ := tt.ActiveSavedFilter(); active.Name != "Open" {
		t.Errorf("active after menu apply = %q, want Open", active.Name)
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("visible = %v, want [a c]", got)
	}

	// "All rows" clears.
	for _, it := range p.menuItems() {
		if it.Label == "All rows (no filter)" {
			it.OnClick()
		}
	}
	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Errorf("all-rows keeps an active filter")
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "b", "c"}) {
		t.Errorf("visible = %v, want all rows", got)
	}
}

func TestSavedFilter_SavePanelValidation(t *testing.T) {
	tt := newSavedFilterTree()
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	bar := NewFilterBar("bar", tt)
	defer bar.Close()
	p := findSavedPicker(bar)
	if p == nil {
		t.Fatalf("no picker with a store installed")
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}

	p.OpenSaveNew()
	panel := p.savePanel
	if panel == nil {
		t.Fatalf("save popover did not open")
	}
	defer p.closeSave()
	saveBtn := findButtonText(panel, "Save")
	if saveBtn == nil {
		t.Fatalf("save panel has no Save button")
	}
	// Blank name commits nothing and errors inline.
	saveBtn.TriggerClick()
	if !panel.name.Error() {
		t.Errorf("blank name shows no inline error")
	}
	if len(tt.SavedFilters()) != 1 {
		t.Errorf("blank name saves")
	}
	// A taken name is rejected with the host's error.
	panel.name.SetText("open")
	saveBtn.TriggerClick()
	if !panel.name.Error() || !strings.Contains(panel.name.ErrorText(), "already exists") {
		t.Errorf("taken name error = %q (hasError=%v), want already-exists", panel.name.ErrorText(), panel.name.Error())
	}
	if len(tt.SavedFilters()) != 1 {
		t.Errorf("taken name saves")
	}
	// A fresh name saves, activates, and closes the popover.
	panel.name.SetText("Mine")
	saveBtn.TriggerClick()
	if p.savePop != nil {
		t.Errorf("save popover stays open after save")
	}
	if active, _ := tt.ActiveSavedFilter(); active.Name != "Mine" {
		t.Errorf("active = %q, want Mine", active.Name)
	}
}

func TestSavedFilter_DeleteConfirms(t *testing.T) {
	tt := newSavedFilterTree()
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	bar := NewFilterBar("bar", tt)
	defer bar.Close()
	p := findSavedPicker(bar)
	if p == nil {
		t.Fatalf("no picker with a store installed")
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}

	for _, it := range p.menuItems() {
		if strings.HasPrefix(it.Label, "Delete ") {
			it.OnClick()
		}
	}
	if p.deletePop == nil {
		t.Fatalf("delete does not ask for confirmation")
	}
	defer p.closeDelete()
	del := findButtonText(p.deletePop.Content(), "Delete")
	if del == nil {
		t.Fatalf("confirmation has no Delete button")
	}
	del.TriggerClick()
	if p.deletePop != nil {
		t.Errorf("confirmation stays open after delete")
	}
	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Errorf("deleted filter stays active")
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("visible = %v, want the kept query's [a c]", got)
	}
}

func TestSavedFilter_NoStoreBarUnchanged(t *testing.T) {
	tt := newSavedFilterTree()
	tt.ShowFilter = true
	bar := NewFilterBar("bar", tt)
	defer bar.Close()
	if p := findSavedPicker(bar); p != nil {
		t.Fatalf("picker exists with no store installed")
	}
	h0 := bar.Measure(render.Constraints{MaxW: 600, MaxH: 200}).H

	tt.SetSavedFilters(NewMemorySavedFilterStore())
	if p := findSavedPicker(bar); p == nil {
		t.Fatalf("no picker after installing a store")
	}
	tt.SetSavedFilters(nil)
	if p := findSavedPicker(bar); p != nil {
		t.Fatalf("picker survives removing the store")
	}
	if h1 := bar.Measure(render.Constraints{MaxW: 600, MaxH: 200}).H; h1 != h0 {
		t.Errorf("bar height = %d after removing the store, want the original %d", h1, h0)
	}
}

func TestSavedFilter_SaveSummaryAndEdit(t *testing.T) {
	if got := summarizeSavedQuery(TreeQuery{}); got != "Saves: no filters, no sort" {
		t.Errorf("empty summary = %q", got)
	}
	q := TreeQuery{
		Where: predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
			{Op: predicate.OpEq, Ref: "Status", Val: "open"},
			{Op: predicate.OpEq, Ref: "Owner", Val: "me"},
		}},
		Sort: QuerySort{Field: "Created", Dir: SortDesc},
	}
	if got := summarizeSavedQuery(q); got != "Saves: 2 filters, sort Created ↓" {
		t.Errorf("summary = %q", got)
	}

	tt := newSavedFilterTree()
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	active, _ := tt.ActiveSavedFilter()
	if err := tt.EditSavedFilter(active.ID, "Mine", "", true); err != nil {
		t.Fatalf("rename: %v", err)
	}
	renamed, ok := tt.ActiveSavedFilter()
	if !ok || renamed.Name != "Mine" || !renamed.Default {
		t.Errorf("renamed = %+v, %v; want Mine marked default", renamed, ok)
	}
	if !renamed.Query.Equal(statusQuery("open")) {
		t.Errorf("rename changes the saved query")
	}
	if err := tt.EditSavedFilter(active.ID, "  ", "", false); err == nil {
		t.Errorf("blank rename succeeds")
	}
}

// TestSavedFilter_PickerMenuStoreErrorIsNotARow: the store error is the menu's
// wrapped error line, never a disabled row (which hovered, dimmed and
// ellipsised the message).
func TestSavedFilter_PickerMenuStoreErrorIsNotARow(t *testing.T) {
	installPopupLayer(t)
	tt := newSavedFilterTree()
	tt.ShowFilter = true
	tt.SetSavedFilters(&errSavedStore{err: errTestStore()})
	bar := NewFilterBar("bar", tt)
	defer bar.Close()
	p := findSavedPicker(bar)
	if p == nil {
		t.Fatalf("no picker with a store installed")
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	_ = tt.SaveNewFilter("Open", "", false)
	errText := tt.SavedFilterError()
	if errText == "" {
		t.Fatalf("failed Save surfaces no error")
	}

	p.OpenMenu()
	items := p.menuItems()
	for _, it := range items {
		if it.Disabled || it.Label == errText {
			t.Errorf("error leaked into a menu item: %+v", it)
		}
	}
	if p.menu == nil || !p.menu.IsOpen() {
		t.Fatalf("menu did not open")
	}
	if got := p.menu.ErrorText(); got != errText {
		t.Errorf("ErrorText = %q, want %q", got, errText)
	}
	body, ok := p.menu.pop.Content().(*menuBody)
	if !ok {
		t.Fatalf("popover content is %T, want *menuBody", p.menu.pop.Content())
	}
	if got := body.line.text(); got != errText {
		t.Errorf("error line = %q, want %q", got, errText)
	}
	if got, want := len(p.menu.content.list.VisibleNodes()), len(items); got != want {
		t.Errorf("visible rows = %d, want %d", got, want)
	}

	tt.ClearSavedFilter()
	p.sync()
	if p.menu == nil || !p.menu.IsOpen() {
		t.Fatalf("picker did not reopen a menu after the error cleared")
	}
	if got := p.menu.ErrorText(); got != "" {
		t.Errorf("error line survives ClearSavedFilter: %q", got)
	}
	p.closeMenu()
}
