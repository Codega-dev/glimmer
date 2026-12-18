package inputs

import (
	"reflect"
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// openLanes opens Board settings on the Lanes tab and answers the lane
// editor showing there, nil when it is not shown.
func openLanes(kb *Kanban) *kanbanLaneEditor {
	kb.OpenSettingsTab(kanbanSettingsLanes)
	if kb.settings == nil {
		return nil
	}
	return kb.settings.lanes
}

// openCards opens Board settings on the Cards tab and answers the card
// settings showing there, nil when it is not shown.
func openCards(kb *Kanban) *kanbanCardSettings {
	kb.OpenSettingsTab(kanbanSettingsCards)
	if kb.settings == nil {
		return nil
	}
	return kb.settings.cards
}

// settingsBoard has both vocabularies: values for the Lanes tab and card
// fields for the Cards tab.
func settingsBoard() *Kanban {
	kb := lookBoard()
	kb.SetValues([]KanbanValue{{Key: "todo", Label: "To Do"}, {Key: "done", Label: "Done"}})
	return kb
}

// tickOption presses option i of l the way a click does: toggle it and
// publish the new selection.
func tickOption(l *SelectableList, i int) {
	if l.applyClick(i) {
		l.changed.Publish(l.SelectedIndexes())
	}
}

func TestKanbanSettingsBothTabs(t *testing.T) {
	kb := settingsBoard()
	if !kb.SettingsAvailable() || !kb.settingsBtn.IsVisible() {
		t.Fatal("gear hidden with both vocabularies")
	}
	kb.OpenSettings()
	st := kb.settings
	if st == nil || kb.settingsPop == nil {
		t.Fatal("OpenSettings did not open Board settings")
	}
	if st.ID() != "kb.settings" || kb.settingsPop.ID() != "kb.settings.pop" {
		t.Fatalf("ids = %s / %s, want kb.settings / kb.settings.pop", st.ID(), kb.settingsPop.ID())
	}
	if title, ok := core.FindByID(st, "kb.settings.title").(*Label); !ok || title.Text != "Board settings" {
		t.Fatal(`no "Board settings" title`)
	}
	if done, ok := core.FindByID(st, "kb.settings.done").(*Button); !ok || done.Text != "Done" {
		t.Fatal("no Done button")
	}
	if !reflect.DeepEqual(st.shown, []string{"Lanes", "Cards"}) {
		t.Fatalf("tabs = %v, want [Lanes Cards]", st.shown)
	}
	if !st.tabs.IsVisible() || st.single.IsVisible() || st.tabs.RailLen() != 2 {
		t.Fatalf("tab strip visible %v with %d tabs, single slot visible %v; want the strip with two",
			st.tabs.IsVisible(), st.tabs.RailLen(), st.single.IsVisible())
	}
	if st.lanes == nil || st.cards == nil {
		t.Fatal("a tab has no content")
	}
	// OpenSettings opens on the first tab; OpenSettingsTab switches.
	if st.ActiveTab() != "Lanes" {
		t.Fatalf("opened on %q, want Lanes", st.ActiveTab())
	}
	kb.OpenSettingsTab("Cards")
	if kb.settings != st || st.ActiveTab() != "Cards" {
		t.Fatalf("OpenSettingsTab(Cards) shows %q", st.ActiveTab())
	}
	if pages := st.tabs.Stack().Pages(); len(pages) != 2 || pages[0] != core.Widget(st.lanes) || pages[1] != core.Widget(st.cards) {
		t.Fatalf("tab pages = %v, want the lane editor then the card settings", pages)
	}
	// The Lanes tab keeps the help line and the row, and no title or footer
	// of its own.
	if core.FindByID(st.lanes, st.lanes.part("help")) == nil || st.lanes.row == nil {
		t.Fatal("the Lanes tab lost its help line or row")
	}
	if core.FindByID(st.lanes, st.lanes.part("title")) != nil || core.FindByID(st.lanes, st.lanes.part("done")) != nil {
		t.Fatal("the Lanes tab still has its own title or Done")
	}
	// The Cards tab: Fields, Colour by, Density, each a Subtitle caption
	// over its control.
	c := st.cards
	for part, want := range map[string]string{"fieldslabel": "Fields", "colorlabel": "Colour by", "densitylabel": "Density"} {
		if l, ok := core.FindByID(c, c.part(part)).(*Label); !ok || l.Text != want {
			t.Fatalf("Cards tab caption %s = %v, want %q", part, l, want)
		}
	}
	if !reflect.DeepEqual(c.fields.Options, []string{"Changed", "Parent", "Created", "Steps"}) {
		t.Fatalf("Fields options = %v, want the vocabulary's labels in order", c.fields.Options)
	}
	if got := c.colorBy.Options(); !reflect.DeepEqual(got, []string{"None", "Changed", "Parent", "Created", "Steps"}) {
		t.Fatalf("Colour by options = %v, want None then the fields", got)
	}
	if c.colorBy.Multiple || c.colorBy.SortOptions {
		t.Fatal("Colour by is not a single select in the given order")
	}
	if c.density.Len() != 2 || c.density.Button(0).Text != "Comfortable" || c.density.Button(1).Text != "Compact" {
		t.Fatal("Density is not Comfortable | Compact")
	}
	// Esc closes it, as Done and a click outside do.
	ev := &core.KeyEvent{Key: core.KeyEscape}
	st.OnKeyDown(ev)
	if kb.settingsPop != nil || !ev.Handled {
		t.Fatal("Esc did not close Board settings")
	}
}

func TestKanbanSettingsOneTabHidesStrip(t *testing.T) {
	// Values only: the Lanes tab alone.
	kb := editorBoard()
	kb.OpenSettings()
	st := kb.settings
	if !reflect.DeepEqual(st.shown, []string{"Lanes"}) || st.cards != nil || st.lanes == nil {
		t.Fatalf("values only: tabs %v", st.shown)
	}
	if st.tabs.IsVisible() || !st.single.IsVisible() || st.tabs.RailLen() != 0 {
		t.Fatal("values only: the strip shows")
	}
	if kids := st.single.Children(); len(kids) != 1 || kids[0] != core.Widget(st.lanes) {
		t.Fatalf("single slot = %v, want the lane editor alone", kids)
	}
	// OpenSettingsTab on a tab that is not offered keeps the one there is.
	kb.OpenSettingsTab("Cards")
	if st.ActiveTab() != "Lanes" {
		t.Fatalf("active tab = %q", st.ActiveTab())
	}
	kb.CloseSettings()

	// Card fields only: the Cards tab alone.
	kb = lookBoard()
	if !kb.SettingsAvailable() || !kb.settingsBtn.IsVisible() {
		t.Fatal("gear hidden with card fields declared")
	}
	c := openCards(kb)
	st = kb.settings
	if c == nil || st.lanes != nil || st.tabs.IsVisible() || !st.single.IsVisible() {
		t.Fatal("fields only: not the Cards tab alone")
	}
	if kids := st.single.Children(); len(kids) != 1 || kids[0] != core.Widget(c) {
		t.Fatalf("single slot = %v, want the card settings alone", kids)
	}

	// Declaring the other vocabulary while open brings the strip back, on
	// the tab that was showing.
	kb.SetValues([]KanbanValue{{Key: "todo", Label: "To Do"}})
	if !reflect.DeepEqual(st.shown, []string{"Lanes", "Cards"}) || !st.tabs.IsVisible() || st.single.IsVisible() || len(st.single.Children()) != 0 {
		t.Fatalf("after SetValues tabs %v, strip %v", st.shown, st.tabs.IsVisible())
	}
	if st.ActiveTab() != "Cards" {
		t.Fatalf("re-arranged onto %q, want Cards kept", st.ActiveTab())
	}
}

func TestKanbanSettingsGearHiddenWithNeither(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns(hostLanes())
	if kb.SettingsAvailable() || kb.settingsBtn.IsVisible() {
		t.Fatal("gear shown with nothing to edit")
	}
	kb.OpenSettings()
	if kb.settingsPop != nil {
		t.Fatal("Board settings opened with nothing to edit")
	}
	kb.SetCardFields(fieldVocabulary())
	if !kb.settingsBtn.IsVisible() {
		t.Fatal("gear hidden after card fields were declared")
	}
	kb.OpenSettings()
	if kb.settingsPop == nil {
		t.Fatal("Board settings did not open")
	}
	kb.SetCardFields(nil)
	if kb.settingsBtn.IsVisible() || kb.settingsPop != nil {
		t.Fatal("emptying the only vocabulary left the gear or Board settings showing")
	}
}

func TestKanbanCardSettingsFieldsEdit(t *testing.T) {
	store := newCountingLayoutStore()
	kb := settingsBoard()
	kb.SetLayoutStore(store)
	var pubs []KanbanLayout
	kb.SubscribeLayoutChanged(func(l KanbanLayout) { pubs = append(pubs, l) })
	c := openCards(kb)
	a := kb.tileByKey["a"]
	// Shown by default: changed, parent, steps.
	if want := map[int]bool{0: true, 1: true, 3: true}; !reflect.DeepEqual(c.fields.Selected, want) {
		t.Fatalf("Fields checked = %v, want %v", c.fields.Selected, want)
	}
	tickOption(c.fields.SelectableList, 2) // Created
	if len(store.saves) != 1 || len(pubs) != 1 {
		t.Fatalf("ticking a field: saves %d, publishes %d, want one each", len(store.saves), len(pubs))
	}
	if got := kb.ShownCardFields(); !reflect.DeepEqual(got, []string{"changed", "parent", "created", "steps"}) {
		t.Fatalf("shown after ticking Created = %v", got)
	}
	if kb.tileByKey["a"] != a {
		t.Fatal("ticking a field rebuilt the tile")
	}
	if cap := tileCaption(kb, "a"); cap == nil || cap.Text != "12m · Ticket board" {
		// Card a has no created value; card fields only show what a card has.
		t.Fatalf("caption = %v", cap)
	}
	tickOption(c.fields.SelectableList, 0) // untick Changed
	if len(store.saves) != 2 {
		t.Fatalf("unticking: %d saves, want 2", len(store.saves))
	}
	if cap := tileCaption(kb, "a"); cap == nil || cap.Text != "Ticket board" {
		t.Fatalf("caption after unticking Changed = %v", cap)
	}
}

func TestKanbanCardSettingsColorByAndDensityEdit(t *testing.T) {
	store := newCountingLayoutStore()
	kb := settingsBoard()
	kb.SetLayoutStore(store)
	var pubs []KanbanLayout
	kb.SubscribeLayoutChanged(func(l KanbanLayout) { pubs = append(pubs, l) })
	c := openCards(kb)
	if c.colorBy.Value() != "" || c.colorBy.Selected != 0 {
		t.Fatalf("Colour by opens on %q (%d), want None", c.colorBy.Value(), c.colorBy.Selected)
	}
	if c.density.Active() != 0 {
		t.Fatal("Density does not open on Comfortable")
	}

	c.colorBy.commitIndex(2) // Parent
	if len(store.saves) != 1 || len(pubs) != 1 || store.saves[0].Card.ColorBy != "parent" {
		t.Fatalf("choosing Parent: saves %v, publishes %d", store.saves, len(pubs))
	}
	if tileStripe(t, kb, "a") == nil {
		t.Fatal("choosing Parent shows no stripe")
	}
	c.colorBy.commitIndex(0) // None
	if len(store.saves) != 2 || kb.currentLayout().Card.ColorBy != "" || tileStripe(t, kb, "a") != nil {
		t.Fatal("choosing None did not clear the stripe with one save")
	}

	c.density.Select(kanbanDensityCompact)
	if len(store.saves) != 3 || len(pubs) != 3 || !store.saves[2].Card.Compact {
		t.Fatalf("choosing Compact: saves %d, publishes %d", len(store.saves), len(pubs))
	}
	if tileCaption(kb, "a") != nil {
		t.Fatal("Compact still shows the caption")
	}
	c.density.Select(0)
	if len(store.saves) != 4 || kb.cardCompact || tileCaption(kb, "a") == nil {
		t.Fatal("choosing Comfortable did not restore the caption with one save")
	}
}

func TestKanbanCardSettingsReflectStoredLayout(t *testing.T) {
	store := newCountingLayoutStore()
	store.mem.Save(KanbanLayout{
		Lanes: []KanbanColumn{{Key: "todo", Title: "To Do"}},
		Card:  KanbanCardLayout{Fields: []string{"created", "parent"}, ColorBy: "parent", Compact: true},
	}, func(error) {})
	kb := settingsBoard()
	var pubs []KanbanLayout
	kb.SetLayoutStore(store)
	kb.SubscribeLayoutChanged(func(l KanbanLayout) { pubs = append(pubs, l) })

	c := openCards(kb)
	if want := map[int]bool{1: true, 2: true}; !reflect.DeepEqual(c.fields.Selected, want) {
		t.Fatalf("Fields checked = %v, want parent and created %v", c.fields.Selected, want)
	}
	if tileCaption(kb, "a") == nil {
		t.Fatal("a stored field choice does not show at Compact")
	}
	if c.colorBy.Value() != "parent" {
		t.Fatalf("Colour by = %q, want parent", c.colorBy.Value())
	}
	if c.density.Active() != kanbanDensityCompact {
		t.Fatal("Density does not show Compact")
	}
	// Opening, and switching tabs, fired no edit and saved nothing.
	kb.OpenSettingsTab("Lanes")
	kb.OpenSettingsTab("Cards")
	if len(store.saves) != 0 || len(pubs) != 0 {
		t.Fatalf("opening Board settings saved %d and published %d", len(store.saves), len(pubs))
	}
	// A change underneath (not through the controls) shows in them, again
	// without an edit of their own.
	kb.SetCardCompact(false)
	kb.SetCardColorBy("ghost")
	kb.SetShownCardFields([]string{"steps"})
	if len(store.saves) != 3 {
		t.Fatalf("three setter calls saved %d times", len(store.saves))
	}
	if c.density.Active() != 0 || c.colorBy.Value() != "" || !reflect.DeepEqual(c.fields.Selected, map[int]bool{3: true}) {
		t.Fatalf("controls after the change: density %d, colour by %q, fields %v",
			c.density.Active(), c.colorBy.Value(), c.fields.Selected)
	}
	// A vocabulary change re-lists the options in place.
	kb.SetCardFields(append(fieldVocabulary(), KanbanCardField{Key: "kind", Label: "Kind"}))
	if kb.settings.cards != c || !slices.Contains(c.fields.Options, "Kind") || !slices.Contains(c.colorBy.Options(), "Kind") {
		t.Fatal("a new field did not reach the Cards controls in place")
	}
	if len(store.saves) != 3 {
		t.Fatal("re-listing the options saved")
	}
}

func TestKanbanSettingsOpeningSavesNothing(t *testing.T) {
	store := newCountingLayoutStore()
	kb := settingsBoard()
	kb.SetLayoutStore(store)
	var pubs []KanbanLayout
	kb.SubscribeLayoutChanged(func(l KanbanLayout) { pubs = append(pubs, l) })
	kb.OpenSettings()
	kb.OpenSettingsTab("Cards")
	kb.CloseSettings()
	kb.OpenSettingsTab("Cards")
	if len(store.saves) != 0 || len(pubs) != 0 {
		t.Fatalf("opening Board settings saved %d and published %d", len(store.saves), len(pubs))
	}
}

// TestKanbanSettingsSizedToBoard pins the popover's content to the board:
// with both tabs it measures no wider and no taller than the board.
func TestKanbanSettingsSizedToBoard(t *testing.T) {
	kb := settingsBoard()
	kb.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 300})
	kb.OpenSettingsTab("Cards")
	sz := kb.settings.Measure(render.Constraints{})
	if sz.W > 500 || sz.H > 300 {
		t.Fatalf("Board settings measures %v on a 500×300 board", sz)
	}
}

// TestKanbanCardSettingsGroupsShareTopEdge lays the Cards tab out: the three
// groups start on one top edge. Alone, the captions share the title's x;
// in the TabView, they sit Space(2) inside its content surface, plus the
// groups' own Space(1).
func TestKanbanCardSettingsGroupsShareTopEdge(t *testing.T) {
	tok := theme.Active().Tokens
	for _, both := range []bool{false, true} {
		kb := lookBoard()
		if both {
			kb = settingsBoard()
		}
		layoutBoard(kb, 1200, 700)
		c := openCards(kb)
		st := kb.settings
		sz := st.Measure(render.Constraints{MaxW: 1200, MaxH: 700})
		st.Layout(render.Rect{W: sz.W, H: sz.H})
		var tops []int
		for _, g := range []string{"fieldsgroup", "colorgroup", "densitygroup"} {
			w := core.FindByID(c, c.part(g))
			if w == nil {
				t.Fatalf("no %s", g)
			}
			tops = append(tops, w.Bounds().Y)
		}
		if tops[0] != tops[1] || tops[1] != tops[2] {
			t.Fatalf("both tabs %v: group tops = %v, want one edge", both, tops)
		}
		fields := core.FindByID(c, c.part("fieldslabel")).Bounds().X
		if !both {
			if title := core.FindByID(st, st.part("title")).Bounds().X; title != fields {
				t.Fatalf("Cards alone: Fields caption x %d, title x %d; want one edge", fields, title)
			}
			continue
		}
		if want := st.tabs.Bounds().X + tok.Space(theme.InsetUnitSm) + tok.Space(1); fields != want {
			t.Fatalf("in the TabView: Fields caption x %d, want %d", fields, want)
		}
	}
}
