package inputs

import (
	"slices"
	"sync"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// KanbanCard is one board card. Pure data — no domain fields — so a
// caller projects its own rows onto it. Column is the card's value: the
// board shows the card in the lane that collects that value (see
// KanbanColumn.Values).
//
// **invariant:** none — see Kanban.
type KanbanCard struct {
	Key    data.Key
	Column data.Key
	Title  string
	Badge  string
	// BadgeTone colours the badge chip with the tone's soft pair; the zero
	// value is neutral.
	BadgeTone Tone
	Labels    []string
	Assignees []string
	// Icon is a theme icon name shown before the title, in the Primary colour;
	// empty for none.
	Icon string
	// IconLabel is what the icon stands for (a kind, a category), shown as
	// the icon's hover text. Empty means no hover text. It is not shown
	// when Icon is empty.
	IconLabel string
	// Values are the card's values for the fields the board declares
	// (SetCardFields), at most one per key (the first wins). A value whose
	// key the board does not declare is never shown.
	Values []KanbanCardValue
	// Access is the card's row access (mirroring data.Row.Access).
	// The zero value (AccessWrite) is draggable; AccessRead or
	// AccessHidden refuses StartDrag.
	Access core.Access
}

// KanbanCardField declares one optional fact a card may show. The host
// names it and says what it means; the board gives no key a meaning, it
// only shows the values of the fields that are switched on.
//
// **invariant:** Key is unique within a board's vocabulary (SetCardFields
// keeps the first of a duplicate); Shown is only the default, used while
// the person has made no choice (KanbanLayout.Card.Fields nil).
type KanbanCardField struct {
	Key   string // unique within the board
	Label string // what the settings and the hover text call it
	Shown bool   // shown until the person chooses otherwise
}

// KanbanCardValue is one card's value for one declared field.
//
// **invariant:** Progress is read only when HasProgress; a value with
// progress shows as a bar row (its Text beside the bar, not in the card's
// caption), one without as a part of the caption, and an empty Text adds
// nothing to the caption.
type KanbanCardValue struct {
	Key         string
	Text        string  // what the card shows; empty shows nothing
	Tone        Tone    // colours a progress bar; later, the card's stripe
	Progress    float64 // 0..1, read only when HasProgress
	HasProgress bool
}

// KanbanColumn is one board lane. Values lists the card values the lane
// collects; empty (nil) means the lane collects exactly its own Key, so a
// board whose lanes name no Values groups cards by lane key, as before. An
// empty but non-nil list collects nothing (a lane the lane editor emptied).
// A value is collected by at most one lane. WipLimit caps the lane (0 = uncapped);
// over-limit lanes mark their header count, and the board refuses drops
// that would breach the cap before any move action runs — the widget owns
// the cap, not the move source. MaxAgeDays caps how long a card stays in the
// lane after it last changed (0 = no cap): the lane collects the value but
// the board shows the card for that many days only. The board never measures
// age itself: it hands the cap to a KanbanAgeScopedSource, and without one
// the number has no effect and the lane editor does not offer it.
//
// **invariant:** none — see Kanban.
type KanbanColumn struct {
	Key      data.Key
	Title    string
	WipLimit int
	// MaxAgeDays caps how long cards this lane collects are shown after they
	// last changed, in whole days (0 = no cap). What "changed" means is the
	// source's.
	MaxAgeDays int
	// Tone colours the lane: its accent bar takes the tone's solid colour
	// and its count chip the soft pair. The zero value is neutral.
	Tone Tone
	// Values are the card values this lane collects, in order; nil
	// collects Key alone, empty but non-nil collects nothing.
	Values []data.Key
}

// KanbanCardMapping names the record fields a projector reads when
// turning records into KanbanCards. Dotted record paths ("assignee.name"
// style, as a record formatter resolves them); empty means the
// projector's default for that slot. It is pure config — declared as a
// Build() literal the way Tree columns are — so the file says *which*
// fields feed the card slots while the code that binds the data owns
// *how* records render and write back.
//
// **invariant:** none — see Kanban.
type KanbanCardMapping struct {
	TitleField     string
	BadgeField     string
	LabelsField    string
	AssigneesField string
	ColumnField    string
	IconField      string
	IconLabelField string
}

// Kanban is a drag-and-drop board: a row of lanes, one per column, each a
// SurfaceLow surface with a tone accent bar and a header (title and a count
// chip) over a body of tiles. A tile is a selectable, Elevated Card in the
// SurfaceHighest tone: a head row holding the icon (when
// the card has one) and then the title on one line, then a row of the badge
// chip in its tone's soft pair, the label chips, a caption of the card's
// shown field values and the assignee avatars, then one progress bar row per
// shown value that carries progress. Which fields exist is the host's
// (SetCardFields) and which show the person's (SetShownCardFields); the board
// gives no field a meaning. Columns render
// even when empty — they say "No cards" — so they stay drop targets.
//
// What a column and a card mean lives one layer up, deliberately: the
// caller maps its values to lanes (KanbanColumns) and its records to KanbanCards,
// and implements KanbanMoveSource to decide whether a move is allowed and
// to persist it. The board moves pixels; the caller decides legality.
//
// One shape: the board. It fills the space it is given. Above the lanes sits
// a band with a leading and a trailing slot that takes no space while empty.
// Each lane's body scrolls vertically inside its column while the header stays
// put; lanes are at least Space(60) wide and share spare width equally, and
// the row of lanes scrolls sideways when they do not fit. A lane builds tiles
// for its first LaneLimit cards and offers "Show N more" for the rest. Tiles
// and lanes are kept across changes, so a live board keeps its scroll
// positions and hover state. Clicking a tile selects it (SubscribeCardClicked); with the board
// focused the arrow keys move the selection, Enter or a double-click
// activates a card (SubscribeCardActivated) and Esc clears the selection.
//
// **invariant:** children are exactly the band and the lanes row; the lanes
// row holds one lane per entry of columns, in order; inside a lane the body
// holds the tiles of the lane's shown cards (all of them, or the first
// LaneLimit until the lane is expanded) in cards order — plus the drop
// target rows only while a card drag is active. A lane holding no card
// while the board awaits its first answer from a bound source is a loading
// lane: its body holds two Skeleton placeholders instead, its count chip
// is hidden and it shows no "No cards" label.
// **invariant:** SetColumns, SetCards, a source fetch and every source
// change reconcile by key: a lane whose column key is still shown and a
// tile whose card key is still shown are the same widgets before and after
// (a tile across a move to another lane too); only widgets for new keys are
// built and only those for vanished keys removed.
// **invariant:** a card shows in the one lane that collects its Column
// value (laneOf); a value is collected by at most one lane (SetColumns
// keeps the first lane that lists it). A card whose value no lane collects
// renders in no lane but stays in Cards() (the arrangement dropped a lane,
// not the data).
// **invariant:** with a move source registered the board never permutes
// on drop — the source echo is the only writer (fire-and-reconcile).
type Kanban struct {
	*core.BaseWidget

	// GapMult overrides the inter-lane and inter-card gaps as a Space
	// multiple; 0 derives theme.GapUnitDefault.
	GapMult int

	// LaneLimit caps the tiles a lane builds (0 = no limit): a lane shows its
	// first LaneLimit cards and a "Show N more" button under them that shows
	// the rest. Set via SetLaneLimit.
	LaneLimit int

	// variant is the board shape (SetVariant / Variant).
	variant KanbanVariant

	// columns are the shown lanes, values deduplicated; valueLane maps
	// each collected value to the lane that collects it (laneOf).
	columns   []KanbanColumn
	valueLane map[data.Key]data.Key
	cards     []KanbanCard
	// layoutApplied is set once a stored layout was loaded or an edit
	// applied: from then on the arrangement is the person's, and SetColumns
	// is ignored.
	layoutApplied bool
	// layoutStore is the host's storage for the arrangement (SetLayoutStore).
	// Its done callbacks may fire on any goroutine, so they only enqueue into
	// layoutPending; drainLayout applies the queue on the UI goroutine, from
	// Update and first in every public layout method. layoutGen drops the
	// answers of a replaced store.
	layoutStore    KanbanLayoutStore
	layoutGen      int
	layoutMu       sync.Mutex
	layoutPending  []func()
	layoutDraining bool
	// layoutErr is the last load or save error ("" when none).
	layoutErr string
	// layoutPub fires after the shown arrangement changes through the store,
	// Board settings or the card-layout setters (SubscribeLayoutChanged).
	layoutPub core.Publisher[KanbanLayout]
	// cardFields is the card-field vocabulary (SetCardFields), keys unique,
	// in host order; cardChoice is the person's choice of the keys that
	// show (nil while there is none, and the fields' Shown defaults apply).
	// See kanban_layout.go (ShownCardFields).
	cardFields []KanbanCardField
	cardChoice []string
	// cardColorBy is the person's colour-by key ("" for none) and
	// cardCompact their density (KanbanCardLayout); see SetCardColorBy and
	// SetCardCompact.
	cardColorBy string
	cardCompact bool
	// lookTheme is the theme the tiles' looks were last applied under
	// (syncLookTheme).
	lookTheme *theme.Theme
	// values is the vocabulary: every value a card may hold, in host
	// order, with its label (SetValues). Only Board settings' Lanes tab reads it.
	values []KanbanValue

	// mapping names the record fields feeding card slots in bound mode.
	// Zero value = projector defaults. Set via SetCardMapping; do not
	// assign directly.
	mapping KanbanCardMapping

	// source, when set via SetSource, drives the cards instead of the
	// cards slice (which then mirrors the last fetch). Columns still come
	// from SetColumns or the layout — they are lanes, not rows. See kanban_source.go. Do not
	// assign directly.
	source      KanbanSource
	sourceUnsub func()
	fetch       data.FetchState
	// laneValuesSent is the collected value set (sorted) last handed to a
	// KanbanValueScopedSource, so an unchanged set is not sent again.
	laneValuesSent []data.Key
	// laneAgeSent is the per-value cap last handed to a
	// KanbanAgeScopedSource, so an unchanged map is not sent again.
	laneAgeSent map[data.Key]time.Duration

	moveSource KanbanMoveSource
	// Movable gates card drags: false makes StartDrag refuse and no drop
	// target accept a card. True from NewKanban; set via SetMovable.
	// Catalog Feature "Cards can be moved".
	Movable  bool
	selected data.Key
	selPub   core.Publisher[data.Key]
	// clickPub fires a card key on every click on its tile, after the click
	// selected it. Subscribe via SubscribeCardClicked.
	clickPub core.Publisher[data.Key]
	// activatePub fires a card key on a double-click on its tile and on
	// Enter while it is selected. Subscribe via SubscribeCardActivated.
	activatePub core.Publisher[data.Key]
	// EmptyIcon, EmptyTitle, EmptyHint and EmptyAction configure the
	// EmptyState the board shows in place of an empty body; see
	// kanban_empty.go. Nothing shows while EmptyTitle is empty.

	// EmptyIcon is the icon name shown above the empty state's title
	// ("inbox" by default, set by NewKanban; empty hides the icon).
	EmptyIcon string
	// EmptyTitle is the bold headline of the empty state. Nothing shows
	// while it is empty; set, the empty state fills the board's body while
	// no lane holds a card, loading is finished and no filter is active.
	EmptyTitle string
	// EmptyHint is the muted sentence under the empty state's title; "" hides it.
	EmptyHint string
	// EmptyAction is the label of the empty state's Filled action button,
	// with an add icon; "" hides the button. A click publishes the
	// EmptyAction signal.
	EmptyAction string
	// empty is the owned empty-state slot, built on first use (emptyStateFor)
	// and parented to the board; its publisher re-publishes the action.
	empty emptySlot
	// fetchDone reports whether the board holds its complete card set: true
	// for static cards (SetCards) and once a bound source's fetch answered,
	// false while a fetch is in flight. The empty state shows only while
	// this is true, so a board still loading shows no empty state yet.
	fetchDone bool
	// awaitingFirst reports whether the board is awaiting its first answer
	// from the current source binding: true from SetSource(non-nil) until
	// the first Page answer of that binding arrives, whether it carries
	// cards or an error. SetSource(nil) and a static write (SetCards) end
	// it. It is not !fetchDone: refetchFromSource clears fetchDone on
	// every refetch, but only the first answer of a binding ends the
	// wait, so a refetch after the first answer never flashes loading
	// placeholders. While awaitingFirst, a lane holding no card is a
	// loading lane (see kanbanLane).
	awaitingFirst bool
	dataErr       *DataError
	inflight      map[data.Key]bool
	// tileKeys and laneKeys index composed children back to the model, and
	// tileByKey and laneByKey index the model to them. reconcile keeps all
	// four current as tiles and lanes are kept, built and removed; tileCards
	// is the card content each tile last rendered.
	tileKeys  map[*Card]data.Key
	laneKeys  map[*kanbanLane]data.Key
	tileByKey map[data.Key]*Card
	laneByKey map[data.Key]*kanbanLane
	tileCards map[data.Key]KanbanCard
	// expanded holds the lanes whose show-more button was clicked; cleared
	// whenever the cards are replaced (SetCards, a full fetch).
	expanded map[data.Key]bool
	// moveFailPub fires one KanbanMoveFailure per refused move (a move
	// source reporting done(false)). Subscribe via SubscribeMoveFailed.
	moveFailPub core.Publisher[KanbanMoveFailure]
	// dragCard is the card of the active card drag (a real one seen through
	// dnd.ActivePayload, or a staged one for shots); "" while no drag shows
	// targets. dragTargets are its filtered targets in order, dragIsGuide
	// whether they came from a KanbanMoveGuide, dragStaged whether they
	// were staged (a real drag takes over from a staged one), and
	// hoveredZone is the resolved row under the cursor, if any.
	// lastPayload is the live payload the rows were built for, so frames
	// where the drag did not change rebuild nothing.
	dragCard    data.Key
	dragTargets []KanbanMoveTarget
	dragIsGuide bool
	dragStaged  bool
	lastPayload *dnd.Payload
	hoveredZone *kanbanDropZone

	// The parts Build declared, resolved in wire.
	band     *Container
	lead     *Container
	trail    *Container
	lanesRow *Container
	// settingsBtn is the band's "Board settings" gear (.band.settings),
	// shown only while SettingsAvailable. settings and settingsPop are the
	// open Board settings and its popover; nil while closed.
	settingsBtn *Button
	settings    *kanbanSettings
	settingsPop *Popover

	// filterFields is the filter vocabulary the host declares
	// (SetFilterFields): one entry per thing a rule may name. A field's
	// index is the "column" index the filter interfaces speak of.
	filterFields []KanbanFilterField
	// rules holds the authoritative predicate per filter-field index, one
	// rule each, joined under filterLogic (FilterLogicAnd/Or). See
	// inputs/kanban_filter.go; do not assign directly.
	rules       map[int]predicate.Node
	filterLogic FilterLogic
	// compiled holds the paint-ready per-field predicate programs, rebuilt
	// by every filter mutation; a nil entry denies (fail closed).
	compiled map[int]*predicate.Program
	// filterPub publishes the flat filter set after every rules/logic
	// change, once per change. queryPub publishes the joined Query the
	// same way; lastQuery is the last published value. Subscribe via
	// SubscribeFilterChanged / SubscribeQueryChanged.
	filterPub core.Publisher[map[int]ColumnFilter]
	queryPub  core.Publisher[TreeQuery]
	lastQuery TreeQuery
	// filterBar is the board's own chip FilterBar, bound to the board
	// itself and living in the band's leading slot. Created lazily via
	// ensureFilterBar; nil until first needed and on boards that never
	// filter.
	filterBar *FilterBar
	// saved owns the saved-filter bookkeeping for this board's named
	// filters: the store, the list and audience cache, the active filter,
	// the edited flag, and every UI read of them. See
	// saved_filter_session.go. It reaches the board only through the live
	// query, SetQuery and Repaint.
	saved savedFilterSession
	// whereSrc and whereKey record the filter last handed to a bound
	// KanbanFilteringSource, so it is only re-sent when the query
	// actually changes.
	whereSrc KanbanSource
	whereKey string
}

// kanbanDefaultLaneLimit is a new board's LaneLimit.
const kanbanDefaultLaneLimit = 20

// NewKanban builds an empty board. At AccessRead no card can be
// dragged; the Movable setter keeps working either way.
func NewKanban(id string) *Kanban {
	kb := &Kanban{
		BaseWidget: core.NewBaseWidget(id),
		Movable:    true,
		EmptyIcon:  treeEmptyIconDefault,
		fetchDone:  true,
		inflight:   map[data.Key]bool{},
		tileKeys:   map[*Card]data.Key{},
		laneKeys:   map[*kanbanLane]data.Key{},
		tileByKey:  map[data.Key]*Card{},
		laneByKey:  map[data.Key]*kanbanLane{},
		tileCards:  map[data.Key]KanbanCard{},
		expanded:   map[data.Key]bool{},
		LaneLimit:  kanbanDefaultLaneLimit,
	}
	// Lanes and tiles parent to the *Kanban, not the inner BaseWidget, so
	// the drag controller's parent-chain walk from a pressed tile reaches
	// the board's DragSource and DropTarget.
	kb.SetSelf(kb)
	kb.Build()
	kb.wire()
	// The board takes focus when a tile is clicked (the dispatcher focuses
	// the nearest focusable ancestor) and then drives the selection by key.
	kb.Focusable = true
	kb.OnKeyDown = kb.handleKey
	return kb
}

// wire resolves the parts Build declared by their fixed ids. The settings
// button's gear is runtime chrome set here, not in Build, so a designer save
// neither drops nor forks it.
func (kb *Kanban) wire() {
	kb.band = core.FindByID(kb, kb.ID()+".band").(*Container)
	kb.lead = core.FindByID(kb, kb.ID()+".band.lead").(*Container)
	kb.trail = core.FindByID(kb, kb.ID()+".band.trail").(*Container)
	kb.lanesRow = core.FindByID(kb, kb.ID()+".lanes").(*Container)
	kb.settingsBtn = core.FindByID(kb, kb.ID()+".band.settings").(*Button)
	kb.settingsBtn.SetStartIcon(theme.IconSettings)
	kb.settingsBtn.SetTooltip("Board settings")
	kb.settingsBtn.SubscribeClicked(kb.OpenSettings)
}

// Measure shows the band's slots only while they hold a visible child, and
// the band only while a slot shows, then measures as a vertical stack.
func (kb *Kanban) Measure(c render.Constraints) render.Size {
	kb.syncBand()
	return kb.BaseWidget.Measure(c)
}

// syncBand hides each band slot that holds no visible child, and the band
// while neither slot shows, so an empty band takes no space and no gap.
func (kb *Kanban) syncBand() {
	lead := hasVisibleChild(kb.lead)
	trail := hasVisibleChild(kb.trail)
	setVisibleIfChanged(kb.lead, lead)
	setVisibleIfChanged(kb.trail, trail)
	setVisibleIfChanged(kb.band, lead || trail)
}

// hasVisibleChild reports whether any child of w is visible.
func hasVisibleChild(w core.Widget) bool {
	for _, ch := range w.Children() {
		if ch != nil && ch.Base().IsVisible() {
			return true
		}
	}
	return false
}

// setVisibleIfChanged sets w's visibility only when it differs, so a
// steady-state Measure dirties nothing.
func setVisibleIfChanged(w core.Widget, v bool) {
	if w.Base().IsVisible() != v {
		w.Base().SetVisible(v)
	}
}

// SetColumns replaces the lanes and reconciles: lanes of kept keys stay.
// A value listed by more than one lane stays with the first lane that
// lists it and is dropped from the later ones.
//
// The lanes given here are the shown lanes until a stored layout has been
// loaded or an edit applied; after that the arrangement is the person's and
// SetColumns is ignored (see SetLayoutStore).
func (kb *Kanban) SetColumns(cols []KanbanColumn) {
	kb.drainLayout()
	if kb.layoutApplied {
		return
	}
	kb.setShownColumns(cols)
	kb.reconcile()
	kb.syncSettings()
}

// SetCards replaces the card model and reconciles: tiles of kept keys stay. Order within a column
// is slice order. A static write is complete data, so it marks the board loaded
// and ends any wait for a source's first answer.
func (kb *Kanban) SetCards(cards []KanbanCard) {
	kb.cards = append([]KanbanCard(nil), cards...)
	kb.fetchDone = true
	kb.awaitingFirst = false
	clear(kb.expanded)
	kb.reconcile()
}

// SetCardFields replaces the card-field vocabulary: every optional fact a
// card may show, in the order the tile shows them. A key given twice keeps
// its first entry. Tiles re-render in place to the new vocabulary, with no
// source fetch. The gear and an open Board settings follow the vocabulary.
func (kb *Kanban) SetCardFields(fields []KanbanCardField) {
	kb.drainLayout()
	out := make([]KanbanCardField, 0, len(fields))
	seen := map[string]bool{}
	for _, f := range fields {
		if seen[f.Key] {
			continue
		}
		seen[f.Key] = true
		out = append(out, f)
	}
	kb.changeCardFields(func() { kb.cardFields = out })
	kb.syncSettings()
}

// CardFields returns a copy of the card-field vocabulary in host order.
func (kb *Kanban) CardFields() []KanbanCardField {
	return append([]KanbanCardField(nil), kb.cardFields...)
}

// SetLaneLimit sets how many cards a lane shows before its "Show N more"
// button (0 = no limit) and reconciles.
func (kb *Kanban) SetLaneLimit(n int) {
	kb.LaneLimit = max(0, n)
	kb.reconcile()
}

// SetCardMapping replaces the record→card field mapping and repaints.
// Tile content already materialised is untouched — the mapping feeds the
// projector on the next fetch, not the current rows.
func (kb *Kanban) SetCardMapping(m KanbanCardMapping) {
	kb.mapping = m
	kb.Repaint()
}

// CardMapping returns the current record→card field mapping.
func (kb *Kanban) CardMapping() KanbanCardMapping { return kb.mapping }

// Columns returns a copy of the lanes in order.
func (kb *Kanban) Columns() []KanbanColumn {
	return copyKanbanColumns(kb.columns)
}

// Cards returns a copy of the card model in set order.
func (kb *Kanban) Cards() []KanbanCard {
	return append([]KanbanCard(nil), kb.cards...)
}

// ColumnCards returns the cards lane col shows — those whose value the
// lane collects — in card order.
func (kb *Kanban) ColumnCards(col data.Key) []KanbanCard {
	var out []KanbanCard
	for _, c := range kb.cards {
		if lane, ok := kb.laneOf(c.Column); ok && lane == col {
			out = append(out, c)
		}
	}
	return out
}

// WipCount counts the cards lane col currently shows.
func (kb *Kanban) WipCount(col data.Key) int {
	return len(kb.ColumnCards(col))
}

// KanbanVariant selects the board's shape. KanbanLanes — selectable cards
// in lanes with drag-and-drop moves — is the one shape a board has
// today; the type gives Kanban the same SetVariant / Variant verbs as
// every collection widget.
type KanbanVariant int

// KanbanLanes is the lanes-of-cards board.
const KanbanLanes KanbanVariant = iota

// Variant reports the board shape.
func (kb *Kanban) Variant() KanbanVariant { return kb.variant }

// SetVariant switches the board shape.
func (kb *Kanban) SetVariant(v KanbanVariant) {
	kb.variant = v
	kb.Repaint()
}

// SetGapMult overrides the gap multiple and re-lays out.
func (kb *Kanban) SetGapMult(mult int) {
	kb.GapMult = mult
	kb.applyLayout()
	kb.Repaint()
}

// SetMoveSource registers the persistence seam (nil = local mode:
// drops permute immediately; fire-and-reconcile otherwise).
func (kb *Kanban) SetMoveSource(s KanbanMoveSource) {
	kb.moveSource = s
}

// SetMovable gates card drags: false makes StartDrag return nil and no drop
// target accept a card; true restores the board's drag behaviour.
func (kb *Kanban) SetMovable(m bool) {
	if kb.Movable == m {
		return
	}
	kb.Movable = m
	kb.Repaint()
}

// SubscribeMoveFailed registers fn for refused moves: one KanbanMoveFailure
// per move source reporting done(false). The board shows nothing itself; the
// caller decides how to tell the person.
func (kb *Kanban) SubscribeMoveFailed(fn func(KanbanMoveFailure)) func() {
	return kb.moveFailPub.Subscribe(fn)
}

// SelectedCardKey is the string form for bindings and the catalog.
func (kb *Kanban) SelectedCardKey() string { return string(kb.selected) }

// SubscribeSelectedChanged registers fn for selection changes (string keys).
func (kb *Kanban) SubscribeSelectedChanged(fn func(string)) func() {
	return kb.selPub.Subscribe(func(k data.Key) { fn(string(k)) })
}

// SubscribeCardClicked registers fn for clicks on a tile: every completed
// left click, after it selected the card, including a click on the card that
// is already selected. A drag, and a selection moved by key, never fire it.
// fn receives the card key. A double-click fires it once per click and then
// CardActivated.
func (kb *Kanban) SubscribeCardClicked(fn func(string)) func() {
	return kb.clickPub.Subscribe(func(k data.Key) { fn(string(k)) })
}

// SubscribeCardActivated registers fn for card activation: a double-click on
// a tile, or Enter while a card is selected. fn receives the card key.
func (kb *Kanban) SubscribeCardActivated(fn func(string)) func() {
	return kb.activatePub.Subscribe(func(k data.Key) { fn(string(k)) })
}

// activateCard publishes key as activated.
func (kb *Kanban) activateCard(key data.Key) {
	if key != "" {
		kb.activatePub.Publish(key)
	}
}

// handleKey drives the selection while the board has focus: Up and Down move
// it within the lane, Left and Right to the nearest lane in that direction
// that has cards, Enter activates the selected card and Esc clears the
// selection. Keys the board does not use are left unhandled so they bubble.
func (kb *Kanban) handleKey(ev *core.KeyEvent) {
	switch ev.Key {
	case core.KeyEscape:
		if kb.settingsPop != nil {
			kb.CloseSettings()
			break
		}
		if kb.selected == "" {
			return
		}
		kb.selectCard("")
	case core.KeyEnter, core.KeyKPEnter:
		if kb.selected == "" {
			return
		}
		kb.activateCard(kb.selected)
	case core.KeyArrowUp:
		kb.moveSelection(0, -1)
	case core.KeyArrowDown:
		kb.moveSelection(0, 1)
	case core.KeyArrowLeft:
		kb.moveSelection(-1, 0)
	case core.KeyArrowRight:
		kb.moveSelection(1, 0)
	default:
		return
	}
	ev.Handled = true
}

// moveSelection steps the selection dLane lanes sideways (skipping lanes with
// no cards, keeping the card's index or the neighbour's last card) or dCard
// cards along its lane, then scrolls the new tile into view. With nothing
// selected any step selects the first card of the first lane that has one.
func (kb *Kanban) moveSelection(dLane, dCard int) {
	laneIdx, cardIdx := -1, -1
	for i, col := range kb.columns {
		for j, c := range kb.ColumnCards(col.Key) {
			if c.Key == kb.selected {
				laneIdx, cardIdx = i, j
			}
		}
	}
	var next data.Key
	switch {
	case laneIdx < 0:
		for _, col := range kb.columns {
			if cards := kb.ColumnCards(col.Key); len(cards) > 0 {
				next = cards[0].Key
				break
			}
		}
	case dCard != 0:
		cards := kb.ColumnCards(kb.columns[laneIdx].Key)
		j := min(max(cardIdx+dCard, 0), len(cards)-1)
		next = cards[j].Key
	default:
		next = kb.selected
		for i := laneIdx + dLane; i >= 0 && i < len(kb.columns); i += dLane {
			if cards := kb.ColumnCards(kb.columns[i].Key); len(cards) > 0 {
				next = cards[min(cardIdx, len(cards)-1)].Key
				break
			}
		}
	}
	if next == "" {
		return
	}
	kb.selectCard(next)
	kb.scrollToCard(next)
}

// scrollToCard scrolls the lanes row and the card's lane body so its tile is
// in view.
func (kb *Kanban) scrollToCard(key data.Key) {
	tile := kb.tileByKey[key]
	if tile == nil {
		return
	}
	for _, lane := range kb.lanes() {
		if slices.Contains(lane.body.Children(), core.Widget(tile)) {
			kb.lanesRow.RevealChild(lane)
			lane.body.RevealChild(tile)
			return
		}
	}
}

// selectCard marks key selected, syncs tile rings, and publishes.
func (kb *Kanban) selectCard(key data.Key) {
	if kb.selected == key {
		return
	}
	kb.selected = key
	kb.revealCard(key)
	kb.syncSelection()
	kb.selPub.Publish(key)
}

// revealCard expands the lane of a card that the lane limit holds back, so
// a selected card always has a tile.
func (kb *Kanban) revealCard(key data.Key) {
	if key == "" || kb.tileByKey[key] != nil {
		return
	}
	for _, c := range kb.cards {
		if c.Key == key {
			if lane, ok := kb.laneOf(c.Column); ok && !kb.expanded[lane] {
				kb.expanded[lane] = true
				kb.reconcile()
			}
			return
		}
	}
}

func (kb *Kanban) syncSelection() {
	for tile, key := range kb.tileKeys {
		tile.SetSelected(key == kb.selected && kb.selected != "")
	}
}

func (kb *Kanban) gap() int {
	if kb.GapMult > 0 {
		return kb.GapMult
	}
	return theme.GapUnitDefault
}

// applyLayout re-establishes the gap between lanes on the lanes row.
func (kb *Kanban) applyLayout() {
	tok := theme.Active().Tokens
	kb.lanesRow.SetLayout(layout.NewHorizontalLayout(tok.Space(float64(kb.gap()))))
}
