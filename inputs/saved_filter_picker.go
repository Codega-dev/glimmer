package inputs

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// savedFilterHost is the Tree surface the saved-filter picker drives.
// *Tree satisfies it; the FilterBar only builds the picker while its
// target does, so a bar over any other target looks exactly as today.
//
// **invariant:** the picker never caches filter state — every label and
// every menu rebuilds from the host, driven by
// SubscribeSavedFilterChanged.
type savedFilterHost interface {
	HasSavedFilterStore() bool
	SavedFilters() []SavedFilter
	SavedFilterAudiences() []SavedFilterAudience
	ActiveSavedFilter() (SavedFilter, bool)
	SavedFilterEdited() bool
	SavedFilterError() string
	SavedFilterBusy() bool
	Query() TreeQuery
	SubscribeSavedFilterChanged(func(SavedFilterState)) func()
	ApplySavedFilter(id string) error
	ClearSavedFilter()
	SaveNewFilter(name, audience string, makeDefault bool) error
	EditSavedFilter(id, name, audience string, makeDefault bool) error
	SetDefaultSavedFilter(id string) error
	DeleteSavedFilter(id string) error
	SaveActiveFilterChanges() error
	RevertActiveFilter() error
}

// Compile-time guard: the Tree is a valid picker host.
var _ savedFilterHost = (*Tree)(nil)

// savedFilterPicker is the saved-filter control at the head of a
// FilterBar: a picker button (a bookmark icon while no filter is active,
// the active name with a trailing dropdown arrow otherwise), a dot plus inline Edited/Save/Revert while edited, and
// the menu and popovers those open. Built only while a store is installed
// and the bar is visible, so a Tree without a store lays out exactly as
// it does today.
//
// **invariant:** the button is icon-only (bookmark) with no active
// filter, and otherwise labelled with the active name, suffixed with " •"
// while edited; the edited row shows only while
// edited.
// **invariant:** menu actions that would do nothing or be refused are
// hidden, never disabled: Save changes only while an editable active
// filter is edited, Revert only while edited, Edit and Delete only while
// an editable filter is active, Make my default / Stop using as my default
// only while a filter is active (read-only included). Save as new always
// shows.
// **invariant:** the inline Save shows only while the active filter is
// edited and not read-only; Edited and Revert show whenever it is edited.
type savedFilterPicker struct {
	*core.BaseWidget

	host   savedFilterHost
	unsub  func()
	btn    *Button
	edited *Label
	save   *Button
	revert *Button

	menu    *Menu
	menuKey string

	savePop   *Popover
	savePanel *savedFilterSavePanel

	// The delete confirmation: its Cancel/Delete row, the progress
	// indicator that replaces it while the store has the delete, and the
	// error line a failed delete shows. deleteWaiting is set while the
	// delete is in flight; all of them clear when the popover goes.
	deletePop     *Popover
	deleteBtns    *ButtonGroup
	deleteBusy    *ProgressBar
	deleteErr     *Label
	deleteWaiting bool

	// inlineWaiting is set while an inline Save (or the menu's Save
	// changes) is with a background store; afterAction runs when it
	// settles.
	inlineWaiting bool
}

// newSavedFilterPicker builds the picker over host from Build() (the
// saved_filter_picker.glimmer.go declaration) and wires its behaviour.
// The picker subscribes to the host's saved-filter changes for its
// lifetime; call Close when the bar discards it.
func newSavedFilterPicker(id string, host savedFilterHost) *savedFilterPicker {
	p := &savedFilterPicker{
		BaseWidget: core.NewBaseWidget(id),
		host:       host,
	}
	p.SetSelf(p) // before Build: the parts' parent is the picker, not its BaseWidget
	p.Build()
	p.wire()
	p.sync()
	if host != nil {
		p.unsub = host.SubscribeSavedFilterChanged(func(SavedFilterState) {
			p.sync()
			p.Repaint()
		})
	}
	return p
}

// wire resolves the widget Build() declared — by fixed id — into the
// struct's fields and attaches the behaviour: opening the menu, saving
// and reverting. It runs once from newSavedFilterPicker; labels and
// visibility re-sync through sync().
func (p *savedFilterPicker) wire() {
	p.btn = core.FindByID(p, p.ID()+"-btn").(*Button)
	p.edited = core.FindByID(p, p.ID()+"-edited").(*Label)
	p.save = core.FindByID(p, p.ID()+"-save").(*Button)
	p.revert = core.FindByID(p, p.ID()+"-revert").(*Button)
	p.edited.SetTextColor(theme.Active().Tokens.OnSurfaceVariant)
	styleBarIconButton(p.btn)
	p.btn.SubscribeClicked(func() { p.openMenu() })
	p.btn.SetTooltip("Saved filters")
	p.save.SubscribeClicked(func() { p.saveChanges() })
	p.revert.SubscribeClicked(func() { _ = p.host.RevertActiveFilter() })
}

// Close unsubscribes the picker and dismisses any open menu or popover.
func (p *savedFilterPicker) Close() {
	if p.unsub != nil {
		p.unsub()
		p.unsub = nil
	}
	p.closeMenu()
	p.closeSave()
	p.closeDelete()
}

// sync re-derives the button label and the edited row from the host's
// snapshot. An open menu rebuilds when its items changed (a store error
// or an external list change while it stands open); an open save panel
// keeps its draft and only refreshes its error line — or, while it waits
// for the store, settles once the host is no longer busy.
func (p *savedFilterPicker) sync() {
	if p.host == nil {
		return
	}
	active, hasActive := p.host.ActiveSavedFilter()
	edited := p.host.SavedFilterEdited()
	p.syncFace(hasActive, active.Name, edited)
	p.edited.SetVisible(edited)
	p.save.SetVisible(edited && !active.ReadOnly)
	p.revert.SetVisible(edited)
	busy := p.host.SavedFilterBusy()
	if p.savePanel != nil {
		if !p.savePanel.waiting {
			p.savePanel.setStoreError(p.host.SavedFilterError())
		} else if !busy {
			p.settleSave()
		}
	}
	if p.deletePop != nil && p.deleteWaiting && !busy {
		p.settleDelete()
	}
	if p.inlineWaiting && !busy {
		p.inlineWaiting = false
		p.afterAction()
	}
	if p.menu != nil && p.menu.IsOpen() {
		items := p.menuItems()
		if key := menuItemsKey(items, p.host.SavedFilterError()); key != p.menuKey {
			p.menu.Hide()
			p.menu = nil
			p.openMenu()
		}
	}
	p.Repaint()
}

// syncFace puts the picker button in its icon-only face (no active
// filter) or its labelled face (the name, " •" while edited, plus the
// dropdown arrow). The variant switches only when the face changes, so a
// sync with no change does not restyle.
func (p *savedFilterPicker) syncFace(labelled bool, name string, edited bool) {
	if labelled {
		if p.btn.Variant != theme.ButtonText {
			catalog.ApplyVariant(p.btn, "Button", "Text")
			p.btn.SetSize(theme.ButtonSizeSmall)
			p.btn.SetStartIcon(theme.IconBookmark)
		}
		if edited {
			name += " •"
		}
		p.btn.SetText(name)
		p.btn.SetEndIcon(theme.IconExpandMore)
		return
	}
	if p.btn.Variant != theme.ButtonIcon {
		catalog.ApplyVariant(p.btn, "Button", "Icon")
		p.btn.SetSize(theme.ButtonSizeSmall)
		p.btn.SetStartIcon(theme.IconBookmark)
	}
	p.btn.SetText("")
	p.btn.SetEndIcon("")
}

// saveChanges is the inline Save and the menu's Save changes. There is no
// place to show an error beside them, so afterAction runs once the write
// settled: at once for a synchronous store, from sync for a background one.
func (p *savedFilterPicker) saveChanges() {
	_ = p.host.SaveActiveFilterChanges()
	p.waitThenAfterAction()
}

// setDefault is the menu's Make my default (id) and Stop using as my
// default (""). Like saveChanges it has no place for an error beside it.
func (p *savedFilterPicker) setDefault(id string) {
	_ = p.host.SetDefaultSavedFilter(id)
	p.waitThenAfterAction()
}

// waitThenAfterAction runs afterAction once the write a menu or inline
// action started settled: at once for a synchronous store, from sync for
// a background one.
func (p *savedFilterPicker) waitThenAfterAction() {
	if p.host.SavedFilterBusy() {
		p.inlineWaiting = true
		return
	}
	p.afterAction()
}

// afterAction reopens the menu when an inline action left an error, so
// the supporting line shows where the user acted; store errors from an
// already-closed menu surface on the next open.
func (p *savedFilterPicker) afterAction() {
	if p.host.SavedFilterError() != "" {
		p.openMenu()
	}
}

// openMenu builds the menu fresh from the host and drops it beneath the
// picker button: saved filters (checked on the active one), "All rows",
// a divider, then the actions that apply. A store error is the menu's
// error line (Menu.SetErrorText) beneath the rows, not a row.
func (p *savedFilterPicker) openMenu() {
	if p.host == nil || p.btn == nil {
		return
	}
	if p.menu != nil && p.menu.IsOpen() {
		return
	}
	items := p.menuItems()
	p.menuKey = menuItemsKey(items, p.host.SavedFilterError())
	p.menu = NewMenu(p.ID()+"-menu", items)
	p.menu.SetErrorText(p.host.SavedFilterError())
	p.menu.ShowAnchored(p.btn)
}

// closeMenu hides the open menu, if any.
func (p *savedFilterPicker) closeMenu() {
	if p.menu != nil {
		p.menu.Hide()
		p.menu = nil
	}
}

// menuItems lists the menu rows for the current host snapshot: the
// viewer's private filters by name, then one section per audience
// (sections by AudienceLabel, filters by name inside), a divider after
// each section,
// "All rows", a divider, and the actions that apply. The store error is not
// an item: openMenu hands it to the Menu as its error line.
func (p *savedFilterPicker) menuItems() []menus.MenuItem {
	active, hasActive := p.host.ActiveSavedFilter()
	edited := p.host.SavedFilterEdited()
	var items []menus.MenuItem
	for _, section := range sectionSavedFilters(p.host.SavedFilters()) {
		for _, f := range section {
			f := f
			isActive := hasActive && f.ID == active.ID
			it := menus.MenuItem{Label: f.Name, Detail: savedFilterDetail(f, isActive && edited)}
			if isActive {
				it.IconName = theme.IconCheck
			}
			it.OnClick = func() { p.applyFilter(f.ID) }
			items = append(items, it)
		}
		items = append(items, menus.MenuItem{}) // divider
	}
	allRows := menus.MenuItem{Label: "All rows (no filter)"}
	allRows.OnClick = func() { p.host.ClearSavedFilter() }
	items = append(items, allRows)
	items = append(items, menus.MenuItem{}) // divider
	editable := hasActive && !active.ReadOnly
	if edited && editable {
		items = append(items, menus.MenuItem{
			Label:   "Save changes",
			OnClick: func() { p.saveChanges() },
		})
	}
	items = append(items, menus.MenuItem{
		Label:   "Save as new…",
		OnClick: func() { p.openSave(saveModeNew, SavedFilter{}) },
	})
	if editable {
		items = append(items, menus.MenuItem{
			Label:   "Edit…",
			OnClick: func() { p.openSave(saveModeEdit, active) },
		})
	}
	if hasActive {
		id := active.ID
		if active.Default {
			items = append(items, menus.MenuItem{
				Label:   "Stop using as my default",
				OnClick: func() { p.setDefault("") },
			})
		} else {
			items = append(items, menus.MenuItem{
				Label:   "Make my default",
				OnClick: func() { p.setDefault(id) },
			})
		}
	}
	if edited {
		items = append(items, menus.MenuItem{
			Label:   "Revert changes",
			OnClick: func() { _ = p.host.RevertActiveFilter() },
		})
	}
	if editable {
		name := active.Name
		id := active.ID
		items = append(items, menus.MenuItem{
			Label:   fmt.Sprintf("Delete %q", name),
			OnClick: func() { p.openDelete(id, name) },
		})
	}
	return items
}

// sectionSavedFilters splits a listing into the menu's sections: the
// private filters (Audience == "") by name first, then one per audience,
// ordered by AudienceLabel (then id), filters by name inside. Empty
// sections are dropped, so a listing with no filters has no section.
func sectionSavedFilters(in []SavedFilter) [][]SavedFilter {
	var private []SavedFilter
	shared := map[string][]SavedFilter{}
	labels := map[string]string{}
	var ids []string
	for _, f := range in {
		if f.Audience == "" {
			private = append(private, f)
			continue
		}
		if _, ok := shared[f.Audience]; !ok {
			ids = append(ids, f.Audience)
			labels[f.Audience] = f.AudienceLabel
		}
		shared[f.Audience] = append(shared[f.Audience], f)
	}
	sort.SliceStable(ids, func(i, j int) bool {
		li, lj := strings.ToLower(labels[ids[i]]), strings.ToLower(labels[ids[j]])
		if li != lj {
			return li < lj
		}
		return ids[i] < ids[j]
	})
	var out [][]SavedFilter
	if len(private) > 0 {
		out = append(out, sortedSavedFilters(private))
	}
	for _, id := range ids {
		out = append(out, sortedSavedFilters(shared[id]))
	}
	return out
}

// savedFilterDetail is a menu row's second line: whichever of the
// audience label, the author (another person's), "default" and "edited"
// apply, joined with " · " in that order. A private, non-default,
// unedited filter of the viewer's has none.
func savedFilterDetail(f SavedFilter, edited bool) string {
	var parts []string
	if f.Audience != "" && f.AudienceLabel != "" {
		parts = append(parts, f.AudienceLabel)
	}
	if f.Author != "" {
		parts = append(parts, f.Author)
	}
	if f.Default {
		parts = append(parts, "default")
	}
	if edited {
		parts = append(parts, "edited")
	}
	return strings.Join(parts, " · ")
}

// menuItemsKey canonically encodes the menu rows plus the error line, so
// sync can tell whether an open menu went stale.
func menuItemsKey(items []menus.MenuItem, errText string) string {
	var b strings.Builder
	for _, it := range items {
		fmt.Fprintf(&b, "%s\x00%s\x00%s\x00%v;", it.Label, it.IconName, it.Detail, it.Disabled)
	}
	b.WriteString("|" + errText)
	return b.String()
}

// applyFilter applies id and reopens the menu when it errored, so the
// supporting error line shows where the user acted.
func (p *savedFilterPicker) applyFilter(id string) {
	if err := p.host.ApplySavedFilter(id); err != nil {
		p.openMenu()
	}
}

// saveMode selects whether the save popover creates or edits.
type saveMode int

const (
	// saveModeNew stores the live query under a new name, "Only me" first.
	saveModeNew saveMode = iota
	// saveModeEdit renames and re-shares the filter it names, keeping its
	// query.
	saveModeEdit
)

// openSave anchors the save popover to the picker button: the name field
// (required, unique), the "Visible to" choice when the listing offers
// audiences, the "Make my default" checkbox, the "Saves:" query summary,
// and Cancel/Save. New mode starts blank on "Only me"; edit mode is titled
// "Edit filter" and preseeds f's name, audience and default flag.
func (p *savedFilterPicker) openSave(mode saveMode, f SavedFilter) {
	if p.host == nil || p.btn == nil {
		return
	}
	p.closeSave()
	seed := savedSaveSeed{title: "Save filter"}
	if mode == saveModeEdit {
		seed = savedSaveSeed{title: "Edit filter", name: f.Name, audience: f.Audience, def: f.Default}
	}
	id := f.ID
	panel := newSavedFilterSavePanel(p.ID()+"-savepanel", p.host.Query(), seed, p.host.SavedFilterAudiences())
	p.savePanel = panel
	pop := NewPopover(p.ID()+"-savepop", p.btn, panel)
	pop.Fixed = true
	pop.MinWidth = savedFilterPanelMinWidth()
	pop.SetOnDismiss(func() {
		p.savePop = nil
		p.savePanel = nil
		core.FireUnmount(pop)
	})
	p.savePop = pop
	panel.onCancel = func() { p.closeSave() }
	panel.onSave = func(name, audience string, makeDefault bool) {
		var err error
		if mode == saveModeEdit {
			err = p.host.EditSavedFilter(id, name, audience, makeDefault)
		} else {
			err = p.host.SaveNewFilter(name, audience, makeDefault)
		}
		if err != nil {
			panel.setValidationError(err.Error())
			return
		}
		if p.host.SavedFilterBusy() {
			// A background store answers later: wait with the buttons
			// swapped for the progress indicator; sync settles it.
			panel.setWaiting(true)
			return
		}
		p.settleSave()
	}
	pop.Show()
}

// settleSave resolves the save popover once its write settled: a store
// error shows as the name field's supporting line with Save and Cancel
// back for a retry; success closes the popover.
func (p *savedFilterPicker) settleSave() {
	panel := p.savePanel
	if panel == nil {
		return
	}
	panel.setWaiting(false)
	if errText := p.host.SavedFilterError(); errText != "" {
		panel.setStoreError(errText)
		return
	}
	p.closeSave()
}

// closeSave dismisses the save popover, if any.
func (p *savedFilterPicker) closeSave() {
	if p.savePop != nil {
		p.savePop.Dismiss()
		p.savePop = nil
	}
	p.savePanel = nil
}

// OpenSaveNew opens the save popover for a new filter. It is the
// exported equivalent of openSave, exposed for testing and the
// widget-shots tooling.
func (p *savedFilterPicker) OpenSaveNew() { p.openSave(saveModeNew, SavedFilter{}) }

// OpenMenu opens the picker's menu. It is the exported equivalent of
// openMenu, exposed for testing and the widget-shots tooling.
func (p *savedFilterPicker) OpenMenu() { p.openMenu() }

// openDelete anchors the delete confirmation to the picker button. While
// a background store has the delete, the Cancel/Delete row is hidden and
// the progress indicator shows; success closes the confirmation, failure
// shows the store error in it and brings the row back.
func (p *savedFilterPicker) openDelete(id, name string) {
	if p.btn == nil {
		return
	}
	p.closeDelete()
	body := core.NewBaseWidget(p.ID() + "-deletebody")
	tok := theme.Active().Tokens
	body.SetLayout(layout.NewVerticalLayout(tok.Space(theme.GapUnitDefault)))
	pad := tok.Space(theme.InsetUnitSm)
	body.SetStyle(&render.Style{Padding: render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad}})
	body.AddChild(NewLabel(p.ID()+"-deletetitle", fmt.Sprintf("Delete %q?", name)))
	body.AddChild(NewSeparator(p.ID() + "-deletediv"))
	errLine := NewLabel(p.ID()+"-deleteerr", "")
	errLine.SetTextColor(tok.Error)
	errLine.SetVisible(false)
	body.AddChild(errLine)
	grp := NewDialogActionsGroup(p.ID()+"-deletebtns", "Cancel", "Delete", func() { p.closeDelete() }, func() {
		if err := p.host.DeleteSavedFilter(id); err != nil {
			p.showDeleteError(err.Error())
			return
		}
		if p.host.SavedFilterBusy() {
			p.setDeleteWaiting(true)
			return
		}
		p.settleDelete()
	})
	grp.SetSize(theme.ButtonSizeSmall)
	grp.SetStretch(1, 0)
	body.AddChild(grp)
	busy := newSavedFilterBusy(p.ID() + "-deletebusy")
	body.AddChild(busy)
	pop := NewPopover(p.ID()+"-deletepop", p.btn, body)
	pop.Fixed = true
	pop.MinWidth = savedFilterPanelMinWidth()
	pop.SetOnDismiss(func() {
		p.forgetDelete()
		core.FireUnmount(pop)
	})
	p.deletePop = pop
	p.deleteBtns = grp
	p.deleteBusy = busy
	p.deleteErr = errLine
	pop.Show()
}

// setDeleteWaiting swaps the confirmation's Cancel/Delete row for the
// progress indicator while the store has the delete, and back.
func (p *savedFilterPicker) setDeleteWaiting(w bool) {
	p.deleteWaiting = w
	p.deleteBtns.SetVisible(!w)
	p.deleteBusy.SetVisible(w)
	if w {
		p.deleteErr.SetVisible(false)
	}
	p.Repaint()
}

// settleDelete resolves the confirmation once its delete settled: a store
// error shows in the confirmation with the buttons back; success closes it.
func (p *savedFilterPicker) settleDelete() {
	if p.deletePop == nil {
		return
	}
	p.setDeleteWaiting(false)
	if errText := p.host.SavedFilterError(); errText != "" {
		p.showDeleteError(errText)
		return
	}
	p.closeDelete()
}

// showDeleteError puts msg on the confirmation's error line.
func (p *savedFilterPicker) showDeleteError(msg string) {
	if p.deleteErr == nil {
		return
	}
	p.deleteErr.SetText(msg)
	p.deleteErr.SetVisible(true)
	p.Repaint()
}

// closeDelete dismisses the delete confirmation, if any.
func (p *savedFilterPicker) closeDelete() {
	if p.deletePop != nil {
		p.deletePop.Dismiss()
	}
	p.forgetDelete()
}

// forgetDelete drops the confirmation's references; a delete still in
// flight completes in the Tree and the picker updates from its snapshot.
func (p *savedFilterPicker) forgetDelete() {
	p.deletePop = nil
	p.deleteBtns = nil
	p.deleteBusy = nil
	p.deleteErr = nil
	p.deleteWaiting = false
}

// savedFilterSavePanel is the save popover content: the name field, the
// "Visible to" select (only when the listing offers audiences), the
// "Make my default" checkbox, the "Saves:" summary, and Cancel/Save. Validation
// errors show inline on the name field; store errors show as its
// supporting line, refreshed through setStoreError while it stands open.
// While a background store has the write (waiting), Cancel and Save are
// hidden and an indeterminate progress indicator stands in their row.
//
// **invariant:** confirm commits nothing while the name is blank or
// taken — the Tree revalidates anyway, and its error returns here.
// **invariant:** exactly one of {Cancel and Save, the progress indicator}
// is visible; nothing in the row is ever disabled.
// **invariant:** visibleTo is nil exactly when no audience was offered;
// otherwise its option i is "Only me" (i == 0) or audienceIDs[i]'s label.
type savedFilterSavePanel struct {
	*core.BaseWidget

	name        *TextInput
	visibleTo   *ComboBox
	audienceIDs []string
	def         *Checkbox
	saves       *Label
	cancel      *Button
	save        *Button
	busy        *ProgressBar
	waiting     bool

	onCancel func()
	onSave   func(name, audience string, makeDefault bool)
}

// savedSaveSeed is what the save popover opens with: its title, and the
// name, audience and default flag an edit preseeds.
type savedSaveSeed struct {
	title    string
	name     string
	audience string
	def      bool
}

// newSavedFilterSavePanel builds the save content for query from seed.
// auds are the offered audiences; with none, no "Visible to" is built.
func newSavedFilterSavePanel(id string, q TreeQuery, seed savedSaveSeed, auds []SavedFilterAudience) *savedFilterSavePanel {
	tok := theme.Active().Tokens
	p := &savedFilterSavePanel{BaseWidget: core.NewBaseWidget(id)}
	p.SetLayout(layout.NewVerticalLayout(tok.Space(theme.GapUnitDefault)))
	pad := tok.Space(theme.InsetUnitSm)
	p.SetStyle(&render.Style{Padding: render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad}})

	p.AddChild(NewLabel(id+"-title", seed.title))
	p.name = NewTextInput(id + "-name")
	p.name.SetLabel("Name")
	p.name.SetText(seed.name)
	p.AddChild(p.name)
	if len(auds) > 0 {
		labels := []string{"Only me"}
		p.audienceIDs = []string{""}
		sel := 0
		for _, a := range auds {
			if a.ID == seed.audience {
				sel = len(labels)
			}
			labels = append(labels, a.Label)
			p.audienceIDs = append(p.audienceIDs, a.ID)
		}
		p.visibleTo = NewComboBox(id+"-visible", nil)
		// Offer order is the host's; "Only me" stays first.
		p.visibleTo.SortOptions = false
		p.visibleTo.SetOptions(labels)
		p.visibleTo.SetLabel("Visible to")
		p.visibleTo.Selected = sel
		p.AddChild(p.visibleTo)
	}
	p.def = NewCheckbox(id+"-def", []string{"Make my default"})
	p.def.SetChecked(seed.def)
	p.AddChild(p.def)
	p.saves = NewLabel(id+"-saves", summarizeSavedQuery(q))
	p.saves.SetTextColor(tok.OnSurfaceVariant)
	p.AddChild(p.saves)
	p.AddChild(NewSeparator(id + "-div"))
	row := core.NewBaseWidget(id + "-btns")
	row.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitDefault)))
	spacer := core.NewBaseWidget(id + "-spacer")
	spacer.SetStretch(1, 0)
	row.AddChild(spacer)
	p.cancel = NewButton(id+"-cancel", "Cancel")
	p.cancel.SetSize(theme.ButtonSizeSmall)
	p.cancel.SetVariant(theme.ButtonText)
	row.AddChild(p.cancel)
	p.save = NewButton(id+"-save", "Save")
	p.save.SetSize(theme.ButtonSizeSmall)
	p.save.SetVariant(theme.ButtonFilled)
	row.AddChild(p.save)
	p.busy = newSavedFilterBusy(id + "-busy")
	row.AddChild(p.busy)
	p.SetStretch(1, 0)
	row.SetStretch(1, 0)
	p.AddChild(row)
	p.cancel.SubscribeClicked(func() {
		if p.onCancel != nil {
			p.onCancel()
		}
	})
	p.save.SubscribeClicked(func() {
		p.commit()
	})
	p.name.SubscribeChanged(func(string) {
		p.name.SetError(false)
	})
	return p
}

// commit validates the name and hands it to onSave.
func (p *savedFilterSavePanel) commit() {
	name := strings.TrimSpace(p.name.Text())
	if name == "" {
		p.setValidationError("Name is required.")
		return
	}
	if p.onSave != nil {
		def := false
		if p.def.Selected != nil && p.def.Selected[0] {
			def = true
		}
		p.onSave(name, p.audience(), def)
	}
}

// audience is the chosen "Visible to" id: "" for "Only me", and always
// "" when no audience was offered.
func (p *savedFilterSavePanel) audience() string {
	if p.visibleTo == nil {
		return ""
	}
	if i := p.visibleTo.Selected; i > 0 && i < len(p.audienceIDs) {
		return p.audienceIDs[i]
	}
	return ""
}

// setWaiting swaps Cancel and Save for the progress indicator while the
// store has the write, and back once it settled. The name keeps its text.
func (p *savedFilterSavePanel) setWaiting(w bool) {
	p.waiting = w
	p.cancel.SetVisible(!w)
	p.save.SetVisible(!w)
	p.busy.SetVisible(w)
	p.Repaint()
}

// newSavedFilterBusy builds the hidden indeterminate indicator the save
// and delete popovers show in their button row while the store works.
func newSavedFilterBusy(id string) *ProgressBar {
	b := NewCircularProgress(id)
	b.Indeterminate = true
	b.SetVisible(false)
	return b
}

// setValidationError shows a name problem inline on the field.
func (p *savedFilterSavePanel) setValidationError(msg string) {
	p.name.SetErrorText(msg)
	p.name.SetError(true)
}

// setStoreError shows a store failure as the field's supporting line —
// or clears it when the store recovered.
func (p *savedFilterSavePanel) setStoreError(msg string) {
	if msg == "" {
		if p.name.Text() != "" {
			p.name.SetError(false)
		}
		return
	}
	p.name.SetErrorText(msg)
	p.name.SetError(true)
}

// summarizeSavedQuery renders the "Saves:" line in words: the number of
// filters and the sort column and direction.
func summarizeSavedQuery(q TreeQuery) string {
	n := 0
	if !nodeEmpty(q.Where) {
		n = 1
		if q.Where.Op == predicate.OpAnd || q.Where.Op == predicate.OpOr {
			n = len(q.Where.Args)
		}
	}
	filters := "no filters"
	if n == 1 {
		filters = "1 filter"
	} else if n > 1 {
		filters = fmt.Sprintf("%d filters", n)
	}
	sort := "no sort"
	if q.Sort.Dir == SortAsc || q.Sort.Dir == SortDesc {
		arrow := "↑"
		if q.Sort.Dir == SortDesc {
			arrow = "↓"
		}
		field := strings.TrimSpace(q.Sort.Field)
		if field == "" {
			field = "sort"
		}
		sort = fmt.Sprintf("sort %s %s", field, arrow)
	}
	return fmt.Sprintf("Saves: %s, %s", filters, sort)
}

// savedFilterPanelMinWidth floors the save/delete popovers so the name
// field and the button row never crush below a legible width.
const savedFilterPanelMinWidthMult = 60

func savedFilterPanelMinWidth() int { return theme.Active().Tokens.Space(savedFilterPanelMinWidthMult) }
