package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/selection"
)

// Per-option collection mutators. Options is the canonical list; Descriptions,
// Trailing, and OptionWidgets are index-aligned parallel arrays (each may be
// shorter than Options — a missing entry reads as empty), and Selected /
// Indeterminate are int-keyed maps over the same indices with SelectedIndex the
// single-select cursor. These four methods are the ONLY sanctioned way to grow,
// shrink, or reorder the list: they move a whole option — its label,
// description, trailing value, embedded widget, and selection — as one unit so
// the parallel arrays and selection maps can never drift out of alignment. The
// the host's option editor drives them; the catalog Options field goes
// through SetOptions, which replaces the whole list.

// SetOptions replaces the option labels wholesale and repaints. It is the
// whole-list path (catalog Set, bulk load); per-option edits use AddOption,
// RemoveOption and friends.
func (s *SelectableList) SetOptions(opts []string) {
	s.Options = opts
	s.Repaint()
}

// AddOption appends a new option with the given label and returns its index.
// The parallel arrays are left short (their missing tail reads as empty),
// matching how the draw and measure paths already index defensively.
func (s *SelectableList) AddOption(label string) int {
	idx := len(s.Options)
	s.Options = append(s.Options, label)
	s.Repaint()
	return idx
}

// SetOptionLabel renames option i in place. No-op when i is out of range.
func (s *SelectableList) SetOptionLabel(i int, label string) {
	if i < 0 || i >= len(s.Options) {
		return
	}
	s.Options[i] = label
	s.Repaint()
}

// RemoveOption deletes option i, splicing every parallel array and renumbering
// the selection maps + SelectedIndex so the surviving options keep their state.
// When the removed option was the single-select choice of a RequireSelection
// group (a radio), the nearest remaining option is selected so the group is
// never left empty. No-op when i is out of range.
func (s *SelectableList) RemoveOption(i int) {
	if i < 0 || i >= len(s.Options) {
		return
	}
	if w := s.optionWidget(i); w != nil {
		s.BaseWidget.RemoveChild(w) // detach parent/history before dropping the slot
	}
	s.Options = spliceStr(s.Options, i)
	s.Descriptions = spliceStr(s.Descriptions, i)
	s.Trailing = spliceStr(s.Trailing, i)
	s.OptionWidgets = spliceWidget(s.OptionWidgets, i)
	s.Selected = remapMapAfterRemove(s.Selected, i)
	s.Indeterminate = remapMapAfterRemove(s.Indeterminate, i)
	s.SelectedIndex = remapAfterRemove(s.SelectedIndex, i)

	// A radio never sits with no choice: reselect the option that slid into the
	// removed slot (or the new last one). Only single-select RequireSelection
	// groups enforce this — checkboxes and clearable toggles may end empty.
	if s.SelectedIndex == -1 && s.RequireSelection && s.Mode == selection.Single && len(s.Options) > 0 {
		ni := i
		if ni >= len(s.Options) {
			ni = len(s.Options) - 1
		}
		s.Selected = map[int]bool{ni: true}
		s.SelectedIndex = ni
	}
	s.Repaint()
}

// MoveOption reorders option from to index to (final-space), carrying its
// label, description, trailing value, embedded widget, and selection with it.
// No-op when either index is out of range or from == to.
func (s *SelectableList) MoveOption(from, to int) {
	n := len(s.Options)
	if from < 0 || from >= n || to < 0 || to >= n || from == to {
		return
	}
	s.Options = moveStr(s.Options, from, to)
	s.Descriptions = movePaddedStr(s.Descriptions, from, to, n)
	s.Trailing = movePaddedStr(s.Trailing, from, to, n)
	s.OptionWidgets = movePaddedWidget(s.OptionWidgets, from, to, n)
	s.Selected = remapMapAfterMove(s.Selected, from, to)
	s.Indeterminate = remapMapAfterMove(s.Indeterminate, from, to)
	s.SelectedIndex = remapAfterMove(s.SelectedIndex, from, to)
	s.Repaint()
}

// --- index-space helpers -------------------------------------------------

// remapAfterRemove maps an old index to its position after index removed is
// deleted: the removed index itself becomes -1, later indices shift down.
func remapAfterRemove(old, removed int) int {
	switch {
	case old == removed:
		return -1
	case old > removed:
		return old - 1
	default:
		return old
	}
}

// remapAfterMove maps an old index to its position after the element at from is
// moved to to (final-space), matching moveStr's remove-then-insert semantics.
func remapAfterMove(old, from, to int) int {
	if old < 0 || old == from {
		if old == from {
			return to
		}
		return old
	}
	k := old
	if old > from {
		k--
	}
	if k >= to {
		k++
	}
	return k
}

func remapMapAfterRemove(m map[int]bool, removed int) map[int]bool {
	out := make(map[int]bool, len(m))
	for k, v := range m {
		if k == removed {
			continue
		}
		out[remapAfterRemove(k, removed)] = v
	}
	return out
}

func remapMapAfterMove(m map[int]bool, from, to int) map[int]bool {
	out := make(map[int]bool, len(m))
	for k, v := range m {
		out[remapAfterMove(k, from, to)] = v
	}
	return out
}

// --- slice helpers -------------------------------------------------------

// spliceStr removes index i when in range, else returns s unchanged (parallel
// arrays shorter than i simply have nothing to drop).
func spliceStr(s []string, i int) []string {
	if i < 0 || i >= len(s) {
		return s
	}
	return append(s[:i], s[i+1:]...)
}

func spliceWidget(s []core.Widget, i int) []core.Widget {
	if i < 0 || i >= len(s) {
		return s
	}
	return append(s[:i], s[i+1:]...)
}

// moveStr moves s[from] to index to (final-space). Callers guarantee from,to are
// in range.
func moveStr(s []string, from, to int) []string {
	v := s[from]
	s = append(s[:from], s[from+1:]...)
	return append(s[:to], append([]string{v}, s[to:]...)...)
}

// movePaddedStr reorders a parallel string array that may be shorter than n:
// pad to n with empties, move, then trim the trailing empties back off so the
// array stays as short as it was semantically.
func movePaddedStr(s []string, from, to, n int) []string {
	if len(s) == 0 {
		return s
	}
	full := make([]string, n)
	copy(full, s)
	full = moveStr(full, from, to)
	end := len(full)
	for end > 0 && full[end-1] == "" {
		end--
	}
	if end == 0 {
		return nil
	}
	return full[:end]
}

func movePaddedWidget(s []core.Widget, from, to, n int) []core.Widget {
	if len(s) == 0 {
		return s
	}
	full := make([]core.Widget, n)
	copy(full, s)
	v := full[from]
	full = append(full[:from], full[from+1:]...)
	full = append(full[:to], append([]core.Widget{v}, full[to:]...)...)
	end := len(full)
	for end > 0 && full[end-1] == nil {
		end--
	}
	if end == 0 {
		return nil
	}
	return full[:end]
}
