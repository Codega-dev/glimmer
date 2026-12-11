package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// The option-collection mutators are the only sanctioned way to grow/shrink/
// reorder a SelectableList, and their whole job is to keep the index-aligned
// parallel arrays (Options / Descriptions / Trailing / OptionWidgets) and the
// int-keyed selection maps in lockstep. These tests pin that alignment across
// remove and move — the cross-array desync the old wholesale-Set FieldSpec path
// could produce.

func radioWith(opts, descs, trailing []string) *RadioButton {
	r := NewRadioButton("r", opts)
	r.SetVariant(RadioCard) // Card is the variant that reads Descriptions/Trailing
	r.Descriptions = append([]string(nil), descs...)
	r.Trailing = append([]string(nil), trailing...)
	return r
}

func TestAddOption_AppendsAndReturnsIndex(t *testing.T) {
	r := NewRadioButton("r", []string{"a", "b"})
	if got := r.AddOption("c"); got != 2 {
		t.Fatalf("AddOption returned %d, want 2", got)
	}
	if len(r.Options) != 3 || r.Options[2] != "c" {
		t.Fatalf("Options = %v, want [a b c]", r.Options)
	}
}

func TestSetOptionLabel_RenamesInPlace(t *testing.T) {
	r := NewRadioButton("r", []string{"a", "b", "c"})
	r.SetOptionLabel(1, "B!")
	if r.Options[1] != "B!" {
		t.Fatalf("Options[1] = %q, want B!", r.Options[1])
	}
	r.SetOptionLabel(9, "x") // out of range: no panic, no change
	if len(r.Options) != 3 {
		t.Fatalf("out-of-range SetOptionLabel mutated the list: %v", r.Options)
	}
}

func TestRemoveOption_KeepsParallelArraysAligned(t *testing.T) {
	r := radioWith(
		[]string{"a", "b", "c", "d"},
		[]string{"da", "db", "dc", "dd"},
		[]string{"ta", "tb", "tc", "td"},
	)
	// Embed a widget in option 2 so OptionWidgets is exercised too.
	w := core.NewBaseWidget("w2")
	r.SetOptionWidget(2, w)

	r.RemoveOption(1) // drop "b"

	wantOpts := []string{"a", "c", "d"}
	wantDesc := []string{"da", "dc", "dd"}
	wantTrail := []string{"ta", "tc", "td"}
	assertStrs(t, "Options", r.Options, wantOpts)
	assertStrs(t, "Descriptions", r.Descriptions, wantDesc)
	assertStrs(t, "Trailing", r.Trailing, wantTrail)
	// The widget that was at index 2 must now be at index 1, still parented.
	if got := r.optionWidget(1); got != w {
		t.Fatalf("OptionWidgets misaligned after remove: option 1 widget = %v, want the embedded widget", got)
	}
}

func TestRemoveOption_ReindexesSelection(t *testing.T) {
	r := NewRadioButton("r", []string{"a", "b", "c", "d"})
	r.Selected = map[int]bool{2: true}
	r.SelectedIndex = 2

	r.RemoveOption(0) // drop "a"; selection should slide from 2 -> 1
	if r.SelectedIndex != 1 || !r.Selected[1] || r.Selected[2] {
		t.Fatalf("after removing index 0, selection = idx %d map %v, want idx 1", r.SelectedIndex, r.Selected)
	}
}

func TestRemoveOption_RadioNeverEmpty(t *testing.T) {
	r := NewRadioButton("r", []string{"a", "b", "c"})
	r.Selected = map[int]bool{1: true}
	r.SelectedIndex = 1

	r.RemoveOption(1) // removing the selected option of a radio must reselect a neighbor
	if r.SelectedIndex < 0 || len(r.Selected) != 1 {
		t.Fatalf("radio left with no selection after removing the selected option: idx %d map %v", r.SelectedIndex, r.Selected)
	}
	if r.SelectedIndex != 1 { // "c" slid into slot 1
		t.Fatalf("expected the option that slid into the removed slot (idx 1) to be selected, got %d", r.SelectedIndex)
	}
}

func TestMoveOption_ReordersEveryArray(t *testing.T) {
	r := radioWith(
		[]string{"a", "b", "c", "d"},
		[]string{"da", "db", "dc", "dd"},
		[]string{"ta", "tb", "tc", "td"},
	)
	r.MoveOption(1, 2) // [a b c d] -> [a c b d]
	assertStrs(t, "Options", r.Options, []string{"a", "c", "b", "d"})
	assertStrs(t, "Descriptions", r.Descriptions, []string{"da", "dc", "db", "dd"})
	assertStrs(t, "Trailing", r.Trailing, []string{"ta", "tc", "tb", "td"})
}

func TestMoveOption_ReindexesSelection(t *testing.T) {
	r := NewRadioButton("r", []string{"a", "b", "c", "d"})
	r.Selected = map[int]bool{1: true}
	r.SelectedIndex = 1

	r.MoveOption(1, 3) // "b" moves to the end; selection follows it
	if r.Options[3] != "b" {
		t.Fatalf("Options = %v, want b at index 3", r.Options)
	}
	if r.SelectedIndex != 3 || !r.Selected[3] {
		t.Fatalf("selection did not follow the moved option: idx %d map %v, want idx 3", r.SelectedIndex, r.Selected)
	}
}

func TestMoveOption_BackwardReindexes(t *testing.T) {
	r := NewRadioButton("r", []string{"a", "b", "c", "d"})
	r.Selected = map[int]bool{2: true}
	r.SelectedIndex = 2

	r.MoveOption(2, 0) // [a b c d] -> [c a b d]; selection (c) now at 0
	assertStrs(t, "Options", r.Options, []string{"c", "a", "b", "d"})
	if r.SelectedIndex != 0 || !r.Selected[0] {
		t.Fatalf("backward move selection = idx %d map %v, want idx 0", r.SelectedIndex, r.Selected)
	}
}

func TestMoveOption_ShortParallelArrays(t *testing.T) {
	// Descriptions shorter than Options: only option 0 has one. Moving option 0
	// to the end must carry its description with it and keep alignment.
	r := radioWith(
		[]string{"a", "b", "c"},
		[]string{"da"}, // only a has a description
		nil,
	)
	r.MoveOption(0, 2) // [a b c] -> [b c a]
	assertStrs(t, "Options", r.Options, []string{"b", "c", "a"})
	// "a" (now index 2) still owns "da"; earlier slots have none.
	if len(r.Descriptions) != 3 || r.Descriptions[2] != "da" || r.Descriptions[0] != "" || r.Descriptions[1] != "" {
		t.Fatalf("short-array move misaligned Descriptions: %v, want [\"\" \"\" \"da\"]", r.Descriptions)
	}
}

func assertStrs(t *testing.T, name string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %v, want %v (length)", name, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s = %v, want %v (index %d)", name, got, want, i)
		}
	}
}
