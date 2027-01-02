package inputs

import (
	"strconv"

	"github.com/ricochet2200/glimmer/data"
)

// SetSource binds a data.PagedSource[string] as the destination provider: each
// item becomes one destination button label. Spacers and action entries are
// chrome, not data, so they survive a rebuild in place; only kindButton
// entries are replaced. The active destination tracks its label across the
// rebuild, so a choice survives an item insert / remove / reorder.
//
// SetSource fetches the root page immediately. A static [data.Strings]
// resolves synchronously, so a bound group populates during the same call; an
// async (server) source additionally needs the per-frame Update pump below.
//
// Pass nil to detach: the subscription is dropped and the current buttons are
// left in place.
func (bg *ButtonGroup) SetSource(src data.PagedSource[string]) {
	if bg.sourceUnsub != nil {
		bg.sourceUnsub()
		bg.sourceUnsub = nil
	}
	bg.source = src
	if src == nil {
		return
	}
	bg.sourceUnsub = src.Changes().Subscribe(func(data.Change[string]) {
		bg.refetchFromSource()
	})
	bg.refetchFromSource()
}

// Source returns the bound destination source, or nil when the group authors
// its own members. Ownership is not transferred — sharing one source across
// groups makes both observe the same list.
func (bg *ButtonGroup) Source() data.PagedSource[string] { return bg.source }

// DataState reports the bound source's load state.
func (bg *ButtonGroup) DataState() (data.State, error) { return bg.fetch.Get() }

// Update pumps a bound source's Poller so async fetches drain on the UI
// goroutine, then runs the base update. A server-backed string source (a
// GraphQL query projected to labels) delivers Page results only from Poll —
// without this the destination list of a query-bound group would stay empty.
// Mirrors ComboBox.Update / SelectableList.Update.
func (bg *ButtonGroup) Update() {
	data.PollIfPoller(bg.source)
	if bg.waitingData() {
		bg.dataTick++
	}
	bg.BaseWidget.Update()
}

// refetchFromSource reads the source's complete item set (data.FetchAll) and
// rebuilds the destination entries from it, preserving selection by label.
// Never a first page: a rail that dropped later items would silently lose
// destinations.
func (bg *ButtonGroup) refetchFromSource() {
	if bg.source == nil {
		return
	}
	src := bg.source
	bg.fetch.Begin()
	data.FetchAll(src, "", func(items []string, err error) {
		if err != nil {
			bg.fetch.Fail(err)
			return
		}
		bg.fetch.Succeed()
		// Guard against a stale callback landing after a detach or rebind:
		// only the currently bound source may rewrite the rail.
		if bg.source != src {
			return
		}
		bg.setButtonsFromSource(items)
	})
}

// setButtonsFromSource replaces every destination entry with one button per
// item, keeping spacers and action entries at their indices. The active
// destination follows its label; when the label is gone the rail keeps its
// AllowNone rest state (or re-selects the first destination for 1-hot rails).
// A MultiToggle rail keeps each button's checked state by label instead.
func (bg *ButtonGroup) setButtonsFromSource(items []string) {
	activeLabel := ""
	checkedLabels := map[string]bool{}
	if bg.MultiToggle {
		for i, btn := range bg.buttons {
			if btn == nil || bg.kindAt(i) != kindButton || !btn.Checked() {
				continue
			}
			checkedLabels[btn.Text] = true
		}
	} else if bg.active >= 0 && bg.active < len(bg.buttons) {
		if btn := bg.buttons[bg.active]; btn != nil && bg.kindAt(bg.active) == kindButton {
			activeLabel = btn.Text
		}
	}
	// Drop existing destinations first, clearing their variant pins so the
	// override map can never name a detached button.
	keptButtons := bg.buttons[:0]
	keptKinds := bg.entryKind[:0]
	for i, btn := range bg.buttons {
		if bg.kindAt(i) == kindButton {
			if btn != nil {
				btn.SetParent(nil)
				delete(bg.variantOverride, btn)
			}
			continue
		}
		keptButtons = append(keptButtons, btn)
		keptKinds = append(keptKinds, bg.kindAt(i))
	}
	// Truncate to the kept length without aliasing surprises, then append the
	// fresh destinations in source order.
	for i := len(keptButtons); i < len(bg.buttons); i++ {
		bg.buttons[i] = nil
	}
	bg.buttons = keptButtons
	for i := len(keptKinds); i < len(bg.entryKind); i++ {
		bg.entryKind[i] = kindSpacer
	}
	bg.entryKind = keptKinds
	bg.active = -1
	for i, label := range items {
		btn := NewButton(bg.ID()+"-opt-"+strconv.Itoa(i), label)
		btn.Checkable = !bg.MultiToggle
		btn.SetParent(bg)
		btn.SubscribeClicked(func() { bg.selectButton(bg.IndexOf(btn)) })
		bg.buttons = append(bg.buttons, btn)
		bg.entryKind = append(bg.entryKind, kindButton)
		bg.inheritGroupProps(btn)
		if bg.MultiToggle {
			if checkedLabels[label] {
				btn.SetChecked(true)
			}
			continue
		}
		if label == activeLabel && activeLabel != "" {
			bg.active = len(bg.buttons) - 1
		}
	}
	if activeLabel != "" {
		if bg.active < 0 && !bg.AllowNone && !bg.MultiToggle {
			for i := range bg.buttons {
				if bg.kindAt(i) == kindButton {
					bg.selectButtonSilent(i)
					break
				}
			}
		} else if bg.active >= 0 {
			bg.selectButtonSilent(bg.active)
		}
	}
	bg.clearOverflow()
	bg.rebuildConnectedStyles()
	bg.Repaint()
}

// selectButtonSilent re-asserts the checked state for idx without publishing:
// source rebuilds must not read as author edits.
func (bg *ButtonGroup) selectButtonSilent(idx int) {
	if bg.kindAt(idx) != kindButton {
		return
	}
	bg.active = idx
	for i, btn := range bg.buttons {
		if btn == nil {
			continue
		}
		btn.SetChecked(i == idx)
	}
}
