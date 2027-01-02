package inputs

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/undo"
)

// SliderOrientation is horizontal (default) or vertical.
type SliderOrientation int

const (
	SliderHorizontal SliderOrientation = iota
	SliderVertical
)

// SliderTrackVariant mirrors MUI Slider's `track` prop:
//   - TrackNormal:   the active range (Min..Value, or Value..Value2 for range)
//     is filled with the active color (default).
//   - TrackInverted: the inactive range is filled instead — useful for
//     "darker = more" semantics like brightness sliders.
//   - TrackFalse:    no track fill at all, only the marks and handle render.
type SliderTrackVariant int

const (
	SliderTrackNormal SliderTrackVariant = iota
	SliderTrackInverted
	SliderTrackFalse
)

// SliderValueLabelDisplay mirrors MUI's `valueLabelDisplay` prop: the
// floating bubble showing the current value above the active handle.
type SliderValueLabelDisplay int

const (
	SliderValueLabelOff  SliderValueLabelDisplay = iota // never show
	SliderValueLabelAuto                                // show on hover / focus / drag
	SliderValueLabelOn                                  // always show
)

// SliderMark places a tick mark at Value with an optional label rendered
// below the track. Mirrors MUI's `marks` array. A nil/empty Marks slice
// disables tick rendering.
type SliderMark struct {
	Value float64
	Label string
}

// Slider is a draggable value selector matching MUI's Slider component.
//
// NewSlider builds a slider. At read access (core.AccessRead, own or
// inherited) the filled track and value label show at full strength but the
// thumb is not drawn, and drags, clicks, keys and hover change nothing and
// fire no change event; a disabled slider that is also read looks disabled.
//
// Variants supported (mirrors https://mui.com/material-ui/react-slider/):
//   - Continuous (default) and discrete (Step > 0).
//   - Single (Range=false) and dual-handle range (Range=true) selection.
//   - Marks (manual via Marks, or auto-generated via MarksAuto + Step).
//   - Value label bubble (off / on / auto via ValueLabelDisplay).
//
// **invariant:** when Range is true, value ≤ value2. SetValue / SetValue2
// enforce this on every external write; internal drag / arrow / wheel
// paths apply clampAll after every mutation. Direct external write of
// the fields is impossible (both are unexported), so the invariant
// holds without the historic "swap on read" workaround.
type Slider struct {
	*core.BaseWidget
	Min, Max float64
	value    float64
	value2   float64 // upper bound when Range == true
	Range    bool
	Step     float64 // 0 = continuous; positive snaps Value to multiples of Step
	// TrackColor / HandleColor overlay the derived groove and thumb tones;
	// zero follows the theme.
	TrackColor  theme.ColorValue
	HandleColor theme.ColorValue

	// trackStyle memoises the derived track style. ResolveStyle keys its cache
	// on the pointer it is handed, so a freshly built Style every frame would
	// re-resolve every frame.
	trackStyle    *render.Style
	trackStyleKey color.RGBA
	// HandleUnits / TrackUnits are the handle diameter and track thickness in
	// SpacingBase grid units. The pixel sizes are theme.Space(*Units), resolved
	// at draw time so they track the theme's SpacingBase. Variants set these via
	// FieldOverrides; the property panel exposes them for per-instance override.
	HandleUnits float64
	TrackUnits  float64
	Orientation SliderOrientation
	// Track selects how the track is painted (normal/inverted/false). MUI's
	// `track` prop. Defaults to SliderTrackNormal.
	Track SliderTrackVariant

	// Marks renders tick marks on the track at the listed values; non-empty
	// Label strings render below the track in the slider's caption font.
	Marks []SliderMark
	// MarksAuto, when true and Step > 0, generates an unlabeled mark at every
	// Step between Min and Max. Marks (explicit) takes precedence.
	MarksAuto bool

	// ValueLabelDisplay controls the floating value bubble above the handle.
	ValueLabelDisplay SliderValueLabelDisplay
	// ValueLabelFormat formats the value shown in the bubble. Defaults to
	// printf("%v").
	ValueLabelFormat func(float64) string

	Enabled bool

	dragging     bool
	activeHandle int // 0 or 1 (only meaningful when Range)
	hovered      bool
	focused      bool
	changed      core.Publisher[float64]

	// localHistory tracks per-drag and per-arrow-key value changes.
	// One drag (mouse-down through mouse-up) is one undo entry; each
	// arrow-key press is its own entry.
	localHistory *undo.History
	// dragStart{Value,Value2} snapshot the value(s) when the drag
	// began; used to construct the inverse on mouse-up.
	dragStartValue  float64
	dragStartValue2 float64
}

// SubscribeChanged registers fn to be called whenever the slider value
// changes. For range sliders the fired value is the handle that just moved.
// Returns a handle that unsubscribes fn when called.
func (s *Slider) SubscribeChanged(fn func(float64)) func() {
	return s.changed.Subscribe(fn)
}

// Value returns the slider's current primary value. For Range sliders
// this is the lower handle.
func (s *Slider) Value() float64 { return s.value }

// Value2 returns the upper handle of a Range slider. Meaningless when
// Range is false.
func (s *Slider) Value2() float64 { return s.value2 }

// isRead reports whether effective access is AccessRead: the filled track
// and value label show at full strength, but no thumb paints and drags,
// clicks, keys and hover change nothing.
func (s *Slider) isRead() bool { return core.EffectiveAccess(s) == core.AccessRead }

// SetEnabled toggles the enabled state and repaints. A disabled slider
// draws at disabled tones and ignores drags, clicks and keys.
func (s *Slider) SetEnabled(enabled bool) {
	if s.Enabled == enabled {
		return
	}
	s.Enabled = enabled
	s.RepaintSelf()
}

// SetValue updates the primary handle. Clamps into [Min, Max], snaps to
// Step, enforces value ≤ value2 when Range, fires Changed only on a
// transition, and repaints when the value moves.
func (s *Slider) SetValue(v float64) {
	prev := s.value
	s.value = v
	s.clampAll()
	if s.value != prev {
		s.changed.Publish(s.value)
		s.Repaint()
	}
}

// SetValue2 updates the upper handle of a Range slider. Same clamp /
// snap / publish / repaint rules as SetValue.
func (s *Slider) SetValue2(v float64) {
	prev := s.value2
	s.value2 = v
	s.clampAll()
	if s.value2 != prev {
		s.changed.Publish(s.value2)
		s.Repaint()
	}
}

func NewSlider(id string) *Slider {
	s := &Slider{
		BaseWidget:  core.NewBaseWidget(id),
		Min:         0,
		Max:         1,
		value:       0,
		value2:      1,
		HandleUnits: 5, // 20dp Material 3 handle at the default 4dp grid
		TrackUnits:  1, // 4dp Material 3 track
		Orientation: SliderHorizontal,
		Enabled:     true,
	}
	s.localHistory = undo.New(s)
	s.Focusable = true
	s.SetShape(render.Pill)
	s.SetStretch(1, 0)
	s.OnMouseDown = func(ev *core.MouseEvent) {
		if !s.Enabled || s.isRead() || ev.Button != core.MouseButtonLeft {
			return
		}
		// Snapshot the pre-drag value(s) so the entire drag becomes
		// one undo step (start → end). Intermediate Mouse-Move
		// updates do NOT push.
		s.dragStartValue = s.value
		s.dragStartValue2 = s.value2
		s.dragging = true
		if s.Range {
			s.activeHandle = s.nearestHandle(ev.Pos)
		}
		dispatch.CaptureMouse(s)
		s.setValueFromPoint(ev.Pos)
	}
	s.OnMouseUp = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft || !s.dragging {
			return
		}
		s.dragging = false
		if dispatch.ActiveDispatcher() != nil && dispatch.ActiveDispatcher().Captured() == core.Widget(s) {
			dispatch.ReleaseMouse()
		}
		// Push one undo entry covering the entire drag — restoring
		// the pre-drag value(s) on Undo. If the drag landed back at
		// the start (no net change), skip.
		if s.value != s.dragStartValue || s.value2 != s.dragStartValue2 {
			s.localHistory.Push(&opSetSliderValue{
				target: s,
				value:  s.dragStartValue,
				value2: s.dragStartValue2,
			})
		}
	}
	s.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if s.isRead() || !s.dragging {
			return
		}
		if !ev.Buttons.IsPressed(core.MouseButtonLeft) {
			s.dragging = false
			return
		}
		s.setValueFromPoint(ev.Pos)
	}
	s.OnHover = func(ev *core.HoverEvent) {
		if s.isRead() {
			// Default cursor at read: no thumb to drag.
			core.SetCursorShape(core.CursorShapeDefault)
			if s.hovered {
				s.hovered = false
				s.Repaint()
			}
			return
		}
		s.hovered = ev.Entered
		s.Repaint()
	}
	s.OnFocus = func(ev *core.FocusEvent) {
		s.focused = ev.Gained
		s.Repaint()
	}
	s.OnKeyDown = func(ev *core.KeyEvent) {
		if !s.Enabled || s.isRead() {
			return
		}
		ctrl := ev.Modifiers.Primary()
		shift := ev.Modifiers.Has(core.ModShift)
		// Local undo / redo before any value-mutating key: bubble
		// when the local stack is empty so the page-level command
		// fires.
		if ctrl && ev.Key == core.KeyZ && !shift {
			if s.localHistory.CanUndo() {
				s.localHistory.Undo()
				ev.Handled = true
			}
			return
		}
		if (ctrl && ev.Key == core.KeyZ && shift) || (ctrl && ev.Key == core.KeyY) {
			if s.localHistory.CanRedo() {
				s.localHistory.Redo()
				ev.Handled = true
			}
			return
		}
		span := s.Max - s.Min
		if span <= 0 {
			return
		}
		step := s.Step
		if step <= 0 {
			step = span / 100
		}
		// Range mode: arrow keys move the active handle. Tab/shift-tab in a
		// real focus model would switch handles; use Home/End to jump and a
		// modifier-free PageUp/PageDown to swap handles for keyboard parity.
		target := &s.value
		if s.Range && s.activeHandle == 1 {
			target = &s.value2
		}
		// Snapshot pre-key state for the undo entry.
		prevValue, prevValue2 := s.value, s.value2
		switch ev.Key {
		case core.KeyArrowLeft, core.KeyArrowDown:
			*target -= step
		case core.KeyArrowRight, core.KeyArrowUp:
			*target += step
		case core.KeyHome:
			*target = s.Min
		case core.KeyEnd:
			*target = s.Max
		default:
			return
		}
		s.clampAll()
		s.Repaint()
		s.changed.Publish(*target)
		// Each arrow-key press is its own undo entry (no coalescing
		// — there's no continuous drag boundary to use).
		if s.value != prevValue || s.value2 != prevValue2 {
			s.localHistory.Push(&opSetSliderValue{
				target: s,
				value:  prevValue,
				value2: prevValue2,
			})
		}
	}
	return s
}

// sliderHorizTrackLength() / sliderVertTrackLength are the intrinsic lengths
// along the slider's main axis when no parent stretches it. Vertical sliders
// default shorter by convention. Sliders are inherently stretchy
// (SetStretch(1,0) at construction) — these are just the fallback.
const (
	sliderHorizTrackLengthMult = 50
	sliderVertTrackLength      = 100
)

// handlePx / trackPx resolve the handle diameter and track thickness to pixels
// from their grid-unit multiples against the active theme's SpacingBase.
func (s *Slider) handlePx() int { return theme.Active().Tokens.Space(s.HandleUnits) }
func (s *Slider) trackPx() int  { return theme.Active().Tokens.Space(s.TrackUnits) }

// valueBubbleGap is the gap reserved between the value-label bubble and the
// track. Single source for the Measure and Draw passes so the two cannot
// drift.
func (s *Slider) valueBubbleGap() int {
	return theme.Active().Tokens.Space(theme.GapUnitTight)
}

func (s *Slider) Measure(c render.Constraints) render.Size {
	w, h := sliderHorizTrackLength(), s.handlePx()
	if s.Orientation == SliderVertical {
		w, h = s.handlePx(), sliderVertTrackLength
	}
	// Marks with labels need extra room below the track.
	if s.Orientation == SliderHorizontal && s.hasLabeledMarks() {
		h += render.BasicTextHeight + 4
	}
	// Value-label bubble shown "On" needs persistent room above.
	if s.Orientation == SliderHorizontal && s.ValueLabelDisplay == SliderValueLabelOn {
		h += render.BasicTextHeight + s.valueBubbleGap()
	}
	// Intrinsic min: the cross-axis can't go below the handle, and the track
	// keeps a small usable length so a stretchy slider in a tight row stays
	// draggable rather than collapsing.
	if s.Orientation == SliderVertical {
		s.Hints.Min = render.Size{W: s.handlePx(), H: 2 * s.handlePx()}
	} else {
		s.Hints.Min = render.Size{W: 2 * s.handlePx(), H: s.handlePx()}
	}
	return s.ClampToHints(render.Size{W: w, H: h}, c)
}

func (s *Slider) hasLabeledMarks() bool {
	for _, m := range s.Marks {
		if m.Label != "" {
			return true
		}
	}
	return false
}

// effectiveMarks returns Marks if non-empty, otherwise auto-generated marks
// at every Step between Min and Max when MarksAuto is set. Returns nil when
// no marks should render.
func (s *Slider) effectiveMarks() []SliderMark {
	if len(s.Marks) > 0 {
		return s.Marks
	}
	if !s.MarksAuto || s.Step <= 0 || s.Max <= s.Min {
		return nil
	}
	out := make([]SliderMark, 0, int((s.Max-s.Min)/s.Step)+1)
	for v := s.Min; v <= s.Max+1e-9; v += s.Step {
		out = append(out, SliderMark{Value: v})
	}
	return out
}

// snap rounds v to the nearest multiple of Step within [Min, Max].
func (s *Slider) snap(v float64) float64 {
	if s.Step <= 0 {
		return v
	}
	n := math.Round((v - s.Min) / s.Step)
	out := s.Min + n*s.Step
	if out < s.Min {
		out = s.Min
	}
	if out > s.Max {
		out = s.Max
	}
	return out
}

func (s *Slider) clampOne(v float64) float64 {
	if v < s.Min {
		v = s.Min
	}
	if v > s.Max {
		v = s.Max
	}
	return v
}

// clampAll snaps and clamps both handles, enforcing the Range invariant
// (Value ≤ Value2) by sliding the inactive handle when the active one
// crosses it. Mirrors MUI's `disableSwap` default behaviour.
func (s *Slider) clampAll() {
	s.value = s.snap(s.clampOne(s.value))
	if !s.Range {
		return
	}
	s.value2 = s.snap(s.clampOne(s.value2))
	if s.value > s.value2 {
		if s.activeHandle == 1 {
			s.value = s.value2
		} else {
			s.value2 = s.value
		}
	}
}

func (s *Slider) clampedValue() float64  { return s.clampOne(s.value) }
func (s *Slider) clampedValue2() float64 { return s.clampOne(s.value2) }

// nearestHandle picks which range handle is closer to point p (only
// meaningful when Range is true). Used on MouseDown to decide which thumb
// to grab.
func (s *Slider) nearestHandle(p render.Point) int {
	if !s.Range {
		return 0
	}
	a := s.handleCenter(s.clampedValue())
	b := s.handleCenter(s.clampedValue2())
	var pa, pb int
	if s.Orientation == SliderVertical {
		pa, pb = render.AbsInt(p.Y-a), render.AbsInt(p.Y-b)
	} else {
		pa, pb = render.AbsInt(p.X-a), render.AbsInt(p.X-b)
	}
	if pb < pa {
		return 1
	}
	return 0
}

// handleCenter returns the on-axis pixel coordinate of the handle for the
// given value (X for horizontal, Y for vertical) in the slider's local
// coordinate space.
func (s *Slider) handleCenter(v float64) int {
	denom := s.Max - s.Min
	if denom == 0 {
		return 0
	}
	progress := (s.clampOne(v) - s.Min) / denom
	if s.Orientation == SliderVertical {
		trackY := s.handlePx() / 2
		trackH := s.Bounds().H - s.handlePx()
		return trackY + int(float64(trackH)*progress)
	}
	trackX := s.handlePx() / 2
	trackW := s.Bounds().W - s.handlePx()
	return trackX + int(float64(trackW)*progress)
}

func (s *Slider) setValueFromPoint(p render.Point) {
	if s.Max == s.Min {
		return
	}
	target := &s.value
	if s.Range && s.activeHandle == 1 {
		target = &s.value2
	}
	prev := *target
	if s.Orientation == SliderVertical {
		denom := float64(s.Bounds().H - s.handlePx())
		if denom <= 0 {
			return
		}
		t := float64(p.Y-s.Bounds().Y-s.handlePx()/2) / denom
		*target = s.Min + t*(s.Max-s.Min)
	} else {
		denom := float64(s.Bounds().W - s.handlePx())
		if denom <= 0 {
			return
		}
		t := float64(p.X-s.Bounds().X-s.handlePx()/2) / denom
		*target = s.Min + t*(s.Max-s.Min)
	}
	s.clampAll()
	if *target != prev {
		s.Repaint()
		s.changed.Publish(*target)
	}
}

// formatValue renders v using ValueLabelFormat, or printf %v as a fallback.
func (s *Slider) formatValue(v float64) string {
	if s.ValueLabelFormat != nil {
		return s.ValueLabelFormat(v)
	}
	if math.Abs(v-math.Round(v)) < 1e-9 {
		return fmt.Sprintf("%d", int(math.Round(v)))
	}
	return fmt.Sprintf("%g", v)
}

// shouldShowValueLabel decides whether the value-label bubble should render
// for the current state. Auto shows on hover/drag and on a focus
// that is to be shown; On always shows.
func (s *Slider) shouldShowValueLabel() bool {
	switch s.ValueLabelDisplay {
	case SliderValueLabelOn:
		return true
	case SliderValueLabelAuto:
		return s.hovered || s.dragging || s.focused && dispatch.FocusVisible()
	}
	return false
}

// sliderTrackFill and sliderHandleFill are the resting tones of the groove and
// the thumb. They reproduce what themes/build.go put in the old SliderStyles
// table, read live so a theme edit cascades.
func sliderTrackFill(t theme.Tokens) color.RGBA  { return t.SurfaceHighest }
func sliderHandleFill(t theme.Tokens) color.RGBA { return t.Primary }

// trackStyleFor returns the derived track style, rebuilt only when the resolved
// colour changes so ResolveStyle's pointer-keyed cache keeps holding.
func (s *Slider) trackStyleFor(t theme.Tokens) *render.Style {
	col := s.TrackColor.Or(sliderTrackFill(t))
	if s.trackStyle == nil || s.trackStyleKey != col {
		c := col
		s.trackStyle = &render.Style{BackgroundColor: &c}
		s.trackStyleKey = col
	}
	return s.trackStyle
}

// effTrackColor / effHandleColor report what the property panel should show: the
// override when set, else the derived default recovered to its theme token.
func (s *Slider) effTrackColor() theme.ColorValue {
	if !s.TrackColor.IsZero() {
		return s.TrackColor
	}
	return theme.ColorValueForColor(sliderTrackFill(theme.Active().Tokens))
}

func (s *Slider) effHandleColor() theme.ColorValue {
	if !s.HandleColor.IsZero() {
		return s.HandleColor
	}
	return theme.ColorValueForColor(sliderHandleFill(theme.Active().Tokens))
}

func (s *Slider) Draw(surf canvas.Surface) {
	t := theme.Active()
	track := s.ResolveStyle(s.trackStyleFor(t.Tokens))

	activeTrackCol := t.Tokens.Primary
	handleCol := s.HandleColor.Or(sliderHandleFill(t.Tokens))
	inactiveTrackCol := sliderTrackFill(t.Tokens)
	if trackBg := track.BackgroundColor; trackBg != nil {
		inactiveTrackCol = *trackBg
	}

	if !s.Enabled {
		activeTrackCol = render.WithOpacity(activeTrackCol, render.DisabledContentOpacity)
		inactiveTrackCol = render.WithOpacity(inactiveTrackCol, render.DisabledContentOpacity)
		handleCol = render.WithOpacity(handleCol, render.DisabledContentOpacity)
	}

	s.DrawCachedSelf(surf, func(layer canvas.Surface) {
		denom := s.Max - s.Min
		if denom == 0 {
			return
		}
		if s.Orientation == SliderVertical {
			s.drawVertical(layer, activeTrackCol, inactiveTrackCol, handleCol, denom)
			return
		}

		trackX, trackY, trackW := s.horizontalTrack()
		if trackW <= 0 {
			return
		}
		// Track painting per MUI variant:
		//   Normal   – inactive base + active range fill.
		//   Inverted – active base   + inactive (complement) fill.
		//   False    – neither rect; only marks and handle render.
		if s.Track != SliderTrackFalse {
			baseCol := inactiveTrackCol
			fillCol := activeTrackCol
			if s.Track == SliderTrackInverted {
				baseCol, fillCol = activeTrackCol, inactiveTrackCol
			}
			layer.FillRect(image.Rect(trackX, trackY, trackX+trackW, trackY+s.trackPx()), baseCol)

			startProgress := (s.clampedValue() - s.Min) / denom
			endProgress := startProgress
			if s.Range {
				endProgress = (s.clampedValue2() - s.Min) / denom
			} else {
				startProgress = 0
			}
			ax := trackX + int(float64(trackW)*startProgress)
			aw := int(float64(trackW)*endProgress) + trackX - ax
			if aw > 0 {
				layer.FillRect(image.Rect(ax, trackY, ax+aw, trackY+s.trackPx()), fillCol)
			}
		}

		// Tick marks on the track.
		s.drawMarksHorizontal(layer, trackX, trackY, trackW, denom, t.Tokens.OnSurfaceVariant)

		// Hover/active state layer + handle. At read the thumb is the handle
		// that changes the value, so it is not drawn.
		if !s.isRead() {
			s.drawHandleHorizontal(layer, trackX, trackW, trackY, s.clampedValue(), denom, handleCol, 0)
			if s.Range {
				s.drawHandleHorizontal(layer, trackX, trackW, trackY, s.clampedValue2(), denom, handleCol, 1)
			}
		}

		// Value-label bubble above the active handle(s).
		if s.shouldShowValueLabel() {
			s.drawValueLabel(layer, trackX, trackW, denom, t.Tokens.Primary, t.Tokens.OnPrimary)
		}
	})
}

func (s *Slider) drawVertical(layer canvas.Surface, active, inactive, handleCol color.RGBA, denom float64) {
	trackX := (s.Bounds().W - s.trackPx()) / 2
	trackY := s.handlePx() / 2
	trackH := s.Bounds().H - s.handlePx()
	if trackH <= 0 {
		return
	}
	if s.Track != SliderTrackFalse {
		baseCol, fillCol := inactive, active
		if s.Track == SliderTrackInverted {
			baseCol, fillCol = active, inactive
		}
		layer.FillRect(image.Rect(trackX, trackY, trackX+s.trackPx(), trackY+trackH), baseCol)
		progress := (s.clampedValue() - s.Min) / denom
		activeH := int(float64(trackH) * progress)
		if activeH > 0 {
			layer.FillRect(image.Rect(trackX, trackY+trackH-activeH, trackX+s.trackPx(), trackY+trackH), fillCol)
		}
	}
	if !s.isRead() {
		progress := (s.clampedValue() - s.Min) / denom
		handleY := trackY + int(float64(trackH)*progress) - s.handlePx()/2
		handleRect := render.Rect{X: 0, Y: handleY, W: s.Bounds().W, H: s.handlePx()}
		render.DrawBackgroundBorder(layer, &render.Style{
			BackgroundColor: rgba(handleCol),
			BorderRadius:    theme.ShapeRadius(s.Shape(), handleRect.W, handleRect.H),
		}, handleRect)
	}
}

func (s *Slider) drawMarksHorizontal(layer canvas.Surface, trackX, trackY, trackW int, denom float64, dotCol color.RGBA) {
	marks := s.effectiveMarks()
	if len(marks) == 0 {
		return
	}
	dotSize := 2
	for _, m := range marks {
		if m.Value < s.Min || m.Value > s.Max {
			continue
		}
		t := (m.Value - s.Min) / denom
		x := trackX + int(float64(trackW)*t)
		// Tick: 2x2 dot centred on the track.
		dotR := render.Rect{X: x - dotSize/2, Y: trackY + (s.trackPx()-dotSize)/2, W: dotSize, H: dotSize}
		layer.FillRect(image.Rect(dotR.X, dotR.Y, dotR.X+dotR.W, dotR.Y+dotR.H), dotCol)
		if m.Label != "" {
			lr := s.markLabelRect(m, trackX, trackY, trackW, denom)
			render.DrawUIText(layer, m.Label, lr.X, lr.Y+render.UITextBaseline, dotCol)
		}
	}
}

func (s *Slider) drawHandleHorizontal(layer canvas.Surface, trackX, trackW, trackY int, v, denom float64, handleCol color.RGBA, handleIdx int) {
	progress := (v - s.Min) / denom
	handleX := trackX + int(float64(trackW)*progress) - s.handlePx()/2
	handleY := trackY + s.trackPx()/2 - s.handlePx()/2
	// State layer: hover or active-drag overlay 2× handle diameter.
	active := s.dragging && (!s.Range || s.activeHandle == handleIdx)
	if (s.hovered || active) && s.Enabled {
		layerCol := render.WithOpacity(handleCol, render.StateHoverOpacity)
		stateLayerSize := s.handlePx() * 2
		layerR := render.Rect{
			X: handleX + s.handlePx()/2 - stateLayerSize/2,
			Y: handleY + s.handlePx()/2 - stateLayerSize/2,
			W: stateLayerSize, H: stateLayerSize,
		}
		render.DrawRoundedFilled(layer, layerR, theme.ShapeRadius(s.Shape(), layerR.W, layerR.H), layerCol)
	}
	handleRect := render.Rect{X: handleX, Y: handleY, W: s.handlePx(), H: s.handlePx()}
	render.DrawBackgroundBorder(layer, &render.Style{
		BackgroundColor: rgba(handleCol),
		BorderRadius:    theme.ShapeRadius(s.Shape(), handleRect.W, handleRect.H),
	}, handleRect)
}

func (s *Slider) drawValueLabel(layer canvas.Surface, trackX, trackW int, denom float64, bubbleCol, textCol color.RGBA) {
	values := []float64{s.clampedValue()}
	if s.Range {
		values = append(values, s.clampedValue2())
	}
	for _, v := range values {
		text := s.formatValue(v)
		tw := render.MeasureUITextWidth(text)
		bubble := s.valueBubbleRect(text, v, trackX, trackW, denom)
		bx, by, bw, bh := bubble.X, bubble.Y, bubble.W, bubble.H
		render.DrawBackgroundBorder(layer, &render.Style{
			BackgroundColor: rgba(bubbleCol),
			BorderRadius:    theme.ShapeRadius(s.Shape(), bw, bh),
		}, render.Rect{X: bx, Y: by, W: bw, H: bh})
		render.DrawUIText(layer, text, bx+(bw-tw)/2, by+render.UITextBaseline+2, textCol)
	}
}

func sliderHorizTrackLength() int { return theme.Active().Tokens.Space(sliderHorizTrackLengthMult) }

// horizontalTrack returns a horizontal slider's track in layer-local
// coordinates: its left edge, top and length. The value-label bubble row is
// reserved above it when the label is always On; when marks have labels, the
// labels eat into the bottom, so the track centres in the upper portion of the
// remaining space. Shared by Draw and PaintedText.
func (s *Slider) horizontalTrack() (trackX, trackY, trackW int) {
	trackOffsetY := 0
	if s.ValueLabelDisplay == SliderValueLabelOn {
		trackOffsetY = render.BasicTextHeight + s.valueBubbleGap()
	}
	trackY = trackOffsetY + (s.Bounds().H-trackOffsetY-s.trackPx())/2
	if s.hasLabeledMarks() {
		usable := s.Bounds().H - trackOffsetY - (render.BasicTextHeight + 4)
		if usable < s.trackPx() {
			usable = s.trackPx()
		}
		trackY = trackOffsetY + (usable-s.trackPx())/2
	}
	return s.handlePx() / 2, trackY, s.Bounds().W - s.handlePx()
}

// markLabelRect is the layer-local rect mark m's label paints in: its measured
// width centred under the mark's tick, one UI text line tall below the track.
func (s *Slider) markLabelRect(m SliderMark, trackX, trackY, trackW int, denom float64) render.Rect {
	x := trackX + int(float64(trackW)*((m.Value-s.Min)/denom))
	labelW := render.MeasureUITextWidth(m.Label)
	baseline := trackY + s.trackPx() + render.BasicTextHeight + 2
	return render.Rect{X: x - labelW/2, Y: baseline - render.UITextBaseline, W: labelW, H: render.UITextHeight}
}

// valueBubbleRect is the layer-local value-label bubble for value v showing
// text: the text's width plus padding, centred over the handle, at the top.
func (s *Slider) valueBubbleRect(text string, v float64, trackX, trackW int, denom float64) render.Rect {
	bw := render.MeasureUITextWidth(text) + 12
	bh := render.BasicTextHeight + 4
	cx := trackX + int(float64(trackW)*((v-s.Min)/denom))
	return render.Rect{X: cx - bw/2, Y: 0, W: bw, H: bh}
}
