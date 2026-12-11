package inputs

import (
	"strings"
	"sync"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
)

// heldSavedStore is a background store under the test's control: every
// write (and, with holdLists, every List) is held until the test releases
// it — optionally from another goroutine, optionally failed. A released
// call runs against the inner memory store on the releasing goroutine, so
// its done and the Changes broadcast fire there, off the UI goroutine.
type heldSavedStore struct {
	inner     *MemorySavedFilterStore
	holdLists bool

	mu    sync.Mutex
	held  []func(fail error)
	lists int
}

func newHeldSavedStore(holdLists bool) *heldSavedStore {
	return &heldSavedStore{inner: NewMemorySavedFilterStore(), holdLists: holdLists}
}

func (s *heldSavedStore) Changes() *core.Publisher[struct{}] { return s.inner.Changes() }

func (s *heldSavedStore) hold(fn func(fail error)) {
	s.mu.Lock()
	s.held = append(s.held, fn)
	s.mu.Unlock()
}

func (s *heldSavedStore) List(done func(SavedFilterListing, error)) {
	s.mu.Lock()
	s.lists++
	s.mu.Unlock()
	if !s.holdLists {
		s.inner.List(done)
		return
	}
	s.hold(func(fail error) {
		if fail != nil {
			done(SavedFilterListing{}, fail)
			return
		}
		s.inner.List(done)
	})
}

func (s *heldSavedStore) Save(f SavedFilter, done func(SavedFilter, error)) {
	s.hold(func(fail error) {
		if fail != nil {
			done(SavedFilter{}, fail)
			return
		}
		s.inner.Save(f, done)
	})
}

func (s *heldSavedStore) SetDefault(id string, done func(error)) {
	s.hold(func(fail error) {
		if fail != nil {
			done(fail)
			return
		}
		s.inner.SetDefault(id, done)
	})
}

func (s *heldSavedStore) Delete(id string, done func(error)) {
	s.hold(func(fail error) {
		if fail != nil {
			done(fail)
			return
		}
		s.inner.Delete(id, done)
	})
}

// pending reports how many calls are held.
func (s *heldSavedStore) pending() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.held)
}

// listCalls reports how many List calls the store has received.
func (s *heldSavedStore) listCalls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lists
}

// release answers every held call on the caller's goroutine, failing
// each with fail when it is non-nil.
func (s *heldSavedStore) release(fail error) {
	s.mu.Lock()
	q := s.held
	s.held = nil
	s.mu.Unlock()
	for _, fn := range q {
		fn(fail)
	}
}

// releaseFromGoroutine answers every held call on another goroutine and
// waits for it to finish.
func (s *heldSavedStore) releaseFromGoroutine(fail error) {
	done := make(chan struct{})
	go func() {
		s.release(fail)
		close(done)
	}()
	<-done
}

// seedDefault stores an "Open" filter marked Default straight into the
// inner store, as if another session had saved it.
func (s *heldSavedStore) seedDefault() {
	s.inner.Seed(SavedFilter{Name: "Open", Query: statusQuery("open"), Default: true})
}

func TestSavedFilterAsync_UpdateAppliesList(t *testing.T) {
	store := newHeldSavedStore(true)
	store.seedDefault()
	tt := newSavedFilterTree()
	var last SavedFilterState
	fires := 0
	tt.SubscribeSavedFilterChanged(func(s SavedFilterState) { last = s; fires++ })
	tt.SetSavedFilters(store)
	if store.pending() != 1 {
		t.Fatalf("held calls = %d, want the install List", store.pending())
	}
	store.releaseFromGoroutine(nil)
	before := fires
	tt.Update()
	if fires == before {
		t.Fatalf("Update applied nothing")
	}
	if len(last.Filters) != 1 || last.Filters[0].Name != "Open" {
		t.Errorf("listed = %+v, want the seeded Open", last.Filters)
	}
	if !last.HasActive || last.Active.Name != "Open" {
		t.Errorf("default not applied: active = %+v, %v", last.Active, last.HasActive)
	}
	if !tt.Query().Equal(statusQuery("open")) {
		t.Errorf("query = %s, want the default's", EncodeTreeQuery(tt.Query()))
	}
	if got := visibleSavedLabels(tt); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("visible = %v, want [a c]", got)
	}
}

func TestSavedFilterAsync_UpdateAppliesSave(t *testing.T) {
	store := newHeldSavedStore(false)
	tt := newSavedFilterTree()
	tt.ShowFilter = true
	tt.SetSavedFilters(store)
	bar := NewFilterBar("bar", tt)
	defer bar.Close()
	p := findSavedPicker(bar)
	if p == nil {
		t.Fatalf("no picker with a store installed")
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	if err := tt.SaveNewFilter("Open", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	if p.btn.Label.Text != "" {
		t.Fatalf("button = %q before the store answered", p.btn.Label.Text)
	}
	store.releaseFromGoroutine(nil)
	tt.Update()
	if got := p.btn.Label.Text; got != "Open" {
		t.Errorf("button = %q after one Update, want Open", got)
	}
	if active, ok := tt.ActiveSavedFilter(); !ok || active.Name != "Open" {
		t.Errorf("active = %+v, %v; want Open", active, ok)
	}
}

func TestSavedFilterAsync_EmptyQueueIsSilent(t *testing.T) {
	store := newHeldSavedStore(false)
	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)
	tt.Update()
	fires := 0
	tt.SubscribeSavedFilterChanged(func(SavedFilterState) { fires++ })
	gen := core.FrameGeneration()
	for i := 0; i < 5; i++ {
		tt.Update()
	}
	if fires != 0 {
		t.Errorf("Update with an empty queue published %d times", fires)
	}
	if core.FrameGeneration() != gen {
		t.Errorf("Update with an empty queue requested a repaint")
	}
}

func TestSavedFilterAsync_ChangesListsDuringDrain(t *testing.T) {
	store := newHeldSavedStore(false)
	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)
	tt.Update()
	before := store.listCalls()
	done := make(chan struct{})
	go func() {
		store.Changes().Publish(struct{}{})
		close(done)
	}()
	<-done
	if got := store.listCalls(); got != before {
		t.Fatalf("Changes issued %d List calls off the UI goroutine", got-before)
	}
	tt.Update()
	if got := store.listCalls(); got != before+1 {
		t.Errorf("List calls after the drain = %d, want exactly one", got-before)
	}
}

func TestSavedFilterAsync_BusySpansEveryWrite(t *testing.T) {
	store := newHeldSavedStore(false)
	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)
	var states []SavedFilterState
	tt.SubscribeSavedFilterChanged(func(s SavedFilterState) { states = append(states, s) })

	step := func(name string, call func() error) {
		t.Helper()
		states = states[:0]
		if err := call(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !tt.SavedFilterBusy() {
			t.Errorf("%s: not busy before the store answered", name)
		}
		if len(states) == 0 || !states[len(states)-1].Busy {
			t.Errorf("%s: published snapshot does not carry Busy", name)
		}
		store.releaseFromGoroutine(nil)
		if tt.Update(); tt.SavedFilterBusy() {
			t.Errorf("%s: still busy after the release and one Update", name)
		}
		if last := states[len(states)-1]; last.Busy {
			t.Errorf("%s: last published snapshot still busy", name)
		}
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	step("save", func() error { return tt.SaveNewFilter("Open", "", false) })
	active, _ := tt.ActiveSavedFilter()
	step("edit", func() error { return tt.EditSavedFilter(active.ID, "Mine", "", false) })
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	step("save changes", tt.SaveActiveFilterChanges)
	step("delete", func() error { return tt.DeleteSavedFilter(active.ID) })
	if len(tt.SavedFilters()) != 0 {
		t.Errorf("delete left %d filters", len(tt.SavedFilters()))
	}

	// A failed write settles too.
	states = states[:0]
	if err := tt.SaveNewFilter("Other", "", false); err != nil {
		t.Fatalf("save: %v", err)
	}
	store.releaseFromGoroutine(errTestStore())
	tt.Update()
	if tt.SavedFilterBusy() || tt.SavedFilterError() == "" {
		t.Errorf("failed save: busy=%v err=%q, want settled with the error", tt.SavedFilterBusy(), tt.SavedFilterError())
	}

	// Removing the store clears Busy.
	_ = tt.SaveNewFilter("Third", "", false)
	tt.SetSavedFilters(nil)
	if tt.SavedFilterBusy() {
		t.Errorf("removing the store keeps Busy")
	}
}

func TestSavedFilterAsync_MemoryStoreNeverBusy(t *testing.T) {
	tt := newSavedFilterTree()
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	busySeen := false
	tt.SubscribeSavedFilterChanged(func(s SavedFilterState) { busySeen = busySeen || s.Busy })
	check := func(name string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if tt.SavedFilterBusy() {
			t.Errorf("%s: busy after a synchronous call returned", name)
		}
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	check("save", tt.SaveNewFilter("Open", "", false))
	active, _ := tt.ActiveSavedFilter()
	check("edit", tt.EditSavedFilter(active.ID, "Mine", "", true))
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	check("save changes", tt.SaveActiveFilterChanges())
	check("delete", tt.DeleteSavedFilter(active.ID))
	if busySeen {
		t.Errorf("a published snapshot carried Busy with the memory store")
	}
}

// savePanelWaiting reports whether the save panel is in its waiting face.
func savePanelWaiting(panel *savedFilterSavePanel) bool {
	return !panel.save.IsVisible() && !panel.cancel.IsVisible() && panel.busy.IsVisible()
}

func TestSavedFilterAsync_SavePopoverWaits(t *testing.T) {
	store := newHeldSavedStore(false)
	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)
	bar := NewFilterBar("bar", tt)
	defer bar.Close()
	p := findSavedPicker(bar)
	if p == nil {
		t.Fatalf("no picker with a store installed")
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})

	p.OpenSaveNew()
	panel := p.savePanel
	if panel == nil {
		t.Fatalf("save popover did not open")
	}
	defer p.closeSave()
	if panel.busy.IsVisible() || !panel.save.IsVisible() || !panel.cancel.IsVisible() {
		t.Fatalf("fresh panel: want Save and Cancel, no indicator")
	}
	panel.name.SetText("Mine")
	panel.save.TriggerClick()
	if p.savePop == nil {
		t.Fatalf("popover closed before the store answered")
	}
	if !savePanelWaiting(panel) {
		t.Errorf("waiting panel: save=%v cancel=%v busy=%v, want only the indicator",
			panel.save.IsVisible(), panel.cancel.IsVisible(), panel.busy.IsVisible())
	}
	if panel.name.Text() != "Mine" {
		t.Errorf("name = %q while waiting, want it kept", panel.name.Text())
	}

	// Failure: the buttons come back and the error shows on the name.
	store.releaseFromGoroutine(errTestStore())
	tt.Update()
	if p.savePop == nil {
		t.Fatalf("failed save closed the popover")
	}
	if !panel.save.IsVisible() || !panel.cancel.IsVisible() || panel.busy.IsVisible() {
		t.Errorf("after failure: save=%v cancel=%v busy=%v, want both buttons back",
			panel.save.IsVisible(), panel.cancel.IsVisible(), panel.busy.IsVisible())
	}
	if !panel.name.Error() || !strings.Contains(panel.name.ErrorText(), errTestStore().Error()) {
		t.Errorf("name error = %q (hasError=%v), want the store error", panel.name.ErrorText(), panel.name.Error())
	}

	// Retry: waits, then closes once the store succeeds.
	panel.save.TriggerClick()
	if p.savePop == nil || !savePanelWaiting(panel) {
		t.Fatalf("retry does not wait")
	}
	store.releaseFromGoroutine(nil)
	tt.Update()
	if p.savePop != nil {
		t.Errorf("popover stays open after a successful save")
	}
	if active, _ := tt.ActiveSavedFilter(); active.Name != "Mine" {
		t.Errorf("active = %q, want Mine", active.Name)
	}
}

func TestSavedFilterAsync_SavePopoverDismissedInFlight(t *testing.T) {
	store := newHeldSavedStore(false)
	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)
	bar := NewFilterBar("bar", tt)
	p := findSavedPicker(bar)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	p.OpenSaveNew()
	p.savePanel.name.SetText("Mine")
	p.savePanel.save.TriggerClick()
	p.savePop.OnDismiss() // a click outside: the dispatcher's close path
	if p.savePanel != nil {
		t.Fatalf("dismiss keeps the panel")
	}
	store.releaseFromGoroutine(nil)
	tt.Update()
	if got := p.btn.Label.Text; got != "Mine" {
		t.Errorf("button = %q, want the picker updated to Mine", got)
	}
	// The bar (and its picker) goes while another save is in flight.
	_ = tt.SaveNewFilter("Other", "", false)
	bar.Close()
	store.releaseFromGoroutine(nil)
	tt.Update()
	if active, _ := tt.ActiveSavedFilter(); active.Name != "Other" {
		t.Errorf("active = %q, want Other saved after the bar closed", active.Name)
	}
}

// deleteWaitingFace reports whether the confirmation shows only the
// indicator in place of its buttons.
func deleteWaitingFace(p *savedFilterPicker) bool {
	return !p.deleteBtns.IsVisible() && p.deleteBusy.IsVisible()
}

func TestSavedFilterAsync_DeleteConfirmationWaits(t *testing.T) {
	store := newHeldSavedStore(false)
	tt := newSavedFilterTree()
	tt.SetSavedFilters(store)
	bar := NewFilterBar("bar", tt)
	defer bar.Close()
	p := findSavedPicker(bar)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	_ = tt.SaveNewFilter("Open", "", false)
	store.release(nil)
	tt.Update()
	active, ok := tt.ActiveSavedFilter()
	if !ok {
		t.Fatalf("setup save did not land")
	}

	p.openDelete(active.ID, active.Name)
	defer p.closeDelete()
	del := findButtonText(p.deletePop.Content(), "Delete")
	if del == nil {
		t.Fatalf("confirmation has no Delete button")
	}
	if p.deleteBusy.IsVisible() || p.deleteErr.IsVisible() {
		t.Fatalf("fresh confirmation shows the indicator or an error")
	}
	del.TriggerClick()
	if p.deletePop == nil || !deleteWaitingFace(p) {
		t.Fatalf("confirmation does not wait for the store")
	}

	// Failure: the error shows in the confirmation, buttons back.
	store.releaseFromGoroutine(errTestStore())
	tt.Update()
	if p.deletePop == nil {
		t.Fatalf("failed delete closed the confirmation")
	}
	if !p.deleteBtns.IsVisible() || p.deleteBusy.IsVisible() {
		t.Errorf("after failure: want the buttons back, indicator hidden")
	}
	if !p.deleteErr.IsVisible() || !strings.Contains(p.deleteErr.Text, errTestStore().Error()) {
		t.Errorf("error line = %q (visible=%v), want the store error", p.deleteErr.Text, p.deleteErr.IsVisible())
	}

	// Retry: waits, then closes on success.
	del.TriggerClick()
	if p.deletePop == nil || !deleteWaitingFace(p) {
		t.Fatalf("retry does not wait")
	}
	store.releaseFromGoroutine(nil)
	tt.Update()
	if p.deletePop != nil {
		t.Errorf("confirmation stays open after a successful delete")
	}
	if _, ok := tt.ActiveSavedFilter(); ok {
		t.Errorf("deleted filter stays active")
	}
}

// menuHasLabel reports whether the open menu's items carry label.
func menuHasLabel(items []menus.MenuItem, label string) bool {
	for _, it := range items {
		if it.Label == label {
			return true
		}
	}
	return false
}

func TestSavedFilterAsync_InlineSaveErrorOpensMenuOnSettle(t *testing.T) {
	store := newHeldSavedStore(false)
	tt := newSavedFilterTree()
	tt.ShowFilter = true
	tt.SetSavedFilters(store)
	bar := NewFilterBar("bar", tt)
	defer bar.Close()
	p := findSavedPicker(bar)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	_ = tt.SaveNewFilter("Open", "", false)
	store.release(nil)
	tt.Update()
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "blocked"})
	if !p.save.IsVisible() {
		t.Fatalf("inline Save hidden on an edited filter")
	}

	p.save.TriggerClick()
	if p.menu != nil && p.menu.IsOpen() {
		t.Fatalf("menu opened before the store answered")
	}
	store.releaseFromGoroutine(errTestStore())
	tt.Update()
	if p.menu == nil || !p.menu.IsOpen() {
		t.Fatalf("menu not opened once the failed write settled")
	}
	defer p.closeMenu()
	if p.menu.ErrorText() != tt.SavedFilterError() || tt.SavedFilterError() == "" {
		t.Errorf("menu lacks the error line %q", tt.SavedFilterError())
	}
}
