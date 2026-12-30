package datetime

import (
	"slices"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// Mode selects how a composite picker presents its body. The same picker type
// answers every mode; only the presentation changes.
type Mode int

const (
	Static  Mode = iota // body and chrome drawn in place; no field, no popup
	Desktop             // input field with the body in an anchored popup
	Mobile              // input field with the body in a modal dialog (OK / Cancel)
	Auto                // Mobile below 600dp, Desktop at or above

	// Toolbar: a button that shows the value opens the body in a popover with
	// a preset rail and Cancel / Apply. DateRangePicker only; the other
	// families build Desktop for it.
	Toolbar
)

// pickerHooks are the per-family seams of the shared shell: how a value is
// normalised and how it reaches the body, the input face and the toolbar. A
// family fills the ones it needs; nil hooks are skipped.
type pickerHooks[V any] struct {
	norm      func(V) V         // storage form of a written value (DateOnly, TimeOnly…); nil = as-is
	isZero    func(V) bool      // an unset value is not pushed into the body when a dialog opens
	toBody    func(V)           // push the value into the calendar / clock / body
	toFace    func(V)           // push the value into the input field(s)
	setTitle  func(V)           // Static toolbar heading for the value
	constrain func(Constraints) // forward validation rules to the body and fields

	closeOnPick bool // Desktop: a body pick dismisses the popup
}

// pickerPart is the surface Auto mode drives on the Mobile and Desktop
// pickers it composes; every picker embedding a pickerShell[V] satisfies it.
type pickerPart[V any] interface {
	core.Widget
	Value() V
	SetValue(V)
	SubscribeChanged(func(V)) func()
	SetConstraints(Constraints)
}

// pickerState is the composite half of pickerShell[V]: the committed value, the
// Mobile draft, and the popup / dialog the non-Static modes open.
//
// **invariant:** value is the committed value in every mode. In Mobile and
// Toolbar mode draft and value are distinct: body edits write to draft, and
// only the OK (Mobile) or Apply (Toolbar) action commits draft into value and
// publishes through changed; Cancel discards draft. In Desktop and Static modes body picks commit directly.
type pickerState[V any] struct {
	// Mode is the presentation; set it only through configure / the family's
	// WithMode, which rebuild the picker for the mode.
	Mode  Mode
	hooks pickerHooks[V]

	face  core.Widget // Desktop / Mobile / Auto: what is drawn in place of the chrome
	bare  bool        // Static: draw the body alone, without toolbar or action bar
	parts []pickerPart[V]

	value, draft V
	changed      core.Publisher[V]

	pop   *inputs.Popover
	dlg   *dialogs.Dialog
	shell *pickerShell[V] // Mobile: the chrome wrapped around the body inside dlg
}

// configure wires the shell for mode: Static hosts body in its own chrome,
// Desktop and Mobile draw face and open body on demand.
func (s *pickerShell[V]) configure(mode Mode, body, face core.Widget, h pickerHooks[V]) {
	s.Mode, s.hooks, s.body, s.face = mode, h, body, face
	if mode == Static {
		if body != nil {
			s.AddChild(body)
		}
		return
	}
	s.AddChild(face)
	if mode != Mobile {
		return
	}
	s.dlg = dialogs.NewDialog(s.ID() + "-dlg")
	s.shell = newPickerShell[V](s.ID()+"-shell", body)
	s.shell.SetActions([]PickerAction{ActionCancel, ActionOK})
	s.shell.ActionHandlers[ActionCancel] = func() { s.dlg.Close() }
	s.shell.ActionHandlers[ActionOK] = func() {
		s.value = s.draft
		s.toFace(s.value)
		s.changed.Publish(s.value)
		s.dlg.Close()
	}
	s.dlg.AddChild(s.shell)
}

// configureAuto makes the shell a Mobile / Desktop pair that mk builds, picked
// by width at the Material 3 medium-screen breakpoint (600dp). Values and constraints
// fan out to both flavours; either one's commits publish through this shell.
func (s *pickerShell[V]) configureAuto(mk func(id string, mode Mode) pickerPart[V]) {
	mob := mk(s.ID()+"-mob", Mobile)
	desk := mk(s.ID()+"-desk", Desktop)
	r := layout.NewResponsive(s.ID() + "-responsive")
	r.Below(600, mob)
	r.Default(desk)
	s.Mode, s.face, s.parts = Auto, r, []pickerPart[V]{mob, desk}
	s.AddChild(r)
	for _, p := range s.parts {
		p.SubscribeChanged(func(v V) {
			s.value = v
			s.changed.Publish(v)
		})
	}
}

// AllChildren is Children plus the body a Desktop or Mobile picker shows only
// in its popup or dialog, so that unmount and [core.FindByID] reach it while it
// is closed.
func (s *pickerShell[V]) AllChildren() []core.Widget {
	all := slices.Clone(s.Children())
	switch {
	case s.pop != nil:
		all = append(all, s.pop)
	case s.dlg != nil:
		all = append(all, s.dlg)
	case s.face != nil && s.body != nil:
		all = append(all, s.body)
	}
	return all
}

func (s *pickerShell[V]) normalize(v V) V {
	if s.hooks.norm == nil {
		return v
	}
	return s.hooks.norm(v)
}

func (s *pickerShell[V]) toFace(v V) {
	if s.hooks.toFace != nil {
		s.hooks.toFace(v)
	}
}

func (s *pickerShell[V]) toBody(v V) {
	if s.hooks.toBody != nil {
		s.hooks.toBody(v)
	}
}

// SetValue updates the picked value, normalised to the family's storage form,
// and mirrors it into the body and the input face. It does not publish.
func (s *pickerShell[V]) SetValue(v V) {
	if s.Mode == Auto {
		for _, p := range s.parts {
			p.SetValue(v)
		}
		s.value = s.parts[0].Value()
		return
	}
	s.value = s.normalize(v)
	if s.Mode != Static {
		s.toFace(s.value)
	}
	s.toBody(s.value)
	if s.Mode == Static && s.hooks.setTitle != nil {
		s.hooks.setTitle(s.value)
	}
	s.RepaintSelf()
}

// Value returns the committed value.
func (s *pickerShell[V]) Value() V { return s.value }

// SubscribeChanged registers fn for committed value changes.
func (s *pickerShell[V]) SubscribeChanged(fn func(V)) func() { return s.changed.Subscribe(fn) }

// SetConstraints forwards validation rules to the body and the input fields.
func (s *pickerShell[V]) SetConstraints(c Constraints) {
	if s.Mode == Auto {
		for _, p := range s.parts {
			p.SetConstraints(c)
		}
		return
	}
	if s.hooks.constrain != nil {
		s.hooks.constrain(c)
	}
}

// onBody handles a user pick in the body. Static commits and retitles,
// Desktop commits into the field and closes the popup, Mobile only drafts.
func (s *pickerShell[V]) onBody(v V) {
	switch s.Mode {
	case Static:
		s.value = v
		s.changed.Publish(v)
		if s.hooks.setTitle != nil {
			s.hooks.setTitle(v)
		}
	case Desktop:
		s.value = s.normalize(v)
		s.toFace(s.value)
		s.changed.Publish(s.value)
		if s.hooks.closeOnPick {
			s.closePopup()
		}
	case Mobile:
		s.draft = s.normalize(v)
	}
}

// onFace handles an edit in a single input field: a set value flows into the
// body and out through changed, a cleared field is ignored.
func (s *pickerShell[V]) onFace(v V) {
	if s.hooks.isZero != nil && s.hooks.isZero(v) {
		return
	}
	s.value = s.normalize(v)
	s.toBody(s.value)
	s.changed.Publish(s.value)
}

// openOnClick is the face's mouse-down handler.
func (s *pickerShell[V]) openOnClick(ev *core.MouseEvent) {
	if s.Mode == Mobile {
		if s.hooks.isZero == nil || !s.hooks.isZero(s.value) {
			s.toBody(s.value)
		}
		// 0/0 lets Dialog defer screen-size capture to the first Draw frame.
		s.dlg.Show(0, 0)
	} else {
		s.openPopup()
	}
	ev.Handled = true
}

func (s *pickerShell[V]) openPopup() {
	if s.pop != nil {
		return
	}
	// A picker body has a fixed natural size and must not crop, so the Popover
	// runs in Fixed mode (anchor-below, flip-above when tight, never shrink).
	pop := inputs.NewPopover(s.ID()+"-popup", s.face, s.body)
	pop.Fixed = true
	pop.SetOnDismiss(func() { s.pop = nil })
	s.pop = pop
	pop.Show()
	pop.Layout(render.Rect{}) // lay the body in before the first Draw
}

func (s *pickerShell[V]) closePopup() {
	if s.pop == nil {
		return
	}
	s.pop.Dismiss()
	s.pop = nil
}

// ── Layout / Draw ───────────────────────────────────────────────────────

// Measure sizes the input face, the bare body, or the full chrome by mode.
func (s *pickerShell[V]) Measure(c render.Constraints) render.Size {
	switch {
	case s.face != nil:
		return s.face.Measure(c)
	case s.bare:
		return s.body.Measure(c)
	}
	return s.measureChrome(c)
}

func (s *pickerShell[V]) Layout(r render.Rect) {
	switch {
	case s.face != nil:
		s.SetBounds(r)
		s.face.Layout(r)
	case s.bare:
		s.SetBounds(r)
		s.body.Layout(r)
	default:
		s.layoutChrome(r)
	}
}

func (s *pickerShell[V]) Draw(dst canvas.Surface) {
	switch {
	case s.face != nil:
		s.face.Draw(dst)
	case s.bare:
		s.body.Draw(dst)
	default:
		s.drawChrome(dst)
	}
}
