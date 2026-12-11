package inputs

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// Shared, read-only and per-viewer default saved filters: the model, the
// memory store, the Tree's enforcement, the menu, the inline row and the
// save popover's "Visible to".

// countingSavedStore records every write the Tree hands the memory store,
// so a test can prove a refused call never reached it.
type countingSavedStore struct {
	*MemorySavedFilterStore
	mu    sync.Mutex
	calls []string
}

func newCountingSavedStore() *countingSavedStore {
	return &countingSavedStore{MemorySavedFilterStore: NewMemorySavedFilterStore()}
}

func (s *countingSavedStore) record(c string) {
	s.mu.Lock()
	s.calls = append(s.calls, c)
	s.mu.Unlock()
}

func (s *countingSavedStore) Save(f SavedFilter, done func(SavedFilter, error)) {
	s.record("save " + f.ID)
	s.MemorySavedFilterStore.Save(f, done)
}

func (s *countingSavedStore) SetDefault(id string, done func(error)) {
	s.record("default " + id)
	s.MemorySavedFilterStore.SetDefault(id, done)
}

func (s *countingSavedStore) Delete(id string, done func(error)) {
	s.record("delete " + id)
	s.MemorySavedFilterStore.Delete(id, done)
}

func (s *countingSavedStore) writes() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.calls...)
}

func (s *countingSavedStore) reset() {
	s.mu.Lock()
	s.calls = nil
	s.mu.Unlock()
}

// twoAudiences is the audience list the sharing tests offer.
var twoAudiences = []SavedFilterAudience{{ID: "aud-s", Label: "Sales"}, {ID: "aud-p", Label: "Support"}}

// listing reads the store's listing synchronously.
func listing(t *testing.T, s SavedFilterStore) SavedFilterListing {
	t.Helper()
	var out SavedFilterListing
	var err error
	s.List(func(l SavedFilterListing, e error) { out, err = l, e })
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	return out
}

// byName finds a filter in a listing by name.
func byName(fs []SavedFilter, name string) (SavedFilter, bool) {
	for _, f := range fs {
		if f.Name == name {
			return f, true
		}
	}
	return SavedFilter{}, false
}

func TestMemorySavedFilterStore_ListingRoundTripsSharedFields(t *testing.T) {
	store := NewMemorySavedFilterStore()
	store.SetAudiences(twoAudiences)
	var own SavedFilter
	store.Save(SavedFilter{Name: "Mine", Query: statusQuery("open"), Audience: "aud-s",
		AudienceLabel: "ignored", Author: "ignored", ReadOnly: true}, func(f SavedFilter, err error) {
		if err != nil {
			t.Fatalf("save: %v", err)
		}
		own = f
	})
	if own.AudienceLabel != "Sales" || own.Author != "" || own.ReadOnly {
		t.Errorf("saved = %+v; want label Sales, no author, editable", own)
	}
	seeded := store.Seed(SavedFilter{Name: "Theirs", Query: statusQuery("blocked"), Audience: "aud-p",
		Author: "Alex", ReadOnly: true})
	if seeded.ID == "" {
		t.Fatalf("Seed assigned no id")
	}
	l := listing(t, store)
	if !equalAudiences(l.Audiences, twoAudiences) {
		t.Errorf("audiences = %+v, want %+v", l.Audiences, twoAudiences)
	}
	mine, _ := byName(l.Filters, "Mine")
	if mine.Audience != "aud-s" || mine.AudienceLabel != "Sales" || mine.Author != "" || mine.ReadOnly {
		t.Errorf("listed own = %+v", mine)
	}
	theirs, _ := byName(l.Filters, "Theirs")
	if theirs.Audience != "aud-p" || theirs.AudienceLabel != "Support" || theirs.Author != "Alex" || !theirs.ReadOnly {
		t.Errorf("listed seeded = %+v", theirs)
	}
	if !theirs.Query.Equal(statusQuery("blocked")) {
		t.Errorf("seeded query = %s", EncodeTreeQuery(theirs.Query))
	}
}

func equalAudiences(a, b []SavedFilterAudience) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestMemorySavedFilterStore_SetDefaultKeepsOneAndClears(t *testing.T) {
	store := NewMemorySavedFilterStore()
	var a, b SavedFilter
	store.Save(SavedFilter{Name: "A"}, func(f SavedFilter, _ error) { a = f })
	store.Save(SavedFilter{Name: "B"}, func(f SavedFilter, _ error) { b = f })
	defaults := func() []string {
		var out []string
		for _, f := range listing(t, store).Filters {
			if f.Default {
				out = append(out, f.Name)
			}
		}
		return out
	}
	store.SetDefault(a.ID, func(err error) {
		if err != nil {
			t.Errorf("set default: %v", err)
		}
	})
	store.SetDefault(b.ID, func(error) {})
	if got := defaults(); !equalStrings(got, []string{"B"}) {
		t.Errorf("defaults = %v, want [B]", got)
	}
	store.SetDefault("", func(err error) {
		if err != nil {
			t.Errorf("clear default: %v", err)
		}
	})
	if got := defaults(); len(got) != 0 {
		t.Errorf("defaults after clear = %v, want none", got)
	}
	store.SetDefault("nope", func(err error) {
		if err == nil {
			t.Errorf("unknown id becomes the default")
		}
	})
}

func TestMemorySavedFilterStore_SaveIgnoresDefault(t *testing.T) {
	store := NewMemorySavedFilterStore()
	var a SavedFilter
	store.Save(SavedFilter{Name: "A", Default: true}, func(f SavedFilter, _ error) { a = f })
	if a.Default || listing(t, store).Filters[0].Default {
		t.Errorf("Save with Default set made a default")
	}
	store.SetDefault(a.ID, func(error) {})
	a.Default = false
	a.Name = "A2"
	store.Save(a, func(f SavedFilter, _ error) {
		if !f.Default {
			t.Errorf("Save with Default unset cleared the default")
		}
	})
	if !listing(t, store).Filters[0].Default {
		t.Errorf("listing lost the default after a Save")
	}
}

func TestMemorySavedFilterStore_RefusesUnknownAudienceAndReadOnly(t *testing.T) {
	store := NewMemorySavedFilterStore()
	store.SetAudiences(twoAudiences)
	store.Save(SavedFilter{Name: "X", Audience: "aud-unknown"}, func(_ SavedFilter, err error) {
		if err == nil || !strings.Contains(err.Error(), "audience") {
			t.Errorf("unknown audience: err = %v, want an audience error", err)
		}
	})
	ro := store.Seed(SavedFilter{Name: "Locked", Audience: "aud-s", Author: "Alex", ReadOnly: true})
	ro.Name = "Changed"
	store.Save(ro, func(_ SavedFilter, err error) {
		if err == nil || !strings.Contains(err.Error(), "read-only") {
			t.Errorf("replace read-only: err = %v, want a read-only error", err)
		}
	})
	store.Delete(ro.ID, func(err error) {
		if err == nil {
			t.Errorf("read-only filter deleted")
		}
	})
	if f, ok := byName(listing(t, store).Filters, "Locked"); !ok || !f.ReadOnly {
		t.Errorf("read-only filter changed: %+v, %v", f, ok)
	}
}

// sharedTree installs a counting store offering twoAudiences.
func sharedTree(t *testing.T) (*Tree, *countingSavedStore) {
	t.Helper()
	store := newCountingSavedStore()
	store.SetAudiences(twoAudiences)
	tt := newSavedFilterTree()
	tt.ShowFilter = true
	tt.SetSavedFilters(store)
	return tt, store
}

func TestSavedFilterShare_SaveNewWithAudience(t *testing.T) {
	tt, store := sharedTree(t)
	if got := tt.SavedFilterAudiences(); !equalAudiences(got, twoAudiences) {
		t.Fatalf("audiences = %+v", got)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "aud-s", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	active, ok := tt.ActiveSavedFilter()
	if !ok || active.Audience != "aud-s" || active.AudienceLabel != "Sales" {
		t.Errorf("active = %+v, %v; want shared with Sales", active, ok)
	}
	if f, _ := byName(listing(t, store).Filters, "Open"); f.Audience != "aud-s" {
		t.Errorf("stored audience = %q", f.Audience)
	}
	store.reset()
	if err := tt.SaveNewFilter("Other", "aud-unknown", false); err == nil {
		t.Errorf("unknown audience accepted")
	}
	if w := store.writes(); len(w) != 0 {
		t.Errorf("refused save reached the store: %v", w)
	}
}

func TestSavedFilterShare_EditRenamesReSharesOrBoth(t *testing.T) {
	tt, store := sharedTree(t)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	active, _ := tt.ActiveSavedFilter()
	check := func(name, wantName, wantAud string) {
		t.Helper()
		f, ok := tt.ActiveSavedFilter()
		if !ok || f.Name != wantName || f.Audience != wantAud {
			t.Errorf("%s: active = %+v, %v; want %q in %q", name, f, ok, wantName, wantAud)
		}
		if !f.Query.Equal(statusQuery("open")) {
			t.Errorf("%s: edit changed the stored query", name)
		}
	}
	// The live query changes; Edit keeps the stored one.
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if err := tt.EditSavedFilter(active.ID, "Renamed", "", false); err != nil {
		t.Fatalf("rename: %v", err)
	}
	check("rename", "Renamed", "")
	if err := tt.EditSavedFilter(active.ID, "Renamed", "aud-p", false); err != nil {
		t.Fatalf("re-share: %v", err)
	}
	check("re-share", "Renamed", "aud-p")
	if err := tt.EditSavedFilter(active.ID, "Both", "aud-s", false); err != nil {
		t.Fatalf("both: %v", err)
	}
	check("both", "Both", "aud-s")
	if f, _ := byName(listing(t, store).Filters, "Both"); f.AudienceLabel != "Sales" {
		t.Errorf("stored = %+v", f)
	}
}

func TestSavedFilterShare_DefaultFollowsMakeDefault(t *testing.T) {
	tt, store := sharedTree(t)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "aud-s", true); err != nil {
		t.Fatalf("save: %v", err)
	}
	open, _ := tt.ActiveSavedFilter()
	if !open.Default {
		t.Errorf("create with makeDefault: not the default")
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if err := tt.SaveNewFilter("Blocked", "", false); err != nil {
		t.Fatalf("save blocked: %v", err)
	}
	blocked, _ := tt.ActiveSavedFilter()
	if blocked.Default {
		t.Errorf("create without makeDefault became the default")
	}
	store.reset()
	if err := tt.EditSavedFilter(blocked.ID, "Blocked", "", true); err != nil {
		t.Fatalf("edit to default: %v", err)
	}
	if w := store.writes(); !equalStrings(w, []string{"save " + blocked.ID, "default " + blocked.ID}) {
		t.Errorf("edit to default wrote %v, want save then default", w)
	}
	l := listing(t, store)
	if f, _ := byName(l.Filters, "Blocked"); !f.Default {
		t.Errorf("edit with makeDefault: not the default")
	}
	if f, _ := byName(l.Filters, "Open"); f.Default {
		t.Errorf("the old default kept its mark")
	}
	store.reset()
	if err := tt.EditSavedFilter(blocked.ID, "Blocked", "", false); err != nil {
		t.Fatalf("edit untick: %v", err)
	}
	if w := store.writes(); !equalStrings(w, []string{"save " + blocked.ID, "default "}) {
		t.Errorf("unticking edit wrote %v, want save then a cleared default", w)
	}
	for _, f := range tt.SavedFilters() {
		if f.Default {
			t.Errorf("default %q survives an unticking edit", f.Name)
		}
	}
}

func TestSavedFilterShare_ReadOnlyRefusedWithoutStore(t *testing.T) {
	tt, store := sharedTree(t)
	ro := store.Seed(SavedFilter{Name: "Theirs", Query: statusQuery("open"), Audience: "aud-s", Author: "Alex", ReadOnly: true})
	if err := tt.ApplySavedFilter(ro.ID); err != nil {
		t.Fatalf("apply read-only: %v", err)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	store.reset()
	if err := tt.SaveActiveFilterChanges(); err == nil {
		t.Errorf("SaveActiveFilterChanges on a read-only filter succeeded")
	}
	if err := tt.EditSavedFilter(ro.ID, "Mine now", "", false); err == nil {
		t.Errorf("EditSavedFilter on a read-only filter succeeded")
	}
	if err := tt.DeleteSavedFilter(ro.ID); err == nil {
		t.Errorf("DeleteSavedFilter on a read-only filter succeeded")
	}
	if w := store.writes(); len(w) != 0 {
		t.Errorf("refused calls reached the store: %v", w)
	}
	// The default is the viewer's: it works on a read-only filter.
	if err := tt.SetDefaultSavedFilter(ro.ID); err != nil {
		t.Fatalf("SetDefaultSavedFilter on read-only: %v", err)
	}
	if f, _ := tt.ActiveSavedFilter(); !f.Default {
		t.Errorf("read-only filter did not become the default")
	}
	if err := tt.SetDefaultSavedFilter(""); err != nil {
		t.Fatalf("clear default: %v", err)
	}
	if f, _ := tt.ActiveSavedFilter(); f.Default {
		t.Errorf("SetDefaultSavedFilter(\"\") kept the default")
	}
	if err := tt.SetDefaultSavedFilter("nope"); err == nil {
		t.Errorf("unknown id accepted as default")
	}
}

func TestSavedFilterShare_NamesUniqueAmongOwnOnly(t *testing.T) {
	tt, store := sharedTree(t)
	store.Seed(SavedFilter{Name: "Triage", Audience: "aud-s", Author: "Priya", ReadOnly: true})
	if err := tt.SaveNewFilter("Triage", "aud-s", false); err != nil {
		t.Errorf("same name as another author's filter refused: %v", err)
	}
	store.reset()
	if err := tt.SaveNewFilter("triage", "", false); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("same name as the viewer's own: err = %v, want already exists", err)
	}
	if w := store.writes(); len(w) != 0 {
		t.Errorf("refused name reached the store: %v", w)
	}
}

func TestSavedFilterShare_VanishedSharedActiveKeepsQuery(t *testing.T) {
	tt, store := sharedTree(t)
	other := store.Seed(SavedFilter{Name: "Theirs", Query: statusQuery("open"), Audience: "aud-s", Author: "Alex"})
	if err := tt.ApplySavedFilter(other.ID); err != nil {
		t.Fatalf("apply: %v", err)
	}
	// The author unshares it: it leaves the next listing.
	store.MemorySavedFilterStore.Delete(other.ID, func(error) {})
	tt.Update()
	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Errorf("vanished filter stays active")
	}
	if !tt.Query().Equal(statusQuery("open")) {
		t.Errorf("query = %s, want the vanished filter's kept", EncodeTreeQuery(tt.Query()))
	}
}

func TestSavedFilterShare_FirstListingAppliesOthersDefault(t *testing.T) {
	store := NewMemorySavedFilterStore()
	store.SetAudiences(twoAudiences)
	store.Seed(SavedFilter{Name: "Theirs", Query: statusQuery("open"), Audience: "aud-s",
		Author: "Alex", ReadOnly: true, Default: true})
	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)
	active, ok := tt.ActiveSavedFilter()
	if !ok || active.Name != "Theirs" {
		t.Fatalf("active = %+v, %v; want the viewer's default by another author", active, ok)
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("visible = %v, want [a c]", got)
	}
}

// sharedPicker builds a bar over tt and returns its picker.
func sharedPicker(t *testing.T, tt *Tree) *savedFilterPicker {
	t.Helper()
	bar := NewFilterBar("bar", tt)
	t.Cleanup(bar.Close)
	p := findSavedPicker(bar)
	if p == nil {
		t.Fatalf("no picker with a store installed")
	}
	return p
}

// menuRows lists every menu row's label, "" for a divider.
func menuRows(p *savedFilterPicker) []string {
	var out []string
	for _, it := range p.menuItems() {
		out = append(out, it.Label)
	}
	return out
}

// menuDetail returns the Detail of the row labelled label.
func menuDetail(p *savedFilterPicker, label string) string {
	for _, it := range p.menuItems() {
		if it.Label == label {
			return it.Detail
		}
	}
	return "<missing>"
}

// clickMenu runs the row labelled label.
func clickMenu(t *testing.T, p *savedFilterPicker, label string) {
	t.Helper()
	for _, it := range p.menuItems() {
		if it.Label == label && it.OnClick != nil {
			it.OnClick()
			return
		}
	}
	t.Fatalf("no menu row %q in %q", label, menuRows(p))
}

func TestSavedFilterShare_MenuSectionsAndDividers(t *testing.T) {
	tt, store := sharedTree(t)
	// Support is offered first but sorts after Sales by label.
	store.SetAudiences([]SavedFilterAudience{{ID: "aud-p", Label: "Support"}, {ID: "aud-s", Label: "Sales"}})
	store.Seed(SavedFilter{Name: "Zed private", Query: statusQuery("open")})
	store.Seed(SavedFilter{Name: "Alpha private", Query: statusQuery("open")})
	store.Seed(SavedFilter{Name: "Triage", Audience: "aud-p", Author: "Priya"})
	store.Seed(SavedFilter{Name: "Stale", Audience: "aud-s", Author: "Alex", ReadOnly: true})
	store.Seed(SavedFilter{Name: "Mine shared", Audience: "aud-s"})
	store.Seed(SavedFilter{Name: "Escalations", Audience: "aud-p", Author: "Alex", ReadOnly: true})
	p := sharedPicker(t, tt)
	want := []string{
		"Alpha private", "Zed private", "",
		"Mine shared", "Stale", "",
		"Escalations", "Triage", "",
		"All rows (no filter)", "",
		"Save as new…",
	}
	if got := menuRows(p); !equalStrings(got, want) {
		t.Errorf("menu = %q, want %q", got, want)
	}
	for _, it := range p.menuItems() {
		if it.Disabled {
			t.Errorf("row %q is disabled", it.Label)
		}
	}
}

func TestSavedFilterShare_MenuDetailLines(t *testing.T) {
	tt, store := sharedTree(t)
	plain := store.Seed(SavedFilter{Name: "Plain", Query: statusQuery("open")})
	store.Seed(SavedFilter{Name: "Mine shared", Query: statusQuery("open"), Audience: "aud-s"})
	other := store.Seed(SavedFilter{Name: "Theirs", Query: statusQuery("open"), Audience: "aud-s", Author: "Alex", ReadOnly: true})
	p := sharedPicker(t, tt)
	cases := map[string]string{"Plain": "", "Mine shared": "Sales", "Theirs": "Sales · Alex"}
	for name, want := range cases {
		if got := menuDetail(p, name); got != want {
			t.Errorf("%s detail = %q, want %q", name, got, want)
		}
	}
	if err := tt.SetDefaultSavedFilter(other.ID); err != nil {
		t.Fatal(err)
	}
	if got := menuDetail(p, "Theirs"); got != "Sales · Alex · default" {
		t.Errorf("default detail = %q", got)
	}
	if err := tt.ApplySavedFilter(other.ID); err != nil {
		t.Fatal(err)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if got := menuDetail(p, "Theirs"); got != "Sales · Alex · default · edited" {
		t.Errorf("edited default detail = %q", got)
	}
	if err := tt.SetDefaultSavedFilter(plain.ID); err != nil {
		t.Fatal(err)
	}
	if got := menuDetail(p, "Plain"); got != "default" {
		t.Errorf("private default detail = %q", got)
	}
	if err := tt.ApplySavedFilter(plain.ID); err != nil {
		t.Fatal(err)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if got := menuDetail(p, "Plain"); got != "default · edited" {
		t.Errorf("private edited default detail = %q", got)
	}
	if err := tt.SetDefaultSavedFilter(""); err != nil {
		t.Fatal(err)
	}
	if got := menuDetail(p, "Plain"); got != "edited" {
		t.Errorf("private edited detail = %q", got)
	}
}

// menuActions lists the rows after "All rows" and its divider.
func menuActions(p *savedFilterPicker) []string {
	rows := menuRows(p)
	for i, r := range rows {
		if r == "All rows (no filter)" {
			return rows[i+2:]
		}
	}
	return nil
}

func TestSavedFilterShare_MenuActionsPerCase(t *testing.T) {
	editableIdle := func(name string) []string {
		return []string{"Save as new…", "Edit…", "Make my default", `Delete "` + name + `"`}
	}
	editableEdited := func(name string) []string {
		return []string{"Save changes", "Save as new…", "Edit…", "Make my default", "Revert changes", `Delete "` + name + `"`}
	}
	cases := []struct {
		name   string
		seed   SavedFilter
		idle   []string
		edited []string
	}{
		{"own private", SavedFilter{Name: "Own"}, editableIdle("Own"), editableEdited("Own")},
		{"own shared", SavedFilter{Name: "Own", Audience: "aud-s"}, editableIdle("Own"), editableEdited("Own")},
		{"other read-only", SavedFilter{Name: "Theirs", Audience: "aud-s", Author: "Alex", ReadOnly: true},
			[]string{"Save as new…", "Make my default"},
			[]string{"Save as new…", "Make my default", "Revert changes"}},
		{"other editable", SavedFilter{Name: "Theirs", Audience: "aud-s", Author: "Priya"}, editableIdle("Theirs"), editableEdited("Theirs")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tt, store := sharedTree(t)
			seed := c.seed
			seed.Query = statusQuery("open")
			f := store.Seed(seed)
			p := sharedPicker(t, tt)
			if got := menuActions(p); !equalStrings(got, []string{"Save as new…"}) {
				t.Errorf("no active filter: actions = %q", got)
			}
			if err := tt.ApplySavedFilter(f.ID); err != nil {
				t.Fatal(err)
			}
			if got := menuActions(p); !equalStrings(got, c.idle) {
				t.Errorf("idle actions = %q, want %q", got, c.idle)
			}
			tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
			if got := menuActions(p); !equalStrings(got, c.edited) {
				t.Errorf("edited actions = %q, want %q", got, c.edited)
			}
			// Make my default works from the menu, read-only included, and
			// flips to Stop using as my default.
			clickMenu(t, p, "Make my default")
			if a, _ := tt.ActiveSavedFilter(); !a.Default {
				t.Errorf("Make my default did not make it the default")
			}
			rows := menuActions(p)
			if !containsString(rows, "Stop using as my default") || containsString(rows, "Make my default") {
				t.Errorf("default actions = %q, want Stop using as my default only", rows)
			}
			clickMenu(t, p, "Stop using as my default")
			if a, _ := tt.ActiveSavedFilter(); a.Default {
				t.Errorf("Stop using as my default kept the default")
			}
		})
	}
}

func containsString(in []string, s string) bool {
	for _, v := range in {
		if v == s {
			return true
		}
	}
	return false
}

func TestSavedFilterShare_InlineRowHidesSaveOnReadOnly(t *testing.T) {
	tt, store := sharedTree(t)
	ro := store.Seed(SavedFilter{Name: "Theirs", Query: statusQuery("open"), Audience: "aud-s", Author: "Alex", ReadOnly: true})
	p := sharedPicker(t, tt)
	if err := tt.ApplySavedFilter(ro.ID); err != nil {
		t.Fatal(err)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if p.save.IsVisible() {
		t.Errorf("inline Save shows on an edited read-only filter")
	}
	if !p.revert.IsVisible() || !p.edited.IsVisible() {
		t.Errorf("inline Edited/Revert hidden on an edited read-only filter")
	}
	if got := p.btn.Label.Text; got != "Theirs •" {
		t.Errorf("button = %q, want the name with the edited dot", got)
	}
}

func TestSavedFilterShare_PopoverWithoutAudiences(t *testing.T) {
	tt := newSavedFilterTree()
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	p := sharedPicker(t, tt)
	p.OpenSaveNew()
	defer p.closeSave()
	if p.savePanel.visibleTo != nil {
		t.Errorf("Visible to built with no audiences")
	}
	if p.savePanel.def.Options[0] != "Make my default" {
		t.Errorf("checkbox = %q, want Make my default", p.savePanel.def.Options[0])
	}
}

func TestSavedFilterShare_PopoverVisibleTo(t *testing.T) {
	tt, store := sharedTree(t)
	shared := store.Seed(SavedFilter{Name: "Shared", Query: statusQuery("open"), Audience: "aud-p", Default: true})
	p := sharedPicker(t, tt)
	if err := tt.ApplySavedFilter(shared.ID); err != nil {
		t.Fatal(err)
	}

	// Save as new from a shared filter starts on Only me.
	clickMenu(t, p, "Save as new…")
	panel := p.savePanel
	if panel == nil || panel.visibleTo == nil {
		t.Fatalf("no Visible to with audiences offered")
	}
	if got := panel.visibleTo.Options(); !equalStrings(got, []string{"Only me", "Sales", "Support"}) {
		t.Errorf("options = %q, want Only me then the labels in order", got)
	}
	if panel.visibleTo.Selected != 0 || panel.audience() != "" {
		t.Errorf("save as new starts on %d (%q), want Only me", panel.visibleTo.Selected, panel.audience())
	}
	if panel.def.Selected != nil && panel.def.Selected[0] {
		t.Errorf("save as new starts ticked")
	}
	if got := savedPanelTitle(panel); got != "Save filter" {
		t.Errorf("title = %q", got)
	}
	// The chosen audience reaches the store.
	panel.name.SetText("Copy for sales")
	panel.visibleTo.Selected = 1
	findButtonText(panel, "Save").TriggerClick()
	if p.savePop != nil {
		t.Fatalf("save popover stays open after save")
	}
	if f, _ := byName(listing(t, store).Filters, "Copy for sales"); f.Audience != "aud-s" {
		t.Errorf("stored audience = %q, want aud-s", f.Audience)
	}

	// Edit starts on the filter's audience and default flag.
	if err := tt.ApplySavedFilter(shared.ID); err != nil {
		t.Fatal(err)
	}
	clickMenu(t, p, "Edit…")
	panel = p.savePanel
	if panel == nil {
		t.Fatalf("Edit… opened no popover")
	}
	defer p.closeSave()
	if got := savedPanelTitle(panel); got != "Edit filter" {
		t.Errorf("edit title = %q", got)
	}
	if panel.name.Text() != "Shared" || panel.audience() != "aud-p" || panel.visibleTo.Selected != 2 {
		t.Errorf("edit seed = %q / %q (%d), want Shared in aud-p", panel.name.Text(), panel.audience(), panel.visibleTo.Selected)
	}
	if panel.def.Selected == nil || !panel.def.Selected[0] {
		t.Errorf("edit of the default starts unticked")
	}
}

// savedPanelTitle reads the save panel's title label.
func savedPanelTitle(p *savedFilterSavePanel) string {
	if l, ok := core.FindByID(p, p.ID()+"-title").(*Label); ok {
		return l.Text
	}
	return ""
}

// TestSavedFilterShare_VisibleToDropdownInsidePopover drives the real
// dispatcher: the Visible to dropdown opens stacked above the save
// popover, a click on one of its rows is kept, and that click does not
// dismiss the save popover beneath.
func TestSavedFilterShare_VisibleToDropdownInsidePopover(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	d.AttachOverlayLayer(overlay.NewLayer())

	tt, _ := sharedTree(t)
	p := sharedPicker(t, tt)
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 1200, H: 800})
	bar := p.Parent()
	root.AddChild(bar)
	bar.Layout(render.Rect{X: 0, Y: 0, W: 1200, H: 48})

	p.OpenSaveNew()
	t.Cleanup(p.closeSave)
	pop := p.savePop
	pop.Layout(render.Rect{})
	combo := p.savePanel.visibleTo
	tb := combo.Trigger().Bounds()
	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: tb.X + tb.W/2, Y: tb.Y + tb.H/2}, core.Modifiers(0), time.Now())
	if !combo.Expanded() {
		t.Fatal("a trigger click inside the save popover did not open Visible to")
	}
	if p.savePop == nil {
		t.Fatal("opening Visible to dismissed the save popover")
	}
	ws := popup.Widgets()
	if len(ws) < 2 || ws[len(ws)-1] != combo.Popup() {
		t.Fatalf("dropdown is not stacked above the save popover: %d popups", len(ws))
	}
	l := combo.content.list
	row := combo.optionRow(2)
	pt := render.ScreenPoint{X: l.Bounds().X + 10, Y: l.bodyTop() + row*l.RowHeightPx() + l.RowHeightPx()/2}
	d.SimulateClick(root, core.MouseButtonLeft, pt, core.Modifiers(0), time.Now())
	if combo.Selected != 2 || p.savePanel.audience() != "aud-p" {
		t.Errorf("choice not kept: Selected = %d (%q)", combo.Selected, p.savePanel.audience())
	}
	if combo.Expanded() {
		t.Errorf("choosing left the dropdown open")
	}
	if p.savePop == nil {
		t.Errorf("choosing dismissed the save popover")
	}
}

// TestSavedFilterShare_PopoverWaitsThroughSetDefault holds a background
// store: the save popover waits while the save, then the SetDefault it
// leads to, are with the store, and closes once both settled.
func TestSavedFilterShare_PopoverWaitsThroughSetDefault(t *testing.T) {
	store := newHeldSavedStore(false)
	store.inner.SetAudiences(twoAudiences)
	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)
	tt.Update()
	p := sharedPicker(t, tt)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	p.OpenSaveNew()
	panel := p.savePanel
	panel.name.SetText("Open")
	panel.visibleTo.Selected = 1
	panel.def.SetChecked(true)
	findButtonText(panel, "Save").TriggerClick()
	if !panel.waiting || !panel.busy.IsVisible() || panel.save.IsVisible() {
		t.Fatalf("popover not waiting while the save is held")
	}
	store.releaseFromGoroutine(nil)
	tt.Update()
	if store.pending() != 1 {
		t.Fatalf("held calls after the save = %d, want the SetDefault", store.pending())
	}
	if !tt.SavedFilterBusy() || p.savePop == nil || !panel.waiting {
		t.Errorf("popover stopped waiting between the save and the SetDefault")
	}
	store.releaseFromGoroutine(nil)
	tt.Update()
	if tt.SavedFilterBusy() {
		t.Errorf("still busy after both writes settled")
	}
	if p.savePop != nil {
		t.Errorf("popover stays open after the sequence settled")
	}
	a, ok := tt.ActiveSavedFilter()
	if !ok || a.Name != "Open" || !a.Default || a.Audience != "aud-s" {
		t.Errorf("active = %+v, %v; want Open, shared with Sales, the default", a, ok)
	}
}

// TestSavedFilterShare_PopoverShowsSetDefaultError fails the SetDefault a
// save leads to: the popover keeps its draft and shows the error in place.
func TestSavedFilterShare_PopoverShowsSetDefaultError(t *testing.T) {
	store := newHeldSavedStore(false)
	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)
	tt.Update()
	p := sharedPicker(t, tt)
	p.OpenSaveNew()
	panel := p.savePanel
	panel.name.SetText("Open")
	panel.def.SetChecked(true)
	findButtonText(panel, "Save").TriggerClick()
	store.releaseFromGoroutine(nil)
	tt.Update()
	store.releaseFromGoroutine(errTestStore())
	tt.Update()
	if p.savePop == nil || panel.waiting {
		t.Fatalf("failed SetDefault: popover closed or still waiting")
	}
	if !panel.name.Error() || !strings.Contains(panel.name.ErrorText(), "test store error") {
		t.Errorf("error line = %q, want the store error", panel.name.ErrorText())
	}
}

func TestSavedFilterShare_StatePublishesOncePerChange(t *testing.T) {
	tt, store := sharedTree(t)
	f := store.Seed(SavedFilter{Name: "F", Query: statusQuery("open")})
	tt.Update()
	fires := 0
	tt.SubscribeSavedFilterChanged(func(SavedFilterState) { fires++ })
	step := func(name string, change func()) {
		t.Helper()
		fires = 0
		change()
		tt.Update()
		tt.Update()
		if fires != 1 {
			t.Errorf("%s: published %d snapshots, want exactly one", name, fires)
		}
	}
	step("audience list", func() { store.SetAudiences(twoAudiences[:1]) })
	step("filter audience", func() { f.Audience = "aud-s"; store.Seed(f) })
	step("author", func() { f.Author = "Alex"; store.Seed(f) })
	step("read-only", func() { f.ReadOnly = true; store.Seed(f) })
	step("default", func() { f.Default = true; store.Seed(f) })
	var seen []string
	for _, it := range menuItemsOf(t, tt) {
		seen = append(seen, it.Detail)
	}
	if !containsString(seen, "Sales · Alex · default") {
		t.Errorf("details = %q, want the shared row's full second line", seen)
	}
}

// menuItemsOf builds a picker over tt and returns its rows.
func menuItemsOf(t *testing.T, tt *Tree) []menus.MenuItem {
	t.Helper()
	return sharedPicker(t, tt).menuItems()
}

// TestSavedFilterShare_OpenMenuRebuildsOnSharedChange pins that an open
// menu rebuilds when a filter's audience, author or default changes.
func TestSavedFilterShare_OpenMenuRebuildsOnSharedChange(t *testing.T) {
	tt, store := sharedTree(t)
	f := store.Seed(SavedFilter{Name: "F", Query: statusQuery("open")})
	p := sharedPicker(t, tt)
	p.openMenu()
	defer p.closeMenu()
	for _, change := range []func(){
		func() { f.Audience = "aud-s"; store.Seed(f) },
		func() { f.Author = "Alex"; store.Seed(f) },
		func() { f.Default = true; store.Seed(f) },
	} {
		before := p.menu
		change()
		tt.Update()
		if p.menu == before || p.menu == nil || !p.menu.IsOpen() {
			t.Errorf("open menu did not rebuild after a shared-field change")
		}
	}
}
