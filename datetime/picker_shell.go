package datetime

import (
	"image/color"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// PickerAction enumerates the buttons the action bar can host. Composite
// pickers list the ones they want via `Actions []PickerAction`; the
// pickerShell renders them in that order. Mirrors MUI's `ActionList`
// preset list.
type PickerAction int

const (
	ActionClear  PickerAction = iota // resets value to zero
	ActionCancel                     // dismisses without committing
	ActionToday                      // sets value to today (date / datetime widgets)
	ActionOK                         // commits the current draft
	ActionNow                        // sets value to clock.Now (time / datetime widgets)
)

// PickerOrientation picks the layout of the toolbar relative to the
// picker body.
type PickerOrientation int

const (
	OrientationPortrait  PickerOrientation = iota // toolbar on top
	OrientationLandscape                          // toolbar on the side
)

// pickerShell[V] is the one composite picker shell, generic over the value
// type V the picker commits (time.Time or Range). In Static mode it wraps a
// picker body (Calendar / Clock / both) in the shared toolbar + action bar
// chrome; in Desktop and Mobile mode it draws the input face and opens the
// body in a popup or dialog (whose own chrome is a Static shell). The Date,
// Time, DateTime and DateRange pickers each embed one; picker.go holds the
// mode behaviour.
//
// A static picker is one rounded card: the shell paints the card, the header
// takes its top corners, and clock bodies sit one inset from its edges.
//
// **invariant:** at most one of orientation modes is active at a time;
// the toolbar always faces the body across one axis (top or side), and
// the action bar always sits along the opposite edge of the body when
// it's enabled.
type pickerShell[V any] struct {
	*core.BaseWidget

	body     core.Widget // Calendar, Clock, or a Stack of both
	Title    string      // large heading drawn in the toolbar
	Subtitle string      // small caption (e.g. the formatted current value)

	Actions []PickerAction
	// ActionHandlers maps each action to the closure to fire on click.
	// Composite pickers populate this with their own commit / cancel
	// hooks. Missing entries render a disabled button.
	ActionHandlers map[PickerAction]func()

	Orientation PickerOrientation

	// buttons holds the in-order list of action buttons. Rebuilt
	// whenever Actions changes.
	buttons []*inputs.Button

	// stateOnViewToggle fires when the toolbar's title is clicked
	// (Calendar header toggle equivalent). pickerShell raises this so
	// the composite can swap its body's view.
	viewToggle core.Publisher[struct{}]

	pickerState[V]
}

func newPickerShell[V any](id string, body core.Widget) *pickerShell[V] {
	s := &pickerShell[V]{
		BaseWidget:     core.NewBaseWidget(id),
		body:           body,
		ActionHandlers: map[PickerAction]func(){},
	}
	s.SetSelf(s)
	if body != nil {
		s.AddChild(body)
	}
	return s
}

// SetActions replaces the action list and rebuilds the button row.
func (s *pickerShell[V]) SetActions(actions []PickerAction) {
	s.Actions = actions
	s.buildButtons()
	s.Repaint()
}

func (s *pickerShell[V]) buildButtons() {
	// Remove old buttons from the child tree.
	for _, b := range s.buttons {
		s.RemoveChild(b)
	}
	s.buttons = s.buttons[:0]
	for _, a := range s.Actions {
		label := actionLabel(a)
		b := inputs.NewButton(s.ID()+"-"+label, label)
		b.Variant = theme.ButtonText
		b.Size = theme.ButtonSizeSmall
		action := a
		b.SubscribeClicked(func() {
			if fn := s.ActionHandlers[action]; fn != nil {
				fn()
			}
		})
		s.AddChild(b)
		s.buttons = append(s.buttons, b)
	}
}

// SetTitle / SetSubtitle update the toolbar heading. Both repaint.
func (s *pickerShell[V]) SetTitle(t string)    { s.Title = t; s.RepaintSelf() }
func (s *pickerShell[V]) SetSubtitle(t string) { s.Subtitle = t; s.RepaintSelf() }

// SubscribeViewToggle fires when the toolbar title is clicked. The
// composite uses this to flip the body between day / month / year
// views (mirrors MUI's toolbar click-to-cycle behavior).
func (s *pickerShell[V]) SubscribeViewToggle(fn func()) func() {
	return s.viewToggle.Subscribe(func(struct{}) { fn() })
}

// SetTitleFromTime renders title from t using the supplied layout
// preset. Convenience for composite pickers.
func (s *pickerShell[V]) SetTitleFromTime(t time.Time, layoutStr string) {
	s.Title = timefmt.Render(t, layoutStr)
	s.RepaintSelf()
}

// ── Layout / Draw ───────────────────────────────────────────────────────

// pickerToolbarStripPx is the fixed 168px side-strip width of a landscape
// picker toolbar: a chrome size, not spacing, so it does not scale with
// SpacingBase.
const pickerToolbarStripPx = 168

func (s *pickerShell[V]) measureChrome(c render.Constraints) render.Size {
	t := theme.Active().Tokens
	bodyNat := render.Size{}
	if s.body != nil {
		bodyNat = s.body.Measure(c)
	}
	inset := s.bodyInset()
	toolbarH := t.PickerToolbarHeight
	actionsH := 0
	if len(s.Actions) > 0 {
		actionsH = t.PickerActionsHeight
	}
	switch s.Orientation {
	case OrientationLandscape:
		w := bodyNat.W + 2*inset + pickerToolbarStripPx // toolbar side strip
		h := bodyNat.H + 2*inset
		if actionsH > 0 {
			h += actionsH
		}
		return s.ClampToHints(render.Size{W: w, H: h}, c)
	default:
		w := bodyNat.W + 2*inset
		h := toolbarH + bodyNat.H + 2*inset + actionsH
		return s.ClampToHints(render.Size{W: w, H: h}, c)
	}
}

func (s *pickerShell[V]) layoutChrome(r render.Rect) {
	s.SetBounds(r)
	t := theme.Active().Tokens
	toolbarH := t.PickerToolbarHeight
	inset := s.bodyInset()
	actionsH := 0
	if len(s.Actions) > 0 {
		actionsH = t.PickerActionsHeight
	}
	switch s.Orientation {
	case OrientationLandscape:
		side := pickerToolbarStripPx
		if s.body != nil {
			s.body.Layout(render.Rect{X: r.X + side + inset, Y: r.Y + inset, W: r.W - side - 2*inset, H: r.H - actionsH - 2*inset})
		}
		s.layoutActions(render.Rect{X: r.X + side, Y: r.Y + r.H - actionsH, W: r.W - side, H: actionsH})
	default:
		if s.body != nil {
			s.body.Layout(render.Rect{X: r.X + inset, Y: r.Y + toolbarH + inset, W: r.W - 2*inset, H: r.H - toolbarH - actionsH - 2*inset})
		}
		s.layoutActions(render.Rect{X: r.X, Y: r.Y + r.H - actionsH, W: r.W, H: actionsH})
		s.fuseBodyCorners(r, actionsH > 0)
	}
}

// bodyInset is the gap between the card's edge and the body: clock bodies sit
// one InsetUnitSm inset from the card the shell paints (drawCard). A Calendar
// body fuses with the card — its own surface is the card colour — and the
// date-time body is a Plain container carrying its own InsetUnitLg padding,
// so both sit flush at zero.
func (s *pickerShell[V]) bodyInset() int {
	if s.body == nil {
		return 0
	}
	switch s.body.(type) {
	case *Calendar, *dateTimeBody:
		return 0
	}
	return theme.Active().Tokens.Space(theme.InsetUnitSm)
}

// fuseBodyCorners lets a Calendar body share the composite's Soft card radius so
// the picker reads as one card: the calendar squares its top edge to butt the
// toolbar, and rounds its bottom edge only when it is the card's bottom (no
// action bar sits below it). Portrait only; the side-toolbar landscape layout
// fuses along a different axis and is left standalone.
func (s *pickerShell[V]) fuseBodyCorners(r render.Rect, hasActions bool) {
	cal, ok := s.body.(*Calendar)
	if !ok {
		return
	}
	botR := theme.ShapeRadius(cal.Shape(), r.W, r.H)
	if hasActions {
		botR = 0
	}
	cal.setHostedCorners(0, botR)
}

func (s *pickerShell[V]) layoutActions(r render.Rect) {
	if len(s.buttons) == 0 || r.H <= 0 {
		return
	}
	// Right-align action buttons with a standard action-button gap between them.
	gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
	x := r.X + r.W
	for i := len(s.buttons) - 1; i >= 0; i-- {
		b := s.buttons[i]
		sz := b.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
		x -= sz.W
		b.Layout(render.Rect{X: x, Y: r.Y + (r.H-sz.H)/2, W: sz.W, H: sz.H})
		x -= gap
	}
}

// pickerToolbarTones are the fill and text of a picker's header band: the
// primary accent, so the selected value reads as the picker's headline.
func pickerToolbarTones(t theme.Tokens) (fill, text color.RGBA) {
	return t.Primary, t.OnPrimary
}

// drawCard paints the picker's card: one anti-aliased rounded rectangle
// filling the shell's bounds in the Calendar surface colour, so every static
// picker sits in the same rounded card the DatePicker's calendar formed alone.
// It returns the Soft radius the header and the hosted corners share.
func (s *pickerShell[V]) drawCard(layer canvas.Surface, w, h int) (radius int) {
	radius = theme.ShapeRadius(render.Soft, w, h)
	col := theme.Active().Tokens.SurfaceLow
	if st := theme.Active().Calendar.Surface; st != nil && st.BackgroundColor != nil {
		col = *st.BackgroundColor
	}
	render.DrawRoundedFilledCornersAA(layer, render.Rect{W: w, H: h}, radius, radius, radius, radius, col)
	return radius
}

func (s *pickerShell[V]) drawChrome(dst canvas.Surface) {
	s.DrawCachedSelf(dst, func(layer canvas.Surface) {
		tok := theme.Active().Tokens
		bounds := s.Bounds()
		// The card first: the whole picker sits in one rounded card.
		radius := s.drawCard(layer, bounds.W, bounds.H)
		toolbarH := tok.PickerToolbarHeight
		// Toolbar surface.
		var toolbarRect render.Rect
		if s.Orientation == OrientationLandscape {
			toolbarRect = render.Rect{X: 0, Y: 0, W: pickerToolbarStripPx, H: bounds.H}
		} else {
			toolbarRect = render.Rect{X: 0, Y: 0, W: bounds.W, H: toolbarH}
		}
		// The header always takes the card's outer corners: portrait rounds
		// the top two, landscape the left two; the card behind carries the
		// corners the toolbar does not.
		tbFill, tbText := pickerToolbarTones(tok)
		if s.Orientation == OrientationLandscape {
			render.DrawRoundedFilledCornersAA(layer, toolbarRect, radius, 0, 0, radius, tbFill)
		} else {
			render.DrawRoundedFilledCornersAA(layer, toolbarRect, radius, radius, 0, 0, tbFill)
		}
		// Subtitle (small caption).
		if s.Subtitle != "" {
			tw := render.MeasureUITextWidthSmall(s.Subtitle)
			x := (toolbarRect.W - tw) / 2
			if s.Orientation == OrientationLandscape {
				x = toolbarRect.X + (toolbarRect.W-tw)/2
			} else {
				x = toolbarRect.X + tok.Space(4)
			}
			render.DrawUITextSmall(layer, s.Subtitle, x, toolbarRect.Y+tok.Space(3), tbText)
		}
		// Title — the headline value, painted in the Headline text role so it
		// tracks the theme's type scale. On a narrow picker (e.g. the time
		// list) the role steps down until the headline fits the toolbar.
		if s.Title != "" {
			role := pickerHeadlineRole(s.Title, toolbarRect.W-2*tok.Space(4))
			attr := theme.UIText(role)
			th, tb := theme.UITextMetrics(role)
			tx := toolbarRect.X + tok.Space(4)
			// No subtitle → vertically centre the headline in the band; with a
			// subtitle, keep it anchored toward the bottom below the caption.
			ty := toolbarRect.Y + (toolbarRect.H-th)/2 + tb
			if s.Subtitle != "" {
				ty = toolbarRect.Y + toolbarRect.H - tok.Space(3) - th + tb
			}
			render.DrawRichStyledText(layer, s.Title, tx, ty, tbText, attr)
		}
	})
	// Default child rendering handles body + action buttons.
	for _, c := range s.Children() {
		c.Draw(dst)
	}
}

// pickerHeadlineSteps are the roles a picker headline tries, largest first:
// Headline, then progressively smaller roles. Body is the floor.
var pickerHeadlineSteps = [...]theme.UITextStyleVariant{
	theme.UITextStyleHeadline,
	theme.UITextStyleTitle,
	theme.UITextStyleSubtitle,
	theme.UITextStyleBody,
}

// pickerHeadlineRole is the first of pickerHeadlineSteps whose measured width
// of title fits availW; Body when none does, so the headline never vanishes.
func pickerHeadlineRole(title string, availW int) theme.UITextStyleVariant {
	for _, v := range pickerHeadlineSteps {
		if render.MeasureRichText(title, theme.UIText(v)) <= availW {
			return v
		}
	}
	return theme.UITextStyleBody
}

func actionLabel(a PickerAction) string {
	switch a {
	case ActionClear:
		return "Clear"
	case ActionCancel:
		return "Cancel"
	case ActionToday:
		return "Today"
	case ActionOK:
		return "OK"
	case ActionNow:
		return "Now"
	}
	return ""
}

// Compile-time guard: ensure pickerShell satisfies core.Widget.
var _ core.Widget = (*pickerShell[time.Time])(nil)
