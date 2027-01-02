package inputs

import (
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/selection"
)

// SetSource binds a data.PagedSource[string] as the option provider: each item
// becomes one option label, and the list stops authoring its own labels — it
// caches the source and rebuilds Options on every Changes delta. This is the
// mechanism behind sharing a single list across widgets (two radios, a radio and
// a tab strip): point them at the same source and neither owns the text.
//
// SetSource fetches the root page immediately. Because a static [data.Strings]
// resolves synchronously, a bound list populates during the same call; an async
// (server) source would additionally need a per-frame Poller pump (as ComboBox
// has) — out of scope until a paged string source drives a SelectableList.
//
// Selection is widget state, not source data: it is preserved across a rebuild
// by matching option *labels*, so the user's choice survives an item insert /
// remove / reorder. A [RadioButton]'s RequireSelection re-clamps to the first
// option if the previously selected label is gone.
//
// A bound source supplies labels only; the parallel Descriptions / Trailing
// arrays are cleared on bind (they cannot stay index-aligned with a
// source-driven list). Pass nil to detach — the subscription is dropped and the
// current options are left in place.
func (s *SelectableList) SetSource(src data.PagedSource[string]) {
	if s.sourceUnsub != nil {
		s.sourceUnsub()
		s.sourceUnsub = nil
	}
	s.source = src
	if src == nil {
		return
	}
	s.sourceUnsub = src.Changes().Subscribe(func(data.Change[string]) {
		s.refetchFromSource()
	})
	s.refetchFromSource()
}

// Update pumps a bound source's Poller so async option fetches drain on the UI
// goroutine, then runs the base update. A static [data.Strings] is synchronous
// and needs no pump, but a server-backed string source (a GraphQL query
// projected to labels) delivers Page results only from Poll — without this the
// option list of a query-bound radio / checkbox / segmented strip would stay
// empty. Mirrors ComboBox.Update / Tree.Update.
func (s *SelectableList) Update() {
	data.PollIfPoller(s.source)
	if s.waitingData() {
		s.dataTick++
	}
	s.BaseWidget.Update()
}

// Source returns the bound label source, or nil when the list authors its own
// options. Ownership is not transferred — a caller sharing this to another
// widget's SetSource makes both observe the same list (the hand-written-app
// sharing path; the host shares by promoting to a named dataset instead).
func (s *SelectableList) Source() data.PagedSource[string] { return s.source }

// DataState reports the bound source's load state.
func (s *SelectableList) DataState() (data.State, error) { return s.fetch.Get() }

// refetchFromSource reads the source's complete option set (data.FetchAll)
// and rebuilds the option list from it, preserving selection by label. Never
// a first page: options past it would be unselectable.
func (s *SelectableList) refetchFromSource() {
	if s.source == nil {
		return
	}
	src := s.source
	s.fetch.Begin()
	data.FetchAll(src, "", func(items []string, err error) {
		if err != nil {
			s.fetch.Fail(err)
			return
		}
		s.fetch.Succeed()
		if src != s.source {
			return // detached mid-flight; the newer binding owns the options
		}
		s.setOptionsFromSource(items)
	})
}

// setOptionsFromSource replaces Options with items, re-deriving the selection
// maps by label so a choice survives the swap. See SetSource for the policy.
func (s *SelectableList) setOptionsFromSource(items []string) {
	selectedLabels := s.labelMultiset(s.Selected)
	indetLabels := s.labelMultiset(s.Indeterminate)

	s.Options = append([]string(nil), items...)
	// A source drives labels only; parallel per-option arrays can't stay aligned.
	s.Descriptions = nil
	s.Trailing = nil

	s.Selected = remapLabels(items, selectedLabels)
	s.Indeterminate = remapLabels(items, indetLabels)
	s.SelectedIndex = -1
	if s.Mode == selection.Single {
		for i := range items {
			if s.Selected[i] {
				s.SelectedIndex = i
				break
			}
		}
		// A radio is never left empty: fall back to the first option.
		if s.SelectedIndex == -1 && s.RequireSelection && len(items) > 0 {
			s.Selected = map[int]bool{0: true}
			s.SelectedIndex = 0
		}
	}
	s.Repaint()
}

// labelMultiset counts how many currently-selected (per m) options carry each
// label, so the same label can be re-found after the option list changes.
func (s *SelectableList) labelMultiset(m map[int]bool) map[string]int {
	out := map[string]int{}
	for i := range s.Options {
		if m[i] {
			out[s.Options[i]]++
		}
	}
	return out
}

// remapLabels marks the first `count` occurrences of each wanted label in the
// new item list, so selection tracks its label across an insert / remove /
// reorder (first-match when a label repeats).
func remapLabels(items []string, want map[string]int) map[int]bool {
	out := map[int]bool{}
	if len(want) == 0 {
		return out
	}
	remaining := make(map[string]int, len(want))
	for k, v := range want {
		remaining[k] = v
	}
	for i, it := range items {
		if remaining[it] > 0 {
			out[i] = true
			remaining[it]--
		}
	}
	return out
}
