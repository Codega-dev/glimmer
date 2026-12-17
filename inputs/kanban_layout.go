package inputs

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ricochet2200/glimmer/data"
)

// Values and lanes: a card's Column is its value, and a lane collects the
// values KanbanColumn.Values lists. A lane that lists none (Values nil)
// collects its own Key; a lane whose list is empty but not nil — one the
// lane editor emptied, or an added lane — collects nothing.
// laneOf is the one answer to "which lane shows this value": ColumnCards,
// WipCount, the reconcile, dropSlot and wipBlocked all group through it.

// laneOf reports the lane that collects value, or false when no lane does.
func (kb *Kanban) laneOf(value data.Key) (data.Key, bool) {
	lane, ok := kb.valueLane[value]
	return lane, ok
}

// laneFirstValue is the value a card takes when a local move drops it into
// lane: the lane's first collected value, or the lane key itself.
func (kb *Kanban) laneFirstValue(lane data.Key) data.Key {
	for _, col := range kb.columns {
		if col.Key == lane {
			if vals := collectedValues(col); len(vals) > 0 {
				return vals[0]
			}
			return col.Key
		}
	}
	return lane
}

// collectedValues lists the values col collects: its Values, or its Key when
// Values is nil.
func collectedValues(col KanbanColumn) []data.Key {
	if col.Values == nil {
		return []data.Key{col.Key}
	}
	return col.Values
}

// setShownColumns replaces the shown lanes with a normalised copy of cols and
// rebuilds the value index. Normalising keeps a value with the first lane
// that lists it and drops it from later lanes, so a value is collected by at
// most one lane.
func (kb *Kanban) setShownColumns(cols []KanbanColumn) {
	kb.columns = normalizeKanbanColumns(cols)
	kb.valueLane = make(map[data.Key]data.Key, len(kb.columns))
	for _, col := range kb.columns {
		for _, v := range collectedValues(col) {
			if _, taken := kb.valueLane[v]; !taken {
				kb.valueLane[v] = col.Key
			}
		}
	}
	kb.syncLaneValues(false)
	kb.syncLaneAge(false)
}

// laneValueSet is every value some lane collects, sorted, so two
// arrangements collecting the same values compare equal whatever their lane
// order.
func (kb *Kanban) laneValueSet() []data.Key {
	out := make([]data.Key, 0, len(kb.valueLane))
	for v := range kb.valueLane {
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}

// syncLaneValues tells a bound KanbanValueScopedSource the collected values:
// always when force (a fresh bind), otherwise only when the set changed since
// it was last sent.
func (kb *Kanban) syncLaneValues(force bool) {
	scoped, ok := kb.source.(KanbanValueScopedSource)
	if !ok {
		return
	}
	set := kb.laneValueSet()
	if !force && slices.Equal(set, kb.laneValuesSent) {
		return
	}
	kb.laneValuesSent = set
	scoped.SetLaneValues(append([]data.Key(nil), set...))
}

// laneAgeMap is the per-value cap for the shown lanes: each collected value
// takes the MaxAgeDays of the lane that collects it, in days. Values with no
// cap are absent; nil means no caps.
func (kb *Kanban) laneAgeMap() map[data.Key]time.Duration {
	var out map[data.Key]time.Duration
	for _, col := range kb.columns {
		if col.MaxAgeDays <= 0 {
			continue
		}
		d := time.Duration(col.MaxAgeDays) * 24 * time.Hour
		for _, v := range collectedValues(col) {
			// A value is collected by at most one lane; only the lane the
			// index names may speak for it.
			if lane, ok := kb.valueLane[v]; !ok || lane != col.Key {
				continue
			}
			if out == nil {
				out = map[data.Key]time.Duration{}
			}
			out[v] = d
		}
	}
	return out
}

// laneAgeEqual reports whether two cap maps hold the same caps.
func laneAgeEqual(a, b map[data.Key]time.Duration) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}

// syncLaneAge tells a bound KanbanAgeScopedSource the per-value caps: always
// when force (a fresh bind), otherwise only when the caps changed since they
// were last sent. A rename, a reorder or a limit edit leaves the map equal,
// so it is not sent again.
func (kb *Kanban) syncLaneAge(force bool) {
	scoped, ok := kb.source.(KanbanAgeScopedSource)
	if !ok {
		return
	}
	m := kb.laneAgeMap()
	if !force && laneAgeEqual(m, kb.laneAgeSent) {
		return
	}
	var sent map[data.Key]time.Duration
	for k, v := range m {
		if sent == nil {
			sent = make(map[data.Key]time.Duration, len(m))
		}
		sent[k] = v
	}
	kb.laneAgeSent = sent
	var give map[data.Key]time.Duration
	for k, v := range sent {
		if give == nil {
			give = make(map[data.Key]time.Duration, len(sent))
		}
		give[k] = v
	}
	scoped.SetValueMaxAge(give)
}

// LaneAgeAvailable reports whether the bound source can apply lane age caps:
// true exactly when it implements KanbanAgeScopedSource.
func (kb *Kanban) LaneAgeAvailable() bool {
	_, ok := kb.source.(KanbanAgeScopedSource)
	return ok
}

// normalizeKanbanColumns deep-copies cols, dropping every value an earlier
// lane already collects (listed, or as its own key when Values is nil). A
// lane whose every value was dropped keeps an empty, non-nil list: it
// collects nothing rather than falling back to its key. Negative MaxAgeDays
// are stored as 0.
func normalizeKanbanColumns(cols []KanbanColumn) []KanbanColumn {
	out := make([]KanbanColumn, 0, len(cols))
	seen := map[data.Key]bool{}
	for _, col := range cols {
		c := col
		if c.MaxAgeDays < 0 {
			c.MaxAgeDays = 0
		}
		if col.Values == nil {
			seen[col.Key] = true
			out = append(out, c)
			continue
		}
		c.Values = make([]data.Key, 0, len(col.Values))
		for _, v := range col.Values {
			if seen[v] {
				continue
			}
			seen[v] = true
			c.Values = append(c.Values, v)
		}
		out = append(out, c)
	}
	return out
}

// copyKanbanColumns deep-copies cols, Values and MaxAgeDays included.
func copyKanbanColumns(cols []KanbanColumn) []KanbanColumn {
	if cols == nil {
		return nil
	}
	out := make([]KanbanColumn, len(cols))
	for i, c := range cols {
		out[i] = c
		if c.Values != nil {
			out[i].Values = append(make([]data.Key, 0, len(c.Values)), c.Values...)
		}
	}
	return out
}

// KanbanValue is one entry of a board's vocabulary: a value a card's Column
// may hold and the text the lane editor shows for it.
//
// **invariant:** none — see Kanban.
type KanbanValue struct {
	Key   data.Key
	Label string
}

// SetValues replaces the vocabulary: every value a card may hold, in the
// order the host gives them, with the text to show for each. The board uses
// it only for Board settings' Lanes tab, which lists the values no lane
// collects and shows each by its label.
func (kb *Kanban) SetValues(values []KanbanValue) {
	kb.values = append([]KanbanValue(nil), values...)
	kb.syncSettings()
}

// Values returns a copy of the vocabulary in host order.
func (kb *Kanban) Values() []KanbanValue {
	return append([]KanbanValue(nil), kb.values...)
}

// valueLabel is the text shown for value: its vocabulary label, or the key
// itself for a value the vocabulary does not hold.
func (kb *Kanban) valueLabel(value data.Key) string {
	for _, v := range kb.values {
		if v.Key == value && v.Label != "" {
			return v.Label
		}
	}
	return string(value)
}

// KanbanLayout is a person's board arrangement: the lanes in order, each
// with the values it collects, and the card fields the tiles show.
//
// **invariant:** none — see Kanban.
type KanbanLayout struct {
	Lanes []KanbanColumn
	Card  KanbanCardLayout
}

// KanbanCardLayout is the person's choice of what a card shows and how.
//
// **invariant:** Fields nil means no choice — the vocabulary's Shown
// fields show; a non-nil list, empty included, is the choice, and only its
// keys the vocabulary still declares show, in vocabulary order.
// **invariant:** ColorBy is a card-field key or "" for none; a key the
// vocabulary does not declare colours nothing, exactly as "". Compact false
// is the comfortable tile.
type KanbanCardLayout struct {
	Fields []string
	// ColorBy is the field whose value colours a card's leading stripe;
	// "" for none.
	ColorBy string
	// Compact tightens the tile's padding. With no field choice (Fields
	// nil) it also drops the field caption and the progress; a choice shows
	// its fields, with progress on the body row instead of under it.
	Compact bool
}

// kanbanLayoutVersion is the EncodeKanbanLayout text version.
const kanbanLayoutVersion = 1

type kanbanLaneWire struct {
	Key        string `json:"key"`
	Title      string `json:"title,omitempty"`
	WipLimit   int    `json:"wipLimit,omitempty"`
	MaxAgeDays int    `json:"maxAgeDays,omitempty"`
	// Tone is the lane tone as a word (kanbanToneWord), omitted for neutral.
	Tone string `json:"tone,omitempty"`
	// Values is a pointer so a lane that lists no values (nil, collects its
	// key) and one whose list is empty (collects nothing) stay apart.
	Values *[]string `json:"values,omitempty"`
}

// kanbanCardWire is the card part of the layout, omitted while every part
// is zero. Fields is a pointer so an empty choice ([]) stays apart from none
// (omitted); colorBy and compact are omitted when zero.
type kanbanCardWire struct {
	Fields  *[]string `json:"fields,omitempty"`
	ColorBy string    `json:"colorBy,omitempty"`
	Compact bool      `json:"compact,omitempty"`
}

type kanbanLayoutWire struct {
	V     int              `json:"v"`
	Lanes []kanbanLaneWire `json:"lanes"`
	Card  *kanbanCardWire  `json:"card,omitempty"`
}

// kanbanToneWord is tone's layout word: "info", "success", "warning",
// "error" or "primary"; "" for neutral, so the wire omits it.
func kanbanToneWord(tone Tone) string {
	return tone.String()
}

// kanbanToneFromWord reads a layout word back; an empty or unknown word is
// neutral.
func kanbanToneFromWord(word string) Tone {
	return ParseTone(word)
}

// EncodeKanbanLayout produces versioned JSON text that is canonical: equal
// layouts encode to equal text.
func EncodeKanbanLayout(l KanbanLayout) string {
	w := kanbanLayoutWire{V: kanbanLayoutVersion, Lanes: make([]kanbanLaneWire, 0, len(l.Lanes))}
	for _, col := range l.Lanes {
		lw := kanbanLaneWire{Key: string(col.Key), Title: col.Title, WipLimit: col.WipLimit, MaxAgeDays: col.MaxAgeDays, Tone: kanbanToneWord(col.Tone)}
		if col.Values != nil {
			vals := make([]string, len(col.Values))
			for i, v := range col.Values {
				vals[i] = string(v)
			}
			lw.Values = &vals
		}
		w.Lanes = append(w.Lanes, lw)
	}
	if l.Card.Fields != nil || l.Card.ColorBy != "" || l.Card.Compact {
		w.Card = &kanbanCardWire{ColorBy: l.Card.ColorBy, Compact: l.Card.Compact}
		if l.Card.Fields != nil {
			fields := append(make([]string, 0, len(l.Card.Fields)), l.Card.Fields...)
			w.Card.Fields = &fields
		}
	}
	b, err := json.Marshal(w)
	if err != nil {
		return ""
	}
	return string(b)
}

// DecodeKanbanLayout reads EncodeKanbanLayout text back. An unknown version
// or malformed JSON errors.
func DecodeKanbanLayout(s string) (KanbanLayout, error) {
	var w kanbanLayoutWire
	if err := json.Unmarshal([]byte(strings.TrimSpace(s)), &w); err != nil {
		return KanbanLayout{}, fmt.Errorf("kanban layout: %w", err)
	}
	if w.V != kanbanLayoutVersion {
		return KanbanLayout{}, fmt.Errorf("kanban layout: unknown version %d", w.V)
	}
	var l KanbanLayout
	for _, lw := range w.Lanes {
		col := KanbanColumn{Key: data.Key(lw.Key), Title: lw.Title, WipLimit: lw.WipLimit, MaxAgeDays: lw.MaxAgeDays, Tone: kanbanToneFromWord(lw.Tone)}
		if col.MaxAgeDays < 0 {
			col.MaxAgeDays = 0
		}
		if lw.Values != nil {
			col.Values = make([]data.Key, len(*lw.Values))
			for i, v := range *lw.Values {
				col.Values[i] = data.Key(v)
			}
		}
		l.Lanes = append(l.Lanes, col)
	}
	if w.Card != nil {
		if w.Card.Fields != nil {
			l.Card.Fields = append(make([]string, 0, len(*w.Card.Fields)), *w.Card.Fields...)
		}
		l.Card.ColorBy, l.Card.Compact = w.Card.ColorBy, w.Card.Compact
	}
	return l, nil
}

// KanbanLayoutStore is the host's storage for one board's arrangement for one person.
// done fires exactly once per call and may fire on any goroutine.
//
// The board only queues what arrives and applies it on the UI goroutine on
// the next frame (Update drains the queue), so a background store needs no
// marshalling; a synchronous store settles inside the call that issued it.
//
// **invariant:** each Load and Save calls its done exactly once, with either a
// result or an error; a Load after a successful Save reports that layout.
type KanbanLayoutStore interface {
	Load(done func(layout KanbanLayout, found bool, err error))
	Save(layout KanbanLayout, done func(error))
}

// SetLayoutStore installs the host's storage for this board's arrangement and
// loads from it at once; nil removes it and leaves the shown lanes as they
// are. A loaded layout replaces the shown lanes, and from then on — as after
// any Board settings edit — SetColumns no longer changes them. Without
// a store Board settings still works and the arrangement lasts for the life
// of the widget.
//
// **invariant:** replacing the store drops every stale answer: each queued
// result carries its install generation and older ones are ignored.
func (kb *Kanban) SetLayoutStore(store KanbanLayoutStore) {
	kb.layoutGen++
	kb.layoutMu.Lock()
	kb.layoutPending = nil
	kb.layoutMu.Unlock()
	kb.layoutStore = store
	kb.layoutErr = ""
	if store != nil {
		gen := kb.layoutGen
		store.Load(func(l KanbanLayout, found bool, err error) {
			kb.enqueueLayout(func() { kb.onLayoutLoad(gen, l, found, err) })
		})
	}
	kb.drainLayout()
	kb.syncSettings()
}

// LayoutError is the last load or save error, or "" when there is none. A
// later success clears it.
func (kb *Kanban) LayoutError() string {
	kb.drainLayout()
	return kb.layoutErr
}

// SubscribeLayoutChanged registers fn for changes to the shown lanes or the
// card layout (shown fields, colour by, density) made through the layout
// store, Board settings, SetShownCardFields, SetCardColorBy or
// SetCardCompact; fn receives the new layout.
func (kb *Kanban) SubscribeLayoutChanged(fn func(KanbanLayout)) func() {
	return kb.layoutPub.Subscribe(fn)
}

// currentLayout is the shown arrangement.
func (kb *Kanban) currentLayout() KanbanLayout {
	return KanbanLayout{Lanes: copyKanbanColumns(kb.columns), Card: kb.cardLayout()}
}

// cardLayout is the shown card part of the arrangement: the field choice,
// the colour-by key and the density.
func (kb *Kanban) cardLayout() KanbanCardLayout {
	return KanbanCardLayout{Fields: cloneChoice(kb.cardChoice), ColorBy: kb.cardColorBy, Compact: kb.cardCompact}
}

// cloneChoice copies a field choice, keeping nil apart from empty.
func cloneChoice(keys []string) []string {
	if keys == nil {
		return nil
	}
	return append(make([]string, 0, len(keys)), keys...)
}

// onLayoutLoad applies a Load answer on the UI goroutine.
func (kb *Kanban) onLayoutLoad(gen int, l KanbanLayout, found bool, err error) {
	if gen != kb.layoutGen {
		return
	}
	if err != nil {
		kb.layoutErr = err.Error()
		kb.syncSettings()
		return
	}
	kb.layoutErr = ""
	if found {
		kb.layoutApplied = true
		kb.showLayout(l)
	}
	kb.syncSettings()
}

// showLayout makes l the shown arrangement — its lanes and its card part
// (the field choice, the colour-by key and the density) — and reports
// whether that changed it; a change re-renders the tiles it touches,
// reconciles, re-syncs the settings and publishes the layout.
func (kb *Kanban) showLayout(l KanbanLayout) bool {
	before := EncodeKanbanLayout(kb.currentLayout())
	kb.changeCardFields(func() {
		kb.cardChoice = normalizeChoice(l.Card.Fields)
		kb.cardColorBy, kb.cardCompact = l.Card.ColorBy, l.Card.Compact
	})
	kb.setShownColumns(l.Lanes)
	after := kb.currentLayout()
	if EncodeKanbanLayout(after) == before {
		return false
	}
	kb.reconcile()
	kb.syncSettings()
	kb.layoutPub.Publish(after)
	return true
}

// editLanes applies an edit from the lane editor: cols become the shown
// lanes and, when they changed and a store is installed, are saved once.
func (kb *Kanban) editLanes(cols []KanbanColumn) {
	kb.drainLayout()
	kb.layoutApplied = true
	if kb.showLayout(KanbanLayout{Lanes: cols, Card: kb.cardLayout()}) {
		kb.saveLayout()
	}
}

// ShownCardFields answers the keys of the card fields the tiles show, in
// vocabulary order: the person's choice when there is one, else the
// vocabulary's Shown fields. A chosen key the vocabulary no longer declares
// is dropped.
func (kb *Kanban) ShownCardFields() []string {
	kb.drainLayout()
	return kb.shownCardFieldKeys()
}

// shownCardFieldKeys is ShownCardFields without the drain.
func (kb *Kanban) shownCardFieldKeys() []string {
	out := make([]string, 0, len(kb.cardFields))
	for _, f := range kb.cardFields {
		if kb.cardFieldShown(f) {
			out = append(out, f.Key)
		}
	}
	return out
}

// SetShownCardFields records keys as the person's choice of the card fields
// the tiles show (a nil or empty keys shows none), the way a lane edit
// applies: the tiles show it at once, with no source fetch, and when it
// changed the arrangement it is saved once to the store, if any, and
// published on SubscribeLayoutChanged. Order is the vocabulary's, not
// keys'; a key given twice counts once.
func (kb *Kanban) SetShownCardFields(keys []string) {
	choice := normalizeChoice(keys)
	if choice == nil {
		choice = []string{}
	}
	kb.editCard(func(c *KanbanCardLayout) { c.Fields = choice })
}

// SetCardColorBy records key as the field whose value colours a card's
// leading stripe ("" for none), the way SetShownCardFields applies: the
// tiles show it at once, and when it changed the arrangement it is saved
// once and published once. A key the vocabulary does not declare colours
// nothing, as "".
func (kb *Kanban) SetCardColorBy(key string) {
	kb.editCard(func(c *KanbanCardLayout) { c.ColorBy = key })
}

// SetCardCompact records the tile density: compact tightens the padding and,
// with no field choice, drops the field caption and the progress; a choice
// keeps its fields showing, with progress on the body row instead of under
// it. It applies the way SetShownCardFields does: shown at once, saved once
// and published once when it changed the arrangement.
func (kb *Kanban) SetCardCompact(compact bool) {
	kb.editCard(func(c *KanbanCardLayout) { c.Compact = compact })
}

// editCard applies fn to a copy of the card part of the arrangement as the
// person's edit: shown at once and, when it changed the arrangement, saved
// once and published once.
func (kb *Kanban) editCard(fn func(*KanbanCardLayout)) {
	kb.drainLayout()
	card := kb.cardLayout()
	fn(&card)
	kb.layoutApplied = true
	if kb.showLayout(KanbanLayout{Lanes: kb.columns, Card: card}) {
		kb.saveLayout()
	}
}

// colorByField is the declared field the stripe colours by, false while the
// colour-by key is "" or names no declared field.
func (kb *Kanban) colorByField() (KanbanCardField, bool) {
	if kb.cardColorBy == "" {
		return KanbanCardField{}, false
	}
	for _, f := range kb.cardFields {
		if f.Key == kb.cardColorBy {
			return f, true
		}
	}
	return KanbanCardField{}, false
}

// normalizeChoice copies a field choice without repeated keys, keeping nil
// apart from empty.
func normalizeChoice(keys []string) []string {
	if keys == nil {
		return nil
	}
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out
}

// saveLayout hands the shown arrangement to the store, if any; the answer
// lands through the queue.
func (kb *Kanban) saveLayout() {
	st := kb.layoutStore
	if st == nil {
		return
	}
	gen := kb.layoutGen
	st.Save(kb.currentLayout(), func(err error) {
		kb.enqueueLayout(func() {
			if gen != kb.layoutGen {
				return
			}
			if err != nil {
				kb.layoutErr = err.Error()
			} else {
				kb.layoutErr = ""
			}
			kb.syncSettings()
		})
	})
	kb.drainLayout()
}

// enqueueLayout queues a store answer for the UI goroutine. Safe from any
// goroutine; drainLayout applies the queue.
func (kb *Kanban) enqueueLayout(fn func()) {
	kb.layoutMu.Lock()
	kb.layoutPending = append(kb.layoutPending, fn)
	kb.layoutMu.Unlock()
}

// drainLayout applies every queued store answer, in order, until the queue
// is empty. Reentrant-safe: a nested call during a drain is a no-op and the
// outer loop picks the new work up.
func (kb *Kanban) drainLayout() {
	if kb.layoutDraining {
		return
	}
	kb.layoutDraining = true
	defer func() { kb.layoutDraining = false }()
	for {
		kb.layoutMu.Lock()
		if len(kb.layoutPending) == 0 {
			kb.layoutMu.Unlock()
			return
		}
		q := kb.layoutPending
		kb.layoutPending = nil
		kb.layoutMu.Unlock()
		for _, fn := range q {
			fn()
		}
	}
}

// NewMemoryKanbanLayoutStore returns the synchronous in-memory
// KanbanLayoutStore for tests and shots: done fires inline on the caller's
// goroutine. Safe for concurrent use.
func NewMemoryKanbanLayoutStore() *MemoryKanbanLayoutStore {
	return &MemoryKanbanLayoutStore{}
}

// MemoryKanbanLayoutStore is the synchronous in-memory KanbanLayoutStore.
// See NewMemoryKanbanLayoutStore.
//
// **invariant:** Load reports found only after a Save; what it returns
// equals the last layout saved.
type MemoryKanbanLayoutStore struct {
	mu    sync.Mutex
	text  string
	found bool
}

// Load implements KanbanLayoutStore.
func (s *MemoryKanbanLayoutStore) Load(done func(KanbanLayout, bool, error)) {
	s.mu.Lock()
	text, found := s.text, s.found
	s.mu.Unlock()
	if !found {
		done(KanbanLayout{}, false, nil)
		return
	}
	l, err := DecodeKanbanLayout(text)
	done(l, err == nil, err)
}

// Save implements KanbanLayoutStore.
func (s *MemoryKanbanLayoutStore) Save(l KanbanLayout, done func(error)) {
	s.mu.Lock()
	s.text, s.found = EncodeKanbanLayout(l), true
	s.mu.Unlock()
	done(nil)
}

// changeCardFields applies change, a change to the card-field vocabulary or
// to the card part of the person's arrangement (shown fields, colour by,
// density), then re-renders every kept tile whose look it changed: the body
// when its shown values, the density or the presence of a field choice
// changed, the stripe and padding
// (syncTileLook) always — in place, the tile staying the same *Card, and
// with no source fetch.
func (kb *Kanban) changeCardFields(change func()) {
	before := make(map[data.Key]kanbanTileLook, len(kb.tileByKey))
	for key := range kb.tileByKey {
		before[key] = kb.tileLook(kb.tileCards[key])
	}
	change()
	changed := false
	for key, tile := range kb.tileByKey {
		card := kb.tileCards[key]
		was, now := before[key], kb.tileLook(card)
		if was.equal(now) {
			continue
		}
		if !slices.Equal(was.vals, now.vals) || was.compact != now.compact || was.chosen != now.chosen {
			kb.fillBody(tile, card)
		}
		kb.syncTileLook(tile, card)
		changed = true
	}
	if changed {
		kb.Repaint()
	}
}
