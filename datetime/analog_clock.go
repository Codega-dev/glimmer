package datetime

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// ClockView selects which time component the analog face is editing
// at a moment in time. The composite TimePicker cycles through them
// after each commit (hours → minutes → seconds when WithSeconds).
type ClockView int

const (
	ClockHours ClockView = iota
	ClockMinutes
	ClockSeconds
)

// ClockVariant is an alias for ClockView, kept so the AnalogClock family
// has its own Variant vocabulary while sharing the single component scale
// (Hours / Minutes / Seconds). Same pattern as CheckboxSize =
// SelectableSize: an identical type, so Clock* names keep compiling wherever
// they are used today. Fronted by the Variant()/SetVariant() pair below over
// the live view — a Variant *field* would collide with the method and
// duplicate the TimePicker-cycled state.
type ClockVariant = ClockView

// AnalogClock renders a circular clock face whose hand drags to a
// chosen tick. Mirrors MUI's TimeClock — drag the hand, click a tick,
// or arrow-key step by MinutesStep / SecondsStep.
//
// Variants supported (mirrors https://mui.com/x/react-date-pickers/time-clock/):
//   - Views — any subset of {ClockHours, ClockMinutes, ClockSeconds};
//     default [ClockHours, ClockMinutes].
//   - AMPM — adds a small AM/PM toggle below the face.
//   - MinutesStep / SecondsStep — sub-minute / sub-second tick density
//     (default 1).
//   - Constraints — Min/Max plus ShouldDisableTime for non-contiguous
//     blocked windows.
//
// **invariant:** value is always normalised through [TimeOnly] when
// IsSet(value) is true. Arrow-key steps clamp through the Constraints
// validators so a step into a disabled tick is rejected silently
// (Focus stays where it was; the hand doesn't move).
type AnalogClock struct {
	*core.BaseWidget

	Views []ClockView
	view  ClockView

	AMPM        bool
	MinutesStep int
	SecondsStep int

	Constraints

	value time.Time

	// ampm is the Segmented AM/PM toggle below the face. It is a real
	// widget (a horizontal Small ButtonGroup), so it owns hover, focus
	// and the Button text style — the face painter never draws pills.
	ampm *inputs.ButtonGroup

	// Drag state.
	dragging bool

	// Hover index for the focused tick (so the state-layer overlay
	// reads which one will commit on release).
	hoverTick int

	changed core.Publisher[time.Time]
}

// NewAnalogClock builds an hour-and-minute clock at 1-minute / 1-second
// resolution. Defaults to 12-hour with AMPM toggle.
func NewAnalogClock(id string) *AnalogClock {
	c := &AnalogClock{
		BaseWidget:  core.NewBaseWidget(id),
		Views:       []ClockView{ClockHours, ClockMinutes},
		AMPM:        true,
		MinutesStep: 1,
		SecondsStep: 1,
		hoverTick:   -1,
	}
	c.SetSelf(c)
	loc := timefmt.ActiveLocale()
	c.ampm = inputs.NewSegmentedGroup(id+"-ampm", loc.AMText, loc.PMText)
	c.ampm.SetSize(theme.ButtonSizeSmall)
	c.ampm.SubscribeChanged(func(i int) {
		if i < 0 {
			return
		}
		c.toggleMeridiem(i == 1)
	})
	c.AddChild(c.ampm)
	c.ampm.Base().SetVisible(c.AMPM)
	c.syncAmpmSelection()
	c.Focusable = true
	c.OnMouseDown = c.handleMouseDown
	c.OnMouseUp = c.handleMouseUp
	c.OnMouseMove = c.handleMouseMove
	c.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered {
			c.hoverTick = -1
			c.RepaintSelf()
		}
	}
	c.OnKeyDown = c.handleKeyDown
	return c
}

// SetValue updates the picked time; date parts are stripped.
func (c *AnalogClock) SetValue(t time.Time) {
	if t.IsZero() {
		c.value = time.Time{}
	} else {
		c.value = TimeOnly(t)
	}
	c.syncAmpmSelection()
	c.RepaintSelf()
}

// Value returns the current selection.
func (c *AnalogClock) Value() time.Time { return c.value }

// SetView changes the active component (Hours / Minutes / Seconds).
func (c *AnalogClock) SetView(v ClockView) {
	if v == c.view {
		return
	}
	c.view = v
	c.RepaintSelf()
}

// View reports the current sub-view.
func (c *AnalogClock) View() ClockView { return c.view }

// Variant returns the edited component (Hours / Minutes / Seconds) under
// the framework's Variant name. Delegates to View — the single source of
// truth, which the composite TimePicker cycles after each commit.
func (c *AnalogClock) Variant() ClockVariant { return c.View() }

// SetVariant switches the edited component under the framework's Variant
// name. Delegates to SetView, so repaint follows exactly as it does for
// View callers.
func (c *AnalogClock) SetVariant(v ClockVariant) { c.SetView(v) }

// SubscribeChanged registers fn for value-change notifications.
func (c *AnalogClock) SubscribeChanged(fn func(time.Time)) func() {
	return c.changed.Subscribe(fn)
}

// SetDragging exposes the internal drag flag for shot factories and
// tests that want to render the dragging affordance without
// synthesising mouse events. The widget toggles this internally on
// MouseDown / MouseUp during normal interaction.
func (c *AnalogClock) SetDragging(v bool) { c.dragging = v; c.RepaintSelf() }

// Dragging reports whether the user is currently holding the hand.
func (c *AnalogClock) Dragging() bool { return c.dragging }

// ── Layout / measurement ───────────────────────────────────────────────

func (c *AnalogClock) Measure(cs render.Constraints) render.Size {
	tok := theme.Active().Tokens
	sz := tok.ClockFaceSize
	w, h := sz, sz
	if c.AMPM {
		c.syncAmpmLabels()
		c.ampm.Base().SetVisible(true)
		gsz := c.ampm.Measure(render.Constraints{})
		// Toggle row = gap + group height + bottom padding, all on the
		// Space grid (no literal px). The clock is at least as wide as the
		// group, so the toggle never needs squeezing at the clock's measure.
		h += tok.Space(1.5) + gsz.H + tok.Space(1.5)
		w = max(w, gsz.W)
	} else {
		c.ampm.Base().SetVisible(false)
	}
	return c.ClampToHints(render.Size{W: w, H: h}, cs)
}

func (c *AnalogClock) Layout(r render.Rect) {
	c.SetBounds(r)
	c.syncAmpmLabels()
	c.ampm.Base().SetVisible(c.AMPM)
	if !c.AMPM {
		core.CollapseHiddenBounds(c.BaseWidget.Children(), r)
		return
	}
	tok := theme.Active().Tokens
	// The group sits at its measured size, centred under the face. A grant
	// smaller than the clock's measure keeps it inside the clock: the width
	// is capped at the grant (the Segmented strip squeezes its segments to
	// fit) and the row is pulled up so its bottom stays within bounds.
	gsz := c.ampm.Measure(render.Constraints{MaxW: r.W})
	gw, gh := min(gsz.W, r.W), min(gsz.H, r.H)
	gx := r.X + (r.W-gw)/2
	gy := r.Y + tok.ClockFaceSize + tok.Space(1.5)
	if gy+gh > r.Y+r.H {
		gy = max(r.Y, r.Y+r.H-gh)
	}
	c.ampm.Layout(render.Rect{X: gx, Y: gy, W: gw, H: gh})
	core.CollapseHiddenBounds(c.BaseWidget.Children(), r)
}

// ── Drawing ────────────────────────────────────────────────────────────

func (c *AnalogClock) Draw(s canvas.Surface) {
	c.DrawCachedSelf(s, func(layer canvas.Surface) {
		t := theme.Active()
		tok := t.Tokens
		face := tok.ClockFaceSize
		cx := float64(face / 2)
		cy := float64(face / 2)
		r := float64(face/2) - 4
		// Face.
		faceCol := tok.SurfaceHighest
		if t.Clock.Face != nil && t.Clock.Face.BackgroundColor != nil {
			faceCol = *t.Clock.Face.BackgroundColor
		}
		render.DrawFilledCircle(layer, cx, cy, r, faceCol)
		// Hairline edge so the disc reads as a defined object on a same-tone
		// canvas instead of floating. Stays inside the 4px cached-layer inset.
		render.DrawCircleOutline(layer, cx, cy, r, 1, tok.OutlineVariant)

		// Tick numerals — laid out with the same tickR the hand uses
		// so the selected-tick disc lines up exactly with the number.
		labels, n := c.tickLabels()
		tickCol := tok.OnSurfaceVariant
		tickOverride := false
		if t.Clock.Tick != nil && t.Clock.Tick.TextColor != nil {
			tickCol = *t.Clock.Tick.TextColor
			tickOverride = true
		}
		tickR := r - 22
		// Per-tick paint loop. Skip the selected hour here so the disc
		// painted below can stamp the number in OnPrimary without
		// double-rendering.
		var selectedTickIdx int = -1
		if !c.value.IsZero() {
			selectedTickIdx = c.selectedTickIndex(n)
		}
		for i := 0; i < n; i++ {
			if i == selectedTickIdx {
				continue
			}
			angle := -math.Pi/2 + 2*math.Pi*float64(i)/float64(n)
			tx := cx + tickR*math.Cos(angle)
			ty := cy + tickR*math.Sin(angle)
			label := labels[i]
			lw := render.MeasureUITextWidth(label)
			col := tickCol
			if !tickOverride {
				// Cardinal hours (12/3/6/9, and 00/15/30/45 in minutes view) at
				// full contrast; the rest recede — lifts a flat uniform ring.
				col = tok.OnSurfaceVariant
				if i%3 == 0 {
					col = tok.OnSurface
				}
			}
			render.DrawUIText(layer, label, int(tx)-lw/2, int(ty)-render.UITextHeight/2+render.UITextBaseline, col)
		}

		// Hand.
		if !c.value.IsZero() {
			handAngle := c.handAngle()
			handCol := tok.Primary
			if t.Clock.Hand != nil && t.Clock.Hand.BackgroundColor != nil {
				handCol = *t.Clock.Hand.BackgroundColor
			}
			// Hand reaches the tick position so the selected-tick
			// disc covers the number exactly.
			hx := cx + tickR*math.Cos(handAngle)
			hy := cy + tickR*math.Sin(handAngle)
			// Dragging affordance: one translucent state-layer wash behind the
			// hand, hub and disc (Material 3 dragged opacity). It must stay
			// inside the dial: tickR + haloR < r.
			restDisc := float64(tok.Space(3))
			dragDisc := restDisc + float64(tok.Space(0.25))
			if c.dragging {
				haloR := dragDisc + float64(tok.Space(1))
				render.DrawFilledCircle(layer, hx, hy, haloR, inputs.WithOpacity(handCol, inputs.StateDraggedOpacity))
			}
			hw := float32(tok.ClockHandWidth)
			if hw <= 0 {
				hw = 2
			}
			// Stroke the hand from the hub edge to the tick — leaves a
			// little gap around the centre hub so the geometry doesn't
			// clash at the rotation centre.
			hubR := float64(tok.ClockHubRadius)
			if hubR <= 0 {
				hubR = 6
			}
			startX := cx + hubR*math.Cos(handAngle)
			startY := cy + hubR*math.Sin(handAngle)
			render.DrawAALine(layer, startX, startY, hx, hy, float64(hw), handCol)

			// Centre hub — visible Primary disc with a small OnPrimary
			// dot inside so the rotation centre reads as a pivot, not
			// a blob. The dot scales from the hub so the pivot stays
			// proportional to the (now heavier) hand.
			render.DrawFilledCircle(layer, cx, cy, hubR, handCol)
			render.DrawFilledCircle(layer, cx, cy, hubR/3, tok.OnPrimary)

			// Selected-tick disc — sized to comfortably contain a
			// 2-digit numeral; grows slightly while dragging.
			discR := restDisc
			if c.dragging {
				discR = dragDisc
			}
			render.DrawFilledCircle(layer, hx, hy, discR, handCol)

			// Selected-tick numeral, centred on the disc.
			label := labels[selectedTickIdx]
			lw := render.MeasureUITextWidth(label)
			render.DrawUIText(layer, label, int(hx)-lw/2, int(hy)-render.UITextHeight/2+render.UITextBaseline, tok.OnPrimary)
		}
	})
	if c.AMPM && c.ampm.Base().IsVisible() {
		c.ampm.Draw(s)
	}
}

// syncAmpmSelection re-syncs the Segmented toggle without publishing:
// the programmatic restore path (SetValue / steps / face clicks drive the
// value; the toggle follows silently).
func (c *AnalogClock) syncAmpmSelection() {
	if c.value.IsZero() {
		c.ampm.SetActive(-1)
		return
	}
	c.ampm.SetActive(btoi(c.value.Hour() >= 12))
}

// syncAmpmLabels re-labels the toggle members from the active locale.
// Member texts are set directly (no SetSource churn), so selection stays
// put and no publish fires.
func (c *AnalogClock) syncAmpmLabels() {
	loc := timefmt.ActiveLocale()
	if b := c.ampm.Button(0); b != nil && b.Text != loc.AMText {
		b.SetText(loc.AMText)
	}
	if b := c.ampm.Button(1); b != nil && b.Text != loc.PMText {
		b.SetText(loc.PMText)
	}
}

// selectedTickIndex returns the index of the tick at the current value
// in the current view, or -1 when the value lands between ticks.
func (c *AnalogClock) selectedTickIndex(n int) int {
	h, m, s := c.value.Clock()
	switch c.view {
	case ClockMinutes:
		if m%5 != 0 {
			return -1
		}
		return m / 5
	case ClockSeconds:
		if s%5 != 0 {
			return -1
		}
		return s / 5
	default:
		// hours
		hh := h % 12
		return hh
	}
}

// ── Tick math ──────────────────────────────────────────────────────────

// tickLabels returns the tick ring labels for the current view. The
// hours view is always 12-hour — the AM/PM toggle below the face
// disambiguates morning vs. evening. A 24-hour analog face was
// dropped after user feedback ("this is for selection, not display").
//
// The label sets are fixed, so they are built once; the returned slice is
// shared and must not be modified.
func (c *AnalogClock) tickLabels() ([]string, int) {
	switch c.view {
	case ClockMinutes, ClockSeconds:
		return clockMinuteLabels, len(clockMinuteLabels)
	default:
		return clockHourLabels, len(clockHourLabels)
	}
}

var (
	clockMinuteLabels = func() []string {
		l := make([]string, 12)
		for i := range l {
			l[i] = fmt.Sprintf("%02d", i*5)
		}
		return l
	}()
	clockHourLabels = func() []string {
		l := make([]string, 12)
		for i := range l {
			h := i
			if h == 0 {
				h = 12
			}
			l[i] = strconv.Itoa(h)
		}
		return l
	}()
)

func (c *AnalogClock) handAngle() float64 {
	h, m, s := c.value.Clock()
	switch c.view {
	case ClockMinutes:
		// 60 minute ticks → 6° each. -90° offset so 0 points up.
		return -math.Pi/2 + 2*math.Pi*float64(m)/60
	case ClockSeconds:
		return -math.Pi/2 + 2*math.Pi*float64(s)/60
	default:
		hh := h % 12
		return -math.Pi/2 + 2*math.Pi*float64(hh)/12
	}
}

// ── Input ──────────────────────────────────────────────────────────────

func (c *AnalogClock) handleMouseDown(ev *core.MouseEvent) {
	if ev.Button != core.MouseButtonLeft {
		return
	}
	// The AM/PM toggle is a child widget and receives its own clicks via
	// hit-testing — but the press still bubbles here (a Button never marks
	// it handled), so ignore presses inside the toggle's bounds. Without
	// this a PM click would also commit a face tick underneath it.
	if c.AMPM && c.ampm.Base().IsVisible() && c.ampm.Bounds().ContainsPoint(ev.Pos) {
		return
	}
	c.dragging = true
	c.applyClickAt(ev.Pos)
	ev.Handled = true
}

// toggleMeridiem flips the value's hour between morning and evening
// (12-hour offset). When the value is unset, seeds it with noon (PM)
// or midnight (AM) so the user always has a starting point.
func (c *AnalogClock) toggleMeridiem(pm bool) {
	if c.value.IsZero() {
		h := 0
		if pm {
			h = 12
		}
		c.value = TimeOnly(time.Date(timeOnlySentinelYear, 1, 1, h, 0, 0, 0, time.UTC))
	} else {
		h, m, s := c.value.Clock()
		if pm && h < 12 {
			h += 12
		}
		if !pm && h >= 12 {
			h -= 12
		}
		c.value = time.Date(timeOnlySentinelYear, 1, 1, h, m, s, 0, time.UTC)
	}
	c.syncAmpmSelection()
	c.changed.Publish(c.value)
	c.RepaintSelf()
}

func (c *AnalogClock) handleMouseUp(ev *core.MouseEvent) {
	if c.dragging {
		c.dragging = false
		c.RepaintSelf()
		ev.Handled = true
	}
}

func (c *AnalogClock) handleMouseMove(ev *core.MouseMoveEvent) {
	if !c.dragging {
		return
	}
	c.applyClickAt(ev.Pos)
}

func (c *AnalogClock) handleKeyDown(ev *core.KeyEvent) {
	step := 1
	switch c.view {
	case ClockMinutes:
		step = c.MinutesStep
	case ClockSeconds:
		step = c.SecondsStep
	}
	if step < 1 {
		step = 1
	}
	switch ev.Key {
	case core.KeyArrowLeft, core.KeyArrowDown:
		c.tryStep(-step)
		ev.Handled = true
	case core.KeyArrowRight, core.KeyArrowUp:
		c.tryStep(step)
		ev.Handled = true
	}
}

func (c *AnalogClock) tryStep(delta int) {
	if c.value.IsZero() {
		c.value = TimeOnly(time.Date(timeOnlySentinelYear, 1, 1, 12, 0, 0, 0, time.UTC))
	}
	h, m, s := c.value.Clock()
	switch c.view {
	case ClockMinutes:
		m = (m + delta + 60) % 60
	case ClockSeconds:
		s = (s + delta + 60) % 60
	default:
		maxH := 24
		if c.AMPM {
			maxH = 12
		}
		h = (h + delta + maxH) % maxH
	}
	candidate := time.Date(timeOnlySentinelYear, 1, 1, h, m, s, 0, time.UTC)
	if ValidateTime(candidate, c.Constraints) != ErrNone {
		return
	}
	c.value = candidate
	c.syncAmpmSelection()
	c.changed.Publish(c.value)
	c.RepaintSelf()
}

// applyClickAt converts a screen-space point into a tick index and
// commits the value if not disabled.
func (c *AnalogClock) applyClickAt(p render.Point) {
	bounds := c.Bounds()
	t := theme.Active().Tokens
	face := t.ClockFaceSize
	cx := bounds.X + face/2
	cy := bounds.Y + face/2
	dx := float64(p.X - cx)
	dy := float64(p.Y - cy)
	// atan2 gives -π..π; convert so 12 o'clock is 0.
	angle := math.Atan2(dy, dx) + math.Pi/2
	if angle < 0 {
		angle += 2 * math.Pi
	}
	_, _, secs := c.value.Clock()
	h, m, _ := c.value.Clock()
	switch c.view {
	case ClockMinutes:
		step := c.MinutesStep
		if step < 1 {
			step = 1
		}
		newM := int(math.Round(angle/(2*math.Pi)*60)) % 60
		newM = (newM / step) * step
		candidate := time.Date(timeOnlySentinelYear, 1, 1, h, newM, secs, 0, time.UTC)
		if ValidateTime(candidate, c.Constraints) == ErrNone {
			c.value = candidate
			c.syncAmpmSelection()
			c.changed.Publish(c.value)
			c.RepaintSelf()
		}
	case ClockSeconds:
		step := c.SecondsStep
		if step < 1 {
			step = 1
		}
		newS := int(math.Round(angle/(2*math.Pi)*60)) % 60
		newS = (newS / step) * step
		candidate := time.Date(timeOnlySentinelYear, 1, 1, h, m, newS, 0, time.UTC)
		if ValidateTime(candidate, c.Constraints) == ErrNone {
			c.value = candidate
			c.syncAmpmSelection()
			c.changed.Publish(c.value)
			c.RepaintSelf()
		}
	default:
		if c.AMPM {
			newH := int(math.Round(angle/(2*math.Pi)*12)) % 12
			// preserve AM/PM (existing wrap)
			if h >= 12 {
				newH += 12
			}
			candidate := time.Date(timeOnlySentinelYear, 1, 1, newH, m, secs, 0, time.UTC)
			if ValidateTime(candidate, c.Constraints) == ErrNone {
				c.value = candidate
				c.syncAmpmSelection()
				c.changed.Publish(c.value)
				c.RepaintSelf()
			}
		} else {
			newH := int(math.Round(angle/(2*math.Pi)*24)) % 24
			candidate := time.Date(timeOnlySentinelYear, 1, 1, newH, m, secs, 0, time.UTC)
			if ValidateTime(candidate, c.Constraints) == ErrNone {
				c.value = candidate
				c.syncAmpmSelection()
				c.changed.Publish(c.value)
				c.RepaintSelf()
			}
		}
	}
}
