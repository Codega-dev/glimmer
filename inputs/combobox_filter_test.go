package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

func newFilterCombo(variant ComboVariant, opts []string) *ComboBox {
	c := NewComboBox("c", opts)
	c.SetComboVariant(variant)
	c.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 36})
	return c
}

// TestComboBox_AutocompleteFilters verifies the ComboAutocomplete variant
// narrows the option set by case-insensitive substring, and shows all on empty.
func TestComboBox_AutocompleteFilters(t *testing.T) {
	c := newFilterCombo(ComboAutocomplete, []string{"Apple", "Apricot", "Banana"})
	c.input.SetText("ap")
	c.refilter()
	if got := len(c.filtered); got != 2 {
		t.Fatalf("filter %q: want 2 (Apple, Apricot), got %d %v", "ap", got, c.filtered)
	}
	c.input.SetText("")
	c.refilter()
	if got := len(c.filtered); got != 3 {
		t.Fatalf("empty filter: want 3, got %d", got)
	}
}

// TestComboBox_ReopenBrowsesNotFilters covers the reported bug: clicking an
// editable combo that already has a committed selection must BROWSE — show the
// whole list with the current selection highlighted — rather than treat the
// committed label sitting in the trigger as a filter query (which would narrow
// the list to just the already-selected option). The first keystroke then
// resumes live filtering.
func TestComboBox_ReopenBrowsesNotFilters(t *testing.T) {
	c := newFilterCombo(ComboAutocomplete, []string{"Apple", "Apricot", "Banana"})
	c.SetValue("Apricot") // commit a selection; the trigger now shows "Apricot"
	if c.Trigger().Text() != "Apricot" {
		t.Fatalf("setup: trigger should show the committed label, got %q", c.Trigger().Text())
	}

	// Click to reopen: the whole list shows (not just the "Apricot" match)...
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !c.Expanded() {
		t.Fatalf("click should open the dropdown")
	}
	if got := len(c.visibleOptionIndices()); got != 3 {
		t.Fatalf("reopen with a selection should browse (show all 3), got %d: %v", got, c.visibleOptionIndices())
	}
	// ...with the committed option highlighted, not the first row.
	if hot := c.hotOption(); hot != 1 {
		t.Errorf("browse-open should highlight the committed option (Apricot=1), got %d", hot)
	}

	// The first keystroke ends browse mode and resumes filtering.
	c.input.SetText("ap")
	if got := len(c.visibleOptionIndices()); got != 2 {
		t.Errorf("typing should resume filtering (Apple, Apricot = 2), got %d: %v", got, c.visibleOptionIndices())
	}
}

// TestComboBox_SelectStaysReadOnly locks in that ComboSelect (the default) keeps
// a non-typing trigger and shows every option — the historical behavior. Since
// Plan 690 the trigger switches typing off through the composer seam
// (typingOff), not the user-facing ReadOnly state, so it keeps the normal
// field look and hover instead of the read-only outline.
func TestComboBox_SelectStaysReadOnly(t *testing.T) {
	c := newFilterCombo(ComboSelect, []string{"A", "B", "C"})
	if !c.input.typingOff {
		t.Errorf("ComboSelect trigger should have typing off")
	}
	if c.input.ReadOnly {
		t.Errorf("ComboSelect trigger should not be ReadOnly (that paints the read-only look)")
	}
	if got := len(c.visibleOptionIndices()); got != 3 {
		t.Errorf("ComboSelect should show all options, got %d", got)
	}
}

// TestComboBox_FreeSoloCommitsTypedText verifies ComboFreeSolo commits an
// off-list value on Enter via SubscribeChanged with Index -1.
func TestComboBox_FreeSoloCommitsTypedText(t *testing.T) {
	c := newFilterCombo(ComboFreeSolo, []string{"Apple", "Banana"})
	var got ComboChangeEvent
	calls := 0
	c.SubscribeChanged(func(ev ComboChangeEvent) { calls++; got = ev })
	c.input.SetText("Custom")
	c.refilter()
	if len(c.filtered) != 0 {
		t.Fatalf("setup: %q should match nothing, got %v", "Custom", c.filtered)
	}
	c.acceptEditable()
	if calls != 1 || got.Value != "Custom" || got.Index != -1 {
		t.Errorf("free-solo accept: want 1 call Value=Custom Index=-1, got calls=%d ev=%+v", calls, got)
	}
}

// TestComboBox_MultiSelectValueAPI verifies the unified value-based multi-select
// API: Values/SetValues are machine values, Selection() derives the option
// indices, and SetSelected toggles membership.
func TestComboBox_MultiSelectValueAPI(t *testing.T) {
	c := NewComboBox("c", []string{"Red", "Green", "Blue"})
	c.Multiple = true
	pub := 0
	c.SubscribeMultiChanged(func([]string) { pub++ })

	c.SetValues([]string{"Red", "Blue"}) // programmatic — no publish
	if vals := c.Values(); len(vals) != 2 || vals[0] != "Red" || vals[1] != "Blue" {
		t.Fatalf("Values after SetValues: %v", c.Values())
	}
	if sel := c.Selection(); len(sel) != 2 || sel[0] != 0 || sel[1] != 2 {
		t.Errorf("Selection indices: got %v, want [0 2]", c.Selection())
	}
	if pub != 0 {
		t.Errorf("SetValues must not publish, got %d", pub)
	}

	c.SetSelected(1, true) // add Green
	if !c.isSelectedValue("Green") {
		t.Errorf("SetSelected(1,true) should add Green, got %v", c.Values())
	}
	c.SetSelected(0, false) // remove Red
	if c.isSelectedValue("Red") {
		t.Errorf("SetSelected(0,false) should remove Red, got %v", c.Values())
	}
}

// TestComboBox_EditableMultiValueSet verifies editable multi-select: adding
// values (chips), hiding picked values from the filter, toggle-off on re-add,
// Backspace removing the last, and free-solo adding typed text.
func TestComboBox_EditableMultiValueSet(t *testing.T) {
	c := newFilterCombo(ComboAutocomplete, []string{"Apple", "Banana", "Cherry"})
	c.Multiple = true
	pubs := 0
	c.SubscribeMultiChanged(func([]string) { pubs++ })

	c.addValue("Apple")
	c.addValue("Cherry")
	if got := c.Values(); len(got) != 2 || got[0] != "Apple" || got[1] != "Cherry" {
		t.Fatalf("Values after adds: %v", c.Values())
	}
	if pubs != 2 {
		t.Errorf("addValue should publish each time, got %d", pubs)
	}

	// Picked values are hidden from the filtered list.
	c.refilter()
	for _, i := range c.filtered {
		if l := c.Options()[i]; l == "Apple" || l == "Cherry" {
			t.Errorf("picked %q should be hidden from filter, filtered=%v", l, c.filtered)
		}
	}

	c.addValue("Apple") // re-add toggles off
	if c.isSelectedValue("Apple") {
		t.Errorf("re-adding should remove Apple, got %v", c.Values())
	}

	c.SetValues([]string{"Apple", "Banana"})
	c.removeLastValue() // Backspace
	if got := c.Values(); len(got) != 1 || got[0] != "Apple" {
		t.Errorf("after removeLast: %v", c.Values())
	}

	// Free-solo multi: typed text not in Options becomes a value.
	f := newFilterCombo(ComboFreeSolo, []string{"Apple"})
	f.Multiple = true
	f.setTriggerText("Custom")
	f.acceptEditable()
	if !f.isSelectedValue("Custom") {
		t.Errorf("free-solo multi should add Custom, got %v", f.Values())
	}
}

// TestComboBox_ValueLabelOptions verifies the value≠display option model:
// SetValue/Value and the change event carry the machine VALUE, while the trigger
// and dropdown render the LABEL — for both the read-only and editable variants.
func TestComboBox_ValueLabelOptions(t *testing.T) {
	pairs := []ComboOption{{Value: "US", Label: "United States"}, {Value: "CA", Label: "Canada"}}

	// ComboSelect (read-only): display the label, store/emit the value.
	c := NewComboBox("c", nil)
	c.SetOptionPairs(pairs)
	c.SetValue("US")
	if c.Value() != "US" {
		t.Errorf("Value: got %q, want US", c.Value())
	}
	if c.triggerLabel() != "United States" {
		t.Errorf("display: got %q, want United States", c.triggerLabel())
	}
	var got ComboChangeEvent
	c.SubscribeChanged(func(ev ComboChangeEvent) { got = ev })
	c.commitIndex(1) // Canada
	if got.Value != "CA" {
		t.Errorf("change event Value: got %q, want CA (machine value, not label)", got.Value)
	}
	if c.Value() != "CA" {
		t.Errorf("Value after commit: got %q, want CA", c.Value())
	}

	// Editable variant: same value/label split; trigger shows the label.
	e := NewComboBox("e", nil)
	e.SetComboVariant(ComboAutocomplete)
	e.SetOptionPairs(pairs)
	e.SetValue("CA")
	if e.Value() != "CA" {
		t.Errorf("editable Value: got %q, want CA", e.Value())
	}
	if e.Trigger().Text() != "Canada" {
		t.Errorf("editable display: got %q, want Canada (label)", e.Trigger().Text())
	}
}

// TestComboBox_CreateNewFiresCreateRequested verifies the create-new footer
// fires SubscribeCreateRequested (not SubscribeChanged) with the typed text.
func TestComboBox_CreateNewFiresCreateRequested(t *testing.T) {
	c := newFilterCombo(ComboAutocomplete, []string{"Apple", "Banana"})
	c.CreateNew = true
	c.input.SetText("Customer")
	if !c.showCreateNew() {
		t.Fatalf("create-new footer should show for unmatched text")
	}
	changed, created := 0, ""
	c.SubscribeChanged(func(ComboChangeEvent) { changed++ })
	c.SubscribeCreateRequested(func(s string) { created = s })
	c.fireCreateNew()
	if changed != 0 || created != "Customer" {
		t.Errorf("create-new: want 0 changed + created=Customer, got changed=%d created=%q", changed, created)
	}
}

// TestComboBox_FreeSoloCommitsTypedTextOnDismiss: typing into an open-domain
// combo and clicking away (Apply, another field) must keep the text —
// dismissal commits exactly like Enter with no highlight does.
func TestComboBox_FreeSoloCommitsTypedTextOnDismiss(t *testing.T) {
	c := newFilterCombo(ComboFreeSolo, []string{"Apple", "Banana"})
	var got string
	c.SubscribeChanged(func(ev ComboChangeEvent) { got = ev.Value })
	c.input.SetText("typed-value")
	c.onUserDismiss()
	if c.Value() != "typed-value" {
		t.Errorf("Value() = %q, want the typed text committed on dismiss", c.Value())
	}
	if got != "typed-value" {
		t.Errorf("published value = %q, want typed-value", got)
	}
}

// TestComboBox_AutocompleteRevertsTypedTextOnDismiss: a closed-domain combo
// must never adopt search text as a value — dismissal restores the
// committed display instead.
func TestComboBox_AutocompleteRevertsTypedTextOnDismiss(t *testing.T) {
	c := newFilterCombo(ComboAutocomplete, []string{"Apple", "Banana"})
	c.SetValue("Apple")
	c.input.SetText("xyz")
	c.onUserDismiss()
	if c.Value() != "Apple" {
		t.Errorf("Value() = %q, want the committed Apple kept", c.Value())
	}
	if c.Trigger().Text() != "Apple" {
		t.Errorf("trigger = %q, want reverted to the committed label", c.Trigger().Text())
	}
}

// TestComboBox_FreeSoloMultiChipsTypedTextOnDismiss: a typed member becomes
// a chip when the multi dropdown goes away.
func TestComboBox_FreeSoloMultiChipsTypedTextOnDismiss(t *testing.T) {
	c := newFilterCombo(ComboFreeSolo, []string{"Apple", "Banana"})
	c.Multiple = true
	c.input.SetText("Cherry")
	c.onUserDismiss()
	vals := c.Values()
	if len(vals) != 1 || vals[0] != "Cherry" {
		t.Errorf("Values() = %v, want [Cherry]", vals)
	}
}

// TestComboBox_EscapeRevertsTypedText: Escape abandons the typing — the
// trigger snaps back to the committed display and nothing publishes, so a
// later dismissal finds nothing pending to settle.
func TestComboBox_EscapeRevertsTypedText(t *testing.T) {
	c := newFilterCombo(ComboFreeSolo, []string{"Apple", "Banana"})
	var calls int
	c.SubscribeChanged(func(ComboChangeEvent) { calls++ })
	c.input.SetText("App")
	if !c.Expanded() {
		t.Fatal("setup: dropdown should open on matching text")
	}
	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEscape})
	if c.Expanded() {
		t.Error("Escape should close the dropdown")
	}
	if c.Trigger().Text() != "" {
		t.Errorf("trigger = %q, want reverted to empty", c.Trigger().Text())
	}
	if c.Value() != "" {
		t.Errorf("Value() = %q, want nothing committed", c.Value())
	}
	if calls != 0 {
		t.Errorf("changed calls = %d, want 0", calls)
	}
}

// TestComboBox_EscapeRestoresCommittedLabel: with a committed value,
// Escape restores its label rather than keeping the filter text.
func TestComboBox_EscapeRestoresCommittedLabel(t *testing.T) {
	c := newFilterCombo(ComboAutocomplete, []string{"Apple", "Banana"})
	c.SetValue("Apple")
	c.input.SetText("Ban")
	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEscape})
	if c.Trigger().Text() != "Apple" {
		t.Errorf("trigger = %q, want the committed label back", c.Trigger().Text())
	}
	if c.Value() != "Apple" {
		t.Errorf("Value() = %q, want Apple kept", c.Value())
	}
}

// (refilter emptying mid-typing) must not commit or revert — the user is
// still composing. Only a real user dismissal settles.
func TestComboBox_HousekeepingCollapseSettlesNothing(t *testing.T) {
	c := newFilterCombo(ComboFreeSolo, []string{"Apple", "Banana"})
	var calls int
	c.SubscribeChanged(func(ComboChangeEvent) { calls++ })
	c.input.SetText("zzz")
	c.collapse()
	if c.Value() != "" {
		t.Errorf("Value() = %q, want empty (nothing committed)", c.Value())
	}
	if c.Trigger().Text() != "zzz" {
		t.Errorf("trigger = %q, want the in-progress text kept", c.Trigger().Text())
	}
	if calls != 0 {
		t.Errorf("changed calls = %d, want 0", calls)
	}
}

// option text without picking it still resolves on the way out —
// abandoning an exact match would discard unambiguous intent.
func TestComboBox_AutocompleteAdoptsExactMatchOnDismiss(t *testing.T) {
	c := newFilterCombo(ComboAutocomplete, []string{"Apple", "Banana"})
	c.input.SetText("Banana")
	c.onUserDismiss()
	if c.Value() != "Banana" {
		t.Errorf("Value() = %q, want the exact match adopted", c.Value())
	}
}

// TestComboBox_AutocompleteMultiAdoptsExactMatchOnDismiss: same for the
// multi set — an exact typed member chips on the way out.
func TestComboBox_AutocompleteMultiAdoptsExactMatchOnDismiss(t *testing.T) {
	c := newFilterCombo(ComboAutocomplete, []string{"Apple", "Banana"})
	c.Multiple = true
	c.input.SetText("Apple")
	c.onUserDismiss()
	vals := c.Values()
	if len(vals) != 1 || vals[0] != "Apple" {
		t.Errorf("Values() = %v, want [Apple]", vals)
	}
}

// focusedCombo is an editable combo with the focus in its trigger, and a second
// field to move it to, on a dispatcher of their own.
func focusedCombo(t *testing.T, v ComboVariant, opts []string) (*dispatch.Dispatcher, *ComboBox, *TextInput) {
	t.Helper()
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	c := newFilterCombo(v, opts)
	next := NewTextInput("next")
	d.SetFocus(c.Trigger())
	return d, c, next
}

// TestComboBox_FreeSoloCommitsUnmatchedTextOnBlur: text no option matches has no
// open list to dismiss, so leaving the field is what commits it.
func TestComboBox_FreeSoloCommitsUnmatchedTextOnBlur(t *testing.T) {
	d, c, next := focusedCombo(t, ComboFreeSolo, []string{"Apple", "Banana"})
	var got []string
	c.SubscribeChanged(func(ev ComboChangeEvent) { got = append(got, ev.Value) })
	c.input.SetText("Cherry")
	if c.Expanded() {
		t.Fatal("setup: the list should be closed, nothing matches")
	}
	d.SetFocus(next)
	if c.Value() != "Cherry" || len(got) != 1 || got[0] != "Cherry" {
		t.Errorf("after leaving the field: Value = %q, published %q; want Cherry once", c.Value(), got)
	}
	d.SetFocus(c.Trigger())
	d.SetFocus(next)
	if len(got) != 1 {
		t.Errorf("leaving the field unchanged published again: %q", got)
	}
}

// TestComboBox_EscapeThenBlurCommitsNothing: Escape with no list open is for the
// dialog around the combo, and the typing it abandons must not be committed as
// that dialog takes the focus away.
func TestComboBox_EscapeThenBlurCommitsNothing(t *testing.T) {
	d, c, next := focusedCombo(t, ComboFreeSolo, []string{"Apple", "Banana"})
	c.SetValue("Apple")
	c.input.SetText("Cherry")
	ev := &core.KeyEvent{Key: core.KeyEscape}
	c.input.OnKeyDown(ev)
	d.SetFocus(next)
	if ev.Handled || c.Value() != "Apple" || c.Trigger().Text() != "Apple" {
		t.Errorf("handled %v, Value = %q, text = %q; want the key passed on and Apple back", ev.Handled, c.Value(), c.Trigger().Text())
	}
}

// TestComboBox_BlurPublishesNoUntypedValue: a value set before its option
// arrived shows as itself, not as the option's label; leaving the field is no
// edit of it.
func TestComboBox_BlurPublishesNoUntypedValue(t *testing.T) {
	d, c, next := focusedCombo(t, ComboFreeSolo, nil)
	c.SetValue("US")
	c.SetOptionPairs([]ComboOption{{Value: "US", Label: "United States"}})
	calls := 0
	c.SubscribeChanged(func(ComboChangeEvent) { calls++ })
	d.SetFocus(next)
	if calls != 0 {
		t.Errorf("changed calls = %d, want 0", calls)
	}
}

// TestComboBox_BlurKeepsAutocompleteText: a closed-domain combo's unmatched text
// is a search, which a host may be reading; leaving the field neither commits
// nor clears it.
func TestComboBox_BlurKeepsAutocompleteText(t *testing.T) {
	d, c, next := focusedCombo(t, ComboAutocomplete, []string{"Apple", "Banana"})
	c.input.SetText("Cherry")
	d.SetFocus(next)
	if c.Value() != "" || c.Trigger().Text() != "Cherry" {
		t.Errorf("Value = %q, text = %q; want nothing committed and the text kept", c.Value(), c.Trigger().Text())
	}
}

// TestComboBox_BlurIntoTheListCommitsNothing: a press on a row of the open list
// takes the focus before it picks; the typed text must not be committed first.
func TestComboBox_BlurIntoTheListCommitsNothing(t *testing.T) {
	d, c, _ := focusedCombo(t, ComboFreeSolo, []string{"Apple", "Banana"})
	calls := 0
	c.SubscribeChanged(func(ComboChangeEvent) { calls++ })
	c.input.SetText("App")
	d.SetFocus(c.content.list)
	if calls != 0 || !c.Expanded() {
		t.Errorf("focus in the list: %d changes, expanded %v; want none and still open", calls, c.Expanded())
	}
}

// TestComboBox_TabDismissesTheOpenList: Tab leaves the field like a click
// outside does, so the list closes and the typed text settles.
func TestComboBox_TabDismissesTheOpenList(t *testing.T) {
	for _, tc := range []struct {
		variant ComboVariant
		want    string
	}{{ComboFreeSolo, "App"}, {ComboAutocomplete, ""}} {
		_, c, _ := focusedCombo(t, tc.variant, []string{"Apple", "Banana"})
		c.input.SetText("App")
		if !c.Expanded() {
			t.Fatal("setup: the list should be open")
		}
		ev := &core.KeyEvent{Key: core.KeyTab}
		c.input.OnKeyDown(ev)
		if c.Expanded() || ev.Handled {
			t.Errorf("variant %v: expanded %v, handled %v; want the list closed and Tab left to move the focus", tc.variant, c.Expanded(), ev.Handled)
		}
		if c.Value() != tc.want || c.Trigger().Text() != tc.want {
			t.Errorf("variant %v: Value = %q, text = %q, want %q", tc.variant, c.Value(), c.Trigger().Text(), tc.want)
		}
	}
}
