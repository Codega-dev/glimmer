package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// TabSource feeds destination-tab membership to a TabView. It is a
// data.PagedSource[data.Row] so a strip can observe a shared record —
// workflow states from a server subscription, or an in-memory slice —
// instead of owning its own copy. One tab per row: label from row.Label,
// key from row.Key, icon from row.Icon when set. Tab content pages stay
// manually composed (AddTab's content arg); the source owns membership,
// labels, icons, and keys only, so each page keeps binding its own record
// independently (the two-level binding rule: the source decides how many
// tabs, each tab decides what it shows).
//
// Page is asynchronous: it returns immediately and invokes done later,
// possibly from another goroutine. A source that delivers from background
// goroutines implements data.Poller so TabView.Update can drain its queue
// on the UI goroutine.
//
// **invariant:** for a given tab the source returns the same Key on
// every Page call. Rows with an empty Key are skipped (keys are identity;
// IndexOfTabKey never matches "").
type TabSource interface {
	data.PagedSource[data.Row]
}

// TabKey returns tab idx's key, or "" when idx is out of range or unkeyed.
func (tv *TabView) TabKey(idx int) string {
	if idx < 0 || idx >= len(tv.tabKeys) {
		return ""
	}
	return tv.tabKeys[idx]
}

// setTabKey pins key to the tab at rail idx — the record id a source-bound
// tab carries (see syncTabs) — and mirrors it onto the destination's step,
// so the step rail's keyed API (Steps().SetActiveKey, SyncWorkflowState)
// addresses the same tabs. No-op on an out-of-range idx; an empty key
// clears the slot back to unkeyed.
func (tv *TabView) setTabKey(idx int, key string) {
	if idx < 0 || idx >= len(tv.tabKeys) {
		return
	}
	tv.tabKeys[idx] = key
	if s := tv.group.StackIndex(idx); s >= 0 {
		tv.steps.SetStepKey(s, key)
	}
}

// IndexOfTabKey returns the rail index of the tab carrying key, or -1
// when no tab does. An empty key never matches — unkeyed entries are
// position-addressed only.
func (tv *TabView) IndexOfTabKey(key string) int {
	if key == "" {
		return -1
	}
	for i, k := range tv.tabKeys {
		if i >= tv.group.Len() {
			break
		}
		if k == key {
			return i
		}
	}
	return -1
}

// SetSource binds destination-tab membership to src: one tab per row,
// keyed by row.Key and labelled by row.Label (icon from row.Icon when
// set). Pages load once on bind; Changes() deltas (insert / update /
// remove / reload) re-sync after that. Sync is key-stable: content pages
// travel with their key (matched, never rebuilt), labels and icons update
// in place, destination order converges to source order, and the active
// tab is preserved by button (reselected when it survives).
//
// Spacer and action-tab entries are manual chrome: reconciliation never
// creates, drops, or retargets them (only destination tabs, recognised
// by a stack page, are managed), though converging destinations may shift
// their absolute rail positions. While bound, manual AddTab still works
// but a source that echoes it back will double-add — pick one writer per
// strip. Binding drops pre-existing unkeyed destination tabs (in source
// mode the binding owns membership, mirroring Container.SetSource).
//
// Pass nil to detach: the subscription is dropped and the strip is left
// at its current tabs. Sources that deliver from background goroutines
// must implement data.Poller; TabView.Update drains it each frame.
func (tv *TabView) SetSource(src TabSource) {
	if tv.tabUnsub != nil {
		tv.tabUnsub()
		tv.tabUnsub = nil
	}
	tv.tabSource = src
	if src == nil {
		tv.tabRows = nil
		return
	}
	tv.tabUnsub = src.Changes().Subscribe(tv.onTabSourceChange)
	tv.fetchTabs(src)
}

// fetchTabs reads the source's complete tab set (data.FetchAll) and syncs
// the strip to it. A single Page with limit 0 is not "everything" for every
// source — a server source substitutes its own page size — so the strip
// always walks to exhaustion.
func (tv *TabView) fetchTabs(src TabSource) {
	tv.fetch.Begin()
	data.FetchAll[data.Row](src, "", func(items []data.Row, err error) {
		if err != nil {
			tv.fetch.Fail(err)
			return
		}
		if tv.tabSource != src {
			return
		}
		tv.fetch.Succeed()
		tv.tabRows = append([]data.Row(nil), items...)
		tv.syncTabs(tv.tabRows)
	})
}

// Source returns the bound TabSource, or nil when unbound.
func (tv *TabView) Source() TabSource { return tv.tabSource }

// DataState reports the bound source's load state.
func (tv *TabView) DataState() (data.State, error) { return tv.fetch.Get() }

// Update pumps a bound source's Poller so async fetches and queued change
// broadcasts drain on the UI goroutine, then runs the base update. A
// server-backed strip needs this: without a per-frame pump the SetSource
// callbacks never land and the strip stays empty.
func (tv *TabView) Update() {
	data.PollIfPoller(tv.tabSource)
	if tv.waitingData() {
		tv.dataTick++
	}
	tv.BaseWidget.Update()
}

// isTabDestination reports whether rail idx is a destination tab (owns a
// stack page) as opposed to spacer / action chrome.
func (tv *TabView) isTabDestination(idx int) bool {
	return idx >= 0 && idx < tv.group.Len() && tv.group.StackIndex(idx) >= 0
}

// syncTabs converges destination membership on rows: drops keyed tabs
// whose key is gone (and unkeyed manual destinations — binding owns
// membership), adds missing keys with nil content pages, updates labels
// and icons in place, moves destinations to source order carrying their
// content pages, and reselects the previously active tab when it
// survives. Rails are small, so every change re-syncs wholesale instead
// of windowing.
func (tv *TabView) syncTabs(rows []data.Row) {
	activeBtn := tv.group.Button(tv.group.Active())
	desired := make([]data.Row, 0, len(rows))
	seen := map[data.Key]bool{}
	for _, r := range rows {
		if r.Key == "" || seen[r.Key] {
			continue
		}
		seen[r.Key] = true
		desired = append(desired, r)
	}
	want := map[data.Key]bool{}
	for _, r := range desired {
		want[r.Key] = true
	}
	for i := tv.group.Len() - 1; i >= 0; i-- {
		if !tv.isTabDestination(i) {
			continue
		}
		k := data.Key(tv.TabKey(i))
		if k == "" || !want[k] {
			tv.RemoveTab(i)
		}
	}
	placed := map[int]bool{}
	cursor := 0
	advance := func() {
		// Skip already-fixed destinations and manual extras (spacers /
		// actions stay where they are); the cursor lands on the next
		// unfixed destination.
		for cursor < tv.group.Len() && (placed[cursor] || !tv.isTabDestination(cursor)) {
			cursor++
		}
	}
	for _, r := range desired {
		advance()
		idx := tv.IndexOfTabKey(string(r.Key))
		if idx < 0 {
			tv.AddTab(r.Label, nil)
			idx = tv.group.Len() - 1
			tv.setTabKey(idx, string(r.Key))
		}
		if idx != cursor {
			tv.moveTab(idx, cursor)
		}
		tv.SetTabLabel(cursor, r.Label)
		tv.setTabKey(cursor, string(r.Key))
		if r.Icon != "" {
			tv.SetTabIcon(cursor, r.Icon)
		}
		placed[cursor] = true
		cursor++
	}
	if activeBtn != nil {
		if idx := tv.group.IndexOf(activeBtn); idx >= 0 {
			tv.Select(idx)
		}
	}
	tv.tabRows = append([]data.Row(nil), rows...)
	tv.Repaint()
}

// moveTab relocates the destination entry at rail index from to rail
// index to, carrying its content page, tooltip, badge, close button, key,
// and step (with its per-step state). Spacer / action entries are never
// moved directly; converging destinations may shift their absolute
// positions. No-op unless from is a destination.
func (tv *TabView) moveTab(from, to int) {
	if from == to || !tv.isTabDestination(from) {
		return
	}
	if to < 0 {
		to = 0
	}
	if to >= tv.group.Len() {
		to = tv.group.Len() - 1
	}
	btn := tv.group.Button(from)
	if btn == nil {
		return
	}
	sIdx := tv.group.StackIndex(from)
	var page core.Widget
	if sIdx >= 0 {
		// Move the live page: DetachPage keeps it mounted for InsertPage.
		page = tv.stack.DetachPage(sIdx)
	}
	label := tv.labels[from]
	icon := tv.icons[from]
	key := tv.tabKeys[from]
	tip := tv.tips[from]
	badge := tv.badges[from]
	tabTip := tv.tabTips[from]
	closeBtn := tv.closeButtons[from]
	hidden := false
	if from < len(tv.hidden) {
		hidden = tv.hidden[from]
	}
	actionOn := false
	if from < len(tv.actionOn) {
		actionOn = tv.actionOn[from]
	}
	tv.group.RemoveButton(from)
	spliceOut(&tv.labels, from)
	spliceOut(&tv.icons, from)
	spliceOut(&tv.tabKeys, from)
	spliceOut(&tv.tips, from)
	spliceOut(&tv.badges, from)
	spliceOut(&tv.tabTips, from)
	spliceOut(&tv.closeButtons, from)
	spliceOut(&tv.hidden, from)
	spliceOut(&tv.actionOn, from)
	if from < to {
		to--
	}
	tv.group.insertEntry(to, btn, kindButton)
	// The moved entry's page and step land at its new destination index,
	// which spacer / action entries ahead of it keep below the rail index.
	newS := tv.group.StackIndex(to)
	if page != nil || sIdx >= 0 {
		tv.stack.InsertPage(newS, page)
	}
	tv.steps.moveStep(sIdx, newS)
	spliceIn(&tv.labels, to, label)
	spliceIn(&tv.icons, to, icon)
	spliceIn(&tv.tabKeys, to, key)
	spliceIn(&tv.tips, to, tip)
	spliceIn(&tv.badges, to, badge)
	spliceIn(&tv.tabTips, to, tabTip)
	spliceIn(&tv.closeButtons, to, closeBtn)
	spliceIn(&tv.hidden, to, hidden)
	spliceIn(&tv.actionOn, to, actionOn)
	tv.group.rebuildConnectedStyles()
	tv.group.clearOverflow()
	tv.syncTabTip(to)
	tv.syncStepActive()
	tv.Repaint()
}

func spliceOut[T any](s *[]T, i int) {
	*s = append((*s)[:i], (*s)[i+1:]...)
}

func spliceIn[T any](s *[]T, i int, v T) {
	if i < 0 {
		i = 0
	}
	if i > len(*s) {
		i = len(*s)
	}
	var zero T
	*s = append(*s, zero)
	copy((*s)[i+1:], (*s)[i:])
	(*s)[i] = v
}

// onTabSourceChange routes source deltas through the last-fetched row
// order, then re-syncs. Insert/Update carry their Item; Remove drops the
// key; Reload re-pages from scratch. A nil-Item update only repaints.
func (tv *TabView) onTabSourceChange(ch data.Change[data.Row]) {
	if tv.tabSource == nil {
		return
	}
	switch ch.Kind {
	case data.ChangeInsert:
		if ch.Item == nil {
			return
		}
		idx := ch.Index
		if idx < 0 || idx > len(tv.tabRows) {
			idx = len(tv.tabRows)
		}
		tv.tabRows = append(tv.tabRows, data.Row{})
		copy(tv.tabRows[idx+1:], tv.tabRows[idx:])
		tv.tabRows[idx] = *ch.Item
		tv.syncTabs(tv.tabRows)
	case data.ChangeUpdate:
		if ch.Item == nil {
			tv.Repaint()
			return
		}
		for i, r := range tv.tabRows {
			if r.Key == ch.Key {
				tv.tabRows[i] = *ch.Item
				break
			}
		}
		tv.syncTabs(tv.tabRows)
	case data.ChangeRemove:
		for i, r := range tv.tabRows {
			if r.Key == ch.Key {
				tv.tabRows = append(tv.tabRows[:i], tv.tabRows[i+1:]...)
				break
			}
		}
		tv.syncTabs(tv.tabRows)
	case data.ChangeReload:
		tv.fetchTabs(tv.tabSource)
	}
}
