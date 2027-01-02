package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// ComboChangeEvent carries the index and value of a ComboBox selection.
// For multi-select boxes (Multiple=true) Index is the option that was
// just toggled; use Selected to read the full set after the change.
type ComboChangeEvent struct {
	Index int
	Value string
	// Selected is the full set of currently-selected option indices.
	// For single-select it's a one-element slice (or empty when nothing
	// is selected). Always sorted ascending.
	Selected []int
}

// ComboChip is a small leading adornment shown inside a ComboBox's
// trigger field, ahead of the value text — a chip that makes the
// control's purpose obvious at a glance (e.g. an icon picker shows the
// currently-chosen glyph). IconName resolves through theme.Active().Icons
// at draw time; Text, when set, renders as a small Chip (24dp, outlined).
//
// **invariant:** a zero-value ComboChip (both fields empty) draws nothing,
// and a caller-built chip's value is always empty (only activeChips sets it).
type ComboChip struct {
	IconName string
	Text     string

	// value is the machine value a selection-derived chip stands for (set by
	// activeChips; empty on a caller's static chip). Its ✕ deselects it.
	value string
	// status, with tone, draws the chip as a status chip (set by activeChips
	// from a Chip option).
	status bool
	tone   Tone
}

// ComboOption is a (machine value, display label) pair for a ComboBox whose
// stored value differs from what the user sees — e.g. {Value:"US", Label:
// "United States"}. Set via SetOptionPairs. The plain NewComboBox/SetOptions
// []string path is shorthand for options whose Value == Label, so existing
// callers need no change: an option "Open" has Value "Open" and Label "Open".
//
// The widget filters and renders Labels; Value() / Values() and the bound data
// output return Values.
type ComboOption struct {
	Value string
	Label string

	// Detail is the option's supporting text — the muted second line of an Material 3
	// two-line list item. Use it when the label alone doesn't identify the
	// choice: a workflow state beside what being in it means, a method beside
	// what it does. Empty leaves that option single-line. It is the data-side
	// twin of the OptionDetail callback, which wins when both are set.
	Detail string

	// Icon is the option's leading icon name (a theme icon). A plain option
	// shows it ahead of its label in the dropdown row; a Chip option draws it
	// as the chip's leading glyph. Empty draws none.
	Icon string
	// Tone is the status the option's chip is drawn in. It is read only when
	// Chip is set; the zero value is neutral.
	Tone Tone
	// Chip draws this option as a status chip, NewStatusChip(label, Icon, Tone),
	// in the dropdown row and, when selected, in the trigger. The chip is
	// display only: Label still drives filtering, typeahead and the cursor,
	// and the commit is still Value. A ComboBox.RenderRow, when set, wins over
	// the chip row.
	Chip bool
}

// ComboBox is a select drop-down (MUI Select). The trigger field follows
// the same outlined-field style as TextInput. The expanded dropdown is a
// Menu paper with ListView rows at MUI dense-menu-item height (36 px),
// inset by paperPadY top and bottom to match MUI's MenuList paddingY.
// When the natural list is taller than fits below the trigger on screen,
// the dropdown caps its height and scrolls (wheel; a slim track on the
// right edge shows position).
//
// Variants supported (mirrors https://mui.com/material-ui/react-select/):
//   - Single (Multiple=false, default) and multi-select (Multiple=true).
//   - Optional GroupBy callback; identical group keys cluster adjacent
//     options under a sticky-style header, matching MUI's `groupBy`.
//   - RenderValue customises how the selected set is summarised in the
//     trigger label; defaults to a comma-joined list.
//   - Chip: an optional leading adornment in the trigger (see ComboChip).
//
// **invariant:** Selected is a valid index into options (or -1 when nothing
// is selected in single-select mode); the multi-select set is maintained
// separately in the unexported selection field.
// **invariant:** optionValues is nil or as long as options.
type ComboBox struct {
	*core.BaseWidget

	// variant selects the combo family's variant shape — read-only Select (the
	// zero value, today's behavior) vs the editable Autocomplete / FreeSolo
	// modes folded in from the former Autocomplete widget. Set via
	// SetComboVariant, which flips the editable/filter intent flags below. See
	// ComboVariant (combo_variant.go).
	variant ComboVariant
	// filtering / freeSolo are the editable-variant intent flags SetComboVariant
	// derives from variant; they gate the type-to-filter and arbitrary-commit
	// behavior ported from Autocomplete. Both false for ComboSelect.
	filtering bool
	freeSolo  bool

	// CreateNew enables the synthetic "+ Create new <text>" footer in the
	// editable variants when the filter matches no option; selecting it fires
	// SubscribeCreateRequested instead of SubscribeChanged. Folded from the
	// former Autocomplete; inert in ComboSelect.
	CreateNew bool

	// filtered holds the option indices matching the current filter text
	// (editable variants only; all indices when not filtering). createNode is
	// the synthetic create-new footer row — nil when not shown.
	filtered []int
	// browsing is set while an editable dropdown was opened for BROWSING rather
	// than filtering: the user opened it (click / ArrowDown) with a committed
	// value sitting in the trigger, so the whole list shows — the committed label
	// is NOT treated as a filter query — with the current selection highlighted.
	// The first keystroke clears it and live filtering resumes. Without this,
	// reopening a filled Autocomplete filtered the list down to just the option
	// already selected, which is almost never what a user reopening a menu wants.
	browsing        bool
	createRequested core.Publisher[string]
	// footerLabel is the optional action pinned at the bottom of the open
	// list (see SetFooterAction); empty means no footer row. footerAction
	// publishes when that row is activated — it is not an option and never
	// touches the value or trigger text.
	footerLabel  string
	footerAction core.Publisher[struct{}]
	// footerContent is the optional widget pinned above the footer action
	// row, below the scrolling options (see SetFooterContent). It is not an
	// option and never touches the value; clicks inside it do not close the
	// list.
	footerContent core.Widget
	// onCursorMoved, when set, runs after the dropdown's keyboard cursor
	// moves or the filter rebuilds the list (combobox_body.go's pinned
	// footer content follows the cursor). No exported callback field: set
	// only by the Chat's model picker.
	onCursorMoved func()
	// quietDismiss marks a programmatic collapse (housekeeping, Escape
	// after revert, commit paths) so the popover's OnDismiss hook skips
	// settling: only a real user dismissal adopts or reverts trigger
	// text. Consumed by onUserDismiss; collapse resets it for runtimes
	// that never fire the hook (headless tests).
	quietDismiss bool

	options []string // display LABELS (one per option)
	// optionValues holds the machine value per option when it differs from the
	// label (set via SetOptionPairs). nil/short means "value == label" for those
	// indices — the plain []string path. Read through optionValueAt.
	optionValues []string
	// optionDetails holds the per-option supporting text from SetOptionPairs.
	// nil/short means "no detail" for those indices. Read through optionDetailAt,
	// which lets the OptionDetail callback override it.
	optionDetails []string
	// optionStyles holds the per-option Icon / Tone / Chip from
	// SetOptionPairs. nil/short means a plain option for those indices.
	optionStyles []optionStyle
	// committedValue is the machine value the editable variants have committed
	// (single-select). For value==label it equals the trigger text; for a
	// value≠label option it's the option's Value while the trigger shows its
	// Label. Unused by ComboSelect, which derives its value from Selected.
	committedValue string
	Selected       int  // single-select cursor; -1 = nothing selected
	Multiple       bool // when true, rows toggle in/out of Selection() instead of committing
	RowHeight      int  // height of each dropdown item; default 36 (MUI dense)

	// RenderRow, when set, draws a dropdown option's content in place of the
	// default label text. rect is the row's text area (already offset past any
	// multi-select checkbox and row padding); the popup still paints the
	// hover/selection background. Used to preview each option (e.g. a font
	// family rendered in its own typeface). Single-select rows only. When set
	// it wins over a Chip option's status-chip row.
	RenderRow func(dst canvas.Surface, rect render.Rect, idx int, label string)

	// MinWidth is the trigger field's minimum natural width. Defaults to
	// comboMinWidth() (180px) so a standalone select reads as a control rather
	// than a stub, and reserves room for its widest option so the field never
	// resizes as the selection changes.
	//
	// Set to 0 for an inline/compact combo (e.g. an arg picker nested in a
	// line of method-call text): the field drops the floor AND the widest-
	// option reservation, hugging the current value + chevron instead. The
	// trade-off is that the trigger resizes when the selection changes.
	MinWidth int

	// Chips paints small leading pill adornments in the trigger field.
	// Two modes:
	//   - Static: callers populate Chips with fixed entries (e.g. an
	//     icon picker shows the currently-selected glyph). The chips
	//     sit ahead of the value text.
	//   - Selection-driven: when ChipDisplay is true and Multiple is
	//     true, ComboBox auto-builds chips from the current Selection at
	//     draw time (each picked option = one chip) and suppresses the
	//     comma-joined value text. Mirrors MUI Select's
	//     `renderValue={(s) => s.map(v => <Chip ...>)}` pattern. Each
	//     such chip shows its own delete ✕ while hovered; clicking it
	//     removes just that value. Editable multi (Autocomplete /
	//     FreeSolo with Multiple) always works this way.
	Chips []ComboChip

	// ChipDisplay, when true with Multiple=true, makes the trigger
	// render each selected option as a chip pill (auto-derived from
	// Selection() and Options) instead of the comma-joined text. The
	// static Chips slice is ignored in this mode.
	ChipDisplay bool

	// Clearable, when true, shows a trailing clear "✕" before the chevron
	// whenever there's a selection or, for the editable variants, pending
	// filter text; clicking it resets the combo to empty and fires Changed
	// with an empty event. Defaults true for the editable variants
	// (Autocomplete / FreeSolo) and false for plain Select — set via
	// SetComboVariant, overridable afterwards (MUI's clearable / disableClearable
	// model). The ✕ is hidden while there's nothing to clear (no dead control).
	// It does not apply when the chips carry a multi selection: there each
	// chip's hover ✕ removes its own value instead of one ✕ clearing them all.
	Clearable bool

	// SortOptions lists the dropdown's options in alphabetical order of their
	// labels (case-insensitive) instead of the order they were supplied in.
	// Defaults true — a picker the user scans reads best sorted, and a caller
	// who has already ordered its options meaningfully (severity, workflow
	// steps, a most-recently-used run) turns it off.
	//
	// Sorting is a DISPLAY order only: option indices, and therefore Selected,
	// ComboChangeEvent.Index, RenderRow's idx, and the bound value, keep
	// referring to the option list as supplied. With GroupBy set the sort runs
	// within each group and the groups keep first-appearance order, so a
	// group's rows stay clustered under one header.
	SortOptions bool

	// GroupBy, when non-nil, returns a group label per option. Identical
	// group keys appearing consecutively cluster under a single header
	// row in the dropdown. Returning "" means "no group" — those options
	// render flush with no header.
	GroupBy func(idx int, value string) string

	// OptionDetail, when non-nil, returns an option's supporting text — the
	// muted second line of an Material 3 two-line list item (TreeNode.Detail). Use it
	// when the label alone doesn't identify the choice: a method name beside
	// what the method does, a file beside its path. The line wraps, so a long
	// one grows its row rather than ellipsizing, and the filter matches it as
	// well as the label — text you can see is text you expect to search.
	// Returning "" leaves that option single-line.
	//
	// It is the computed form; options that arrive already carrying their
	// supporting text set ComboOption.Detail instead. Setting this callback
	// overrides those.
	OptionDetail func(idx int, value string) string

	// OpenAbove, when true, forces the dropdown to open above the trigger
	// instead of below. The popup uses as much room as available above the
	// anchor (down to a 1-row minimum) and scrolls when the list is taller
	// than that room. Use this when the combo sits at the top of a floating
	// panel whose siblings below must stay visible — the filter popup's
	// operator picker is the canonical case.
	OpenAbove bool

	// RenderValue customises the trigger-label string. Receives the
	// selected indices (always sorted) and returns the text to paint in
	// the field. nil falls back to comma-joined Options for multi-select
	// or the single Options[Selected] for single-select.
	RenderValue func(selected []int) string

	// input renders the outlined-field chrome + selected-value text +
	// state-layer hover. Typing-off so its OnMouseDown / OnKeyDown /
	// OnTextInput suppress all editing while it keeps the normal look; clicks
	// bubble to ComboBox.OnMouseDown which opens the dropdown. The chevron is
	// wired as the input's
	// EndAdornment; the optional Chip becomes its StartAdornment when
	// non-nil — both go through TextInput's regular adornment Layout so
	// padding, vertical centering, and text-avoidance behave normally.
	input         *TextInput
	trailingAdorn *comboTrailing
	chipAdorn     *comboChipAdornment

	// selectedVals is the multi-select value set (Multiple=true), authoritative
	// across all variants — the unified value model. ComboSelect checks dropdown
	// rows whose value is in this set; editable variants render it as chips. Holds
	// machine values (may include off-list free-solo values). Single-select uses
	// Selected / committedValue instead.
	selectedVals []string
	multiChanged core.Publisher[[]string]
	// pop is the live Popover hosting the dropdown while the combo is
	// expanded; content is the scrolling List body inside it. Both nil when
	// closed. The Popover lives on the dispatcher's popup layer, not in the
	// combo's child tree — it draws above siblings and gets clicks routed to
	// it (and thence to the List rows) directly by the dispatcher.
	pop     *Popover
	content *comboDropdown
	// The dropdown List is source-bound (option rows keyed "opt<i>", group
	// subheaders "group#<n>", create-new footer "create"); ComboBox stays
	// the selection model (Selected / multiPicked authoritative), seeding
	// the List on open and reading commits back out through row keys. No
	// node<->option maps: keys decode straight to option indices.
	changed core.Publisher[ComboChangeEvent]

	// source holds the optional data.PagedSource[string] bound via
	// SetSource (the ComboSelect provider). nil when statically configured.
	source      data.PagedSource[string]
	sourceUnsub func()
	fetch       data.FetchState
	dataTick    int
	dataErr     *DataError
	progress    *ProgressBar

	// querySource holds the optional data.QuerySource[string] bound via
	// SetQuerySource for the editable variants (type-to-query, folded from
	// Autocomplete). Distinct from source so a paged ComboSelect and a query
	// editable combo don't share a slot. nil when not query-bound.
	querySource          data.QuerySource[string]
	querySourceUnsub     func()
	querySourceTextUnsub func()
}

// Options returns a copy of the option list.
func (c *ComboBox) Options() []string {
	out := make([]string, len(c.options))
	copy(out, c.options)
	return out
}

// HasSource reports whether the ComboBox has a data source bound — a paged
// source or a query source — as opposed to a static option list. A composition
// check uses it to tell a bound collection from one that is neither sourced nor
// given options (a dead, empty control).
func (c *ComboBox) HasSource() bool {
	return c.source != nil || c.querySource != nil
}

// SetOptions replaces the option list (display==value), drops any live popup,
// and keeps the selection by value: the option whose value equals the previously
// selected value is selected at its new index, whatever it moved to. When the
// previously selected value is not in the new list the selection is cleared
// (Selected = -1, "nothing selected") and one change event is published through
// SubscribeChanged (and SubscribeMultiChanged for multi-select); when it is kept,
// nothing publishes, even if its index changed. With no prior selection (an empty
// previously-reported value) Selected is only clamped into range, as before, so
// callers that build with no options and fill them later keep working.
// Clears any value≠label mapping from a prior SetOptionPairs.
func (c *ComboBox) SetOptions(opts []string) {
	oldSingle := c.Value()
	oldMulti := append([]string(nil), c.selectedVals...)
	c.options = append([]string(nil), opts...)
	c.optionValues = nil
	c.optionDetails = nil
	c.optionStyles = nil
	if c.pop != nil {
		c.collapse()
	}
	c.retainSelectionOnOptionChange(oldSingle, oldMulti)
	c.Repaint()
}

// SetOptionPairs replaces the options with (value, label) pairs — for a combo
// whose stored value differs from the displayed label. The widget filters and
// renders Labels; Value()/Values() and the bound output return Values. Same
// selection-by-value handling as SetOptions (see there): the selection is kept
// by machine value, cleared with one change event when it is gone, and nothing
// publishes when it survives (even at a new index).
func (c *ComboBox) SetOptionPairs(pairs []ComboOption) {
	oldSingle := c.Value()
	oldMulti := append([]string(nil), c.selectedVals...)
	c.options = make([]string, len(pairs))
	c.optionValues = make([]string, len(pairs))
	c.optionDetails = make([]string, len(pairs))
	c.optionStyles = make([]optionStyle, len(pairs))
	for i, p := range pairs {
		c.optionStyles[i] = optionStyle{icon: p.Icon, tone: p.Tone, chip: p.Chip}
		c.options[i] = p.Label
		c.optionValues[i] = p.Value
		c.optionDetails[i] = p.Detail
	}
	if c.pop != nil {
		c.collapse()
	}
	c.retainSelectionOnOptionChange(oldSingle, oldMulti)
	c.Repaint()
}

// SetOptionValues gives the current options machine values, one per option
// in order: the combo then shows Options and Value() returns the matching
// value, as with SetOptionPairs. A list whose length differs from Options
// clears the mapping (labels are values again). Call it after SetOptions;
// SetOptions clears it.
func (c *ComboBox) SetOptionValues(vals []string) {
	if len(vals) == len(c.options) {
		c.optionValues = append([]string(nil), vals...)
	} else {
		c.optionValues = nil
	}
	if c.committedValue != "" {
		c.Selected = c.indexOfValue(c.committedValue)
	}
	c.Repaint()
}

// OptionValues returns a copy of the option values, or nil when labels are
// values.
func (c *ComboBox) OptionValues() []string {
	if len(c.optionValues) == 0 {
		return nil
	}
	out := make([]string, len(c.optionValues))
	copy(out, c.optionValues)
	return out
}

// optionStyle is an option's Icon / Tone / Chip as stored by SetOptionPairs.
type optionStyle struct {
	icon string
	tone Tone
	chip bool
}

// optionStyleAt returns option i's stored style (zero for a plain option).
func (c *ComboBox) optionStyleAt(i int) optionStyle {
	if i >= 0 && i < len(c.optionStyles) {
		return c.optionStyles[i]
	}
	return optionStyle{}
}

// keepChipOrder lists the options in the order given when any is a Chip: a
// status column's menu reads in its ValueIcons / Options order, not
// alphabetically. Call after SetOptionPairs; plain lists keep the default sort.
func (c *ComboBox) keepChipOrder() {
	if c.anyChipOption() {
		c.SortOptions = false
	}
}

// anyChipOption reports whether any option is drawn as a chip.
func (c *ComboBox) anyChipOption() bool {
	for _, st := range c.optionStyles {
		if st.chip {
			return true
		}
	}
	return false
}

// optionValueAt returns the machine value for option i: the SetOptionPairs value
// when present, otherwise the label (display == value).
func (c *ComboBox) optionValueAt(i int) string {
	if i >= 0 && i < len(c.optionValues) {
		return c.optionValues[i]
	}
	if i >= 0 && i < len(c.options) {
		return c.options[i]
	}
	return ""
}

// optionDetailAt returns option i's supporting text: the OptionDetail callback
// when set (it is the computed form and may depend on state the pairs predate),
// otherwise the Detail carried on the option pair.
func (c *ComboBox) optionDetailAt(i int) string {
	if i < 0 || i >= len(c.options) {
		return ""
	}
	if c.OptionDetail != nil {
		return c.OptionDetail(i, c.options[i])
	}
	if i < len(c.optionDetails) {
		return c.optionDetails[i]
	}
	return ""
}

// Expanded reports whether the dropdown popup is currently shown.
// Source of truth is the popover pointer — the combo can't be "expanded
// without a popover" or vice versa, so we derive instead of mirror.
func (c *ComboBox) Expanded() bool { return c.pop != nil }

// SetExpanded opens or closes the dropdown programmatically. Used by
// screenshot scaffolding and tests that need to drive a specific state
// without simulating a click. Production code reaches the same state
// via the user's click on the trigger (which calls c.open internally).
func (c *ComboBox) SetExpanded(v bool) {
	if v == c.Expanded() {
		return
	}
	if v {
		if c.filtering {
			c.browsing = true // a programmatic open browses the whole list
		}
		c.open()
	} else {
		c.collapse()
	}
}

// NewComboBox builds a combo box. At read access (core.AccessRead, own or
// inherited) it behaves and paints as read-only: the selected option's text
// shows at full strength behind the faint OutlineVariant ring, no chevron
// paints, and no popup opens on a click anywhere on the trigger or on
// Space, Enter or the arrow keys; a caller-set ReadOnly is untouched and
// still applies when the widget returns to write.
func NewComboBox(id string, options []string) *ComboBox {
	widget := &ComboBox{
		BaseWidget: core.NewBaseWidget(id),
		options:    append([]string{}, options...),
		Selected:   0,
		RowHeight:  36,
		MinWidth:   comboMinWidth(),
		// Sorted by default: every variant we ship (Select, Autocomplete,
		// FreeSolo) is a list the user scans for a label.
		SortOptions: true,
	}
	widget.Focusable = true
	// Trigger chrome (border, padding, hover state, focus ring) comes
	// from a typing-off TextInput child. Its OnMouseDown/OnKeyDown/
	// OnTextInput suppress all editing thanks to typingOff, while the trigger
	// keeps the normal (non-read-only) look; clicks bubble to
	// ComboBox.OnMouseDown which opens the dropdown.
	widget.input = NewTextInput(id + "_trigger")
	// The trigger is a typing-off TextInput (Outlined, like every new field);
	// a caller wanting a tinted dropdown sets
	// Trigger().SetVariant(theme.TextInputFilled).
	widget.input.typingOff = true
	widget.input.SetParent(widget)
	// The trailing adornment (chevron, plus a clear ✕ when Clearable) is always
	// present so the trigger reserves space for it via the input's normal
	// EndAdornment Layout. Parent it to the trigger so the dispatcher hands it
	// mouse events in its own (scroll-correct) coordinate space; it owns the
	// clear ✕ click itself (see comboTrailing). The chip slot is created lazily —
	// see syncAdornments.
	widget.trailingAdorn = newComboTrailing(widget)
	widget.trailingAdorn.SetParent(widget.input)
	widget.input.setEndAdornment(widget.trailingAdorn)
	widget.OnMouseDown = func(ev *core.MouseEvent) {
		// A disabled or read-only combo never opens on a click anywhere on
		// the trigger; a read-only trigger's own handler already placed the
		// caret / selection for copying.
		if ev.Button != core.MouseButtonLeft || widget.inert() {
			return
		}
		// Editable variants: a click opens the list and leaves it open so the
		// user can place the caret without the popup toggling shut. A FRESH open
		// browses (shows the whole list, committed label not used as a filter);
		// a click while already open leaves any active filter alone.
		if widget.filtering {
			if !widget.Expanded() {
				widget.browsing = true
			}
			widget.refilterAndOpen()
			return
		}
		// Click on the trigger toggles the popup. Clicks INSIDE an
		// already-open popup are handled by the popup widget itself
		// (registered on the dispatcher's popup layer). A click on the
		// trigger of an open one has closed it by the time this handler
		// runs, via the click-outside-dismiss path: it stays closed.
		if widget.Expanded() {
			widget.collapse()
		} else if !PopoverClosedByPress(widget.popID(), widget) {
			widget.open()
		}
	}
	widget.OnTextInput = func(r rune) {
		if widget.filtering || widget.inert() { // editable trigger handles its own typing + filtering
			return
		}
		if r == ' ' { // space toggles open / commits, handled in OnKeyDown
			return
		}
		widget.typeahead(r)
	}
	widget.OnKeyDown = func(ev *core.KeyEvent) {
		if widget.filtering || widget.inert() { // editable: arrows/enter/esc handled on the trigger input
			return
		}
		switch ev.Key {
		case core.KeyArrowDown:
			if widget.Expanded() {
				widget.moveCursor(1)
			} else {
				widget.open()
			}
			ev.Handled = true
		case core.KeyArrowUp:
			if widget.Expanded() {
				widget.moveCursor(-1)
			} else {
				widget.open()
			}
			ev.Handled = true
		case core.KeyHome:
			if widget.Expanded() {
				widget.setCursor(widget.firstVisible())
				ev.Handled = true
			}
		case core.KeyEnd:
			if widget.Expanded() {
				widget.setCursor(widget.lastVisible())
				ev.Handled = true
			}
		case core.KeyEnter, core.KeySpace:
			if widget.Expanded() {
				widget.commitCursor()
			} else {
				widget.open()
			}
			ev.Handled = true
		case core.KeyEscape:
			if widget.Expanded() {
				widget.collapse()
				ev.Handled = true
			}
		}
	}
	// Mirror combo focus into the embedded trigger TextInput so its
	// outlined-field chrome gains/loses the focused state in step with
	// the combo. Event-driven, rather than the old per-frame poll in
	// Draw — the focus state only changes on focus events and on
	// open/close, both of which are explicit hooks.
	widget.OnFocus = func(ev *core.FocusEvent) {
		widget.syncTriggerFocus()
		// A ValidateOnBlur combo checks itself when it loses focus, so a
		// tab-through surfaces a required-empty error without waiting for
		// the save. The trigger's own blur publisher never fires here (its
		// focus is mirrored via SetFocused), so the combo handles it.
		if !ev.Gained && widget.ValidateOn() == ValidateOnBlur {
			widget.Validate()
		}
	}
	inputKey := widget.input.OnKeyDown // the trigger's own editing / selection keys
	widget.wireFilterInput()           // editable-variant typing/filter/commit (no-op while !filtering)
	// An inert (disabled or read-only) combo neither opens from the editable
	// trigger's keys nor removes chips with Backspace: only the trigger's own
	// handler runs, so a read-only value can still be selected and copied.
	filterKey := widget.input.OnKeyDown
	widget.input.OnKeyDown = func(ev *core.KeyEvent) {
		if widget.inert() {
			if inputKey != nil {
				inputKey(ev)
			}
			return
		}
		filterKey(ev)
	}
	widget.SetStretch(1, 0)
	return widget
}

// syncTriggerFocus pushes the combo's "looks focused" state onto the
// embedded TextInput trigger. The trigger should render its Focused
// chrome (Primary 2px border) when ANY of these is true: the dispatcher
// holds focus on the combo, the open popup is active, or the trigger
// already painted itself focused for some other reason (test fixtures
// drive that flag directly). Called from OnFocus, open(), and the
// popup's OnDismiss — the three moments the desired state can change.
func (c *ComboBox) syncTriggerFocus() {
	if c.input == nil {
		return
	}
	want := c.input.IsFocused() || dispatch.Focused() == core.Widget(c) || c.Expanded()
	if c.input.IsFocused() == want {
		return
	}
	c.input.SetFocused(want)
	c.input.RepaintSelf()
}

// Open expands the dropdown. The keyboard handler and trigger-click
// path call the unexported open(); Open is the exported entry point
// for callers without a live dispatcher (widget-shots, headless
// previews) that want to force the popup into its visible state.
func (c *ComboBox) Open() { c.open() }

// Collapse closes the dropdown. Companion to Open for the same
// dispatcher-less call sites.
func (c *ComboBox) Collapse() { c.collapse() }

// Popup returns the live dropdown overlay as a core.Widget, or nil when
// the combo is closed. Exposed for integration tests and headless
// harnesses that need to drive the popup directly (e.g. simulate a
// click on a row); production callers should rely on the dispatcher's
// popup-layer routing.
func (c *ComboBox) Popup() core.Widget {
	if c.pop == nil {
		return nil
	}
	return c.pop
}

// DrawOverlay is a shim for the widget-shots harness, which paints
// any overlay.Overlay-implementing widget's popup paper after the main
// tree. The live dispatcher draws the popover directly via the popup
// layer, so this method does nothing useful in normal use — it just
// lets the headless shot harness include the open dropdown in
// "combobox-open*" captures without rewiring the harness.
func (c *ComboBox) DrawOverlay(s canvas.Surface) {
	if c.pop != nil {
		c.pop.Draw(s)
	}
}

// popID names the dropdown's popover.
func (c *ComboBox) popID() string { return c.ID() + "_pop" }

// open expands the dropdown by hosting a scrolling List (dropdownList) inside a
// Popover anchored to the trigger and installing it on the dispatcher's
// popup layer. The Popover owns the floating paper (anchor, flip, dismiss,
// chrome); the List renders rows, selection, checkbox cells, group subheaders,
// and keyboard nav natively while dropdownList adds scrolling. ComboBox stays
// the selection model: it builds the List nodes, seeds the List from
// Selected/multiPicked, and reads commits back out. No-op when already open,
// and when the combo is disabled or read-only: an inert combo never opens,
// whichever path asks (mouse, keyboard, SetExpanded, Open).
func (c *ComboBox) open() {
	if c.Expanded() || c.inert() {
		return
	}
	c.content = newComboDropdown(c.ID() + "_content")
	c.content.SetRowHeight(c.RowHeight)
	c.content.footerActivate = func() { c.fireFooterAction() }
	c.content.setFooter(c.footerLabel)
	c.content.setFooterContent(c.footerContent)
	// Option rows keep the list's uniform cell inset (cellPad == the vertical
	// RowPadV, one Space multiple on all four sides) so the row's left margin
	// matches its top/bottom and the gap between items — and the leading
	// selection accent sits inside that same inset. Seeding the inset from the
	// trigger's (larger) content-left instead pinned the option under the field
	// value on open, but left the rows visibly lopsided (a wide left margin, a
	// narrow one everywhere else); symmetry reads better than that alignment.
	c.buildListNodes() // SetRoot from options + GroupBy; fills node<->option maps
	c.configureList()  // selection mode, click/activate callbacks, RenderRow cell
	c.seedSelection()  // highlight Selected / check the value set (before subscribing)
	if c.Multiple && !c.filtering {
		// Checkbox-multi (ComboSelect) mirrors the List's selection set; editable
		// multi adds values via OnNodeActivate instead (highlight ≠ selection).
		c.content.list.SubscribeSelectionChanged(c.onMultiSelectionChanged)
	}
	pop := NewPopover(c.popID(), c, c.content)
	pop.MatchAnchorWidth = true
	// The paper is the trigger's width, but never narrower than its options
	// need (within Menu's floor and cap): a bare trigger in a chip sentence is
	// only as wide as its value, and pinning the menu to it ellipsised every
	// option. Past the cap a row ellipsises and its tooltip carries the text.
	pop.MinWidth = c.popupMinWidth()
	c.content.rowTooltips = true
	pop.PreferAbove = c.OpenAbove
	pop.SetOnDismiss(c.onUserDismiss) // user dismissal settles, then clears
	c.pop = pop
	pop.Show()
	pop.Layout(render.Rect{}) // lay content+List into the body so Bounds are valid
	if row := c.content.list.firstSelected(); row >= 0 {
		c.content.scrollToRow(row)
	}
	c.syncTriggerFocus()
	c.notifyCursorMoved()
	c.Repaint()
}
