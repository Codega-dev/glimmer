package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// listedLabels returns the dropdown's option rows in the order it lists them
// (subheaders included, marked, so grouping is visible in the assertion).
func listedLabels(cb *ComboBox) []string {
	var out []string
	for _, n := range cb.content.list.VisibleNodes() {
		if n.IsSubheader {
			out = append(out, "["+n.Label+"]")
			continue
		}
		out = append(out, n.Label)
	}
	return out
}

func openCombo(t *testing.T, cb *ComboBox) {
	t.Helper()
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.SetExpanded(true)
	if cb.content == nil {
		t.Fatalf("combo should be open")
	}
}

// TestComboBox_SortsOptionsByDefault covers the shipped default: a combo built
// from an unordered option list lists them alphabetically, case-insensitively.
func TestComboBox_SortsOptionsByDefault(t *testing.T) {
	cb := NewComboBox("cb", []string{"pear", "Apple", "banana", "Cherry"})
	if !cb.SortOptions {
		t.Fatalf("SortOptions should default on")
	}
	openCombo(t, cb)
	want := "Apple, banana, Cherry, pear"
	if got := strings.Join(listedLabels(cb), ", "); got != want {
		t.Errorf("listed %q, want %q", got, want)
	}
}

// TestComboBox_SortOffKeepsSuppliedOrder covers the opt-out: a caller whose
// order carries meaning (severity here) turns SortOptions off and gets it back.
func TestComboBox_SortOffKeepsSuppliedOrder(t *testing.T) {
	cb := NewComboBox("cb", []string{"Low", "Medium", "High", "Critical"})
	cb.SortOptions = false
	openCombo(t, cb)
	want := "Low, Medium, High, Critical"
	if got := strings.Join(listedLabels(cb), ", "); got != want {
		t.Errorf("listed %q, want %q", got, want)
	}
}

// TestComboBox_SortIsDisplayOnly is the contract that makes sorting safe to
// default on: it reorders ROWS, never the option list. Committing the row a
// user clicks must still report the option's supplied index and its machine
// value — so a caller indexing into its own parallel slice stays correct.
func TestComboBox_SortIsDisplayOnly(t *testing.T) {
	cb := NewComboBox("cb", nil)
	cb.SetOptionPairs([]ComboOption{
		{Value: "us", Label: "United States"},
		{Value: "ar", Label: "Argentina"},
		{Value: "no", Label: "Norway"},
	})
	if got := strings.Join(cb.Options(), ", "); got != "United States, Argentina, Norway" {
		t.Errorf("Options() should be the supplied order, got %q", got)
	}
	openCombo(t, cb)
	if got := strings.Join(listedLabels(cb), ", "); got != "Argentina, Norway, United States" {
		t.Fatalf("listed %q, want sorted", got)
	}

	var ev ComboChangeEvent
	cb.SubscribeChanged(func(e ComboChangeEvent) { ev = e })
	clickComboRow(cb, 1) // the "Argentina" option — first row now, index 1 still
	if ev.Index != 1 || ev.Value != "ar" {
		t.Errorf("commit reported {Index:%d Value:%q}, want {1 \"ar\"}", ev.Index, ev.Value)
	}
	if cb.Selected != 1 || cb.Value() != "ar" {
		t.Errorf("Selected=%d Value=%q, want 1 / \"ar\"", cb.Selected, cb.Value())
	}
}

// TestComboBox_SortKeepsGroupsClustered covers grouping beating sorting: rows
// sort WITHIN a group and the groups keep first-appearance order, so each group
// still renders under exactly one header. A plain alphabetical sort would
// interleave the groups and repeat their headers.
func TestComboBox_SortKeepsGroupsClustered(t *testing.T) {
	cb := NewComboBox("cb", []string{"Zucchini", "Cherry", "Artichoke", "Apple"})
	cb.GroupBy = func(_ int, label string) string {
		switch label {
		case "Cherry", "Apple":
			return "Fruit"
		default:
			return "Vegetable"
		}
	}
	openCombo(t, cb)
	// "Vegetable" is the first group to appear (Zucchini, index 0) and stays
	// first; its members sort among themselves.
	want := "[Vegetable], Artichoke, Zucchini, [Fruit], Apple, Cherry"
	if got := strings.Join(listedLabels(cb), ", "); got != want {
		t.Errorf("listed %q, want %q", got, want)
	}
}

// TestComboBox_SortAppliesToFilteredList covers the editable variants: the
// matches an Autocomplete narrows to are listed sorted too, and arrow keys walk
// them in that order.
func TestComboBox_SortAppliesToFilteredList(t *testing.T) {
	cb := newFilterCombo(ComboAutocomplete, []string{"Apricot", "Banana", "Apple", "Avocado"})
	cb.input.SetText("ap")
	cb.refilter()
	openCombo(t, cb)
	if got := strings.Join(listedLabels(cb), ", "); got != "Apple, Apricot" {
		t.Errorf("filtered rows %q, want \"Apple, Apricot\"", got)
	}
}

// TestComboBox_ArrowKeysFollowListedOrder is the bug sorting would otherwise
// introduce: the cursor steps through option INDICES while the rows show sorted
// labels, so ArrowDown appears to jump around the list. It must walk the rows.
func TestComboBox_ArrowKeysFollowListedOrder(t *testing.T) {
	// Listed: Apple(2) Cherry(1) Pear(0).
	cb := NewComboBox("cb", []string{"Pear", "Cherry", "Apple"})
	cb.Selected = -1 // open with no selection, so the cursor enters at the top row
	openCombo(t, cb)
	for _, want := range []int{2, 1, 0, 0} { // last: End of list, no wrap
		cb.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
		if got := cb.hotOption(); got != want {
			t.Fatalf("ArrowDown: hot option %d, want %d", got, want)
		}
	}
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyHome})
	if got := cb.hotOption(); got != 2 {
		t.Errorf("Home: hot option %d, want 2 (Apple, the first row)", got)
	}
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	if got := cb.hotOption(); got != 0 {
		t.Errorf("End: hot option %d, want 0 (Pear, the last row)", got)
	}
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if got := cb.hotOption(); got != 1 {
		t.Errorf("ArrowUp from the last row: hot option %d, want 1 (Cherry)", got)
	}
}

// TestComboBox_SortRebuildsAfterOptionsChange covers the display order being
// derived, not cached: replacing the options (SetOptions here, the data-source
// path below) must list the NEW set sorted, with no stale order left behind.
func TestComboBox_SortRebuildsAfterOptionsChange(t *testing.T) {
	cb := NewComboBox("cb", []string{"Delta", "Alpha"})
	openCombo(t, cb)
	if got := strings.Join(listedLabels(cb), ", "); got != "Alpha, Delta" {
		t.Fatalf("initial rows %q", got)
	}
	cb.SetOptions([]string{"Zulu", "Echo", "Bravo"}) // collapses the popup
	cb.SetExpanded(true)
	if got := strings.Join(listedLabels(cb), ", "); got != "Bravo, Echo, Zulu" {
		t.Errorf("rows after SetOptions %q, want \"Bravo, Echo, Zulu\"", got)
	}
}

// TestComboBox_SortAppliesToBoundSource covers a source-fed combo: options
// arriving from a data.PagedSource are listed sorted like static ones. Sorting
// is over the options the combo HOLDS, so for a paged source that is the pages
// loaded so far — the same "filter what you have" bargain the column filter
// makes with un-pushed predicates.
func TestComboBox_SortAppliesToBoundSource(t *testing.T) {
	cb := NewComboBox("cb", nil)
	cb.SetSource(&fakeStringSource{items: []string{"gamma", "alpha", "beta"}})
	openCombo(t, cb)
	if got := strings.Join(listedLabels(cb), ", "); got != "alpha, beta, gamma" {
		t.Errorf("source-fed rows %q, want \"alpha, beta, gamma\"", got)
	}
	if got := strings.Join(cb.Options(), ", "); got != "gamma, alpha, beta" {
		t.Errorf("Options() should still be the source's order, got %q", got)
	}
}

// TestComboBox_SortedMultiSelectTogglesRightValue covers the multi path, where
// the row→option mapping is the thing sorting could break: checking the first
// row must toggle the value that row shows, not the option that used to sit
// there.
func TestComboBox_SortedMultiSelectTogglesRightValue(t *testing.T) {
	cb := NewComboBox("cb", []string{"Red", "Green", "Blue"}) // listed: Blue, Green, Red
	cb.Multiple = true
	openCombo(t, cb)
	if got := strings.Join(listedLabels(cb), ", "); got != "Blue, Green, Red" {
		t.Fatalf("rows %q, want sorted", got)
	}
	clickComboRow(cb, 2) // Blue — option 2, first row
	if got := strings.Join(cb.Values(), ", "); got != "Blue" {
		t.Fatalf("after checking the first row, Values()=%q, want \"Blue\"", got)
	}
	clickComboRow(cb, 0) // Red — option 0, last row
	if got := strings.Join(cb.Values(), ", "); got != "Blue, Red" {
		t.Errorf("after checking the last row, Values()=%q, want \"Blue, Red\"", got)
	}
	// Selection() reports option indices, which sorting must leave alone.
	if got := cb.Selection(); len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Errorf("Selection()=%v, want [0 2] (option indices, not row positions)", got)
	}
}

// TestComboBox_SortOptionsFieldRoundTrips covers the designer path: the
// registered FieldSpec must advertise the same default the constructor applies
// (a Default that disagreed would make the inspector show "on" for a widget
// that isn't, or emit a redundant override for one that is) and round-trip.
func TestComboBox_SortOptionsFieldRoundTrips(t *testing.T) {
	w, ok := catalog.Get("ComboBox")
	if !ok {
		t.Fatalf("ComboBox not registered")
	}
	var spec *catalog.FieldSpec
	if f, ok := w.LookupField("SortOptions"); ok {
		spec = &f
	}
	if spec == nil {
		t.Fatal("SortOptions FieldSpec not found on ComboBox")
	}
	if spec.Type != catalog.FieldBool || spec.Default != true {
		t.Errorf("FieldSpec: Type=%v Default=%v, want FieldBool / true", spec.Type, spec.Default)
	}
	inst := w.New("cb").(*ComboBox)
	if got := spec.Get(inst); got != true {
		t.Errorf("Get on a fresh combo: %v, want true (the constructor default)", got)
	}
	spec.Set(inst, false)
	if inst.SortOptions || spec.Get(inst) != false {
		t.Errorf("after Set(false): field=%v Get=%v", inst.SortOptions, spec.Get(inst))
	}
	spec.Set(inst, true)
	if !inst.SortOptions {
		t.Errorf("after Set(true): field=%v", inst.SortOptions)
	}
}
