package datetime

import (
	"fmt"
	"github.com/ricochet2200/glimmer/clock"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// segmentKind classifies one piece of the segmented field. Literals
// (slashes, spaces, colons) are rendered but not selectable; the value
// segments accept typed digits and arrow-key cycling.
type segmentKind int

const (
	segLiteral   segmentKind = iota
	segYear                  // 1, 2, or 4 digits (YYYY most common)
	segMonth                 // 1-2 digits (M / 01)
	segMonthNm               // long month name (January) — keyboard cycles
	segMonthSh               // short month name (Jan)
	segDay                   // 1-2 digits (2 / 02)
	segWeekdayNm             // long weekday name — render-only
	segWeekdaySh             // short weekday name — render-only
	segHour12                // 1-2 digits 1..12
	segHour24                // 1-2 digits 0..23
	segMinute                // 1-2 digits
	segSecond                // 1-2 digits
	segAMPM                  // AM / PM toggle
)

// segment is one piece of the layout. Literals carry their text in
// txt; value segments use kind + width.
type segment struct {
	kind  segmentKind
	txt   string // literal text (kind == segLiteral)
	width int    // expected width in characters (for placeholder layout)
}

// segmentSelectable reports whether this segment receives focus and
// typed input. Literals never do; weekday segments are derived from
// the date so they're render-only too.
func (s segment) selectable() bool {
	return s.kind != segLiteral && s.kind != segWeekdayNm && s.kind != segWeekdaySh
}

// parseLayout converts a Go reference-time layout string into a list
// of segments. Only the tokens used by glimmer's preset layouts are
// recognised — exotic formats (Z07:00, MST, …) pass through as
// literals.
func parseLayout(layout string) []segment {
	var out []segment
	i := 0
	for i < len(layout) {
		consumed := 0
		switch {
		case strings.HasPrefix(layout[i:], "2006"):
			out = append(out, segment{kind: segYear, width: 4})
			consumed = 4
		case strings.HasPrefix(layout[i:], "06"):
			out = append(out, segment{kind: segYear, width: 2})
			consumed = 2
		case strings.HasPrefix(layout[i:], "January"):
			out = append(out, segment{kind: segMonthNm, width: 9})
			consumed = 7
		case strings.HasPrefix(layout[i:], "Jan"):
			out = append(out, segment{kind: segMonthSh, width: 3})
			consumed = 3
		case strings.HasPrefix(layout[i:], "01"):
			out = append(out, segment{kind: segMonth, width: 2})
			consumed = 2
		case strings.HasPrefix(layout[i:], "1") && !strings.HasPrefix(layout[i:], "15"):
			// "1" alone is month (Go reference), and "1" inside other tokens
			// is handled by their longer prefixes above.
			out = append(out, segment{kind: segMonth, width: 1})
			consumed = 1
		case strings.HasPrefix(layout[i:], "Monday"):
			out = append(out, segment{kind: segWeekdayNm, width: 9})
			consumed = 6
		case strings.HasPrefix(layout[i:], "Mon"):
			out = append(out, segment{kind: segWeekdaySh, width: 3})
			consumed = 3
		case strings.HasPrefix(layout[i:], "02"):
			out = append(out, segment{kind: segDay, width: 2})
			consumed = 2
		case strings.HasPrefix(layout[i:], "2") && !strings.HasPrefix(layout[i:], "2006"):
			out = append(out, segment{kind: segDay, width: 1})
			consumed = 1
		case strings.HasPrefix(layout[i:], "15"):
			out = append(out, segment{kind: segHour24, width: 2})
			consumed = 2
		case strings.HasPrefix(layout[i:], "03"):
			out = append(out, segment{kind: segHour12, width: 2})
			consumed = 2
		case strings.HasPrefix(layout[i:], "3"):
			out = append(out, segment{kind: segHour12, width: 1})
			consumed = 1
		case strings.HasPrefix(layout[i:], "04"):
			out = append(out, segment{kind: segMinute, width: 2})
			consumed = 2
		case strings.HasPrefix(layout[i:], "4"):
			out = append(out, segment{kind: segMinute, width: 1})
			consumed = 1
		case strings.HasPrefix(layout[i:], "05"):
			out = append(out, segment{kind: segSecond, width: 2})
			consumed = 2
		case strings.HasPrefix(layout[i:], "5"):
			out = append(out, segment{kind: segSecond, width: 1})
			consumed = 1
		case strings.HasPrefix(layout[i:], "PM"):
			out = append(out, segment{kind: segAMPM, width: 2})
			consumed = 2
		case strings.HasPrefix(layout[i:], "pm"):
			out = append(out, segment{kind: segAMPM, width: 2})
			consumed = 2
		default:
			// Literal: grow until the next token start.
			j := i
			for j < len(layout) && !startsToken(layout[j:]) {
				j++
			}
			if j == i {
				j = i + 1
			}
			out = append(out, segment{kind: segLiteral, txt: layout[i:j], width: j - i})
			consumed = j - i
		}
		i += consumed
	}
	return out
}

func startsToken(s string) bool {
	tokens := []string{"2006", "06", "January", "Jan", "01", "1", "Monday", "Mon", "02", "2", "15", "03", "3", "04", "4", "05", "5", "PM", "pm"}
	for _, t := range tokens {
		if strings.HasPrefix(s, t) {
			return true
		}
	}
	return false
}

// segmentedField is the base widget shared by DateField / TimeField /
// DateTimeField: the segments, the per-segment caret and the typed-input
// FSM. It draws through a TextInput frame, so it has the shared field look
// and API — Label (in the Outlined notch), HelperText, Error + ErrorText,
// Required, Enabled, ReadOnly, the Outlined (default) / Filled / Bare
// variants and Size, with the frame's hover, focus, error, read-only and
// disabled looks. The segments are the frame's SetContent value area: one
// Body line, so the box is the frame's 40 / 24 / 48 at Medium / Small /
// Large. Unexported because callers always reach through one of the
// concrete fields.
//
// The field, not the frame, is the focus stop and handles keys and text.
// Read-only refuses typing, Up / Down cycling and Backspace / Delete
// clearing and keeps the value at full strength; the field has no free-text
// selection model, so read-only allows focus and moving between segments
// (click, Tab, Left / Right) only. Disabled takes no focus and no input,
// and the frame dims the label, the value and the helper row.
//
// **invariant:** focused is either -1 (no focus) or an index into
// segments where segments[focused].selectable() is true. Operations
// that mutate focused skip non-selectable entries.
//
// **invariant:** the field's look state (label, helper and error text,
// error, required, enabled, read-only, variant, size, focus, hover) lives
// in the frame alone; every accessor reads or writes the frame.
type segmentedField struct {
	*core.BaseWidget

	layoutStr string
	segments  []segment

	// Per-segment buffer of typed digits. Length matches len(segments);
	// entries for non-selectable segments stay empty.
	buf []string

	// Per-segment numeric value (for value segments) or AMPM 0/1.
	// year=full year, month=1..12, day=1..31, hour=0..23, minute/second=0..59.
	// -1 sentinel for unset.
	val []int

	focused int

	value time.Time
	loc   *time.Location

	// Clearable adds a clear end-adornment when the field has a value.
	Clearable bool

	// frame is the TextInput frame the field draws through (<id>-frame): the
	// ring, the notched or filled label, the helper and error row, hover and
	// focus. view, the segments, is its SetContent value area.
	frame *inputs.TextInput
	view  *segmentsView

	changed core.Publisher[time.Time]
	errored core.Publisher[TemporalError]

	// kind reports the wrapping widget's semantics — used by validate
	// to pick which Validate* function to call.
	kind        fieldKind
	constraints Constraints

	// ValidationMessage and ValidateOn live on the frame (the field's catalog
	// writes them there, and the getters proxy to it). validOwned tracks
	// whether the error showing is one Validate showed itself; validSavedErr /
	// validSavedText remember the host's error state so a pass can restore it.
	// The frame's SetError / SetErrorText reset the frame's own ownership, so
	// the field keeps its own bookkeeping.
	validOwned     bool
	validSavedErr  bool
	validSavedText string
}

type fieldKind int

const (
	kindDate fieldKind = iota
	kindTime
	kindDateTime
)

// newSegmentedField constructs the unexported base with the given
// layout. Caller supplies kind so OnChange / validation pick the
// right normaliser.
func newSegmentedField(id, layoutStr string, kind fieldKind) *segmentedField {
	f := &segmentedField{
		BaseWidget: core.NewBaseWidget(id),
		layoutStr:  layoutStr,
		segments:   parseLayout(layoutStr),
		focused:    -1,
		kind:       kind,
		loc:        time.Local,
	}
	f.SetSelf(f)
	f.buf = make([]string, len(f.segments))
	f.val = make([]int, len(f.segments))
	for i := range f.val {
		f.val[i] = -1
	}
	f.Focusable = true
	// The frame and the view are not focus stops: the field is. A press on
	// either bubbles here — the field does not forward it — because the frame
	// leaves it unhandled while content owns its value area, and the
	// dispatcher focuses the field, the nearest focusable ancestor.
	f.frame = inputs.NewTextInput(id + "-frame")
	f.frame.Focusable = false
	f.frame.SetParent(f)
	f.view = newSegmentsView(id+"-segments", f)
	f.frame.SetContent(f.view)
	// SetContent routes the view in the frame's Children but leaves its
	// parent unset; the press bubble and click-to-focus climb Parent, so the
	// view hangs under the frame.
	f.view.SetParent(f.frame)
	// First selectable segment grabs focus when the field is focused; the
	// frame shows the focus (its 2px Primary ring).
	f.OnFocus = func(ev *core.FocusEvent) {
		f.frame.SetFocused(ev.Gained)
		if ev.Gained && f.focused < 0 {
			f.focused = f.firstSelectable()
		}
		// ValidateOnBlur fields also check themselves here, so a
		// failed value shows its error the moment the field loses focus.
		if !ev.Gained && f.frame.ValidateOn() == inputs.ValidateOnBlur {
			f.Validate()
		}
		f.RepaintSelf()
	}
	f.OnMouseDown = f.handleMouseDown
	f.OnKeyDown = f.handleKeyDown
	f.OnTextInput = f.handleTextInput
	return f
}

// own records self — the DateField, TimeField or DateTimeField embedding f —
// as the widget the frame hangs under, so the frame's parent chain climbs
// through the catalog widget itself. Each concrete constructor calls it.
func (f *segmentedField) own(self core.Widget) {
	f.SetSelf(self)
	f.frame.SetParent(self)
}

func (f *segmentedField) firstSelectable() int {
	for i, s := range f.segments {
		if s.selectable() {
			return i
		}
	}
	return -1
}

// SetValue updates the displayed value and resets the per-segment
// buffer to match. Pass time.Time{} to clear.
func (f *segmentedField) SetValue(t time.Time) {
	f.value = t
	if t.IsZero() {
		for i := range f.val {
			f.val[i] = -1
			f.buf[i] = ""
		}
		f.RepaintSelf()
		if f.validOwned {
			f.Validate()
		}
		return
	}
	y, m, d := t.Date()
	hh, mm, ss := t.Clock()
	for i, s := range f.segments {
		switch s.kind {
		case segYear:
			f.val[i] = y
			f.buf[i] = ""
		case segMonth, segMonthSh, segMonthNm:
			f.val[i] = int(m)
			f.buf[i] = ""
		case segDay:
			f.val[i] = d
			f.buf[i] = ""
		case segHour12:
			h := hh % 12
			if h == 0 {
				h = 12
			}
			f.val[i] = h
			f.buf[i] = ""
		case segHour24:
			f.val[i] = hh
			f.buf[i] = ""
		case segMinute:
			f.val[i] = mm
			f.buf[i] = ""
		case segSecond:
			f.val[i] = ss
			f.buf[i] = ""
		case segAMPM:
			if hh >= 12 {
				f.val[i] = 1
			} else {
				f.val[i] = 0
			}
		}
	}
	// A shown validation error clears as soon as the value is fixed,
	// whatever ValidateOn says.
	if f.validOwned {
		f.Validate()
	}
}

// Value returns the current value, composed from the per-segment buffer.
func (f *segmentedField) Value() time.Time { return f.value }

// Label returns the frame's label (floated in the Outlined notch).
func (f *segmentedField) Label() string { return f.frame.Label() }

// SetLabel sets the frame's label.
func (f *segmentedField) SetLabel(s string) { f.frame.SetLabel(s) }

// HelperText returns the supporting text shown below the box when not in
// the error state.
func (f *segmentedField) HelperText() string { return f.frame.HelperText() }

// SetHelperText sets the frame's helper text.
func (f *segmentedField) SetHelperText(s string) { f.frame.SetHelperText(s) }

// ErrorText returns the supporting text shown below the box in the error
// state.
func (f *segmentedField) ErrorText() string { return f.frame.ErrorText() }

// SetErrorText sets the frame's error text.
func (f *segmentedField) SetErrorText(s string) { f.frame.SetErrorText(s) }

// Error reports whether the frame shows its error state (the 2px Error
// ring). Validation sets it on every composed edit (see composeAndPublish).
func (f *segmentedField) Error() bool { return f.frame.Error() }

// SetError toggles the frame's error state.
func (f *segmentedField) SetError(v bool) { f.frame.SetError(v) }

// Required reports whether the label carries the required asterisk.
func (f *segmentedField) Required() bool { return f.frame.Required }

// SetRequired toggles the frame's required asterisk.
func (f *segmentedField) SetRequired(v bool) { f.frame.SetRequired(v) }

// ValidationMessage returns the message Validate shows when a check fails.
// Empty (the default) uses each check's own default message: the required
// message, or the temporal text for a filled-but-invalid value. The setting
// lives on the frame, which the field's catalog writes to.
func (f *segmentedField) ValidationMessage() string { return f.frame.ValidationMessage() }

// SetValidationMessage replaces the message Validate shows when a check
// fails; empty restores the per-check defaults.
func (f *segmentedField) SetValidationMessage(s string) { f.frame.SetValidationMessage(s) }

// ValidateOn returns when the field checks itself: ValidateAll only, or also
// on focus loss. The setting lives on the frame, which the field's catalog
// writes to.
func (f *segmentedField) ValidateOn() inputs.ValidateTrigger { return f.frame.ValidateOn() }

// SetValidateOn changes when the field checks itself.
func (f *segmentedField) SetValidateOn(v inputs.ValidateTrigger) { f.frame.SetValidateOn(v) }

// Validate runs the field's checks: a required field may not be empty, and a
// partially or impossibly filled value fails with the field's temporal error
// text. On a failure it shows the failure (sets the error and its text —
// ValidationMessage, or "{Label} is required" when empty, or the temporal
// text) and reports false; on a pass it clears only an error it showed itself
// (restoring the host's error text) and reports true, leaving a host-set
// error untouched.
func (f *segmentedField) Validate() bool {
	if f.isEmpty() {
		if f.Required() {
			f.beginValidationFail()
			f.frame.SetErrorText(f.requiredValidationMessage())
			f.frame.SetError(true)
			return false
		}
		f.endValidationPass()
		return true
	}
	if _, err := f.compose(); err != ErrNone {
		f.beginValidationFail()
		f.frame.SetErrorText(f.temporalDefaultMessage(err))
		f.frame.SetError(true)
		return false
	}
	f.endValidationPass()
	return true
}

// isEmpty reports whether no value segment holds a digit yet — the "nothing
// entered" state, distinct from a partially filled (invalid) one.
func (f *segmentedField) isEmpty() bool {
	for i, s := range f.segments {
		switch s.kind {
		case segYear, segMonth, segMonthSh, segMonthNm, segDay,
			segHour12, segHour24, segMinute, segSecond:
			if f.val[i] >= 0 {
				return false
			}
		}
	}
	return true
}

// beginValidationFail records ownership of the coming error, saving the
// frame's error state the first time so the next pass can restore it.
func (f *segmentedField) beginValidationFail() {
	if !f.validOwned {
		f.validOwned = true
		f.validSavedErr = f.frame.Error()
		f.validSavedText = f.frame.ErrorText()
	}
}

// endValidationPass clears an owned error, restoring the frame's error state.
// With no owned error showing it touches nothing, so a host-set error
// survives a passing Validate.
func (f *segmentedField) endValidationPass() {
	if !f.validOwned {
		return
	}
	f.validOwned = false
	f.frame.SetErrorText(f.validSavedText)
	f.frame.SetError(f.validSavedErr)
}

// requiredValidationMessage builds the default message for a required-and-
// empty field: "{Label} is required" when the field has a label, else
// "Required", or ValidationMessage when set.
func (f *segmentedField) requiredValidationMessage() string {
	if m := f.frame.ValidationMessage(); m != "" {
		return m
	}
	if l := f.frame.Label(); l != "" {
		return l + " is required"
	}
	return "Required"
}

// temporalDefaultMessage builds the default message for a filled-but-invalid
// value: ValidationMessage when set, else "Incomplete …" before every
// segment holds a digit, "Invalid …" when the composed value breaks a
// constraint.
func (f *segmentedField) temporalDefaultMessage(err TemporalError) string {
	if m := f.frame.ValidationMessage(); m != "" {
		return m
	}
	var noun string
	switch f.kind {
	case kindTime:
		noun = "time"
	case kindDateTime:
		noun = "date and time"
	default:
		noun = "date"
	}
	if err == ErrInvalid {
		return "Incomplete " + noun
	}
	return "Invalid " + noun
}

// Enabled reports whether the field takes focus and input (true by
// default).
func (f *segmentedField) Enabled() bool { return f.frame.Enabled }

// SetEnabled toggles the enabled state. A disabled field is not a focus
// stop and ignores every input; the frame dims its label, value and helper.
func (f *segmentedField) SetEnabled(v bool) {
	f.frame.SetEnabled(v)
	f.syncFromFrame()
}

// ReadOnly reports whether the value is locked against editing.
func (f *segmentedField) ReadOnly() bool { return f.frame.ReadOnly }

// SetReadOnly toggles the read-only state: no typing, cycling or clearing,
// the value at full strength, the frame's faint OutlineVariant ring and no
// hover. Focus and moving between segments still work.
func (f *segmentedField) SetReadOnly(v bool) { f.frame.SetReadOnly(v) }

// Variant returns the frame's variant (Outlined by default, Filled, Bare).
func (f *segmentedField) Variant() theme.TextInputVariant { return f.frame.Variant() }

// SetVariant sets the frame's variant.
func (f *segmentedField) SetVariant(v theme.TextInputVariant) { f.frame.SetVariant(v) }

// Size returns the frame's Size.
func (f *segmentedField) Size() theme.TextInputSize { return f.frame.Size() }

// SetSize sets the frame's Size: the box is 40 / 24 / 48 at Medium / Small /
// Large, the segments' one Body line centred in it.
func (f *segmentedField) SetSize(s theme.TextInputSize) { f.frame.SetSize(s) }

// syncFromFrame follows a catalog spec that wrote the frame directly: the
// field is a focus stop only while the frame is enabled.
func (f *segmentedField) syncFromFrame() {
	f.BaseWidget.SetEnabled(f.frame.Enabled)
	f.Focusable = f.frame.Enabled
	f.Repaint()
}

// editable reports whether the user may change the value: enabled and not
// read-only.
func (f *segmentedField) editable() bool { return f.frame.Enabled && !f.frame.ReadOnlyEffective() }

// SubscribeChanged registers fn for value-change notifications.
func (f *segmentedField) SubscribeChanged(fn func(time.Time)) func() {
	return f.changed.Subscribe(fn)
}

// SubscribeError registers fn for error-state transitions.
func (f *segmentedField) SubscribeError(fn func(TemporalError)) func() {
	return f.errored.Subscribe(fn)
}

// Clear resets every segment and emits the zero time.
func (f *segmentedField) Clear() {
	f.SetValue(time.Time{})
	f.changed.Publish(time.Time{})
}

// ── Layout / Measure ───────────────────────────────────────────────────

// UseCellVariant switches the field to the Bare variant — the frame's cell
// face, no border, label or supporting row, with its 2px ring only when
// focused or in error — the shape a Tree cell or a chip segment hosts,
// mirroring TextInput.UseCellVariant.
func (f *segmentedField) UseCellVariant() { f.SetVariant(theme.TextInputBare) }

// Measure is the frame's: the field is its frame, the segments its content.
// The frame publishes its intrinsic minimum height (value row plus label and
// helper reserve) on itself; the field republishes it so a parent reading the
// field's hints sees the room the field needs.
func (f *segmentedField) Measure(cs render.Constraints) render.Size {
	sz := f.frame.Measure(cs)
	f.SetMinSize(f.Hints.Min.W, f.frame.Base().Hints.Min.H)
	return f.ClampToHints(sz, cs)
}

// clampViewInsideFrame moves in inside out without resizing it, centred to
// match TextInput content centring; at natural size nothing moves; when in is
// larger than out on an axis it stays centred there so the overflow is the
// parent's fault.
func clampViewInsideFrame(in, out render.Rect) render.Rect {
	return render.Rect{X: out.X + (out.W-in.W)/2, Y: out.Y + (out.H-in.H)/2, W: in.W, H: in.H}
}

// Layout gives the frame the field's whole rect; the frame lays the segments
// out in its value area, then the view is moved inside the frame without
// resizing it, centred like TextInput content; at natural size nothing moves.
// A view already inside the frame stays where the frame put it: the frame
// reserves its label and helper rows asymmetrically, so centring a view that
// fits would shift it off the value line the frame chose.
func (f *segmentedField) Layout(r render.Rect) {
	f.SetBounds(r)
	f.frame.Layout(r)
	vb := f.view.Bounds()
	fb := f.frame.Bounds()
	if vb.X < fb.X || vb.Y < fb.Y || vb.Right() > fb.Right() || vb.Bottom() > fb.Bottom() {
		f.view.Layout(clampViewInsideFrame(vb, fb))
	}
}

// Children routes the frame, which the field keeps in its own field: the
// dispatcher reaches the frame and the segments through it.
func (f *segmentedField) Children() []core.Widget { return []core.Widget{f.frame} }

// Draw draws the frame, which caches its own chrome and draws the segments
// over it. The field paints nothing of its own.
func (f *segmentedField) Draw(s canvas.Surface) { f.frame.Draw(s) }

func (f *segmentedField) contentWidth() int {
	loc := timefmt.ActiveLocale()
	w := 0
	for _, s := range f.segments {
		if s.kind == segLiteral {
			w += render.MeasureUITextWidth(s.txt)
			continue
		}
		// Measure every value segment at the widest text it can ever
		// paint: zeros for the digits, the placeholder capitals (wider
		// than zeros), and the widest locale name where a name paints.
		widest := render.MeasureUITextWidth(strings.Repeat("0", s.width))
		if ph := render.MeasureUITextWidth(f.placeholder(s)); ph > widest {
			widest = ph
		}
		widen := func(names []string) {
			for _, n := range names {
				if nw := render.MeasureUITextWidth(n); nw > widest {
					widest = nw
				}
			}
		}
		switch s.kind {
		case segAMPM:
			widen([]string{loc.AMText, loc.PMText})
		case segMonthNm:
			widen(loc.MonthNames[:])
		case segMonthSh:
			widen(loc.MonthNamesShort[:])
		case segWeekdayNm:
			widen(loc.WeekdayNames[:])
		case segWeekdaySh:
			widen(loc.WeekdayNamesShort[:])
		}
		w += widest
	}
	return w
}

// segmentsView is the frame's content: the segments, painted in the value
// area. It measures the widest text the segments can paint by one Body line
// and paints nothing else; the frame draws the ring, label and helper around
// it. It is not focusable and has no handlers: a press on it bubbles through
// the frame (whose handlers leave it unhandled while content owns the value
// area) to the segmentedField, which hit-tests the segments against this
// view's laid-out bounds.
type segmentsView struct {
	*core.BaseWidget
	f *segmentedField
}

func newSegmentsView(id string, f *segmentedField) *segmentsView {
	v := &segmentsView{BaseWidget: core.NewBaseWidget(id), f: f}
	v.SetSelf(v)
	return v
}

// Measure is contentWidth by one Body line.
func (v *segmentsView) Measure(render.Constraints) render.Size {
	return render.Size{W: v.f.contentWidth(), H: render.UITextHeight}
}

func (v *segmentsView) Layout(r render.Rect) { v.SetBounds(r) }

// Draw paints the segments in the content rect the frame laid out.
func (v *segmentsView) Draw(s canvas.Surface) {
	b := v.Bounds()
	v.f.drawSegmentsIn(s, b.X, b.Y, b.H)
}

// drawSegmentsIn paints the segment text from x, optically centred in the
// box [top, top+h) using the UI-face metrics the segments actually paint
// with — DrawUIText below, not the mono face (mixing mono metrics into a sans
// draw bottom-weighted the value). A disabled field dims every segment to
// the disabled-content opacity, as the frame dims a TextInput's value;
// read-only keeps them at full strength.
func (f *segmentedField) drawSegmentsIn(layer canvas.Surface, x, top, h int) {
	tok := theme.Active().Tokens
	enabled := f.frame.Enabled
	y := top + (h-render.UITextHeight)/2 + render.UITextBaseline
	for i, s := range f.segments {
		txt := f.segmentText(i, s)
		w := render.MeasureUITextWidth(txt)
		fg := tok.OnSurface
		if !f.isFilled(i, s) && s.selectable() {
			fg = tok.OnSurfaceVariant
		}
		if !enabled {
			fg = render.WithOpacity(tok.OnSurface, render.DisabledContentOpacity)
		}
		if enabled && i == f.focused && f.frame.IsFocused() && s.selectable() {
			// State-layer rectangle behind the focused segment: the state
			// layer alone, over the transparent body (the parent shows
			// through it).
			bg := render.WithOpacity(tok.Primary, render.StateFocusOpacity)
			render.DrawRoundedFilled(layer, render.Rect{X: x - 1, Y: y - render.UITextBaseline - 2, W: w + 2, H: render.UITextHeight + 4}, theme.ShapeRadius(render.Soft, w+2, render.UITextHeight+4), bg)
		}
		render.DrawUIText(layer, txt, x, y, fg)
		x += w
	}
}

func (f *segmentedField) segmentText(i int, s segment) string {
	switch s.kind {
	case segLiteral:
		return s.txt
	case segWeekdayNm, segWeekdaySh:
		// Weekday is derived live from the currently-typed Y/M/D so it
		// stays consistent with the rest of the date as the user edits.
		if y, mo, d, ok := f.dateParts(); ok {
			wd := time.Date(y, mo, d, 0, 0, 0, 0, f.loc).Weekday()
			if s.kind == segWeekdaySh {
				return timefmt.ActiveLocale().WeekdayNamesShort[wd]
			}
			return timefmt.ActiveLocale().WeekdayNames[wd]
		}
		return ""
	default:
		if f.buf[i] != "" {
			return f.buf[i]
		}
		if f.val[i] >= 0 {
			return f.renderValue(s, f.val[i])
		}
		return f.placeholder(s)
	}
}

// dateParts pulls (year, month, day) out of the current per-segment
// values. Returns ok=false when any of the three is missing — used by
// the weekday segment to render only after the date is complete.
func (f *segmentedField) dateParts() (int, time.Month, int, bool) {
	y, mo, d := -1, time.Month(-1), -1
	for i, s := range f.segments {
		v := f.val[i]
		if v < 0 {
			continue
		}
		switch s.kind {
		case segYear:
			if s.width == 2 {
				y = 2000 + v
			} else {
				y = v
			}
		case segMonth, segMonthSh, segMonthNm:
			mo = time.Month(v)
		case segDay:
			d = v
		}
	}
	if y < 0 || mo < 1 || d < 1 {
		return 0, time.January, 0, false
	}
	return y, mo, d, true
}

func (f *segmentedField) isFilled(i int, s segment) bool {
	return f.val[i] >= 0 || f.buf[i] != ""
}

func (f *segmentedField) placeholder(s segment) string {
	switch s.kind {
	case segYear:
		if s.width == 2 {
			return "YY"
		}
		return "YYYY"
	case segMonth:
		return "MM"
	case segMonthSh:
		return "MMM"
	case segMonthNm:
		return "Month"
	case segDay:
		return "DD"
	case segWeekdaySh, segWeekdayNm:
		return ""
	case segHour12, segHour24:
		return "HH"
	case segMinute:
		return "MM"
	case segSecond:
		return "SS"
	case segAMPM:
		return "--"
	}
	return ""
}

func (f *segmentedField) renderValue(s segment, v int) string {
	switch s.kind {
	case segYear:
		if s.width == 2 {
			return fmt.Sprintf("%0*d", 2, v%100)
		}
		return strconv.Itoa(v)
	case segMonth:
		// Go reference layout "1" is a 1- or 2-digit month (no zero
		// padding); "01" pads. Pick based on the parsed segment width.
		if s.width <= 1 {
			return strconv.Itoa(v)
		}
		return fmt.Sprintf("%0*d", 2, v)
	case segMonthSh:
		if v >= 1 && v <= 12 {
			return timefmt.ActiveLocale().MonthNamesShort[v-1]
		}
	case segMonthNm:
		if v >= 1 && v <= 12 {
			return timefmt.ActiveLocale().MonthNames[v-1]
		}
	case segDay:
		if s.width <= 1 {
			return strconv.Itoa(v)
		}
		return fmt.Sprintf("%0*d", 2, v)
	case segWeekdaySh:
		return timefmt.ActiveLocale().WeekdayNamesShort[v%7]
	case segWeekdayNm:
		return timefmt.ActiveLocale().WeekdayNames[v%7]
	case segHour12:
		// "3" → no leading zero; "03" → pad.
		if s.width <= 1 {
			return strconv.Itoa(v)
		}
		return fmt.Sprintf("%0*d", 2, v)
	case segHour24:
		// "15" always pads to 2 (Go reference is two-digit).
		return fmt.Sprintf("%0*d", 2, v)
	case segMinute, segSecond:
		return fmt.Sprintf("%0*d", 2, v)
	case segAMPM:
		loc := timefmt.ActiveLocale()
		if v == 1 {
			return loc.PMText
		}
		return loc.AMText
	}
	return ""
}

// ── Input ──────────────────────────────────────────────────────────────

func (f *segmentedField) handleMouseDown(ev *core.MouseEvent) {
	if !f.frame.Enabled || ev.Button != core.MouseButtonLeft {
		return
	}
	// Hit-test which segment was clicked, from where the frame laid the
	// segments out: the content rect follows the variant and Size.
	x := f.view.Bounds().X
	relX := ev.Pos.X
	for i, s := range f.segments {
		txt := f.segmentText(i, s)
		w := render.MeasureUITextWidth(txt)
		if relX >= x && relX < x+w {
			if s.selectable() {
				f.focused = i
				f.buf[i] = ""
				f.RepaintSelf()
			}
			ev.Handled = true
			return
		}
		x += w
	}
}

func (f *segmentedField) handleKeyDown(ev *core.KeyEvent) {
	if !f.frame.Enabled || f.focused < 0 {
		return
	}
	// Read-only moves between segments (Tab, Left, Right) and nothing else.
	if f.frame.ReadOnlyEffective() {
		switch ev.Key {
		case core.KeyTab, core.KeyArrowRight, core.KeyArrowLeft:
		default:
			return
		}
	}
	switch ev.Key {
	case core.KeyTab:
		if ev.Modifiers.Has(core.ModShift) {
			f.moveFocus(-1)
		} else {
			f.moveFocus(1)
		}
		ev.Handled = true
	case core.KeyArrowRight:
		f.moveFocus(1)
		ev.Handled = true
	case core.KeyArrowLeft:
		f.moveFocus(-1)
		ev.Handled = true
	case core.KeyArrowUp:
		f.cycle(1)
		ev.Handled = true
	case core.KeyArrowDown:
		f.cycle(-1)
		ev.Handled = true
	case core.KeyBackspace, core.KeyDelete:
		f.val[f.focused] = -1
		f.buf[f.focused] = ""
		f.composeAndPublish()
		f.RepaintSelf()
		ev.Handled = true
	case core.KeyEscape:
		f.buf[f.focused] = ""
		f.RepaintSelf()
		ev.Handled = true
	}
}

func (f *segmentedField) handleTextInput(r rune) {
	if !f.editable() || f.focused < 0 {
		return
	}
	s := f.segments[f.focused]
	if s.kind == segAMPM {
		// A toggles AM, P toggles PM (case-insensitive).
		switch unicode.ToUpper(r) {
		case 'A':
			f.val[f.focused] = 0
		case 'P':
			f.val[f.focused] = 1
		default:
			return
		}
		f.composeAndPublish()
		f.moveFocus(1)
		f.RepaintSelf()
		return
	}
	if !unicode.IsDigit(r) {
		return
	}
	f.buf[f.focused] += string(r)
	// Commit buffer to value when it's filled or when the number can
	// no longer accept another digit without overflowing.
	v, _ := strconv.Atoi(f.buf[f.focused])
	committed := false
	switch s.kind {
	case segYear:
		if (s.width == 4 && len(f.buf[f.focused]) >= 4) || (s.width == 2 && len(f.buf[f.focused]) >= 2) {
			f.val[f.focused] = v
			committed = true
		}
	case segMonth, segMonthSh, segMonthNm:
		if v > 12 || len(f.buf[f.focused]) >= 2 || v*10 > 12 {
			if v < 1 {
				v = 1
			}
			if v > 12 {
				v = 12
			}
			f.val[f.focused] = v
			committed = true
		}
	case segDay:
		if v > 31 || len(f.buf[f.focused]) >= 2 || v*10 > 31 {
			if v < 1 {
				v = 1
			}
			if v > 31 {
				v = 31
			}
			f.val[f.focused] = v
			committed = true
		}
	case segHour12:
		if v > 12 || len(f.buf[f.focused]) >= 2 || v*10 > 12 {
			if v < 1 {
				v = 1
			}
			if v > 12 {
				v = 12
			}
			f.val[f.focused] = v
			committed = true
		}
	case segHour24:
		if v > 23 || len(f.buf[f.focused]) >= 2 || v*10 > 23 {
			if v > 23 {
				v = 23
			}
			f.val[f.focused] = v
			committed = true
		}
	case segMinute, segSecond:
		if len(f.buf[f.focused]) >= 2 || v*10 > 59 {
			if v > 59 {
				v = 59
			}
			f.val[f.focused] = v
			committed = true
		}
	}
	if committed {
		f.buf[f.focused] = ""
		f.composeAndPublish()
		f.moveFocus(1)
	}
	f.RepaintSelf()
}

func (f *segmentedField) moveFocus(delta int) {
	if f.focused < 0 {
		return
	}
	// Commit any buffered digits before moving.
	if f.buf[f.focused] != "" {
		v, _ := strconv.Atoi(f.buf[f.focused])
		f.val[f.focused] = v
		f.buf[f.focused] = ""
		f.composeAndPublish()
	}
	i := f.focused
	for {
		i += delta
		if i < 0 || i >= len(f.segments) {
			return
		}
		if f.segments[i].selectable() {
			f.focused = i
			f.RepaintSelf()
			return
		}
	}
}

func (f *segmentedField) cycle(delta int) {
	if f.focused < 0 {
		return
	}
	s := f.segments[f.focused]
	v := f.val[f.focused]
	switch s.kind {
	case segYear:
		if v < 0 {
			v = clock.Now().Year()
		}
		v += delta
	case segMonth, segMonthSh, segMonthNm:
		if v < 0 {
			v = 1
		}
		v = ((v - 1 + delta) + 12) % 12
		v++
	case segDay:
		if v < 0 {
			v = 1
		}
		v = ((v - 1 + delta) + 31) % 31
		v++
	case segHour12:
		if v < 0 {
			v = 12
		}
		v = ((v - 1 + delta) + 12) % 12
		v++
	case segHour24:
		if v < 0 {
			v = 0
		}
		v = ((v + delta) + 24) % 24
	case segMinute, segSecond:
		if v < 0 {
			v = 0
		}
		v = ((v + delta) + 60) % 60
	case segAMPM:
		if v < 0 {
			v = 0
		}
		v = (v + 1) % 2
	}
	f.val[f.focused] = v
	f.composeAndPublish()
	f.RepaintSelf()
}

// composeAndPublish assembles the current per-segment buffer into a
// time.Time, validates it, and publishes if changed.
func (f *segmentedField) composeAndPublish() {
	old := f.value
	t, err := f.compose()
	if !t.Equal(old) {
		f.value = t
		f.changed.Publish(t)
	}
	// The frame's error follows validation: a constraint violation shows the
	// Error ring, an incomplete value (ErrInvalid) does not.
	f.frame.SetError(err != ErrNone && err != ErrInvalid)
	if err != ErrNone {
		f.errored.Publish(err)
	}
	// A shown validation error clears as soon as the value is fixed (the
	// Material behaviour), whatever ValidateOn says.
	if f.validOwned {
		f.Validate()
	}
}

// compose reads f.val into a time.Time + validation error.
func (f *segmentedField) compose() (time.Time, TemporalError) {
	if !f.hasAllRequiredSegments() {
		return time.Time{}, ErrInvalid
	}
	y, mo, d := 0, time.January, 1
	h, m, sec := 0, 0, 0
	ampm := -1
	for i, s := range f.segments {
		v := f.val[i]
		if v < 0 {
			continue
		}
		switch s.kind {
		case segYear:
			y = v
			if s.width == 2 {
				y += 2000
			}
		case segMonth, segMonthSh, segMonthNm:
			mo = time.Month(v)
		case segDay:
			d = v
		case segHour12:
			h = v
		case segHour24:
			h = v
		case segMinute:
			m = v
		case segSecond:
			sec = v
		case segAMPM:
			ampm = v
		}
	}
	if ampm == 1 && h < 12 {
		h += 12
	}
	if ampm == 0 && h == 12 {
		h = 0
	}
	// Reject days that do not exist in their month/year (e.g. 31 Feb).
	// time.Date normalises such dates, so check the round-trip.
	if f.kind != kindTime {
		cand := time.Date(y, mo, d, 0, 0, 0, 0, f.loc)
		if cand.Year() != y || cand.Month() != mo || cand.Day() != d {
			return time.Time{}, ErrNoSuchDate
		}
	}
	var t time.Time
	switch f.kind {
	case kindTime:
		t = time.Date(timeOnlySentinelYear, 1, 1, h, m, sec, 0, time.UTC)
		return t, ValidateTime(t, f.constraints)
	case kindDateTime:
		t = time.Date(y, mo, d, h, m, sec, 0, f.loc)
		return t, ValidateDateTime(t, f.constraints)
	default:
		t = time.Date(y, mo, d, 0, 0, 0, 0, f.loc)
		return t, ValidateDate(t, f.constraints)
	}
}

func (f *segmentedField) hasAllRequiredSegments() bool {
	hasHour12 := false
	for _, s := range f.segments {
		if s.kind == segHour12 {
			hasHour12 = true
		}
	}
	for i, s := range f.segments {
		switch s.kind {
		case segYear, segMonth, segMonthSh, segMonthNm, segDay,
			segHour12, segHour24, segMinute, segSecond:
			if f.val[i] < 0 {
				return false
			}
		case segAMPM:
			if hasHour12 && f.val[i] < 0 {
				return false
			}
		}
	}
	return true
}
