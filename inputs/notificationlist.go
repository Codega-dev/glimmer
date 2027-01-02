package inputs

import (
	"fmt"
	"github.com/ricochet2200/glimmer/clock"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/nav"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// NotificationListVariant selects the NotificationList's density shape.
type NotificationListVariant int

const (
	// NotificationListDefault renders two-line rows: headline plus the
	// supporting detail line.
	NotificationListDefault NotificationListVariant = iota
	// NotificationListCompact renders headline-only rows: the detail line is
	// hidden and rows are denser.
	NotificationListCompact
)

// Column slots of the fixed NotificationList grid.
const (
	notificationBodyCol = iota
	notificationActionCol
	notificationDismissCol
)

// Default field names. They match the host's core-notifications column names so
// an unbound SliceSource keyed by those names needs no setup; each is a
// catalog Field so the property panel and the binding dialog can remap it.
const (
	notificationDefaultTitleField       = "title"
	notificationDefaultBodyField        = "body"
	notificationDefaultSeverityField    = "severity"
	notificationDefaultIconField        = "icon"
	notificationDefaultTimeField        = "created_at"
	notificationDefaultReadField        = "read_at"
	notificationDefaultDismissedField   = "dismissed_at"
	notificationDefaultActionLabelField = "action_label"
	notificationDefaultActionURLField   = "action_url"
	notificationDefaultScopeField       = "scope"
)

// NotificationWriter is the write seam a NotificationList source implements
// to persist read/dismiss writes. It is field-oriented (one row, named
// fields), unlike the cell-oriented RowMutator (one cell, column-indexed
// text) the Tree's inline editing drives — a notice write names read_at /
// dismissed_at, never a column — so the list defines its own seam rather
// than bending RowMutator around field writes.
//
// **invariant:** a failed write returns a non-nil error and leaves the row
// unchanged; the list publishes nothing for a failed write.
type NotificationWriter interface {
	UpdateNotification(key RowKey, fields map[string]any) error
}

// NotificationList is a persistent feed of notices: each row carries a
// severity icon, an unread dot, a headline plus supporting line, an optional
// scope chip and a relative time, an optional action button that navigates
// to the notice's URL, and a dismiss affordance. It is a Tree specialised at
// construction: the Tree already owns paging, stable row keys, action-column
// RowAction events and overflow folding, so the feed adds only the signals
// and behaviours a notice list needs — tapping the action button navigates
// and marks the row read, dismiss writes dismissed_at, a row click marks it
// read.
//
// The Tree lives in a field, not embedded: embedding would promote
// Tree.SetVariant / SetColumns / CellFor and let a consumer collapse the
// fixed three-column grid the feed relies on, and would leave the empty-state
// Label with no child slot. Instead the list owns a *Tree plus a muted empty
// Label as BaseWidget children and routes the whole DataSource surface the
// catalog exposes (SetSource, Reload, SetPage, Source, SubscribeRowsChanged,
// SubscribeRowClicked, SubscribeActivated, SelectedRowKey,
// SubscribeSelectionChanged) — every method, never a subset.
//
// Variants (see notificationlist_catalog.go): Default (two-line rows) and
// Compact (headline only, denser rows).
//
// A Notice given to the list as a child is an authored notice: AddChild /
// InsertChild / RemoveChild of a *Notice are the same as AddNotice /
// RemoveNotice — an insert appends, because authored notices append, in
// the order the source shows them — and every other child stays on the
// BaseWidget list, where Build's own chrome lives. The list declares
// core.ChildHost, so the three overrides and the fallbacks cannot drift
// apart.
//
// **invariant:** a NotificationList never counts or filters a partial set;
// every write goes through the source's NotificationWriter or stays local,
// never both.
type NotificationList struct {
	*core.BaseWidget

	tree      *Tree
	empty     *Label
	stackHost *Container

	// Field mappings: record keys read per row. Defaults are the host's
	// core-notifications column names.
	TitleField       string
	BodyField        string
	SeverityField    string
	IconField        string
	TimeField        string
	ReadField        string
	DismissedField   string
	ActionLabelField string
	ActionURLField   string
	ScopeField       string
	variant          NotificationListVariant

	// ListLayout selects the presentation: NotificationListLayoutList (the Tree-backed
	// feed, the default), NotificationListLayoutStack (a vertical stack of Notices), or
	// NotificationListLayoutToasts (Notices floating at an anchor above the page). Write
	// through SetLayout, not directly — a raw write leaves the Tree/stack
	// host mismatched with the field. Named ListLayout rather than Layout
	// because core.Widget already declares a Layout(render.Rect) method;
	// the catalog registers it under the host-facing name "Layout".
	// See notificationlist_stack.go / notificationlist_toasts.go.
	ListLayout NotificationListLayout
	// Surface is the Notice surface the Stack/Toasts layouts apply to
	// their items; the List layout always forces NoticeRow regardless of
	// this field.
	Surface NoticeSurface

	// Stack fields (notificationlist_stack.go): MaxVisible caps how many
	// items show while !Expanded (0 = all; shared with Toasts, where it
	// caps concurrently-shown toasts). Expanded reveals the overflow.
	// GapMult overrides the inter-item gap as a Space multiple (0 = 1).
	MaxVisible int
	Expanded   bool
	GapMult    int

	// Toasts fields (notificationlist_toasts.go): Anchor selects the
	// screen position; AutoHideDuration is frames before a shown toast
	// auto-hides (0 = never); MaxVisible above caps concurrent toasts.
	Anchor           NoticeAnchor
	AutoHideDuration int

	// Open controls whole-list visibility: false collapses to zero size.
	// Mirrors Alert/Snackbar's Open field — call Show/Hide, not a raw
	// write.
	Open bool

	// EmptyIcon, EmptyTitle, EmptyHint and EmptyAction configure the
	// EmptyState the list shows in place of its body: its icon name
	// ("inbox" by default, set by the constructor; empty hides the icon),
	// bold title, muted hint (empty hides it) and Filled action label
	// (empty hides the button; its icon is theme.IconAdd). Data, like any
	// other label. Nothing shows while EmptyTitle is empty. When set, the
	// empty state fills the body only while the List layout lists no rows
	// and loading is finished; the Toasts layout never shows it. Clicking
	// its action publishes EmptyAction (SubscribeEmptyAction).
	EmptyIcon   string
	EmptyTitle  string
	EmptyHint   string
	EmptyAction string
	// emptyStateSlot is the owned empty-state slot, built on first use
	// (emptyStateFor) and parented to the list; its publisher
	// re-publishes the action.
	emptyStateSlot emptySlot
	// lastEmptyState tracks the previous empty-state visibility so
	// syncEmpty repaints only on transitions.
	lastEmptyState bool

	// Style fields. Each overlays the derived token default: zero means
	// "follow the theme".
	UnreadDot     theme.ColorValue // unread dot ink (derives Primary)
	SecondaryText theme.ColorValue // detail + time ink (derives OnSurfaceVariant)
	IconSize      theme.DimValue   // severity glyph size (derives the dense icon unit)

	// src is the consumer's source; feed is the hiding wrapper the Tree is
	// actually bound to (it drops locally-dismissed rows until reload).
	src  DataSource
	feed *notificationSource

	// concat is the three-part source (authored, posted, bound) the List
	// layout feeds its Tree from and Stack/Toasts read directly.
	concat *data.Concat[Row]

	// authoredItems are host-static Notices added via AddNotice, the
	// way AlertGroup.AddAlert declares a static *Alert. postedItems are
	// Post/Set's in-memory items. Both concatenate ahead of the bound
	// source, in that order.
	authoredItems []authoredNotice
	postedItems   []postedNotice
	postKeySeq    int

	// descendantRules is the retained variant Descendants list for the
	// "Notice" StyleRole, implementing catalog.DescendantStyler.
	descendantRules []catalog.DescendantRule

	toasts toastState

	// stackDataErr holds the Stack layout's failed-first-answer Notice
	// (with its "Try again" action), built on first use. stackDataSk holds
	// the one Skeleton card shown while the first answer is outstanding.
	// toastsDataErr holds the Toasts layout's persistent error toast.
	stackDataErr  *Notice
	stackDataSk   *Skeleton
	toastsDataErr *Notice
	// dataStateDismissed records that the user closed the Stack or
	// Toasts error notice; the sync functions then leave it unmounted
	// until the next SetSource (which clears it).
	dataStateDismissed bool
	// dataStatePending marks the Stack/Toasts first concat fetch as
	// outstanding: set on SetSource, cleared by the first answer (rows or
	// error) from FetchAll. dataStateFailedErr holds the first answer's
	// error text when it failed.
	dataStatePending   bool
	dataStateFailedErr string

	// loaded turns true once the first page (or the first change broadcast)
	// has landed, so the empty state reads "no rows" rather than "not yet".
	loaded      bool
	pendingLoad bool

	actionTap  core.Publisher[RowActivated]
	dismissed  core.Publisher[RowActivated]
	markedRead core.Publisher[RowActivated]
	closedSig  core.Publisher[struct{}]
}

// A NotificationList is a core.ChildHost: a *Notice routes to AddNotice /
// RemoveNotice, anything else to the BaseWidget child list, and all three
// child methods route together (see the type doc).
var _ core.ChildHost = (*NotificationList)(nil)

// NewNotificationList builds an empty feed: TreeList chrome (flat rows, no
// header, hidden root) with the fixed three-column grid — one stretch body
// column plus one trailing action column per button — and no source. Bind a
// source with SetSource before the first layout.
func NewNotificationList(id string) *NotificationList {
	n := &NotificationList{BaseWidget: core.NewBaseWidget(id)}
	n.SetSelf(n)
	n.TitleField = notificationDefaultTitleField
	n.BodyField = notificationDefaultBodyField
	n.SeverityField = notificationDefaultSeverityField
	n.IconField = notificationDefaultIconField
	n.TimeField = notificationDefaultTimeField
	n.ReadField = notificationDefaultReadField
	n.DismissedField = notificationDefaultDismissedField
	n.ActionLabelField = notificationDefaultActionLabelField
	n.ActionURLField = notificationDefaultActionURLField
	n.ScopeField = notificationDefaultScopeField
	n.Open = true
	n.AutoHideDuration = 240
	n.EmptyIcon = treeEmptyIconDefault

	n.Build()
	n.wire()
	tok := theme.Active().Tokens
	n.SetMinSize(tok.Space(72), tok.Space(24))
	return n
}

// wire resolves the children Build() declared — by their fixed ids — and
// attaches the behaviour: the fixed columns, the row cell builder, the
// row and action subscriptions, and the empty label's hidden start.
func (n *NotificationList) wire() {
	n.tree = core.FindByID(n, n.ID()+".tree").(*Tree)
	n.empty = core.FindByID(n, n.ID()+".empty").(*Label)
	n.stackHost = core.FindByID(n, n.ID()+".stack").(*Container)
	n.empty.SetVisible(false)
	n.stackHost.SetVisible(false)
	n.applyColumns()
	n.tree.CellFor = n.cellFor
	n.tree.SubscribeRowClicked(func(ev RowActivated) { n.MarkRead(ev) })
	n.tree.SubscribeRowAction(func(ev RowActionEvent) {
		switch ev.Col {
		case notificationActionCol:
			n.onActionTap(ev.Row)
		case notificationDismissCol:
			n.onDismissTap(ev.Row)
		}
	})
	n.tree.SubscribeRowsChanged(func(RowsChanged) { n.loaded = true })
	n.OnWheel = func(ev *core.WheelEvent) {
		if n.ListLayout == NotificationListLayoutToasts {
			n.scrollToasts(ev)
		}
	}
	n.applyLayoutVisibility()
}

// Variant reports the list's density shape (Default / Compact).
func (n *NotificationList) Variant() NotificationListVariant { return n.variant }

// SetVariant selects the list's density shape and rebuilds the row cells so
// Compact drops the detail line and tightens the rows.
func (n *NotificationList) SetVariant(v NotificationListVariant) {
	if n.variant == v {
		return
	}
	n.variant = v
	n.tree.SetDense(v == NotificationListCompact)
	// Cells cache the variant-dependent row chrome (the detail line), so the
	// cache must drop or Compact would keep showing Default-built rows.
	n.tree.invalidateCellCache()
	n.tree.Refresh()
	n.Repaint()
}

// SetLayout switches the presentation: NotificationListLayoutList (the Tree-backed feed),
// NotificationListLayoutStack (a vertical stack of Notices), or NotificationListLayoutToasts (Notices
// floating at Anchor, above the page). Rebuilds whichever presentation
// becomes active from the current three-part source.
func (n *NotificationList) SetLayout(v NotificationListLayout) {
	if n.ListLayout == v {
		return
	}
	if n.ListLayout == NotificationListLayoutToasts {
		if n.toasts.pushed {
			overlay.PopOverlay(n)
		}
		n.toasts = toastState{}
	}
	n.ListLayout = v
	n.applyLayoutVisibility()
	n.rebuildConcat()
	n.Repaint()
}

// applyLayoutVisibility shows only the child matching the active Layout;
// the others collapse to zero on the next Layout pass via
// core.CollapseHiddenBounds, exactly as the empty label already did.
func (n *NotificationList) applyLayoutVisibility() {
	n.tree.SetVisible(n.ListLayout == NotificationListLayoutList)
	n.stackHost.SetVisible(n.ListLayout == NotificationListLayoutStack)
	if n.ListLayout != NotificationListLayoutList {
		n.empty.SetVisible(false)
	}
}

// SetDescendantRules retains rules for the "Notice" StyleRole and re-styles
// every live Notice — authored children now, and posted/bound items on
// their next rebuild (styleNotice is called at build time in
// rebuildStackChildren, the way RuleEditor styles cells at build time).
// Implements catalog.DescendantStyler.
func (n *NotificationList) SetDescendantRules(rules []catalog.DescendantRule) {
	n.descendantRules = append([]catalog.DescendantRule(nil), rules...)
	for _, a := range n.authoredItems {
		n.styleNotice(a.widget)
	}
	n.rebuildStackChildren()
}

// SetActionsOverflow selects how the list's two action columns behave on a
// narrow list, delegating to the inner Tree: ActionsOverflowNarrow folds both
// buttons into the trailing kebab menu when the granted width cannot fit
// them beside the body column, ActionsOverflowAlways is the dense preset,
// ActionsOverflowNever (the default) keeps them as authored. A code-only knob,
// not host-exposed: the feed's width decides, not its look.
func (n *NotificationList) SetActionsOverflow(m ActionsOverflowMode) {
	n.tree.SetActionsOverflow(m)
}

// applyColumns installs the fixed three-column grid: one stretch body
// column plus one fixed action column per button. Both button columns are
// "action" columns so ActionsOverflow folds them into the kebab menu on a
// narrow list instead of clipping them.
func (n *NotificationList) applyColumns() {
	tok := theme.Active().Tokens
	n.tree.SetColumns([]TreeColumn{
		{Title: "", Sizing: ColumnStretch, Flex: 1},
		{Title: "Action", CellType: "action", Sizing: ColumnFixed, Width: tok.Space(28)},
		{Title: "Dismiss", CellType: "action", Sizing: ColumnFixed, Width: tok.Space(12)},
	})
}

// ── DataSource surface (delegated to the inner Tree) ─────────────────────────

// SetSource binds the feed to s. The Tree is bound to a hiding wrapper, not
// to s directly: the wrapper drops locally-dismissed rows until the source
// reloads, and delegates Reload/Poll so refresh and background polling keep
// working through the indirection.
func (n *NotificationList) SetSource(s DataSource) {
	n.src = s
	n.feed = wrapNotificationSource(s)
	// Stack/Toasts have no Tree of their own subscribed to the feed, so a
	// bound source's own mid-life changes (a push arriving from outside)
	// need an explicit nudge to reach their presentation.
	n.feed.Changes().Subscribe(func(Change) {
		if n.ListLayout != NotificationListLayoutList {
			n.rebuildConcat()
		}
	})
	n.pendingLoad = true
	n.loaded = false
	n.dataStatePending = true
	n.dataStateDismissed = false
	n.dataStateFailedErr = ""
	n.rebuildConcat()
	n.syncEmpty()
}

// Source returns the consumer's source (not the hiding wrapper).
func (n *NotificationList) Source() DataSource { return n.src }

// DataState reports the bound source's load state via the inner Tree.
func (n *NotificationList) DataState() (data.State, error) {
	if n.tree == nil {
		return data.StateWaiting, nil
	}
	return n.tree.DataState()
}

// Reload re-fetches the feed from the top. A reload is the source of truth
// again: locally-dismissed rows that the source still serves reappear unless
// the query hides them (the binding dialog's default "hide dismissed"
// clause).
func (n *NotificationList) Reload() { n.tree.Reload() }

// SetPage moves the root window for paged sources.
func (n *NotificationList) SetPage(p int) { n.tree.SetPage(p) }

// SubscribeRowsChanged registers fn for the Tree's row-mutation broadcast.
func (n *NotificationList) SubscribeRowsChanged(fn func(RowsChanged)) func() {
	return n.tree.SubscribeRowsChanged(fn)
}

// SubscribeRowClicked registers fn for primary-button row clicks (which also
// mark the row read through the list's own handler).
func (n *NotificationList) SubscribeRowClicked(fn func(RowActivated)) func() {
	return n.tree.SubscribeRowClicked(fn)
}

// SubscribeActivated registers fn for row activations.
func (n *NotificationList) SubscribeActivated(fn func(RowActivated)) func() {
	return n.tree.SubscribeActivated(fn)
}

// SubscribeSelectionChanged registers fn for selection changes.
func (n *NotificationList) SubscribeSelectionChanged(fn func(*TreeNode)) func() {
	return n.tree.SubscribeSelectionChanged(fn)
}

// SubscribeRowAction registers fn for action-column button clicks,
// multiplexed by column (Case on Col hands the handler Row).
func (n *NotificationList) SubscribeRowAction(fn func(RowActionEvent)) func() {
	return n.tree.SubscribeRowAction(fn)
}

// SelectedRowKey returns the selected row's DataSource key.
func (n *NotificationList) SelectedRowKey() string { return n.tree.SelectedRowKey() }

// ActivatedRowKey returns the most recently activated row's key.
func (n *NotificationList) ActivatedRowKey() string { return n.tree.ActivatedRowKey() }

// ActionRowKey returns the key of the row whose action button was clicked
// most recently.
func (n *NotificationList) ActionRowKey() string { return n.tree.ActionRowKey() }

// ── Signals ─────────────────────────────────────────────────────────────────

// SubscribeActionTapped registers fn for action-button taps, delivering the
// tapped row. Fires before the row is marked read and before navigation.
func (n *NotificationList) SubscribeActionTapped(fn func(RowActivated)) func() {
	return n.actionTap.Subscribe(fn)
}

// SubscribeDismissed registers fn for dismiss taps, delivering the dismissed
// row.
func (n *NotificationList) SubscribeDismissed(fn func(RowActivated)) func() {
	return n.dismissed.Subscribe(fn)
}

// SubscribeMarkedRead registers fn for mark-read transitions, delivering the
// newly-read row.
func (n *NotificationList) SubscribeMarkedRead(fn func(RowActivated)) func() {
	return n.markedRead.Subscribe(fn)
}

// SubscribeEmptyAction registers fn to run each time the action button of
// the list's empty state is clicked (shown only while EmptyAction is set).
// Returns a handle that unsubscribes fn when called.
func (n *NotificationList) SubscribeEmptyAction(fn func()) func() {
	return n.emptyStateSlot.subscribe(fn)
}

// emptyStateShown reports whether the owned EmptyState fills the body now:
// EmptyTitle is set, the List layout lists zero rows, and loading is
// finished. The Stack layout never shows it (its empty host collapses to
// zero) and the Toasts layout never shows it (it takes no inline space).
// Children, Measure, Layout, Draw and syncEmpty all read this one predicate.
func (n *NotificationList) emptyStateShown() bool {
	if n.EmptyTitle == "" || n.ListLayout != NotificationListLayoutList {
		return false
	}
	if !n.loaded || n.tree == nil {
		return false
	}
	return len(n.tree.VisibleNodes()) == 0
}

// emptyStateFor returns the owned EmptyState, built on first use and
// parented to the list, configured from the Empty* fields. Its action
// re-publishes as the list's EmptyAction.
func (n *NotificationList) emptyStateFor() *EmptyState {
	return n.emptyStateSlot.widget(n, n.EmptyIcon, n.EmptyTitle, n.EmptyHint, n.EmptyAction)
}

// AddChild adds w to the list. A *Notice is an authored item and routes to
// AddNotice — it becomes a row (List layout) or a stack/toast item, styled
// through the "Notice" Descendants rules. Anything else goes to the
// BaseWidget child list, which is where Build's own chrome lives: the Tree,
// the empty label, the stack host.
func (n *NotificationList) AddChild(w core.Widget) {
	if notice, ok := w.(*Notice); ok {
		n.AddNotice(notice)
		return
	}
	n.BaseWidget.AddChild(w)
}

// InsertChild inserts w at index. A *Notice is appended — authored notices
// append, in the order the source shows them, so the index carries no
// meaning for one (HonorsChildIndex reports false) — and routes to
// AddNotice. Anything else goes to the BaseWidget child list at index.
func (n *NotificationList) InsertChild(w core.Widget, index int) {
	if notice, ok := w.(*Notice); ok {
		n.AddNotice(notice)
		return
	}
	n.BaseWidget.InsertChild(w, index)
}

// RemoveChild removes w from the list. A *Notice held in authoredItems
// routes to RemoveNotice and detaches from whichever presentation shows it;
// anything else is removed from the BaseWidget child list.
func (n *NotificationList) RemoveChild(w core.Widget) {
	if notice, ok := w.(*Notice); ok {
		for _, a := range n.authoredItems {
			if a.widget == notice {
				n.RemoveNotice(notice)
				return
			}
		}
	}
	n.BaseWidget.RemoveChild(w)
}

// HonorsChildIndex reports false: a *Notice handed to InsertChild is
// appended, not placed at the requested slot — authored notices append, in
// the order the source shows them.
func (n *NotificationList) HonorsChildIndex() bool { return false }

// Children returns the list's laid-out children plus the owned EmptyState,
// only while it is shown, so hit testing and focus include it then and
// ignore it otherwise — the Tree's empty-state contract. Drawing goes
// through Draw, which paints the state explicitly: the promoted
// BaseWidget.Draw reads BaseWidget.Children directly and would never see
// this override.
func (n *NotificationList) Children() []core.Widget {
	out := n.BaseWidget.Children()
	if !n.emptyStateShown() {
		return out
	}
	st := n.emptyStateFor()
	for _, w := range out {
		if w == core.Widget(st) {
			return out
		}
	}
	return append(append([]core.Widget{}, out...), st)
}

// AllChildren returns every widget the list owns, whether or not it is on
// screen now: Children first, plus the owned EmptyState once built, plus
// every authored notice the stack host does not already hold.
func (n *NotificationList) AllChildren() []core.Widget {
	out := append([]core.Widget{}, n.BaseWidget.Children()...)
	if n.emptyStateSlot.state != nil {
		found := false
		for _, w := range out {
			if w == core.Widget(n.emptyStateSlot.state) {
				found = true
				break
			}
		}
		if !found {
			out = append(out, n.emptyStateSlot.state)
		}
	}
	// In the List layout an authored notice is shown as a row and is
	// nobody's child; in the Stack layout the stack host already holds it
	// (its Parent is stackHost, and the host is itself a child), so only
	// the others are listed here — enough for FindByID and FireUnmount to
	// reach every one.
	for _, a := range n.authoredItems {
		if a.widget.Parent() != core.Widget(n.stackHost) {
			out = append(out, a.widget)
		}
	}
	return out
}

// ── Methods ─────────────────────────────────────────────────────────────────

// MarkRead marks ev's row read: it writes the Read field through the
// source's NotificationWriter when one is available, else flips the node
// locally — never both. A failed source write leaves the row as it was.
func (n *NotificationList) MarkRead(ev RowActivated) {
	if ev.Node == nil || !n.isUnread(ev.Node) {
		return
	}
	key := n.tree.RowKeyOf(ev.Node)
	if w := n.writer(); w != nil && key != "" {
		if err := w.UpdateNotification(key, map[string]any{n.ReadField: clock.Now()}); err != nil {
			return
		}
		n.markedRead.Publish(ev)
		// The source's ChangeUpdate broadcast carries the new state back
		// into the row; nothing is flipped locally on top of the write.
	} else {
		setRecordField(ev.Node, n.ReadField, clock.Now())
		n.markedRead.Publish(ev)
		n.tree.Refresh()
		n.tree.Repaint()
	}
}

// Dismiss marks ev's row dismissed: it writes the Dismissed field through
// the source when one is available (else locally), publishes Dismissed, and
// removes the row locally until the source reloads. A failed source write
// publishes nothing and leaves the row in place.
func (n *NotificationList) Dismiss(ev RowActivated) {
	if ev.Node == nil {
		return
	}
	key := n.tree.RowKeyOf(ev.Node)
	if w := n.writer(); w != nil && key != "" {
		if err := w.UpdateNotification(key, map[string]any{n.DismissedField: clock.Now()}); err != nil {
			return
		}
	} else {
		setRecordField(ev.Node, n.DismissedField, clock.Now())
	}
	n.dismissed.Publish(ev)
	n.closedSig.Publish(struct{}{})
	if key != "" && n.feed != nil {
		n.feed.hide(key)
	} else {
		n.tree.Refresh()
	}
	n.tree.Repaint()
	n.syncEmpty()
}

// MarkAllRead marks every loaded row read. Only the rows the feed has paged
// in are touched — never the whole table — so a MarkAllRead over a partial
// window cannot claim rows it has not seen.
func (n *NotificationList) MarkAllRead() {
	for _, node := range n.tree.VisibleNodes() {
		n.MarkRead(n.tree.rowSnapshot(node))
	}
}

// onActionTap is the internal RowAction route for the action column: publish
// ActionTapped, mark read, then navigate to the row's URL. A missing router
// (ErrNoRouter) is swallowed after the signal fired — a page with no router
// still gets the wire — and rows without a URL navigate nowhere.
func (n *NotificationList) onActionTap(row RowActivated) {
	n.actionTap.Publish(row)
	n.MarkRead(row)
	if row.Node == nil {
		return
	}
	if url := notificationStr(row.Node.Record[n.ActionURLField]); url != "" {
		_ = nav.Open(url)
	}
}

// onDismissTap is the internal RowAction route for the dismiss column.
func (n *NotificationList) onDismissTap(row RowActivated) {
	n.Dismiss(row)
}

// isUnread reports whether the row's Read field is empty.
func (n *NotificationList) isUnread(node *TreeNode) bool {
	if node == nil {
		return false
	}
	v, ok := node.Record[n.ReadField]
	if !ok || v == nil {
		return true
	}
	switch t := v.(type) {
	case string:
		return t == ""
	case time.Time:
		return t.IsZero()
	}
	return false
}

// writer resolves the write seam for the bound source: a source-provided
// NotificationWriter wins; a SliceSource of field maps writes through an
// adapter that mutates the item and republishes; anything else writes
// locally.
func (n *NotificationList) writer() NotificationWriter {
	if w, ok := n.src.(NotificationWriter); ok {
		return w
	}
	if ms, ok := n.src.(*SliceSource[map[string]any]); ok {
		return mapSliceWriter{src: ms}
	}
	return nil
}

// mapSliceWriter adapts a SliceSource of field maps to the NotificationWriter
// seam: it merges the fields into the item and republishes through Update so
// the Tree's own ChangeUpdate path refreshes the row.
type mapSliceWriter struct {
	src *SliceSource[map[string]any]
}

func (w mapSliceWriter) UpdateNotification(key RowKey, fields map[string]any) error {
	if w.src.Key == nil {
		return fmt.Errorf("notificationlist: SliceSource has no Key func")
	}
	for _, item := range w.src.Items {
		if w.src.Key(item) != key {
			continue
		}
		for f, v := range fields {
			item[f] = v
		}
		w.src.Update(key, item)
		return nil
	}
	return fmt.Errorf("notificationlist: no row for key %q", string(key))
}

// ── Cells ───────────────────────────────────────────────────────────────────

// cellFor builds the widget for one cell. The body column composes Labels, a
// scope Chip and (for the action columns) Buttons — never a custom Draw — so
// every pixel still derives from tokens and every control keeps its ripple,
// focus ring and accessibility.
func (n *NotificationList) cellFor(node *TreeNode, col int) core.Widget {
	switch col {
	case notificationActionCol:
		return n.actionCell(node)
	case notificationDismissCol:
		return n.dismissCell(node)
	default:
		return n.bodyCell(node)
	}
}

// bodyCell composes the row body: severity icon, unread dot, headline plus
// supporting line, optional scope chip, trailing relative time.
func (n *NotificationList) bodyCell(node *TreeNode) core.Widget {
	tok := theme.Active().Tokens
	base := n.cellBase(node, notificationBodyCol)
	row := NewContainer(base)
	row.variant = theme.ContainerPlain
	rl := &notificationRowLayout{Spacing: tok.Space(2), MinFill: tok.Space(notificationMinTextMult)}
	// The Tree pads text rows but not control cells, and this composed cell
	// counts as a control: carry the text-row padding here, so a one-line
	// notice has the same margin as a wrapped one at every density.
	padV := n.tree.rowPadPx() / 2
	rl.InnerPadding = render.Box{Top: padV, Bottom: padV}
	row.SetLayout(rl)

	icon := NewLabel(base+".icon", "")
	icon.IconName = n.severityIcon(node)
	icon.IconSize = n.effIconSize()
	icon.TextColor = theme.TokenColor(n.severityToken(node))
	row.AddChild(icon)

	dot := NewLabel(base+".unread", "●")
	dot.TextColor = n.effUnreadDot()
	dot.SetVisible(n.isUnread(node))
	row.AddChild(dot)
	if !dot.IsVisible() {
		// A read row keeps the dot's slot, so every headline starts at the
		// same x whether or not its row is unread.
		rl.Reserve = dot.Measure(render.Constraints{}).W + rl.Spacing
	}

	stack := NewContainer(base + ".stack")
	stack.variant = theme.ContainerPlain
	stack.SetLayout(layout.NewVerticalLayout(tok.Space(1)))
	headline := NewLabel(base+".title", notificationStr(node.Record[n.TitleField]))
	headline.Wrap = true
	stack.AddChild(headline)
	if n.variant == NotificationListDefault {
		if body := notificationStr(node.Record[n.BodyField]); body != "" {
			detail := NewLabel(base+".detail", body)
			detail.Wrap = true
			detail.TextColor = n.effSecondaryText()
			stack.AddChild(detail)
		}
	}
	row.AddChild(stack)
	rl.fill = stack

	if scope := n.scopeLabel(node); scope != "" {
		chip := NewChip(base+".scope", scope)
		chip.ChipSize = ChipSizeSmall
		row.AddChild(chip)
		rl.meta = append(rl.meta, chip)
	}

	if t, ok := notificationTime(node.Record[n.TimeField]); ok {
		stamp := NewLabel(base+".time", formatRelativeTime(clock.Now(), t))
		stamp.TextColor = n.effSecondaryText()
		row.AddChild(stamp)
		rl.meta = append(rl.meta, stamp)
	}
	return row
}

// notificationMinTextMult is the narrowest the headline column may get, in
// Space units, before the scope chip and time move to a line of their own.
const notificationMinTextMult = 24

// notificationRowLayout arranges a row body: leading icon and dot at their
// natural widths, the headline stack taking whatever width is left, and the
// metadata (scope chip, time) at their natural widths after it. When that
// would leave the headline narrower than MinFill, the metadata drops to a
// line under the headline instead, so a narrow list wraps text rather than
// clipping it.
//
// HorizontalLayout cannot do this: it measures each child at the full width
// and shrinks every child in proportion afterwards, so a wrapping headline is
// measured one line tall but laid out three lines tall (the row clips it) and
// the time and chip are squeezed along with it.
//
// **invariant:** Measure and Arrange size the headline stack at the same
// width, so the row height the Tree reserves is the height the text takes.
type notificationRowLayout struct {
	core.BaseLayout
	Spacing int
	// MinFill is the narrowest headline width before the metadata wraps.
	MinFill int
	// Reserve is empty width kept after the leading items: a hidden
	// leading item's slot, so the headline column never shifts.
	Reserve int
	fill    core.Widget
	meta    []core.Widget
}

// notificationRowPlan is one pass of the row arithmetic shared by Measure
// and Arrange.
type notificationRowPlan struct {
	lead, meta    []core.Widget
	leadW, metaW  int
	fillW         int
	inline        bool
	fillH, metaH  int
	leadH, height int
}

func (l *notificationRowLayout) isMeta(w core.Widget) bool {
	for _, m := range l.meta {
		if m == w {
			return true
		}
	}
	return false
}

func (l *notificationRowLayout) plan(children []core.Widget, w int) notificationRowPlan {
	p := notificationRowPlan{leadW: l.Reserve}
	natural := render.Constraints{}
	for _, ch := range children {
		switch {
		case ch == l.fill:
		case l.isMeta(ch):
			p.meta = append(p.meta, ch)
			sz := ch.Measure(natural)
			p.metaW += sz.W + l.Spacing
			p.metaH = max(p.metaH, sz.H)
		default:
			p.lead = append(p.lead, ch)
			sz := ch.Measure(natural)
			p.leadW += sz.W + l.Spacing
			p.leadH = max(p.leadH, sz.H)
		}
	}
	if l.fill == nil {
		return p
	}
	if w <= 0 {
		p.inline = true
		sz := l.fill.Measure(natural)
		p.fillW, p.fillH = sz.W, sz.H
	} else {
		p.inline = w-p.leadW-p.metaW >= l.MinFill
		p.fillW = w - p.leadW
		if p.inline {
			p.fillW -= p.metaW
		}
		p.fillW = max(0, p.fillW)
		p.fillH = l.fill.Measure(render.Constraints{MaxW: p.fillW}).H
	}
	p.height = max(p.leadH, p.fillH)
	if p.inline {
		p.height = max(p.height, p.metaH)
	} else if len(p.meta) > 0 {
		p.height = max(p.height, p.fillH+l.Spacing/2+p.metaH)
	}
	return p
}

func (l *notificationRowLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	pad := l.Padding()
	w := 0
	if c.MaxW > 0 {
		w = max(0, c.MaxW-pad.Left-pad.Right)
	}
	p := l.plan(children, w)
	width := w
	if width == 0 {
		width = p.leadW + p.fillW + p.metaW
	}
	return render.Size{W: width + pad.Left + pad.Right, H: p.height + pad.Top + pad.Bottom}
}

func (l *notificationRowLayout) MinSize(children []core.Widget) render.Size {
	p := l.plan(children, 0)
	pad := l.Padding()
	return render.Size{W: p.leadW + l.MinFill + pad.Left + pad.Right, H: p.leadH + pad.Top + pad.Bottom}
}

func (l *notificationRowLayout) Arrange(children []core.Widget, area render.Rect) {
	pad := l.Padding()
	inner := render.Rect{X: area.X + pad.Left, Y: area.Y + pad.Top,
		W: max(0, area.W-pad.Left-pad.Right), H: max(0, area.H-pad.Top-pad.Bottom)}
	p := l.plan(children, inner.W)
	// Inline, every item centres on the row, the Material 3 two-line list shape;
	// with the metadata on its own line the leading items sit at the top.
	centre := func(h int) int {
		if !p.inline {
			return inner.Y
		}
		return inner.Y + max(0, (inner.H-h)/2)
	}
	x := inner.X
	for _, ch := range p.lead {
		sz := ch.Measure(render.Constraints{})
		ch.Layout(render.Rect{X: x, Y: centre(sz.H), W: sz.W, H: sz.H})
		x += sz.W + l.Spacing
	}
	x += l.Reserve
	if l.fill != nil {
		l.fill.Layout(render.Rect{X: x, Y: centre(p.fillH), W: p.fillW, H: p.fillH})
	}
	mx, my := x+p.fillW+l.Spacing, 0
	if !p.inline {
		mx, my = x, inner.Y+p.fillH+l.Spacing/2
	}
	for _, ch := range p.meta {
		sz := ch.Measure(render.Constraints{})
		y := my + (p.metaH-sz.H)/2
		if p.inline {
			y = centre(sz.H)
		}
		ch.Layout(render.Rect{X: mx, Y: y, W: sz.W, H: sz.H})
		mx += sz.W + l.Spacing
	}
}

// actionCell builds the row's action button. A row with an empty label (and
// URL) renders no button, not a disabled one.
func (n *NotificationList) actionCell(node *TreeNode) core.Widget {
	rec := node.Record
	label := notificationStr(rec[n.ActionLabelField])
	if label == "" {
		return nil
	}
	b := NewButton(n.cellBase(node, notificationActionCol), label)
	b.SetVariant(theme.ButtonText)
	b.SubscribeClicked(func() { n.tree.FireRowAction(notificationActionCol, node) })
	return b
}

// dismissCell builds the row's dismiss affordance: a Button in the dense
// Close variant (an Alert-style ✕), never the Button's Icon variant.
func (n *NotificationList) dismissCell(node *TreeNode) core.Widget {
	b := NewButton(n.cellBase(node, notificationDismissCol), "")
	b.SetVariant(theme.ButtonClose)
	b.SetStartIcon(theme.IconClose)
	b.SubscribeClicked(func() { n.tree.FireRowAction(notificationDismissCol, node) })
	return b
}

// cellBase names the cell's widget subtree after the row's stable key (or
// the node pointer for keyless rows) so sibling rows never share an id.
func (n *NotificationList) cellBase(node *TreeNode, col int) string {
	key := string(n.tree.RowKeyOf(node))
	if key == "" {
		key = fmt.Sprintf("node%p", node)
	}
	return fmt.Sprintf("%s.cell.%s.%d", n.ID(), key, col)
}

// severityIcon resolves the row's leading icon: an explicit Icon field wins,
// else the severity's icon, else the generic notifications glyph.
func (n *NotificationList) severityIcon(node *TreeNode) string {
	if icon := notificationStr(node.Record[n.IconField]); icon != "" {
		return icon
	}
	switch notificationStr(node.Record[n.SeverityField]) {
	case "info":
		return theme.IconInfo
	case "success":
		return theme.IconCheckCircle
	case "warning":
		return theme.IconWarning
	case "error":
		return theme.IconError
	default:
		return theme.IconNotifications
	}
}

// severityToken maps the row's severity to its semantic colour role —
// tokens, never raw colours.
func (n *NotificationList) severityToken(node *TreeNode) theme.ColorToken {
	switch notificationStr(node.Record[n.SeverityField]) {
	case "info":
		return theme.ColorInfo
	case "success":
		return theme.ColorSuccess
	case "warning":
		return theme.ColorWarning
	case "error":
		return theme.ColorError
	default:
		return theme.ColorInfo
	}
}

// scopeLabel returns the row's scope chip text: empty for user-scoped (the
// default) and empty-valued rows — no dead chrome.
func (n *NotificationList) scopeLabel(node *TreeNode) string {
	scope := notificationStr(node.Record[n.ScopeField])
	if scope == "" || scope == "user" {
		return ""
	}
	if c := scope[0]; c >= 'a' && c <= 'z' {
		return string(c-('a'-'A')) + scope[1:]
	}
	return scope
}

// effUnreadDot resolves the unread-dot ink: override else Primary.
func (n *NotificationList) effUnreadDot() theme.ColorValue {
	if !n.UnreadDot.IsZero() {
		return n.UnreadDot
	}
	return theme.TokenColor(theme.ColorPrimary)
}

// effSecondaryText resolves the muted ink for detail + time: override else
// OnSurfaceVariant.
func (n *NotificationList) effSecondaryText() theme.ColorValue {
	if !n.SecondaryText.IsZero() {
		return n.SecondaryText
	}
	return theme.TokenColor(theme.ColorOnSurfaceVariant)
}

// effIconSize resolves the severity glyph size through the grid unit.
func (n *NotificationList) effIconSize() int {
	return n.IconSize.Or(theme.Active().Tokens.Space(theme.IconUnitSm))
}

// ── Layout ──────────────────────────────────────────────────────────────────

// Measure reports the active presentation's natural size: the Tree (floored
// so the empty state still reads when the feed holds no rows) for List, the
// stack host for Stack, or zero for Toasts — and zero whenever the whole
// list is closed (Open is false), mirroring Alert.Measure.
func (n *NotificationList) Measure(cons render.Constraints) render.Size {
	// A closed list, an empty Stack, or Toasts (which never occupies inline
	// space) must report a true zero — not the Tree layout's legibility
	// floor from SetMinSize, which ClampToHints would otherwise enforce as
	// a hard minimum even here.
	if !n.Open {
		return render.Size{}
	}
	switch n.ListLayout {
	case NotificationListLayoutStack:
		if len(n.stackHost.Children()) == 0 {
			return render.Size{}
		}
		return n.ClampToHints(n.stackHost.Measure(cons), cons)
	case NotificationListLayoutToasts:
		return render.Size{}
	default:
		natural := n.tree.Measure(cons)
		if len(n.tree.VisibleNodes()) == 0 {
			tok := theme.Active().Tokens
			var empty render.Size
			if n.emptyStateShown() {
				empty = n.emptyStateFor().Measure(render.Constraints{MaxW: cons.MaxW, MaxH: cons.MaxH})
			} else {
				empty = n.empty.Measure(render.Constraints{MaxW: cons.MaxW, MaxH: cons.MaxH})
			}
			if empty.W+tok.Space(8) > natural.W {
				natural.W = empty.W + tok.Space(8)
			}
			if empty.H+tok.Space(16) > natural.H {
				natural.H = empty.H + tok.Space(16)
			}
		}
		return n.ClampToHints(natural, cons)
	}
}

// Layout lays out the active presentation and collapses the others to
// zero (core.CollapseHiddenBounds, driven by applyLayoutVisibility's
// SetVisible calls). Toasts lays out nothing inline — its content is
// positioned separately in DrawOverlay.
func (n *NotificationList) Layout(r render.Rect) {
	n.SetBounds(r)
	// ListLayout is an exported field: a direct write skips SetLayout, which
	// left the wrong presentation hidden — laid out, then collapsed by the
	// sweep below, on every pass. Re-sync here; SetVisible is a no-op when
	// nothing changed.
	n.applyLayoutVisibility()
	if !n.Open {
		core.CollapseHiddenBounds(n.Children(), r)
		return
	}
	switch n.ListLayout {
	case NotificationListLayoutStack:
		n.stackHost.Layout(r)
	case NotificationListLayoutToasts:
		// zero layout space; DrawOverlay positions the toasts.
	default:
		n.tree.Layout(r)
		if n.emptyStateShown() {
			st := n.emptyStateFor()
			st.Layout(n.emptyStateSlot.rect(r))
		} else if n.empty.IsVisible() {
			// A hidden label is left to the sweep below: placing it first would
			// move it out and back on every pass.
			size := n.empty.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
			w := min(size.W, r.W)
			h := min(size.H, r.H)
			n.empty.Layout(render.Rect{X: r.X + (r.W-w)/2, Y: r.Y + (r.H-h)/2, W: w, H: h})
		}
	}
	core.CollapseHiddenBounds(n.Children(), r)
}

// Draw paints the list and, while it is shown, the owned EmptyState on top
// of the body. It exists because the promoted BaseWidget.Draw calls
// BaseWidget.Children directly, so the Children override (which is what
// includes the state for hit testing and focus) would otherwise never
// paint: with EmptyTitle set the body would draw blank while the muted
// label stays hidden. Like Tree's drawEmptyState it lays the state out
// first, as a host may repaint without re-laying the list out after the
// data settled.
func (n *NotificationList) Draw(s canvas.Surface) {
	n.BaseWidget.Draw(s)
	if !n.emptyStateShown() {
		return
	}
	st := n.emptyStateFor()
	st.Layout(n.emptyStateSlot.rect(n.Bounds()))
	core.DrawChildrenClipped(s, n.Bounds(), []core.Widget{st})
}

// Update polls the bound source (through the inner Tree, which drains Poller
// sources on the UI goroutine), toggles the empty state, and advances the
// Toasts auto-hide countdown.
func (n *NotificationList) Update() {
	n.tree.Update()
	n.BaseWidget.Update()
	if n.pendingLoad {
		n.loaded = true
		n.pendingLoad = false
	}
	n.syncEmpty()
	switch n.ListLayout {
	case NotificationListLayoutStack:
		n.syncStackDataState()
	case NotificationListLayoutToasts:
		n.syncToastsDataState()
		n.updateToasts()
	}
}

// syncEmpty shows the muted "No notifications" Label only once a page has
// landed and the feed holds no rows — or, when EmptyTitle is set, the owned
// EmptyState in its place (hiding the Label). The label is a widget in the
// tree, not a row, and fires nothing; the state's action publishes
// EmptyAction. The Toasts layout never shows either.
func (n *NotificationList) syncEmpty() {
	showState := n.emptyStateShown()
	show := !showState && n.ListLayout == NotificationListLayoutList && n.loaded && len(n.tree.VisibleNodes()) == 0
	labelChanged := n.empty.IsVisible() != show
	stateChanged := showState != n.lastEmptyState
	if !labelChanged && !stateChanged {
		return
	}
	n.empty.SetVisible(show)
	n.lastEmptyState = showState
	n.Repaint()
}

// ── Record helpers ──────────────────────────────────────────────────────────

// notificationStr reads a stringish record value: strings verbatim, times in
// RFC3339, anything else via fmt.Sprint. Nil reads "".
func notificationStr(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case time.Time:
		if t.IsZero() {
			return ""
		}
		return t.Format(time.RFC3339)
	default:
		return fmt.Sprint(v)
	}
}

// notificationTime reads a timestamp record value: time.Time directly, else
// RFC3339 strings and unix seconds. ok=false reads as absent (unread / no
// stamp), never as the zero time.
func notificationTime(v any) (t time.Time, ok bool) {
	switch c := v.(type) {
	case nil:
		return time.Time{}, false
	case time.Time:
		if c.IsZero() {
			return time.Time{}, false
		}
		return c, true
	case string:
		if c == "" {
			return time.Time{}, false
		}
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"} {
			if parsed, err := time.Parse(layout, c); err == nil {
				return parsed, true
			}
		}
		return time.Time{}, false
	case int64:
		return time.Unix(c, 0), true
	case float64:
		return time.Unix(int64(c), 0), true
	case int:
		return time.Unix(int64(c), 0), true
	}
	return time.Time{}, false
}

// setRecordField writes one field into the node's record, allocating the map
// for keyless static rows that carry none.
func setRecordField(node *TreeNode, field string, v any) {
	if node.Record == nil {
		node.Record = map[string]any{}
	}
	node.Record[field] = v
}

// formatRelativeTime renders the trailing stamp: "just now", "3m", "2h",
// "yesterday", "3d", else "Jan 2". Future stamps (clock skew) read "just
// now".
func formatRelativeTime(now, t time.Time) string {
	if t.After(now) {
		return "just now"
	}
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	case d < 48*time.Hour:
		return "yesterday"
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd", int(d/(24*time.Hour)))
	default:
		return t.Format("Jan 2")
	}
}

// ── Hiding wrapper ──────────────────────────────────────────────────────────

// notificationSource wraps the consumer's DataSource so dismissed rows stay
// hidden locally until the source reloads. It forwards pages (minus hidden
// root keys), republishes the inner change broadcast, and delegates Reload
// and Poll so refresh and background polling keep working through the
// indirection.
//
// Dismiss-hiding is keyed, never predicated: only the exact keys dismissed
// this session are dropped from whatever pages arrive, so the "never filter
// a partial set" rule holds — the widget never judges unloaded rows.
type notificationSource struct {
	inner   DataSource
	hidden  map[RowKey]bool
	changes core.Publisher[Change]
	unsub   func()
}

func wrapNotificationSource(inner DataSource) *notificationSource {
	s := &notificationSource{inner: inner, hidden: map[RowKey]bool{}}
	if inner != nil {
		s.unsub = inner.Changes().Subscribe(s.onInnerChange)
	}
	return s
}

// Columns returns nil: the list's columns are fixed by the constructor and a
// source-advertised layout must never replace them.
func (s *notificationSource) Columns() []TreeColumn { return nil }

// Changes returns the wrapper's broadcast: the inner broadcast republished,
// plus locally-synthesised removals for dismiss-hides.
func (s *notificationSource) Changes() *core.Publisher[Change] { return &s.changes }

// Page serves the inner page with locally-dismissed root keys dropped. Total
// is decremented for the dropped keys so the scrollbar stays honest.
func (s *notificationSource) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	if s.inner == nil {
		done(Page{Total: 0}, nil)
		return
	}
	s.inner.Page(parent, offset, limit, func(p Page, err error) {
		if err != nil || len(s.hidden) == 0 || parent != "" {
			done(p, err)
			return
		}
		kept := p.Items[:0]
		dropped := 0
		for _, item := range p.Items {
			if s.hidden[item.Key] {
				dropped++
				continue
			}
			kept = append(kept, item)
		}
		p.Items = kept
		if p.Total >= 0 {
			p.Total -= dropped
			if p.Total < 0 {
				p.Total = 0
			}
		}
		done(p, nil)
	})
}

// Reload re-fetches through the inner source when it supports it.
func (s *notificationSource) Reload() {
	if r, ok := s.inner.(interface{ Reload() }); ok {
		r.Reload()
	}
}

// Poll drains a Poller inner source on the UI goroutine.
func (s *notificationSource) Poll() {
	if p, ok := s.inner.(Poller); ok {
		p.Poll()
	}
}

// hide drops key from the visible feed until the next reload.
func (s *notificationSource) hide(key RowKey) {
	if key == "" || s.hidden[key] {
		return
	}
	s.hidden[key] = true
	s.changes.Publish(Change{Kind: ChangeRemove, Key: key})
}

// onInnerChange republishes the inner broadcast; a reload is the source of
// truth again, so the local hide set clears.
func (s *notificationSource) onInnerChange(c Change) {
	if c.Kind == ChangeReload {
		s.hidden = map[RowKey]bool{}
	}
	s.changes.Publish(c)
}
