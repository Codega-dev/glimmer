package inputs

import (
	"image"
	"image/color"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/selection"
	"github.com/ricochet2200/glimmer/theme"
)

// SelectableIndicator picks the leading glyph painted next to each option.
// Each variant changes the per-row geometry, not the selection model.
type SelectableIndicator int

const (
	// SelectableIndicatorBox is the Checkbox-style filled square (with optional
	// indeterminate bar). Pairs with SelectionMulti by default.
	SelectableIndicatorBox SelectableIndicator = iota
	// SelectableIndicatorRing is the Radio-style ring + dot. Pairs with
	// SelectionSingle by default.
	SelectableIndicatorRing
	// SelectableIndicatorCard renders each option as a full-width outlined tile
	// with a leading ring, a title (the option label), an optional secondary
	// description line (Descriptions), and an optional right-aligned value
	// (Trailing). The selected tile gains a Primary outline + state-layer
	// fill. Single-select only (radio-card).
	//
	// The value is 3, not 2: 2 was the retired ButtonFill (segmented-button)
	// value, which stays unused so stored values keep their meaning.
	SelectableIndicatorCard SelectableIndicator = 3
)

// SelectableOrientation selects the layout axis for the option strip.
type SelectableOrientation int

const (
	SelectableOrientationVertical SelectableOrientation = iota
	SelectableOrientationHorizontal
)

// SelectableSize selects density. Medium is the default; Small tightens
// indicators and row heights.
type SelectableSize int

const (
	SelectableSizeMedium SelectableSize = iota
	SelectableSizeSmall
)

// SelectableList is a row/column of selectable options drawn with a
// configurable indicator glyph. It backs the [Checkbox] and [RadioButton]
// facades — those are thin wrappers that fix the Indicator + Mode pair for
// source-level compatibility. A segmented strip is a [ButtonGroup], not a
// SelectableList.
//
// Variants (mirrors https://mui.com/material-ui/react-checkbox/ +
// /react-radio-button/):
//   - Indicator: Box (Checkbox), Ring (RadioButton), Card (radio-card tiles).
//   - Mode: SelectionSingle (radio-like), SelectionMulti (checkbox-like),
//     SelectionNone (read-only).
//   - Orientation: Vertical (default for Box/Ring) or Horizontal.
//   - Size: Medium / Small.
//   - Color: tints the active-state fill via the shared WidgetColor.
//
// **invariant:** when Mode == selection.Single, at most one entry of
// Selected is true and SelectedIndex points to that entry (or -1 for
// none); the click handler enforces this by replacing Selected on each
// press.
type SelectableList struct {
	*core.BaseWidget

	Options       []string
	Selected      map[int]bool
	Indeterminate map[int]bool
	SelectedIndex int

	// TextColor overlays the derived label tone; zero follows the theme.
	TextColor theme.ColorValue

	// textStyle memoises the derived label style. ResolveStyle keys its cache
	// on the pointer it is handed, so a freshly built Style every frame would
	// re-resolve every frame.
	textStyle    *render.Style
	textStyleKey color.RGBA

	// Card-mode (SelectableIndicatorCard) per-option content. Both are optional and
	// index-aligned with Options; a missing or empty entry simply omits that
	// line. Ignored by the Box / Ring indicators.
	Descriptions []string // secondary line under the title
	Trailing     []string // right-aligned value (e.g. a price)

	// OptionIcons holds per-option leading icons for Card-mode tiles,
	// index-aligned with Options: icon names drawn on the title line before
	// the title through theme.Active().ResolveIcon, so an unknown name shows
	// the missing-icon glyph. A missing or empty entry draws none and shifts
	// nothing. Ignored by the Box / Ring indicators.
	OptionIcons []string

	// OptionWidgets holds an optional live child widget per Card-mode option,
	// index-aligned with Options. A non-nil entry is laid out and drawn inside
	// that tile (in a band below the title/description) and receives its own
	// events — e.g. a ComboBox embedded in a radio-card. The tile grows to fit
	// it. Ignored by the Box / Ring indicators.
	//
	// The canonical entry is a content container obtained from
	// [SelectableList.OptionContainer] — the card's "open" region that hosts
	// zero or more dropped widgets and round-trips through the host. A bare
	// single widget (via [SelectableList.SetOptionWidget]) is also honoured.
	OptionWidgets []core.Widget

	Mode        selection.Mode
	Indicator   SelectableIndicator
	Orientation SelectableOrientation
	Size        SelectableSize
	Color       WidgetColor
	Enabled     bool

	// StrikeOnComplete, when true, renders a checked option's label
	// struck-through in the disabled-content tone — the Material 3 "completed task"
	// treatment. Behaviour, not just paint: it is the opt-in the CheckboxTask
	// variant flips. Off by default; the indicator box itself is unaffected.
	StrikeOnComplete bool

	// RequireSelection, when true, forbids clearing the selection in Single
	// mode: reclicking the active option is a no-op instead of deselecting.
	// This is what makes a [RadioButton] a true radio.
	RequireSelection bool

	// RowHeightMult is the per-option row height as a Space multiple; 0 keeps
	// the per-Indicator/Size default.
	RowHeightMult float64
	// OptionSpacingMult is the gap between options as a Space multiple; the
	// default 1 is 4px at the default 4px SpacingBase.
	OptionSpacingMult float64

	// ContentInsetX adds horizontal inset to the option indicators when used
	// as a Tree cell editor (implements cellInsetEditor). Used by the Tree
	// to align cell content with column padding.
	ContentInsetX int

	changed core.Publisher[[]int]
	hot     int

	// Inline option-label editing (host-driven; see
	// selectablelist_edit.go). editing is true while one option's label is
	// being edited in place; editIndex is which option.
	editing      bool
	editIndex    int
	editBuf      []rune
	editCursor   int
	selectAll    bool
	optionEdited core.Publisher[struct{}]

	// source, when non-nil, is a data.PagedSource[string] that owns the option
	// labels (see selectablelist_source.go). A bound list caches the source's
	// items in Options and rebuilds on every Changes delta; the widget no longer
	// authors its labels. sourceUnsub drops the Changes subscription on rebind /
	// teardown.
	source      data.PagedSource[string]
	sourceUnsub func()
	fetch       data.FetchState
	dataTick    int
	dataErr     *DataError

	// readGated, when true (Checkbox / RadioButton facades), makes the
	// read state ignore clicks and hover. A bare SelectableList is not
	// gated: composite hosts drive its columns directly.
	readGated bool
}

// NewSelectableList constructs a generic SelectableList with no options
// and SelectableIndicatorBox / SelectionMulti defaults. Most callers should use
// [NewCheckbox] or [NewRadioButton] instead —
// those set Indicator + Mode + Orientation for their respective MUI
// component. For a segmented strip of options, use [NewSegmentedGroup].
func NewSelectableList(id string, options []string) *SelectableList {
	s := &SelectableList{
		BaseWidget:        core.NewBaseWidget(id),
		Options:           append([]string{}, options...),
		Selected:          map[int]bool{},
		Indeterminate:     map[int]bool{},
		SelectedIndex:     -1,
		Mode:              selection.Multi,
		Indicator:         SelectableIndicatorBox,
		Orientation:       SelectableOrientationVertical,
		Enabled:           true,
		OptionSpacingMult: 1,
		hot:               -1,
	}
	s.OnMouseDown = func(ev *core.MouseEvent) {
		if !s.Enabled || s.isRead() || s.Mode == selection.None || ev.Button != core.MouseButtonLeft {
			return
		}
		idx := s.optionAt(ev.Pos.X, ev.Pos.Y)
		if idx < 0 || idx >= len(s.Options) {
			return
		}
		// A press inside a tile's embedded widget belongs to that widget
		// (the dispatcher routes it there via Children); don't also toggle.
		if w := s.optionWidget(idx); w != nil && w.Bounds().Contains(ev.Pos.X, ev.Pos.Y) {
			return
		}
		if s.applyClick(idx) {
			s.changed.Publish(s.SelectedIndexes())
			s.RepaintSelf()
		}
		ev.Handled = true
	}
	s.OnHover = func(ev *core.HoverEvent) {
		if s.isRead() {
			// Default cursor at read: the rows are shown, not clickable.
			core.SetCursorShape(core.CursorShapeDefault)
			if s.hot != -1 {
				s.hot = -1
				s.RepaintSelf()
			}
			return
		}
		if !ev.Entered && s.hot != -1 {
			s.hot = -1
			s.RepaintSelf()
		}
	}
	s.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if s.isRead() {
			if s.hot != -1 {
				s.hot = -1
				s.RepaintSelf()
			}
			return
		}
		newHot := s.optionAt(ev.Pos.X, ev.Pos.Y)
		if newHot != s.hot {
			s.hot = newHot
			s.RepaintSelf()
		}
	}
	s.SetStretch(1, 0)
	return s
}

// Variant reports the list's shape under the framework's Variant name: the
// leading indicator, which decides whether rows read as checkboxes, radios
// or cards. It reads the Indicator field — the one source
// of truth layout and paint branch on.
func (s *SelectableList) Variant() SelectableIndicator { return s.Indicator }

// SetVariant switches the indicator under the framework's Variant name and
// repaints.
func (s *SelectableList) SetVariant(v SelectableIndicator) {
	s.Indicator = v
	s.Repaint()
}

// SetStrikeOnComplete toggles the completed-task label treatment (see
// [SelectableList.StrikeOnComplete]) and repaints.
func (s *SelectableList) SetStrikeOnComplete(b bool) {
	s.StrikeOnComplete = b
	s.Repaint()
}

// SetContentInsetX sets the horizontal inset applied to indicators when used
// as a Tree cell editor. Implements the cellInsetEditor interface for use with
// [Tree.Layout] so checkboxes and radios align correctly with other cell editors.
func (s *SelectableList) SetContentInsetX(px int) { s.ContentInsetX = px }

// isRead reports whether effective access is AccessRead and this list is
// read-gated (Checkbox / RadioButton): the marks show at full strength but
// clicks and hover are ignored.
func (s *SelectableList) isRead() bool {
	return s.readGated && core.EffectiveAccess(s) == core.AccessRead
}

// SetEnabled sets the list's Enabled field, the flag its click handling and
// paint read, alongside the base widget's enabled flag, and repaints. It
// shadows [core.BaseWidget.SetEnabled] so `w.SetEnabled(v)` and `w.Enabled = v`
// leave the list in the same state.
func (s *SelectableList) SetEnabled(e bool) {
	s.BaseWidget.SetEnabled(e)
	s.Enabled = e
	s.Repaint()
}

// optionStruck reports whether option i renders with the completed-task
// treatment: StrikeOnComplete on and the option checked.
func (s *SelectableList) optionStruck(i int) bool {
	return s.StrikeOnComplete && s.Selected[i]
}

// SubscribeChanged registers fn for selection-change notifications. The
// payload is the sorted list of currently-selected indices.
func (s *SelectableList) SubscribeChanged(fn func([]int)) func() {
	return s.changed.Subscribe(fn)
}

// SetOptionWidget installs a live child widget in Card-mode option i (see
// [SelectableList.OptionWidgets]), growing the slice as needed. Only the
// SelectableIndicatorCard variant renders it. Pass nil to clear.
func (s *SelectableList) SetOptionWidget(i int, w core.Widget) {
	for len(s.OptionWidgets) <= i {
		s.OptionWidgets = append(s.OptionWidgets, nil)
	}
	s.OptionWidgets[i] = w
}

// OptionContainer returns the content container for Card-mode option i — the
// radio card's "open" region — lazily creating an empty vertical-layout
// container and installing it as OptionWidgets[i] on first request. Drop
// widgets into the returned container (a ComboBox, a TextInput, a row of
// controls) and the tile grows to fit; an empty container renders as a plain
// text card. This is the canonical target a host drops into and
// round-trips ("the right side acts like any other container"). Only the
// SelectableIndicatorCard variant renders it.
//
// The container is a plain [core.BaseWidget] with a vertical layout — glimmer's
// minimal container — so inputs stays free of a containers import.
func (s *SelectableList) OptionContainer(i int) *core.BaseWidget {
	if c, ok := s.optionWidget(i).(*core.BaseWidget); ok && c != nil {
		return c
	}
	c := core.NewBaseWidget(s.ID() + "-card" + strconv.Itoa(i))
	c.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	c.SetStretch(1, 0)
	s.BaseWidget.AddChild(c) // parent link + history propagation, as AddChild does
	s.SetOptionWidget(i, c)
	return c
}

// AddCardChild adds w to Card-mode option i's content container (via
// [SelectableList.OptionContainer], creating it on first use), so a radio card
// can host one or more embedded widgets. This is the managed "add a child to
// option i" primitive a host round-trips — the AddTab analogue
// for radio cards, carrying the target option index explicitly rather than
// relying on child order. Only the SelectableIndicatorCard variant renders it.
func (s *SelectableList) AddCardChild(i int, w core.Widget) {
	if w == nil {
		return
	}
	s.OptionContainer(i).AddChild(w)
}

// CardOptionAt maps a screen point to the Card-mode option index under it, or
// -1 (including for every non-Card indicator). The host uses it to route a
// drop to the card the cursor is over.
func (s *SelectableList) CardOptionAt(x, y int) int {
	if s.Indicator != SelectableIndicatorCard {
		return -1
	}
	return s.optionAt(x, y)
}

// AddChild attaches w as the next Card-mode option widget: it fills the lowest
// option index that has no widget yet (option 0 first). This lets generic
// child-authoring — host drag-drop and the round-tripped
// `radio.AddChild(combo)` source — embed a widget in a radio-card tile without
// a bespoke edge type. Parent/history bookkeeping goes through BaseWidget so
// events route correctly.
//
// Only the Card indicator has anywhere to put a child, so a Ring list
// refuses one outright rather than filing it somewhere nothing draws. That
// is the [core.ChildAcceptor] contract, and it is what stops a design surface
// from accepting a drop the widget could never show. Set the indicator before
// adding children (which is the order both the emitter and the host use).
func (s *SelectableList) AddChild(w core.Widget) {
	if w == nil || !s.AcceptsChildren() {
		return
	}
	s.BaseWidget.AddChild(w) // parent link + history propagation
	for i := 0; i < len(s.OptionWidgets); i++ {
		if s.OptionWidgets[i] == nil {
			s.OptionWidgets[i] = w
			return
		}
	}
	s.OptionWidgets = append(s.OptionWidgets, w)
}

// AcceptsChildren reports whether this list has anywhere to put a child: only
// the Card indicator does, whose option tiles embed widgets. A Ring
// list is a leaf — saying so keeps a design surface from offering it
// as a drop target and then losing the drop. Satisfies [core.ChildAcceptor].
func (s *SelectableList) AcceptsChildren() bool { return s.Indicator == SelectableIndicatorCard }

// InsertChild fills the next free option slot with w; the index is ignored.
// Option slots are addressed by option, not by child order — AddCardChild(i, w)
// is the primitive that names one — so there is no slot an insertion index
// could mean, and HonorsChildIndex reports false. The override still matters:
// it keeps AddChild's slot bookkeeping from being bypassed by BaseWidget's
// promoted InsertChild, which would leave OptionWidgets out of step with the
// children the list actually holds.
func (s *SelectableList) InsertChild(w core.Widget, _ int) { s.AddChild(w) }

// HonorsChildIndex reports false — see InsertChild. Satisfies [core.ChildHost].
func (s *SelectableList) HonorsChildIndex() bool { return false }

// RemoveChild detaches an option widget, clearing its slot (see AddChild).
func (s *SelectableList) RemoveChild(w core.Widget) {
	s.BaseWidget.RemoveChild(w)
	for i := range s.OptionWidgets {
		if s.OptionWidgets[i] == w {
			s.OptionWidgets[i] = nil
			return
		}
	}
}

// SelectedIndexes returns the currently-selected indices in ascending
// order.
func (s *SelectableList) SelectedIndexes() []int {
	out := make([]int, 0, len(s.Selected))
	for i := 0; i < len(s.Options); i++ {
		if s.Selected[i] {
			out = append(out, i)
		}
	}
	return out
}

// applyClick mutates Selected / SelectedIndex in response to a press on
// option idx and reports whether the selection changed. Single-mode
// behaviour: the radio indicators (Ring, Card) are Material 3/MUI radios —
// clicking the selected option keeps it selected (radios are not
// deselectable). Single-mode click on anything else replaces the selection.
// Multi-mode toggles the entry.
func (s *SelectableList) applyClick(idx int) bool {
	if s.Mode == selection.Single {
		if s.Selected[idx] {
			if s.RequireSelection || s.Indicator == SelectableIndicatorRing || s.Indicator == SelectableIndicatorCard {
				return false
			}
			s.Selected = map[int]bool{}
			s.SelectedIndex = -1
		} else {
			s.Selected = map[int]bool{idx: true}
			s.SelectedIndex = idx
		}
		return true
	}
	delete(s.Indeterminate, idx)
	if s.Selected[idx] {
		delete(s.Selected, idx)
	} else {
		s.Selected[idx] = true
	}
	return true
}

// boxSize returns the Box-indicator side length for the current Size.
func (s *SelectableList) boxSize() int {
	if s.Size == SelectableSizeSmall {
		return 14
	}
	return 18
}

// outerD returns the Ring-indicator outer diameter for the current Size.
func (s *SelectableList) outerD() int {
	if s.Size == SelectableSizeSmall {
		return 16
	}
	return 20
}

// innerD returns the Ring-indicator inner-dot diameter for the current
// Size.
func (s *SelectableList) innerD() int {
	if s.Size == SelectableSizeSmall {
		return 8
	}
	return 10
}

// effectiveRowHeight returns the per-option row height — either an
// explicit RowHeightMult if set, or a per-Indicator-and-Size default.
func (s *SelectableList) effectiveRowHeight() int {
	if s.RowHeightMult > 0 {
		return theme.Active().Tokens.Space(s.RowHeightMult)
	}
	if s.Size == SelectableSizeSmall {
		return 20
	}
	return 24
}

// optionsVOffset centres the box/ring option block vertically when the widget's
// bounds are taller than its content — the case when a Tree lays the control out
// edge-to-edge in a 40dp row, so a small checkbox sits (and is clickable) in the
// vertical middle rather than pinned to the top. Zero for a content-sized
// standalone list, and for the card indicator (its own path owns vertical
// layout).
func (s *SelectableList) optionsVOffset() int {
	if s.Indicator == SelectableIndicatorCard {
		return 0
	}
	n := len(s.Options)
	if n == 0 {
		return 0
	}
	st := s.themedStyle()
	rowH := s.effectiveRowHeight()
	contentH := n*rowH + (n-1)*s.optionGap()
	if avail := s.Bounds().H - st.Padding.Top - st.Padding.Bottom; avail > contentH {
		return (avail - contentH) / 2
	}
	return 0
}

// selectableTextColor is the label tone for a checkbox or radio row. The
// Checkbox and RadioButton tables this replaced carried the same value — the
// indicator shape never changed the text — so one derivation covers both.
func selectableTextColor(t theme.Tokens) color.RGBA { return t.OnSurface }

// themedStyle resolves the label style for the current indicator, rebuilt only
// when the resolved colour changes so ResolveStyle's pointer-keyed cache keeps
// holding.
func (s *SelectableList) themedStyle() *render.Style {
	col := s.TextColor.Or(selectableTextColor(theme.Active().Tokens))
	if s.textStyle == nil || s.textStyleKey != col {
		c := col
		s.textStyle = &render.Style{TextColor: &c}
		s.textStyleKey = col
	}
	return s.ResolveStyle(s.textStyle)
}

// effTextColor reports the label colour the property panel should show: the override
// when set, else the derived default recovered to its theme token.
func (s *SelectableList) effTextColor() theme.ColorValue {
	if !s.TextColor.IsZero() {
		return s.TextColor
	}
	return theme.ColorValueForColor(selectableTextColor(theme.Active().Tokens))
}

// maxOptionLabelWidth is the label width SelectableList reserves for its widest
// option. For each label it takes the larger of the proportional UI-face advance
// DrawUIText actually paints (render.MeasureUITextWidth) and the fixed-cell
// monospace estimate render.MaxOptionWidth produces. Reserving only the
// monospace estimate under-reserves proportional labels — "sum"/"max" estimate
// ~21px but paint ~24px — and clip; the max keeps the natural width at least
// as large as before. render.MaxOptionWidth itself is deliberately left
// untouched for its other callers.
func maxOptionLabelWidth(options []string) int {
	width := 0
	for _, option := range options {
		w := render.MaxOptionWidth([]string{option})
		if pw := render.MeasureUITextWidth(option); pw > w {
			w = pw
		}
		if w > width {
			width = w
		}
	}
	return width
}

func (s *SelectableList) Measure(cs render.Constraints) render.Size {
	if s.waitingData() || s.failedData() {
		rowH := s.effectiveRowHeight()
		if rowH < 1 {
			rowH = 1
		}
		return s.ClampToHints(render.Size{W: cs.MaxW, H: 5 * rowH}, cs)
	}
	if s.Indicator == SelectableIndicatorCard {
		return s.measureCard(cs)
	}
	st := s.themedStyle()
	var indicatorW int
	switch s.Indicator {
	case SelectableIndicatorRing:
		indicatorW = s.outerD()
	default:
		indicatorW = s.boxSize()
	}
	rowH := s.effectiveRowHeight()
	labelW := maxOptionLabelWidth(s.Options)
	labelGap := 0
	if labelW > 0 {
		labelGap = theme.Active().Tokens.Space(theme.GapUnitDefault) // only reserve indicator→label gap when at least one option has text
	}
	contentW := indicatorW + labelGap + labelW
	contentH := len(s.Options)*rowH + max(0, len(s.Options)-1)*s.optionGap()
	natural := render.Size{
		W: contentW + st.Padding.Left + st.Padding.Right,
		H: contentH + st.Padding.Top + st.Padding.Bottom,
	}
	// The indicator (checkbox box / radio ring) is uncompressible: a parent
	// that shrinks us — e.g. a narrow Tree column — must floor on the box and
	// never crush it to a clipped sliver. Any option labels stay soft (they
	// ellipsize), so only the indicator + padding enters the intrinsic min.
	if indMin := indicatorW + st.Padding.Left + st.Padding.Right; indMin > s.Hints.Min.W {
		s.Hints.Min.W = indMin
	}
	return s.ClampToHints(natural, cs)
}

// cardPad is the per-side content inset inside a Card tile.
func (s *SelectableList) cardPad() int { return theme.Active().Tokens.Space(3) }

// cardGap is the vertical gap between adjacent Card tiles.
func (s *SelectableList) cardGap() int { return theme.Active().Tokens.Space(2) }

// cardHasDescription reports whether any option carries a description line,
// which makes every tile taller so the stack stays uniform.
func (s *SelectableList) cardHasDescription() bool {
	for _, d := range s.Descriptions {
		if d != "" {
			return true
		}
	}
	return false
}

// cardBaseTileHeight returns the uniform title-region height of a Card tile:
// content padding plus a title line, plus a description line when any option
// has one. Floored so the leading ring always fits. A tile that hosts an
// OptionWidget grows past this — see cardTileHeight.
func (s *SelectableList) cardBaseTileHeight() int {
	tok := theme.Active().Tokens
	h := tok.Space(3)*2 + render.UITextHeight
	if s.cardHasDescription() {
		h += tok.Space(1) + render.UITextHeightSmall
	}
	if floor := s.outerD() + tok.Space(2)*2; h < floor {
		h = floor
	}
	return h
}

// optionWidget returns the embedded child widget for option i, or nil.
func (s *SelectableList) optionWidget(i int) core.Widget {
	if i >= 0 && i < len(s.OptionWidgets) {
		return s.OptionWidgets[i]
	}
	return nil
}

// optionIcon returns the per-option icon name for Card-mode option i, or ""
// when none is set.
func (s *SelectableList) optionIcon(i int) string {
	if i >= 0 && i < len(s.OptionIcons) {
		return s.OptionIcons[i]
	}
	return ""
}

// anyOptionIcon reports whether any option carries a per-option Card-mode
// icon (see OptionIcons).
func (s *SelectableList) anyOptionIcon() bool {
	for i := range s.Options {
		if s.optionIcon(i) != "" {
			return true
		}
	}
	return false
}

// cardTileHeight returns the full height of Card tile i: the base title region
// plus, when option i hosts an OptionWidget, that widget's height and a bottom
// pad. Non-widget tiles equal cardBaseTileHeight.
func (s *SelectableList) cardTileHeight(i int) int {
	h := s.cardBaseTileHeight()
	if w := s.optionWidget(i); w != nil {
		h += w.Measure(render.Constraints{}).H + s.cardPad()
	}
	return h
}

// cardTileTop returns the Y offset (from the widget's top) of Card tile i,
// summing the heights and gaps of the tiles above it.
func (s *SelectableList) cardTileTop(i int) int {
	y := 0
	for k := 0; k < i; k++ {
		y += s.cardTileHeight(k) + s.cardGap()
	}
	return y
}

// measureCard sizes the vertical stack of Card tiles: a full-width column whose
// natural width fits the widest title/description plus the leading ring and an
// optional trailing value, and whose height stacks every tile with cardGap.
func (s *SelectableList) measureCard(cs render.Constraints) render.Size {
	tok := theme.Active().Tokens
	pad := s.cardPad()
	ring := s.outerD()
	gap := tok.Space(2)

	textW := maxOptionLabelWidth(s.Options)
	for _, d := range s.Descriptions {
		if w := render.MeasureUITextWidthSmall(d); w > textW {
			textW = w
		}
	}
	trailW := 0
	for _, tr := range s.Trailing {
		if w := render.MeasureUITextWidth(tr); w > trailW {
			trailW = w
		}
	}
	if s.anyOptionIcon() {
		textW += tok.Space(theme.IconUnitSm) + tok.Space(theme.IconLabelGapUnits)
	}

	contentW := pad + ring + gap + textW
	if trailW > 0 {
		contentW += gap + trailW
	}
	contentW += pad

	n := len(s.Options)
	totalH := max(0, n-1) * s.cardGap()
	for i := range s.Options {
		totalH += s.cardTileHeight(i)
		if w := s.optionWidget(i); w != nil {
			if ww := w.Measure(render.Constraints{}).W + 2*pad; ww > contentW {
				contentW = ww
			}
		}
	}
	return s.ClampToHints(render.Size{W: contentW, H: totalH}, cs)
}

// drawTileEdge paints one tile outline. Split out of drawCardTiles so the
// edge call sits in a function with no checked-fill markers: the
// single-active-signal check reads per function, and the resting hairline
// (like the suppressed-when-selected width the caller passes) is not a
// second active signal.
func drawTileEdge(layer canvas.Surface, tile render.Rect, radius, w int, col color.RGBA) {
	if w <= 0 {
		return
	}
	render.DrawRoundedOutline(layer, tile, radius, w, col)
}

// drawCardTiles paints the Card indicator: a vertical stack of outlined tiles,
// each with a leading ring, a title, an optional description, and an optional
// right-aligned trailing value. The selected tile gains a Primary
// state-layer fill (outline suppressed — single active signal); hover
// lightens the unselected fill.
func (s *SelectableList) drawCardTiles(surf canvas.Surface) {
	tok := theme.Active().Tokens
	_, fillCol := tokenPair(s.Color)
	pad := s.cardPad()
	ring := s.outerD()
	gap := tok.Space(2)
	baseH := s.cardBaseTileHeight()

	s.DrawCachedSelf(surf, func(layer canvas.Surface) {
		w := s.Bounds().W
		radius := theme.ShapeRadius(s.Shape(), w, baseH)
		for i, title := range s.Options {
			tileY := s.cardTileTop(i)
			tileH := s.cardTileHeight(i)
			tile := render.Rect{X: 0, Y: tileY, W: w, H: tileH}
			selected := s.Selected[i] || s.SelectedIndex == i

			fill := tok.SurfaceLow
			if selected {
				fill = render.ApplyStateLayer(tok.SurfaceLow, fillCol, render.StateFocusOpacity)
			} else if i == s.hot && s.Enabled && !s.isRead() {
				fill = render.HoverColor(tok.SurfaceLow)
			}
			render.DrawRoundedFilled(layer, tile, radius, fill)

			borderCol := tok.OutlineVariant
			borderW := 1
			if selected {
				// Fill only: the selected tint is the active signal, so the
				// accent outline stands down (single-active-signal).
				borderW = 0
			}
			if !s.Enabled {
				borderCol = render.WithOpacity(borderCol, render.DisabledContentOpacity)
			}
			drawTileEdge(layer, tile, radius, borderW, borderCol)

			ringCol := tok.OnSurfaceVariant
			if !s.Enabled {
				ringCol = render.WithOpacity(ringCol, render.DisabledContentOpacity)
			}
			indY := tileY + (baseH-ring)/2
			s.drawRingIndicator(layer, render.Rect{X: pad, Y: indY, W: ring, H: ring}, i, ringCol, fillCol, fill)

			titleCol := tok.OnSurface
			descCol := tok.OnSurfaceVariant
			if !s.Enabled {
				titleCol = render.WithOpacity(titleCol, render.DisabledContentOpacity)
				descCol = render.WithOpacity(descCol, render.DisabledContentOpacity)
			}

			desc := ""
			if i < len(s.Descriptions) {
				desc = s.Descriptions[i]
			}
			// Per-option icon: drawn at the unshifted textX on the title line,
			// shifting the title, the description and the in-place editor right
			// by its width plus the icon gap. Resolved through the theme seam
			// so an unknown name draws the missing-icon glyph.
			iconName := s.optionIcon(i)
			iconSize := 0
			var iconImg image.Image
			if iconName != "" {
				iconSize = tok.Space(theme.IconUnitSm)
				iconImg = theme.Active().ResolveIcon(iconName, iconSize)
			}
			iconX := pad + ring + gap
			textX := s.cardTextBox(i).X
			// While this option's label is being edited in place, paint the live
			// edit buffer + caret instead of the static title — the Card analog of
			// the drawIndicatorRows editor path, so double-click-to-rename shows a
			// cursor in card tiles too.
			drawTitleAt := func(baselineY int) {
				if s.editing && i == s.editIndex {
					s.drawOptionEditor(layer, textX, baselineY, titleCol)
				} else {
					render.DrawUIText(layer, title, textX, baselineY, titleCol)
				}
			}
			if desc != "" {
				blockH := render.UITextHeight + tok.Space(1) + render.UITextHeightSmall
				top := tileY + (baseH-blockH)/2
				if iconImg != nil {
					render.DrawIcon(layer, iconImg, iconX+iconSize/2, top+render.UITextHeight/2, titleCol)
				}
				drawTitleAt(top + render.UITextBaseline)
				descY := top + render.UITextHeight + tok.Space(1) + render.UITextBaselineSmall
				render.DrawUITextSmall(layer, desc, textX, descY, descCol)
			} else {
				titleTop := tileY + (baseH-render.UITextHeight)/2
				if iconImg != nil {
					render.DrawIcon(layer, iconImg, iconX+iconSize/2, titleTop+render.UITextHeight/2, titleCol)
				}
				drawTitleAt(titleTop + render.UITextBaseline)
			}

			if i < len(s.Trailing) && s.Trailing[i] != "" {
				tr := s.cardTrailingBox(i)
				ty := tr.Y + (tr.H-render.UITextHeight)/2 + render.UITextBaseline
				render.DrawUIText(layer, s.Trailing[i], tr.X, ty, titleCol)
			}
		}
	})
}

func (s *SelectableList) Layout(r render.Rect) {
	s.SetBounds(r)
	s.layoutDataError()
	if s.Indicator == SelectableIndicatorCard {
		s.layoutOptionWidgets()
	}
	// No blanket repaint: SetBounds dirties on a geometry change, option
	// widgets dirty themselves when laid out, and hosts re-run Layout every
	// frame — an unconditional Repaint here re-rasterised the whole window
	// (it bubbles to the root) once per frame wherever a Checkbox lived.
}

// layoutOptionWidgets positions each Card-mode embedded widget in the band
// below its tile's title region (absolute coordinates), so it draws in place
// and the dispatcher — which reaches it via Children — hit-tests it correctly.
func (s *SelectableList) layoutOptionWidgets() {
	b := s.Bounds()
	pad := s.cardPad()
	baseH := s.cardBaseTileHeight()
	for i := range s.Options {
		w := s.optionWidget(i)
		if w == nil {
			continue
		}
		tileTop := b.Y + s.cardTileTop(i)
		wh := w.Measure(render.Constraints{}).H
		w.Layout(render.Rect{X: b.X + pad, Y: tileTop + baseH, W: b.W - 2*pad, H: wh})
	}
}

// Children exposes Card-mode embedded widgets so the dispatcher routes their
// hover / mouse / update traffic. Non-Card indicators host no children. The
// failed-fetch widget is listed only while it shows, so its retry button
// is clickable then and unreachable otherwise.
func (s *SelectableList) Children() []core.Widget {
	if s.failedData() {
		return []core.Widget{s.dataErrorFor()}
	}
	if s.Indicator != SelectableIndicatorCard {
		return nil
	}
	var out []core.Widget
	for i := range s.Options {
		if w := s.optionWidget(i); w != nil {
			out = append(out, w)
		}
	}
	return out
}

// AllChildren returns the failed-fetch widget once built, whether or not
// it shows now, so unmount tears it down.
func (s *SelectableList) AllChildren() []core.Widget {
	out := s.Children()
	if s.dataErr == nil {
		return out
	}
	for _, w := range out {
		if w == core.Widget(s.dataErr) {
			return out
		}
	}
	return append(append([]core.Widget(nil), out...), core.Widget(s.dataErr))
}

// optionAt returns the option index under (x, y) in screen coordinates,
// or -1. Geometry differs per Indicator: Box / Ring use vertical rows,
// Card uses stacked tiles.
func (s *SelectableList) optionAt(x, y int) int {
	b := s.Bounds()
	if s.Indicator == SelectableIndicatorCard {
		rel := y - b.Y
		if rel < 0 {
			return -1
		}
		yacc := 0
		for i := range s.Options {
			th := s.cardTileHeight(i)
			if rel >= yacc && rel < yacc+th {
				return i
			}
			yacc += th + s.cardGap()
		}
		return -1 // below the last tile or in a gap
	}
	st := s.themedStyle()
	rowH := s.effectiveRowHeight()
	// Hit the FULL bounds, not just the indicator's inset box: a click anywhere
	// in the row's width toggles it (standard checkbox-row behaviour), and the
	// first/last options extend to the top/bottom edges so a control placed
	// edge-to-edge in a taller container — a 40dp Tree cell — has no dead strip
	// above, below, or in its horizontal padding. Middle inter-option gaps stay
	// dead, preserving standalone multi-option lists.
	if x < b.X || x >= b.X+b.W {
		return -1
	}
	contentY := b.Y + st.Padding.Top + s.optionsVOffset()
	for i := range s.Options {
		rowY := contentY + i*(rowH+s.optionGap())
		top, bottom := rowY, rowY+rowH
		if i == 0 {
			top = b.Y
		}
		if i == len(s.Options)-1 {
			bottom = b.Y + b.H
		}
		if y >= top && y < bottom {
			return i
		}
	}
	return -1
}

// OptionRect returns option idx's laid-out rect — the region optionAt maps
// back to that index — and false when idx is out of range. The Tree's
// RowCenterY equivalent, for gesture harnesses and host tooling that
// aim real clicks at an option. In Card mode the rect covers the whole
// tile, including any embedded-widget band; a press meant to toggle should
// aim at the title area near the tile's top, since a press inside the
// embedded widget belongs to that widget.
func (s *SelectableList) OptionRect(idx int) (render.Rect, bool) {
	if idx < 0 || idx >= len(s.Options) {
		return render.Rect{}, false
	}
	b := s.Bounds()
	switch s.Indicator {
	case SelectableIndicatorCard:
		y := b.Y
		for i := 0; i < idx; i++ {
			y += s.cardTileHeight(i) + s.cardGap()
		}
		return render.Rect{X: b.X, Y: y, W: b.W, H: s.cardTileHeight(idx)}, true
	}
	st := s.themedStyle()
	rowH := s.effectiveRowHeight()
	return render.Rect{
		X: b.X + st.Padding.Left,
		Y: b.Y + st.Padding.Top + idx*(rowH+s.optionGap()),
		W: b.W - st.Padding.Left - st.Padding.Right,
		H: rowH,
	}, true
}

func (s *SelectableList) Draw(surf canvas.Surface) {
	if s.waitingData() {
		s.drawDataWaiting(surf)
		return
	}
	if s.failedData() {
		s.drawDataError(surf)
		return
	}
	if s.Indicator == SelectableIndicatorCard {
		s.drawCardTiles(surf)
		for i := range s.Options {
			if w := s.optionWidget(i); w != nil {
				w.Draw(surf)
			}
		}
		return
	}
	s.drawIndicatorRows(surf)
}

// waitingData reports whether the bound source has not answered yet.
func (s *SelectableList) waitingData() bool {
	return s.source != nil && len(s.Options) == 0 && fetchWaiting(&s.fetch)
}

// failedData reports whether the bound source's last fetch failed.
func (s *SelectableList) failedData() bool {
	return s.source != nil && len(s.Options) == 0 && fetchFailed(&s.fetch)
}

// dataErrorFor builds or refreshes the owned failed-fetch widget.
func (s *SelectableList) dataErrorFor() *DataError {
	if s.dataErr == nil {
		s.dataErr = NewDataError(s.ID() + "-data-error")
		s.dataErr.SetParent(s)
		s.dataErr.SubscribeRetry(func() { s.refetchFromSource() })
	}
	_, err := s.fetch.Get()
	s.dataErr.SetError(err)
	return s.dataErr
}

// layoutDataError lays the failed-fetch widget out in the body.
func (s *SelectableList) layoutDataError() {
	if !s.failedData() {
		return
	}
	d := s.dataErrorFor()
	b := s.Bounds()
	h := d.Measure(render.Constraints{MaxW: b.W}).H
	if h < 1 {
		h = 1
	}
	d.Layout(render.Rect{X: b.X, Y: b.Y + max(0, (b.H-h)/2), W: b.W, H: h})
}

// drawDataWaiting paints skeleton option rows while the first answer is
// outstanding.
func (s *SelectableList) drawDataWaiting(surf canvas.Surface) {
	b := s.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	rowH := s.effectiveRowHeight()
	if rowH < 1 {
		rowH = 1
	}
	pad := s.indicatorWidth() + 8
	count := max(1, min(5, b.H/rowH))
	DrawDataSkeletonRows(surf, render.Rect{X: b.X + pad, Y: b.Y, W: b.W - pad - 8, H: b.H}, rowH, min(280, max(1, b.W-pad-8)), count, s.dataTick)
}

// drawDataError paints the failed-fetch line and retry button.
func (s *SelectableList) drawDataError(surf canvas.Surface) {
	s.layoutDataError()
	if s.dataErr != nil {
		s.dataErr.Draw(surf)
	}
}

// drawIndicatorRows paints the Box / Ring indicator variants — a column
// of (indicator + label) rows with a state-layer circle on hover.
func (s *SelectableList) drawIndicatorRows(surf canvas.Surface) {
	t := theme.Active()
	st := s.themedStyle()
	s.DrawCachedSelf(surf, func(layer canvas.Surface) {
		render.DrawBackgroundBorder(layer, st, render.Rect{X: 0, Y: 0, W: s.Bounds().W, H: s.Bounds().H})

		onCol, fillCol := tokenPair(s.Color)
		borderCol := t.Tokens.OnSurfaceVariant
		bgCol := t.Tokens.SurfaceDim
		textCol := t.Tokens.OnSurface
		if st.TextColor != nil {
			textCol = *st.TextColor
		}
		if !s.Enabled {
			borderCol = render.WithOpacity(borderCol, render.DisabledContentOpacity)
			fillCol = render.WithOpacity(fillCol, render.DisabledContentOpacity)
			textCol = render.WithOpacity(textCol, render.DisabledContentOpacity)
		}

		x := st.Padding.Left + s.ContentInsetX
		y := st.Padding.Top + s.optionsVOffset()
		rowH := s.effectiveRowHeight()

		indicatorW := s.indicatorWidth()
		stateLayerSize := indicatorW * 2
		if stateLayerSize < 32 {
			stateLayerSize = 32
		}

		for i, option := range s.Options {
			rowY := y + i*(rowH+s.optionGap())
			indY := rowY + (rowH-indicatorW)/2

			if i == s.hot && s.Enabled && !s.isRead() {
				layerCol := render.WithOpacity(fillCol, render.StateHoverOpacity)
				off := (stateLayerSize - indicatorW) / 2
				layerR := render.Rect{X: x - off, Y: indY - off, W: stateLayerSize, H: stateLayerSize}
				render.DrawRoundedFilled(layer, layerR, stateLayerSize/2, layerCol)
			}

			indicator := render.Rect{X: x, Y: indY, W: indicatorW, H: indicatorW}
			switch s.Indicator {
			case SelectableIndicatorRing:
				s.drawRingIndicator(layer, indicator, i, borderCol, fillCol, bgCol)
			default:
				s.drawBoxIndicator(layer, indicator, i, borderCol, fillCol, onCol)
			}

			tb := s.indicatorTextBox(st, i)
			textX := tb.X
			textY := tb.Y + (tb.H-render.UITextHeight)/2 + render.UITextBaseline
			switch {
			case s.editing && i == s.editIndex:
				s.drawOptionEditor(layer, textX, textY, textCol)
			case s.optionStruck(i):
				// Completed-task treatment: strike + dim. Dim on top of the
				// row's textCol so a disabled group stays doubly dimmed.
				render.DrawUITextStruck(layer, option, textX, textY,
					render.WithOpacity(textCol, render.DisabledContentOpacity))
			default:
				render.DrawUIText(layer, option, textX, textY, textCol)
			}
		}
	})
}

// drawBoxIndicator paints one Checkbox-style cell. Indeterminate beats
// Selected which beats unselected.
func (s *SelectableList) drawBoxIndicator(layer canvas.Surface, r render.Rect, i int, borderCol, fillCol, checkCol color.RGBA) {
	const boxRadius = 2
	if s.Indeterminate[i] {
		render.DrawRoundedFilled(layer, r, boxRadius, fillCol)
		bar := render.Rect{X: r.X + 4, Y: r.Y + (r.H-3)/2, W: r.W - 8, H: 3}
		layer.FillRect(image.Rect(bar.X, bar.Y, bar.X+bar.W, bar.Y+bar.H), checkCol)
		return
	}
	if s.Selected[i] {
		render.DrawRoundedFilled(layer, r, boxRadius, fillCol)
		drawCheckmark(layer, r, checkCol)
		return
	}
	drawRoundedBorder(layer, r, boxRadius, 2, borderCol)
}

// drawRingIndicator paints one Radio-style cell. The selected entry
// fills the ring with the color tone and centers a filled dot inside.
func (s *SelectableList) drawRingIndicator(layer canvas.Surface, r render.Rect, i int, borderCol, dotCol, bgCol color.RGBA) {
	const ringW = 2
	ringCol := borderCol
	selected := s.Selected[i] || s.SelectedIndex == i
	if selected {
		ringCol = dotCol
	}
	render.DrawRoundedFilled(layer, r, r.W/2, ringCol)
	inner := render.Rect{X: r.X + ringW, Y: r.Y + ringW, W: r.W - ringW*2, H: r.H - ringW*2}
	if inner.W > 0 && inner.H > 0 {
		render.DrawRoundedFilled(layer, inner, inner.W/2, bgCol)
	}
	if selected {
		d := s.innerD()
		off := (r.W - d) / 2
		dot := render.Rect{X: r.X + off, Y: r.Y + off, W: d, H: d}
		if dot.W > 0 {
			render.DrawRoundedFilled(layer, dot, d/2, dotCol)
		}
	}
}

// drawCheckboxCell paints an Material 3 checkbox indicator at r — Primary-filled
// with OnPrimary checkmark when checked, 2dp Outline border when unchecked.
// Shared by SelectableList's Box indicator and ComboBox's multi-select
// dropdown rows so both render identically.
func drawCheckboxCell(layer canvas.Surface, r render.Rect, checked bool) {
	tok := theme.Active().Tokens
	const boxRadius = 2
	if checked {
		render.DrawRoundedFilled(layer, r, boxRadius, tok.Primary)
		drawCheckmark(layer, r, tok.OnPrimary)
		return
	}
	drawRoundedBorder(layer, r, boxRadius, 2, tok.Outline)
}

// drawCheckmark draws a ✓ glyph inside r via the shared render primitive, so
// the box indicator and the editor's checkboxes share one check geometry.
func drawCheckmark(s canvas.Surface, r render.Rect, col color.RGBA) {
	render.DrawCheckmark(s, r, 2, col)
}

// drawRoundedBorder draws a rounded rectangle outline (no fill) of
// thickness bw by painting an outer filled rect and punching out the
// interior with the active Surface tone.
func drawRoundedBorder(s canvas.Surface, r render.Rect, radius, bw int, col color.RGBA) {
	render.DrawRoundedFilled(s, r, radius, col)
	inner := render.Rect{X: r.X + bw, Y: r.Y + bw, W: r.W - bw*2, H: r.H - bw*2}
	if inner.W > 0 && inner.H > 0 {
		render.DrawRoundedFilled(s, inner, max(0, radius-bw), theme.Active().Tokens.SurfaceDim)
	}
}

// optionGap is the gap between options in pixels: OptionSpacingMult resolved
// through the active theme's Space grid.
func (s *SelectableList) optionGap() int {
	return theme.Active().Tokens.Space(s.OptionSpacingMult)
}

// indicatorWidth is the width of the Box / Ring indicator a row paints before
// its label.
func (s *SelectableList) indicatorWidth() int {
	if s.Indicator == SelectableIndicatorRing {
		return s.outerD()
	}
	return s.boxSize()
}

// indicatorTextBox returns option i's label box in the list's layer-local
// coordinates (its top-left is 0,0) for the Box / Ring variants: from where the
// label starts past the indicator to the right padding edge, over the option's
// row. Draw starts the label at its X and centres it in its height;
// PaintedText reports it.
func (s *SelectableList) indicatorTextBox(st *render.Style, i int) render.Rect {
	x := st.Padding.Left + s.ContentInsetX
	y := st.Padding.Top + s.optionsVOffset()
	rowH := s.effectiveRowHeight()
	textX := x + s.indicatorWidth() + theme.Active().Tokens.Space(theme.GapUnitDefault)
	return render.Rect{
		X: textX,
		Y: y + i*(rowH+s.optionGap()),
		W: s.Bounds().W - st.Padding.Right - textX,
		H: rowH,
	}
}

// cardTextBox returns card tile i's text column in layer-local coordinates:
// from where the title starts (past the ring and any option icon) to the
// tile's right padding edge, over the tile's base height. Draw starts the title
// and description at its X; PaintedText reports it.
func (s *SelectableList) cardTextBox(i int) render.Rect {
	tok := theme.Active().Tokens
	pad := s.cardPad()
	textX := pad + s.outerD() + tok.Space(2)
	if s.optionIcon(i) != "" {
		textX += tok.Space(theme.IconUnitSm) + tok.Space(theme.IconLabelGapUnits)
	}
	return render.Rect{X: textX, Y: s.cardTileTop(i), W: s.Bounds().W - pad - textX, H: s.cardBaseTileHeight()}
}

// cardTrailingBox returns the rect card tile i's trailing text paints in, in
// layer-local coordinates: right-aligned at the tile's padding edge.
func (s *SelectableList) cardTrailingBox(i int) render.Rect {
	tw := render.MeasureUITextWidth(s.Trailing[i])
	return render.Rect{X: s.Bounds().W - s.cardPad() - tw, Y: s.cardTileTop(i), W: tw, H: s.cardBaseTileHeight()}
}
