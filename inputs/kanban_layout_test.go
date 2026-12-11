package inputs

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/data"
)

func cardKeys(cards []KanbanCard) []data.Key {
	var out []data.Key
	for _, c := range cards {
		out = append(out, c.Key)
	}
	return out
}

func TestKanbanLaneCollectsValues(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{
		{Key: "first", Title: "First", Values: []data.Key{"a", "b"}},
		{Key: "plain", Title: "Plain"},
		{Key: "late", Title: "Late", Values: []data.Key{"b", "c"}},
	})
	kb.SetCards([]KanbanCard{
		{Key: "1", Column: "b"},
		{Key: "2", Column: "a"},
		{Key: "3", Column: "plain"},
		{Key: "4", Column: "c"},
		{Key: "5", Column: "b"},
		{Key: "6", Column: "nowhere"},
	})
	if got := cardKeys(kb.ColumnCards("first")); !reflect.DeepEqual(got, []data.Key{"1", "2", "5"}) {
		t.Fatalf("first shows %v, want [1 2 5] (values a and b, card order)", got)
	}
	if got := cardKeys(kb.ColumnCards("plain")); !reflect.DeepEqual(got, []data.Key{"3"}) {
		t.Fatalf("plain shows %v, want [3] (its own key)", got)
	}
	// b is listed by first and late: only first shows it.
	if got := cardKeys(kb.ColumnCards("late")); !reflect.DeepEqual(got, []data.Key{"4"}) {
		t.Fatalf("late shows %v, want [4]", got)
	}
	if got := kb.Columns()[2].Values; !reflect.DeepEqual(got, []data.Key{"c"}) {
		t.Fatalf("late lists %v after SetColumns, want [c]", got)
	}
	if kb.WipCount("first") != 3 || len(kb.lanes()[0].tiles()) != 3 {
		t.Fatalf("first: WipCount %d, tiles %d, want 3 and 3", kb.WipCount("first"), len(kb.lanes()[0].tiles()))
	}
	// A card no lane collects is in no lane but stays in Cards().
	if len(kb.Cards()) != 6 {
		t.Fatalf("Cards() = %d, want 6", len(kb.Cards()))
	}
	// A local move into a lane takes its first collected value.
	kb.applyMove("3", "c", 0)
	for _, c := range kb.Cards() {
		if c.Key == "3" && c.Column != "c" {
			t.Fatalf("moved card holds %q, want c", c.Column)
		}
	}
}

func TestKanbanLayoutEncodeDecode(t *testing.T) {
	l := KanbanLayout{Lanes: []KanbanColumn{
		{Key: "q", Title: "Queued", WipLimit: 3, Values: []data.Key{"a", "b"}},
		{Key: "k", Title: "Key only"},
		{Key: "e", Title: "Emptied", Values: []data.Key{}},
	}}
	text := EncodeKanbanLayout(l)
	got, err := DecodeKanbanLayout(text)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !reflect.DeepEqual(got, l) {
		t.Fatalf("round trip = %#v, want %#v", got, l)
	}
	again := KanbanLayout{Lanes: copyKanbanColumns(l.Lanes)}
	if EncodeKanbanLayout(again) != text {
		t.Fatalf("equal layouts encode differently:\n%s\n%s", EncodeKanbanLayout(again), text)
	}
	if _, err := DecodeKanbanLayout(`{"v":2,"lanes":[]}`); err == nil {
		t.Fatal("a wrong version decoded without error")
	}
	if _, err := DecodeKanbanLayout(`{"v":1,"lanes":`); err == nil {
		t.Fatal("bad JSON decoded without error")
	}
}

// hostLanes are the lanes a host gives through SetColumns in the store tests.
func hostLanes() []KanbanColumn {
	return []KanbanColumn{{Key: "todo", Title: "To Do"}, {Key: "done", Title: "Done"}}
}

func storedLayout() KanbanLayout {
	return KanbanLayout{Lanes: []KanbanColumn{{Key: "all", Title: "All", Values: []data.Key{"todo", "done"}}}}
}

func TestKanbanLayoutStoreReplacesShownLanes(t *testing.T) {
	store := newCountingLayoutStore()
	store.mem.Save(storedLayout(), func(error) {})
	kb := NewKanban("kb")
	kb.SetColumns(hostLanes())
	var published []KanbanLayout
	kb.SubscribeLayoutChanged(func(l KanbanLayout) { published = append(published, l) })
	kb.SetLayoutStore(store)
	if got := kb.Columns(); !reflect.DeepEqual(got, storedLayout().Lanes) {
		t.Fatalf("shown lanes = %#v, want the stored layout", got)
	}
	if len(published) != 1 {
		t.Fatalf("layout published %d times, want 1", len(published))
	}
	// A later SetColumns is ignored once a stored layout is shown.
	kb.SetColumns([]KanbanColumn{{Key: "x", Title: "X"}})
	if got := kb.Columns(); !reflect.DeepEqual(got, storedLayout().Lanes) {
		t.Fatalf("SetColumns after a load replaced the shown lanes: %#v", got)
	}
	if len(store.saves) != 0 {
		t.Fatalf("a load or a SetColumns saved: %d saves", len(store.saves))
	}
}

func TestKanbanLayoutEditSavesOnce(t *testing.T) {
	store := newCountingLayoutStore()
	kb := NewKanban("kb")
	kb.SetColumns(hostLanes())
	kb.SetLayoutStore(store)
	if got := kb.Columns(); !reflect.DeepEqual(got, hostLanes()) {
		t.Fatalf("nothing stored: shown = %#v, want the host's", got)
	}
	next := []KanbanColumn{{Key: "done", Title: "Done"}, {Key: "todo", Title: "To Do"}}
	kb.editLanes(next)
	if len(store.saves) != 1 || !reflect.DeepEqual(store.saves[0].Lanes, next) {
		t.Fatalf("saves = %#v, want one save of the edit", store.saves)
	}
	// An edit that changes nothing saves nothing.
	kb.editLanes(next)
	if len(store.saves) != 1 {
		t.Fatalf("a no-op edit saved: %d saves", len(store.saves))
	}
	if kb.LayoutError() != "" {
		t.Fatalf("LayoutError = %q, want none", kb.LayoutError())
	}
	store.err = errors.New("disk full")
	kb.editLanes(hostLanes())
	if got := kb.LayoutError(); got != "disk full" {
		t.Fatalf("LayoutError = %q, want the save error", got)
	}
}

// heldLayoutStore keeps every Load callback for the test to answer, from any
// goroutine.
type heldLayoutStore struct {
	loads []func(KanbanLayout, bool, error)
}

func (s *heldLayoutStore) Load(done func(KanbanLayout, bool, error)) { s.loads = append(s.loads, done) }
func (s *heldLayoutStore) Save(_ KanbanLayout, done func(error))     { done(nil) }

func TestKanbanLayoutStoreAnswersOnUIGoroutine(t *testing.T) {
	store := &heldLayoutStore{}
	kb := NewKanban("kb")
	kb.SetColumns(hostLanes())
	kb.SetLayoutStore(store)
	finished := make(chan struct{})
	go func() {
		store.loads[0](storedLayout(), true, nil)
		close(finished)
	}()
	<-finished
	if got := kb.columns; !reflect.DeepEqual(got, hostLanes()) {
		t.Fatalf("an answer from another goroutine applied before Update: %#v", got)
	}
	kb.Update()
	if got := kb.Columns(); !reflect.DeepEqual(got, storedLayout().Lanes) {
		t.Fatalf("after Update shown = %#v, want the stored layout", got)
	}
}

func TestKanbanLayoutReplacedStoreIgnored(t *testing.T) {
	old := &heldLayoutStore{}
	kb := NewKanban("kb")
	kb.SetColumns(hostLanes())
	kb.SetLayoutStore(old)
	kb.SetLayoutStore(NewMemoryKanbanLayoutStore())
	old.loads[0](storedLayout(), true, nil)
	kb.Update()
	if got := kb.Columns(); !reflect.DeepEqual(got, hostLanes()) {
		t.Fatalf("a replaced store's late answer applied: %#v", got)
	}
	old.loads[0](KanbanLayout{}, false, errors.New("late"))
	if kb.LayoutError() != "" {
		t.Fatalf("a replaced store's late error read back: %q", kb.LayoutError())
	}
}

func TestKanbanLayoutLoadError(t *testing.T) {
	store := &heldLayoutStore{}
	kb := NewKanban("kb")
	kb.SetLayoutStore(store)
	store.loads[0](KanbanLayout{}, false, errors.New("offline"))
	if got := kb.LayoutError(); got != "offline" {
		t.Fatalf("LayoutError = %q, want the load error", got)
	}
}

// scopedSource is a KanbanSliceSource that records SetLaneValues calls.
type scopedSource struct {
	*KanbanSliceSource
	calls [][]data.Key
}

func (s *scopedSource) SetLaneValues(values []data.Key) {
	s.calls = append(s.calls, values)
}

func TestKanbanScopedSourceGetsLaneValues(t *testing.T) {
	kb := editorBoard()
	src := &scopedSource{KanbanSliceSource: NewKanbanSliceSource()}
	kb.SetSource(src)
	want := []data.Key{"a", "b", "c", "done"}
	if len(src.calls) != 1 || !reflect.DeepEqual(src.calls[0], want) {
		t.Fatalf("at bind SetLaneValues calls = %v, want one with %v", src.calls, want)
	}
	e := openLanes(kb)
	e.setTitle("doing", "Working")
	if len(src.calls) != 1 {
		t.Fatalf("a rename called SetLaneValues: %v", src.calls)
	}
	e.moveLane("doing", -1)
	if len(src.calls) != 1 {
		t.Fatalf("a lane move (same values) called SetLaneValues: %v", src.calls)
	}
	e.moveValue("x", "doing")
	if len(src.calls) != 2 || !reflect.DeepEqual(src.calls[1], []data.Key{"a", "b", "c", "done", "x"}) {
		t.Fatalf("after a value move SetLaneValues calls = %v, want a second with x", src.calls)
	}
}

func TestKanbanSettingsButtonFollowsVocabulary(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns(hostLanes())
	if kb.SettingsAvailable() || kb.settingsBtn.IsVisible() {
		t.Fatal("gear shown with nothing to edit")
	}
	kb.OpenSettings()
	if kb.settingsPop != nil {
		t.Fatal("Board settings opened with nothing to edit")
	}
	kb.SetValues([]KanbanValue{{Key: "todo", Label: "To Do"}})
	if !kb.SettingsAvailable() || !kb.settingsBtn.IsVisible() {
		t.Fatal("gear hidden with a vocabulary")
	}
	if got := kb.Values(); !reflect.DeepEqual(got, []KanbanValue{{Key: "todo", Label: "To Do"}}) {
		t.Fatalf("Values() = %v", got)
	}
	kb.syncBand()
	if !kb.band.IsVisible() {
		t.Fatal("band hidden while the gear shows")
	}
	kb.OpenSettings()
	if kb.settingsPop == nil || kb.settings == nil {
		t.Fatal("OpenSettings did not open Board settings")
	}
	kb.CloseSettings()
	if kb.settingsPop != nil {
		t.Fatal("CloseSettings left Board settings open")
	}
	kb.SetValues(nil)
	if kb.settingsBtn.IsVisible() {
		t.Fatal("gear shown after the vocabulary emptied")
	}
}

func TestKanbanLayoutMaxAgeRoundTrip(t *testing.T) {
	l := KanbanLayout{Lanes: []KanbanColumn{
		{Key: "q", Title: "Queued", WipLimit: 3, MaxAgeDays: 14, Values: []data.Key{"a", "b"}},
		{Key: "k", Title: "Key only"},
		{Key: "e", Title: "Emptied", MaxAgeDays: 1, Values: []data.Key{}},
	}}
	text := EncodeKanbanLayout(l)
	got, err := DecodeKanbanLayout(text)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !reflect.DeepEqual(got, l) {
		t.Fatalf("round trip = %#v, want %#v", got, l)
	}
	again := KanbanLayout{Lanes: copyKanbanColumns(l.Lanes)}
	if EncodeKanbanLayout(again) != text {
		t.Fatalf("equal layouts encode differently:\n%s\n%s", EncodeKanbanLayout(again), text)
	}
}

func TestKanbanLayoutMaxAgeOmittedAndLegacy(t *testing.T) {
	l := KanbanLayout{Lanes: []KanbanColumn{{Key: "q", Title: "Queued"}}}
	if text := EncodeKanbanLayout(l); strings.Contains(text, "maxAgeDays") {
		t.Fatalf("a layout with 0 encodes with maxAgeDays: %s", text)
	}
	got, err := DecodeKanbanLayout(`{"v":1,"lanes":[{"key":"q","title":"Queued"}]}`)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got.Lanes) != 1 || got.Lanes[0].MaxAgeDays != 0 {
		t.Fatalf("legacy text decodes with MaxAgeDays = %#v, want 0", got.Lanes)
	}
	got, err = DecodeKanbanLayout(`{"v":1,"lanes":[{"key":"q","maxAgeDays":-5}]}`)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Lanes[0].MaxAgeDays != 0 {
		t.Fatalf("negative maxAgeDays decodes as %d, want 0", got.Lanes[0].MaxAgeDays)
	}
	if cols := normalizeKanbanColumns([]KanbanColumn{{Key: "q", MaxAgeDays: -3}}); cols[0].MaxAgeDays != 0 {
		t.Fatalf("normalize stores negative MaxAgeDays as %d, want 0", cols[0].MaxAgeDays)
	}
	if cols := copyKanbanColumns([]KanbanColumn{{Key: "q", MaxAgeDays: 9}}); cols[0].MaxAgeDays != 9 {
		t.Fatalf("copy drops MaxAgeDays: %#v", cols)
	}
}

func TestKanbanLayoutDaysEditSavesAndPublishes(t *testing.T) {
	store := newCountingLayoutStore()
	kb := NewKanban("kb")
	kb.SetColumns(hostLanes())
	kb.SetLayoutStore(store)
	published := 0
	kb.SubscribeLayoutChanged(func(KanbanLayout) { published++ })
	kb.editLanes([]KanbanColumn{{Key: "todo", Title: "To Do", MaxAgeDays: 14}, {Key: "done", Title: "Done"}})
	if len(store.saves) != 1 {
		t.Fatalf("saves = %d, want 1 for a days edit", len(store.saves))
	}
	if published != 1 {
		t.Fatalf("published = %d, want 1 for a days edit", published)
	}
	if got := kb.Columns()[0].MaxAgeDays; got != 14 {
		t.Fatalf("shown MaxAgeDays = %d, want 14", got)
	}
	// The same days again change nothing.
	kb.editLanes([]KanbanColumn{{Key: "todo", Title: "To Do", MaxAgeDays: 14}, {Key: "done", Title: "Done"}})
	if len(store.saves) != 1 || published != 1 {
		t.Fatalf("a no-op days edit saved or published: saves=%d published=%d", len(store.saves), published)
	}
}

// ageScopedSource records both lane-value and lane-age calls.
type ageScopedSource struct {
	*KanbanSliceSource
	values [][]data.Key
	ages   []map[data.Key]time.Duration
}

func (s *ageScopedSource) SetLaneValues(values []data.Key) {
	s.values = append(s.values, values)
}

func (s *ageScopedSource) SetValueMaxAge(maxAge map[data.Key]time.Duration) {
	s.ages = append(s.ages, maxAge)
}

func ageMap(days map[data.Key]int) map[data.Key]time.Duration {
	out := map[data.Key]time.Duration{}
	for k, d := range days {
		out[k] = time.Duration(d) * 24 * time.Hour
	}
	return out
}

func TestKanbanAgeScopedSourceSync(t *testing.T) {
	kb := editorBoard()
	// Give the lanes caps: todo collects a and b for 7 days, done its key for
	// 14; doing has none.
	kb.SetColumns([]KanbanColumn{
		{Key: "todo", Title: "To Do", MaxAgeDays: 7, Values: []data.Key{"a", "b"}},
		{Key: "doing", Title: "Doing", Values: []data.Key{"c"}},
		{Key: "done", Title: "Done", MaxAgeDays: 14},
	})
	src := &ageScopedSource{KanbanSliceSource: NewKanbanSliceSource()}
	kb.SetSource(src)
	if !kb.LaneAgeAvailable() {
		t.Fatal("LaneAgeAvailable = false with an age-scoped source")
	}
	want := ageMap(map[data.Key]int{"a": 7, "b": 7, "done": 14})
	if len(src.ages) != 1 || !reflect.DeepEqual(src.ages[0], want) {
		t.Fatalf("at bind ages = %v, want one with %v", src.ages, want)
	}
	e := openLanes(kb)
	e.setTitle("doing", "Working")
	if len(src.ages) != 1 {
		t.Fatalf("a rename sent the caps: %v", src.ages)
	}
	e.moveLane("doing", -1)
	if len(src.ages) != 1 {
		t.Fatalf("a reorder sent the caps: %v", src.ages)
	}
	e.setLimit("doing", 5)
	if len(src.ages) != 1 {
		t.Fatalf("a limit edit sent the caps: %v", src.ages)
	}
	e.setMaxAge("doing", 3)
	want["c"] = 3 * 24 * time.Hour
	if len(src.ages) != 2 || !reflect.DeepEqual(src.ages[1], want) {
		t.Fatalf("after a days edit ages = %v, want a second with %v", src.ages, want)
	}
	// Moving a value between a capped and an uncapped lane sends again: x
	// joins doing's cap.
	e.moveValue("x", "doing")
	want["x"] = 3 * 24 * time.Hour
	if len(src.ages) != 3 || !reflect.DeepEqual(src.ages[2], want) {
		t.Fatalf("after a value move ages = %v, want a third with %v", src.ages, want)
	}
	// Uncap doing, then move a out of capped todo into it: a loses its cap.
	e.setMaxAge("doing", 0)
	delete(want, "c")
	delete(want, "x")
	if len(src.ages) != 4 || !reflect.DeepEqual(src.ages[3], want) {
		t.Fatalf("after uncapping doing ages = %v, want a fourth with %v", src.ages, want)
	}
	e.moveValue("a", "doing")
	delete(want, "a")
	if len(src.ages) != 5 || !reflect.DeepEqual(src.ages[4], want) {
		t.Fatalf("after moving a capped value to an uncapped lane ages = %v, want a fifth with %v", src.ages, want)
	}
}

func TestKanbanPlainSourceIsNeverAskedForAge(t *testing.T) {
	kb := editorBoard()
	kb.SetSource(NewKanbanSliceSource())
	if kb.LaneAgeAvailable() {
		t.Fatal("LaneAgeAvailable = true with a plain KanbanSliceSource")
	}
	kb2 := editorBoard()
	if kb2.LaneAgeAvailable() {
		t.Fatal("LaneAgeAvailable = true with no source")
	}
}
