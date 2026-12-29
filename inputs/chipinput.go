package inputs

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ChipInput is a list of short values (email addresses, tags) edited as
// removable chips followed by an inline text entry.
//
//   - Enter or comma commits the typed text as a chip; so does leaving the
//     field with text typed.
//   - A press anywhere on the frame puts the caret in the entry.
//   - Backspace on an empty entry removes the last chip.
//   - Every chip is removable by its ✕.
//   - SetValidator marks an entry the validator rejects (the frame's 2px
//     Error ring, the error's text in the error row) and refuses to commit
//     it; the text stays so the user can fix it. The mark clears on the next
//     edit.
//
// It is a field: it draws through TextInput's frame (`<id>-field`), so it has
// the shared field API — Label (in the notch), HelperText, Error + ErrorText,
// Required, Enabled, ReadOnly, the Outlined (default) / Filled / Bare
// variants and Size — and the frame's hover, focus and error rings. The
// frame's content is a wrap row of Small (24px) chips and a bare entry; the
// row is never shorter than one Small chip, so an empty ChipInput is as tall
// as one with a chip: the 40 / 48 box at Medium / Large, and 32 at Small (one
// chip row plus Space(1) above and below — the frame's content rule). More
// rows grow the box.
//
// Read-only or disabled hides the entry and every chip's ✕: nothing can be
// added or removed, so no control for it shows. Disabled also dims the chips.
//
// Values are trimmed and de-duplicated (a repeated value is absorbed
// silently). Without a validator any non-blank text is accepted.
//
// **invariant:** Values never contains a blank or repeated entry.
// **invariant:** SetValues replaces the chips silently; only user edits
// publish Changed.
type ChipInput struct {
	*core.BaseWidget

	values    []string
	validator func(string) error
	// refusal is the validator's message for the refused entry ("" when the
	// last commit was not refused, or the entry was edited since). While set
	// it overrides the authored error state on the frame.
	refusal string
	syncing bool
	// synced is the frame state the content was last brought in line with, so
	// a sync that finds nothing new repaints nothing: Layout runs one on every
	// pass to follow an ancestor's access.
	synced chipFrameState

	// errOn and errText are the authored error state (SetError,
	// SetErrorText, or the catalog writing the frame); a refusal shows over
	// them and they return when it clears.
	errOn   bool
	errText string

	field *TextInput    // the frame, declared by Build
	row   *chipFieldRow // the frame's content: the chips, then the entry
	entry *TextInput
	chips []*Chip

	changed core.Publisher[[]string]
}

// chipFrameState is what the content's look follows from the frame: whether it
// is enabled, and whether it is read-only (its own setting or read access).
type chipFrameState struct{ enabled, readOnly bool }

// NewChipInput builds an empty input. Placeholder text shows only while no
// chip and no text is present. At read access it behaves and paints as
// read-only (no entry, chip adding or removal).
func NewChipInput(id string) *ChipInput {
	c := &ChipInput{BaseWidget: core.NewBaseWidget(id)}
	c.SetSelf(c)
	c.SetStretch(1, 0)
	c.Build()
	c.wire()
	return c
}

// chipFieldLayout is the frame content's layout: chips and the entry wrap
// the tight gap apart (inline chips). It has no inset of its own — the
// frame's padding is the inset, and the frame keeps Space(1) above and below
// the row.
func chipFieldLayout() *layout.WrapLayout {
	gap := theme.Active().Tokens.Space(theme.GapUnitTight)
	return layout.NewWrapLayout(gap, gap)
}

// smallChipHeight is one Small chip's height (the chip's own height unit,
// never copied): the shortest a chip field's row may be.
func smallChipHeight() int {
	return theme.Active().Tokens.Space((&Chip{ChipSize: ChipSizeSmall}).heightUnits())
}

// chipEntryNoRing is the entry's border width: below 1, so the entry paints
// no ring of its own (render draws a border only at a positive width) — the
// frame's ring is the one focus and error signal. A zero DimValue is the
// unset sentinel and would fall back to the Bare focus ring.
var chipEntryNoRing = theme.DimValue{Literal: -1}

// chipFieldRow is the frame's content: a chrome-free Container wrapping the
// chips and the entry. The frame measures its content unconstrained, so the
// row measures at the width the frame will give its content — the width
// ChipInput.Measure was offered, else the frame's laid-out width, less the
// frame's padding — so a second row of chips grows the box, and it is never
// shorter than a Small chip.
type chipFieldRow struct {
	*Container
	frame *TextInput
	// offer is the frame width the host's Measure offered (0 when none):
	// it lets the first Measure, before any Layout, wrap at the real width.
	offer int
}

func newChipFieldRow(id string, frame *TextInput) *chipFieldRow {
	r := &chipFieldRow{Container: NewContainer(id), frame: frame}
	r.SetSelf(r)
	r.SetVariant(theme.ContainerPlain)
	r.SetLayout(chipFieldLayout())
	return r
}

// contentWidth is the value-area width of a frame w wide: the frame has no
// adornments, so it is w less the padding and the content inset.
func (r *chipFieldRow) contentWidth(w int) int {
	st := r.frame.themedStyle()
	return max(0, w-st.Padding.Left-st.Padding.Right-r.frame.ContentInsetX)
}

func (r *chipFieldRow) Measure(c render.Constraints) render.Size {
	if c.MaxW <= 0 {
		w := r.offer
		if w <= 0 {
			w = r.frame.Bounds().W
		}
		if w > 0 {
			c.MaxW = r.contentWidth(w)
		}
	}
	sz := r.Container.Measure(c)
	if h := smallChipHeight(); sz.H < h {
		sz.H = h
	}
	return sz
}

// wire resolves the frame Build declares, assembles its content — the wrap
// row of chips and the bare entry, installed with SetContent because the
// content slot is not an AddChild edge a glimmer file can declare — and
// attaches the behaviour.
func (c *ChipInput) wire() {
	id := c.ID()
	tok := theme.Active().Tokens
	c.field = core.FindByID(c, id+"-field").(*TextInput)
	// The entry takes focus; the frame shows it. With content set the frame
	// types nothing, so it is not a focus stop of its own.
	c.field.Focusable = false

	c.entry = NewTextInput(id + "-text")
	c.entry.SetVariant(theme.TextInputBare)
	c.entry.SetSize(theme.TextInputSizeSmall)
	c.entry.BorderWidth = chipEntryNoRing
	c.entry.SetContentInsetX(tok.Space(1))
	c.entry.SetMinSize(0, smallChipHeight())

	c.row = newChipFieldRow(id+"-row", c.field)
	c.row.AddChild(c.entry)
	c.field.SetContent(c.row)
	c.chainFrameHover(c.entry)

	c.entry.SubscribeChanged(func(string) {
		if c.syncing {
			return
		}
		c.setRefusal("")
	})
	c.entry.SubscribeSubmitted(func() { c.commit() })
	// The entry is the focusable child (the frame is not), so a required-empty
	// field checks itself when the entry loses focus — a tab-through surfaces
	// the error without waiting for save.
	c.entry.SubscribeBlurred(func() {
		// Leaving the field commits what was typed, as a free-solo ComboBox
		// does on dismiss: text left in the entry is not in Values, so a
		// host reading Values on its own button press would miss it.
		if strings.TrimSpace(c.entry.Text()) != "" {
			c.commit()
		}
		if c.field.ValidateOn() == ValidateOnBlur {
			c.Validate()
		}
	})

	// The whole frame is the typing target, as it is for TextInput and
	// ComboBox: an empty entry measures only its inset, so a press on the
	// frame that no chip and not the entry took puts the caret in the entry.
	prevDown := c.field.OnMouseDown
	c.field.OnMouseDown = func(ev *core.MouseEvent) {
		if prevDown != nil {
			prevDown(ev)
		}
		if ev.Button != core.MouseButtonLeft || c.inert() {
			return
		}
		dispatch.SetFocus(c.entry)
	}

	prevText := c.entry.OnTextInput
	c.entry.OnTextInput = func(r rune) {
		if r == ',' {
			c.commit()
			return
		}
		if prevText != nil {
			prevText(r)
		}
	}
	prevKey := c.entry.OnKeyDown
	c.entry.OnKeyDown = func(ev *core.KeyEvent) {
		switch {
		case ev.Key == core.KeyEnter:
			c.commit()
			ev.Handled = true
			return
		case ev.Key == core.KeyBackspace && c.entry.Text() == "" && len(c.values) > 0 && !c.inert():
			c.removeAt(len(c.values) - 1)
			ev.Handled = true
			return
		}
		if prevKey != nil {
			prevKey(ev)
		}
	}

	// The frame shows focus, not the entry: the entry's own handler runs
	// first, then the frame follows it (its 2px Primary ring).
	origFocus := c.entry.OnFocus
	c.entry.OnFocus = func(ev *core.FocusEvent) {
		if origFocus != nil {
			origFocus(ev)
		}
		c.field.SetFocused(c.entry.IsFocused())
	}
}

// chainFrameHover makes the pointer over w (a chip or the entry) hover the
// frame, as the pointer over the frame's own box does: the frame's outline
// takes its hover tone wherever in the field the pointer is.
func (c *ChipInput) chainFrameHover(w core.Widget) {
	bw := w.Base()
	prev := bw.OnHover
	bw.OnHover = func(ev *core.HoverEvent) {
		if prev != nil {
			prev(ev)
		}
		c.field.setHovered(ev.Entered)
	}
}

// inert reports whether nothing can be added or removed: the field is
// disabled or read-only.
func (c *ChipInput) inert() bool { return !c.field.Enabled || c.field.ReadOnlyEffective() }

// syncFrameState brings the frame and the content in line with the state:
// a refusal shows over the authored error state, and a read-only or
// disabled field hides the entry and every chip's ✕ (disabled also dims the
// chips). It repaints only what changed, so a settled field stays clean.
func (c *ChipInput) syncFrameState() {
	if c.refusal != "" {
		c.field.SetError(true)
		c.field.SetErrorText(c.refusal)
	} else if c.field.ownsError {
		// Validate owns the error row (a required-empty failure); the authored
		// state stays as the host set it and is not pushed over the message.
	} else {
		c.field.SetError(c.errOn)
		c.field.SetErrorText(c.errText)
	}
	inert := c.inert()
	c.entry.SetVisible(!inert)
	for _, ch := range c.chips {
		if ch.Deletable == inert {
			ch.Deletable = !inert
			ch.Repaint()
		}
		ch.SetEnabled(c.field.Enabled)
	}
	now := chipFrameState{enabled: c.field.Enabled, readOnly: c.field.ReadOnlyEffective()}
	if c.synced == now {
		return
	}
	c.synced = now
	c.field.Repaint()
}

// syncFromFrame follows a catalog field spec that wrote the frame directly:
// it adopts the frame's error state as the authored one (unless it is the
// refusal showing), then syncs.
func (c *ChipInput) syncFromFrame() {
	if c.field.ownsError {
		// The error row is a validation failure Validate owns, not the host's
		// authored state: adopt nothing, and let the owned error keep showing.
		c.syncFrameState()
		return
	}
	if c.refusal == "" || c.field.ErrorText() != c.refusal {
		c.errText = c.field.ErrorText()
	}
	if c.refusal == "" || !c.field.Error() {
		c.errOn = c.field.Error()
	}
	if !c.field.Error() {
		c.refusal = ""
	}
	c.syncFrameState()
}

// SetLabel sets the frame's label (floated in the Outlined notch).
func (c *ChipInput) SetLabel(s string) { c.field.SetLabel(s) }

// Label returns the frame's label.
func (c *ChipInput) Label() string { return c.field.Label() }

// SetHelperText sets the helper text shown below the box.
func (c *ChipInput) SetHelperText(s string) { c.field.SetHelperText(s) }

// HelperText returns the helper text.
func (c *ChipInput) HelperText() string { return c.field.HelperText() }

// SetErrorText sets the authored error text, shown while Error is on (a
// refused entry's message shows over it until the next edit).
func (c *ChipInput) SetErrorText(s string) { c.errText = s; c.syncFrameState() }

// ErrorText returns the authored error text (the SetErrorText value), never a
// refused entry's message: while a refusal shows, the frame's error row shows
// the refusal and this still reports what the host authored. When Validate owns
// the error row (a required-empty failure), it reports the validation message
// the frame shows, like TextInput.ErrorText does.
func (c *ChipInput) ErrorText() string {
	if c.field.ownsError {
		return c.field.ErrorText()
	}
	return c.errText
}

// SetError toggles the authored error state (the frame's 2px Error ring).
func (c *ChipInput) SetError(v bool) { c.errOn = v; c.syncFrameState() }

// Error reports whether the frame shows its error state (authored, or a
// refused entry).
func (c *ChipInput) Error() bool { return c.field.Error() }

// SetRequired marks the label required: Validate rejects an empty value.
func (c *ChipInput) SetRequired(v bool) { c.field.SetRequired(v) }

// Required reports whether the field is marked required.
func (c *ChipInput) Required() bool { return c.field.Required }

// ValidationMessage returns the message Validate shows when a check fails.
// Empty (the default) uses the required message (the field has no label of its
// own, so "Required"). The setting lives on the frame, which the catalog
// writes to.
func (c *ChipInput) ValidationMessage() string { return c.field.ValidationMessage() }

// SetValidationMessage replaces the message Validate shows when a check
// fails; empty restores the default.
func (c *ChipInput) SetValidationMessage(s string) { c.field.SetValidationMessage(s) }

// ValidateOn returns when the field checks itself: ValidateAll only, or also
// on focus loss.
func (c *ChipInput) ValidateOn() ValidateTrigger { return c.field.ValidateOn() }

// SetValidateOn changes when the field checks itself.
func (c *ChipInput) SetValidateOn(v ValidateTrigger) { c.field.SetValidateOn(v) }

// Validate runs the field's checks: a required field may not be empty. On a
// failure it shows the failure in the frame's error state (the 2px Error ring
// and the required message) and reports false; on a pass it clears only an
// error it showed itself (restoring the host's error text) and reports true,
// leaving a host-set error untouched. The error, its text and the owned-error
// bookkeeping live on the frame.
func (c *ChipInput) Validate() bool {
	if c.Required() && len(c.values) == 0 && c.refusal == "" {
		// A refusal already owns the frame's error row, so it shows over the
		// required message; required only fires when nothing else is showing.
		c.field.showValidationError(c.field.requiredMessage())
		return false
	}
	c.field.clearValidationError()
	return true
}

// revalidateAfterChange re-runs Validate once a validation error has shown,
// so the error clears as soon as a value is added back (the Material
// behaviour), whatever ValidateOn says.
func (c *ChipInput) revalidateAfterChange() {
	if c.field.ownsError {
		c.Validate()
	}
}

// SetEnabled toggles the frame's enabled state; a disabled field hides the
// entry and the chips' ✕ and dims the chips.
func (c *ChipInput) SetEnabled(v bool) { c.field.SetEnabled(v); c.syncFrameState() }

// Enabled reports whether the field is enabled (true by default).
func (c *ChipInput) Enabled() bool { return c.field.Enabled }

// SetReadOnly toggles the frame's read-only state; a read-only field hides
// the entry and the chips' ✕.
func (c *ChipInput) SetReadOnly(v bool) { c.field.SetReadOnly(v); c.syncFrameState() }

// ReadOnly reports whether the field is read-only.
func (c *ChipInput) ReadOnly() bool { return c.field.ReadOnly }

// SetVariant sets the frame's variant (Outlined / Filled / Bare).
func (c *ChipInput) SetVariant(v theme.TextInputVariant) { c.field.SetVariant(v) }

// Variant returns the frame's variant.
func (c *ChipInput) Variant() theme.TextInputVariant { return c.field.Variant() }

// SetSize sets the frame's Size. The chips stay Small, so the box is 40 / 48
// at Medium / Large and 32 at Small.
func (c *ChipInput) SetSize(s theme.TextInputSize) { c.field.SetSize(s) }

// Size returns the frame's Size.
func (c *ChipInput) Size() theme.TextInputSize { return c.field.Size() }

// UseCellVariant shrinks the frame when the Tree mounts it as a cell: a
// Medium field fills the default row and touches both dividers, so the
// in-cell density contract renders fields Small (owner decision
// 2026-12-07). An explicit Small or Large is the author's choice and is
// kept — Medium is the zero value and reads as unset.
//
// **invariant:** UseCellVariant is idempotent — Small stays Small, Large
// stays Large.
func (c *ChipInput) UseCellVariant() {
	if c.field.Size() == theme.TextInputSizeMedium {
		c.SetSize(theme.TextInputSizeSmall)
	}
}

// Measure is the frame's: the ChipInput is its frame. The offered width
// reaches the content row first, so the chips wrap at it and every row they
// need counts toward the box height.
func (c *ChipInput) Measure(con render.Constraints) render.Size {
	c.row.offer = con.MaxW
	return c.field.Measure(con)
}

// Layout gives the frame the whole rect.
func (c *ChipInput) Layout(r render.Rect) {
	c.SetBounds(r)
	c.syncFrameState()
	c.field.Layout(r)
}

// Values returns a copy of the committed values, in order.
func (c *ChipInput) Values() []string { return append([]string(nil), c.values...) }

// SetValues replaces the chips without publishing. Blank and repeated
// entries are dropped.
func (c *ChipInput) SetValues(vs []string) {
	c.values = c.values[:0]
	for _, v := range vs {
		v = strings.TrimSpace(v)
		if v != "" && !c.has(v) {
			c.values = append(c.values, v)
		}
	}
	c.rebuildChips()
	c.revalidateAfterChange()
}

// SetValidator installs the check an entry must pass to become a chip; nil
// accepts everything.
func (c *ChipInput) SetValidator(fn func(string) error) { c.validator = fn }

// Placeholder returns the entry's placeholder text.
func (c *ChipInput) Placeholder() string { return c.entry.Placeholder() }

// SetPlaceholder sets the hint shown in the empty entry.
func (c *ChipInput) SetPlaceholder(s string) { c.entry.SetPlaceholder(s) }

// Invalid reports whether the last commit attempt was refused by the
// validator and the entry has not been edited since.
func (c *ChipInput) Invalid() bool { return c.refusal != "" }

// SubscribeChanged registers fn for every user edit (commit or removal)
// with the new values.
func (c *ChipInput) SubscribeChanged(fn func([]string)) func() {
	return c.changed.Subscribe(fn)
}

// AcceptsChildren reports false: the input owns its field.
func (c *ChipInput) AcceptsChildren() bool { return false }

func (c *ChipInput) has(v string) bool {
	for _, x := range c.values {
		if x == v {
			return true
		}
	}
	return false
}

// commit turns the typed text into a chip, or marks it invalid and keeps
// it. A blank entry is a no-op.
func (c *ChipInput) commit() {
	if c.inert() {
		c.clearEntry()
		return
	}
	text := strings.TrimSpace(c.entry.Text())
	if text == "" {
		c.clearEntry()
		c.revalidateAfterChange()
		return
	}
	if c.validator != nil {
		if err := c.validator(text); err != nil {
			c.setRefusal(err.Error())
			return
		}
	}
	if !c.has(text) {
		c.values = append(c.values, text)
		c.rebuildChips()
		c.changed.Publish(c.Values())
	}
	c.clearEntry()
	c.revalidateAfterChange()
}

func (c *ChipInput) clearEntry() {
	c.syncing = true
	c.entry.SetText("")
	c.syncing = false
	c.setRefusal("")
}

func (c *ChipInput) removeAt(i int) {
	if i < 0 || i >= len(c.values) {
		return
	}
	c.values = append(c.values[:i:i], c.values[i+1:]...)
	c.rebuildChips()
	c.changed.Publish(c.Values())
	c.revalidateAfterChange()
}

// setRefusal shows msg as the frame's error (the 2px Error ring and the
// message in the error row), or clears the mark when msg is empty. The entry
// paints no ring of its own: the frame is the one indication.
func (c *ChipInput) setRefusal(msg string) {
	if c.refusal == msg {
		return
	}
	c.refusal = msg
	c.syncFrameState()
}

// rebuildChips replaces the chip widgets so they mirror values, keeping
// the entry last.
func (c *ChipInput) rebuildChips() {
	for _, ch := range c.chips {
		c.row.RemoveChild(ch)
	}
	c.chips = c.chips[:0]
	inert := c.inert()
	for i, v := range c.values {
		v := v
		ch := NewChip(fmt.Sprintf("%s-chip-%d", c.ID(), i), v)
		ch.SetChipSize(ChipSizeSmall)
		ch.Deletable = !inert
		ch.SetEnabled(c.field.Enabled)
		ch.SubscribeDeleted(func() {
			for j, x := range c.values {
				if x == v {
					c.removeAt(j)
					return
				}
			}
		})
		c.chainFrameHover(ch)
		c.row.InsertChild(ch, i)
		c.chips = append(c.chips, ch)
	}
	c.Repaint()
}

// ChipInputTypeForShot puts text in the entry (and optionally focuses it)
// the way typing would, for the widget-shots tool.
func ChipInputTypeForShot(c *ChipInput, text string, focused bool) {
	c.entry.SetText(text)
	c.entry.SetFocused(focused)
	c.field.SetFocused(focused)
}

// ChipInputCommitForShot runs the commit path as Enter would, for the
// widget-shots tool.
func ChipInputCommitForShot(c *ChipInput) { c.commit() }
