package inputs

import (
	"fmt"
	"math"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// RecordButton is a press-and-hold voice-command affordance: a circular mic
// icon button (FAB-small footprint, Icon-variant chrome, Round shape role)
// that publishes the recording gesture as signals. glimmer has no microphone
// access — audio capture is the consumer's concern; this widget is pure UI:
// pressed-state visuals, hold timing, and pub/sub events.
//
// Gesture: pressing fires RecordStart and enters the recording state (mic
// tinted with the Error token, a pulsing Error state layer, and an elapsed
// mm:ss label that ticks each second). Releasing fires RecordStop with the
// held duration — including a release after dragging off the button, because
// losing captured audio is worse than an accidental capture. A hold shorter
// than Tokens.MotionDurationMedium (~250ms — reused rather than adding a
// bespoke min-hold token) fires RecordCancel instead: it was an accidental
// tap, not a recording.
//
// There is deliberately no disabled state: per the no-dead-controls rule,
// a consumer hides the widget when voice capture isn't available instead of
// rendering an affordance that can't function.
//
// Variants: none — a single circular icon-button look.
//
// **invariant:** exactly one of RecordStop or RecordCancel is published per
// RecordStart, on the release that ends that hold (RecordCancel iff the hold
// was shorter than Tokens.MotionDurationMedium); Recording() is true exactly
// between RecordStart and that terminating publish.
// **invariant:** Draw and Measure are pure — the pulse phase and the elapsed
// label advance only in Update.
type RecordButton struct {
	*Button

	recording bool
	startedAt time.Time
	// now is the clock used for hold timing; tests substitute a fake.
	now func() time.Time
	// pulseFrame drives the recording state-layer pulse; advanced by Update
	// so Draw stays pure.
	pulseFrame int

	recordStart  core.Publisher[struct{}]
	recordStop   core.Publisher[time.Duration]
	recordCancel core.Publisher[struct{}]
}

// NewRecordButton creates a circular press-and-hold mic button. The widget is
// always operable; consumers that can't record hide it rather than disable it.
func NewRecordButton(id string) *RecordButton {
	r := &RecordButton{Button: NewButton(id, ""), now: time.Now}
	r.Button.hugWidth = false
	r.SetVariant(theme.ButtonIcon)
	r.SetStartIcon("mic")
	// Round, not the icon variant's ShapeInherit: this is a circular
	// affordance like the FAB, regardless of the theme's global shape.
	// Must run after SetVariant, which resets the shape.
	r.SetShape(render.Pill)
	// FAB-small footprint: floor both axes to ButtonH (40dp) so the circle
	// reads as a standalone action, not a dense toolbar glyph.
	d := theme.Active().Tokens.Space(buttonMinHeightUnits)
	r.SetMinSize(d, d)

	bw := r.Base()
	prevDown, prevUp := bw.OnMouseDown, bw.OnMouseUp
	bw.OnMouseDown = func(ev *core.MouseEvent) {
		if prevDown != nil {
			prevDown(ev)
		}
		if ev.Button != core.MouseButtonLeft {
			return
		}
		r.beginHold()
	}
	// The dispatcher routes OnMouseUp to the mouse-down target even when the
	// cursor has left the widget, so a drag-off release still lands here and
	// ends (never abandons) the recording.
	bw.OnMouseUp = func(ev *core.MouseEvent) {
		if prevUp != nil {
			prevUp(ev)
		}
		if ev.Button != core.MouseButtonLeft {
			return
		}
		r.endHold()
	}
	// A click or Enter/Space tap has no meaning for a hold gesture; clear the
	// handlers NewButton installed so they can't fire a zero-length "click".
	bw.OnClick = nil
	bw.OnKeyDown = nil
	return r
}

// SubscribeRecordStart registers fn to be called when a hold begins.
// Returns a handle that unsubscribes fn when called.
func (r *RecordButton) SubscribeRecordStart(fn func()) func() {
	return r.recordStart.Subscribe(func(struct{}) { fn() })
}

// SubscribeRecordStop registers fn to be called when a hold at least
// Tokens.MotionDurationMedium long ends; held is the full hold duration.
// Returns a handle that unsubscribes fn when called.
func (r *RecordButton) SubscribeRecordStop(fn func(held time.Duration)) func() {
	return r.recordStop.Subscribe(fn)
}

// SubscribeRecordCancel registers fn to be called when a hold ends before
// the minimum duration (an accidental tap). Returns a handle that
// unsubscribes fn when called.
func (r *RecordButton) SubscribeRecordCancel(fn func()) func() {
	return r.recordCancel.Subscribe(func(struct{}) { fn() })
}

// Recording reports whether a hold gesture is currently in progress.
func (r *RecordButton) Recording() bool { return r.recording }

func (r *RecordButton) beginHold() {
	if r.recording || !r.Enabled {
		return
	}
	r.recording = true
	r.startedAt = r.now()
	r.pulseFrame = 0
	r.applyRecordingStyle()
	r.recordStart.Publish(struct{}{})
}

func (r *RecordButton) endHold() {
	if !r.recording {
		return
	}
	held := r.now().Sub(r.startedAt)
	r.recording = false
	r.clearRecordingStyle()
	if held < r.minHold() {
		r.recordCancel.Publish(struct{}{})
		return
	}
	r.recordStop.Publish(held)
}

// minHold is the shortest press that counts as an intentional recording;
// anything shorter cancels. Reuses the MotionDurationMedium token (frames at
// 60fps, ~250ms) instead of introducing a bespoke min-hold token.
func (r *RecordButton) minHold() time.Duration {
	frames := theme.Active().Tokens.MotionDurationMedium
	if frames <= 0 {
		frames = 15 // themes/build.go default: 250ms at 60fps
	}
	return time.Duration(frames) * time.Second / 60
}

// applyRecordingStyle tints the mic glyph and elapsed label with the Error
// token while recording. ResolveStyle merges the override with the variant
// table, so only TextColor changes — fill, padding, and state layers keep
// the Icon-variant chrome.
func (r *RecordButton) applyRecordingStyle() {
	errCol := theme.Active().Tokens.Error
	tint := &render.Style{TextColor: &errCol}
	r.NormalStyle, r.HoverStyle, r.PressStyle = tint, tint, tint
	r.rebuildResolvedStyles()
	r.Label.Text = formatHold(0)
	r.applyVisualState()
	r.Repaint()
}

func (r *RecordButton) clearRecordingStyle() {
	r.NormalStyle, r.HoverStyle, r.PressStyle = nil, nil, nil
	r.rebuildResolvedStyles()
	r.Label.Text = ""
	r.applyVisualState()
	r.Repaint()
}

// formatHold renders a held duration as mm:ss for the in-button elapsed label.
func formatHold(d time.Duration) string {
	s := int(d / time.Second)
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

// Update advances the recording pulse phase and the elapsed mm:ss label.
func (r *RecordButton) Update() {
	r.Button.Update()
	if !r.recording {
		return
	}
	r.pulseFrame++
	if label := formatHold(r.now().Sub(r.startedAt)); label != r.Label.Text {
		r.Label.Text = label
	}
	r.Repaint()
}

// Draw paints the underlying icon button, then — while recording — an
// Error-tinted state layer whose opacity breathes between the hover and
// pressed state-layer opacities with a MotionDurationLong period, so the
// active recording reads at a glance without repainting the button chrome.
func (r *RecordButton) Draw(s canvas.Surface) {
	r.Button.Draw(s)
	if !r.recording {
		return
	}
	b := r.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	tk := theme.Active().Tokens
	period := tk.MotionDurationLong
	if period <= 0 {
		period = 30 // themes/build.go default: 500ms at 60fps
	}
	phase := 2 * math.Pi * float64(r.pulseFrame%period) / float64(period)
	lo, hi := render.StateHoverOpacity, render.StatePressedOpacity
	opacity := lo + (hi-lo)*(0.5-0.5*math.Cos(phase))
	radius := theme.ShapeRadius(r.Shape(), b.W, b.H)
	render.DrawRoundedFilled(s, b, radius, render.WithOpacity(tk.Error, opacity))
}
