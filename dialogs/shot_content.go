package dialogs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// shotBodyLabel is the one-sentence body the Dialog Example shows. The
// dialogs package cannot import inputs (inputs imports dialogs), so the
// Example's body and actions are dialog-local widgets that paint the same
// text and button chrome the inputs widgets would.
type shotBodyLabel struct {
	*core.BaseWidget
	text string
}

func newShotBodyLabel(id, text string) *shotBodyLabel {
	l := &shotBodyLabel{BaseWidget: core.NewBaseWidget(id), text: text}
	l.SetSelf(l)
	return l
}

func (l *shotBodyLabel) Measure(c render.Constraints) render.Size {
	w := render.MeasureUITextWidth(l.text)
	if c.MaxW > 0 && w > c.MaxW {
		w = c.MaxW
	}
	return l.ClampToHints(render.Size{W: w, H: render.UITextHeight}, c)
}

func (l *shotBodyLabel) Draw(s canvas.Surface) {
	b := l.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	col := theme.Active().Tokens.OnSurface
	render.DrawUIText(s, l.text, b.X, b.Y+(b.H-render.UITextHeight)/2+render.UITextBaseline, col)
}

// PaintedText reports the body text, when laid out.
func (l *shotBodyLabel) PaintedText() []core.TextRun {
	b := l.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return nil
	}
	return []core.TextRun{{
		Text:     l.text,
		Box:      b,
		NaturalW: render.MeasureUITextWidth(l.text),
		NaturalH: render.UITextHeight,
		Color:    theme.Active().Tokens.OnSurface,
	}}
}

var _ core.TextPainter = (*shotBodyLabel)(nil)

// shotAction is the Cancel / OK button the Dialog Example adds. Filled
// paints the primary fill with the OnPrimary text; Text paints no fill.
// Its Variant field is theme.ButtonVariant, the same type inputs.Button
// carries, so the Example's one-primary-action rule reads the same.
type shotAction struct {
	*core.BaseWidget
	label   string
	Variant theme.ButtonVariant
	filled  bool
	optPad  int
}

func newShotAction(id, label string, filled bool) *shotAction {
	a := &shotAction{BaseWidget: core.NewBaseWidget(id), label: label, filled: filled}
	if filled {
		a.Variant = theme.ButtonFilled
	} else {
		a.Variant = theme.ButtonText
		a.optPad = 8
	}
	a.SetSelf(a)
	a.SetShape(render.Pill)
	return a
}

// OpticalPad reports the label inset for a Text action, so the dialog
// pulls the box outward and lands the label on the inset.
func (a *shotAction) OpticalPad() int { return a.optPad }

func (a *shotAction) SetVariant(v theme.ButtonVariant) {
	a.Variant = v
	a.filled = v == theme.ButtonFilled
}

func (a *shotAction) Measure(c render.Constraints) render.Size {
	w := render.MeasureUITextWidth(a.label) + 24
	if c.MaxW > 0 && w > c.MaxW {
		w = c.MaxW
	}
	return a.ClampToHints(render.Size{W: w, H: dlgBtnH()}, c)
}

func (a *shotAction) Draw(s canvas.Surface) {
	b := a.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	tok := theme.Active().Tokens
	if a.filled {
		render.DrawRoundedFilled(s, b, theme.ShapeRadius(a.Shape(), b.W, b.H), tok.Primary)
		render.DrawUIText(s, a.label, b.X+(b.W-render.MeasureUITextWidth(a.label))/2, b.Y+(b.H-render.UITextHeight)/2+render.UITextBaseline, tok.OnPrimary)
		return
	}
	render.DrawUIText(s, a.label, b.X, b.Y+(b.H-render.UITextHeight)/2+render.UITextBaseline, tok.Primary)
}

// PaintedText reports the action label, when laid out.
func (a *shotAction) PaintedText() []core.TextRun {
	b := a.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return nil
	}
	tok := theme.Active().Tokens
	col, fill := tok.Primary, color.RGBA{}
	if a.filled {
		col, fill = tok.OnPrimary, tok.Primary
	}
	return []core.TextRun{{
		Text:     a.label,
		Box:      b,
		NaturalW: render.MeasureUITextWidth(a.label),
		NaturalH: render.UITextHeight,
		Color:    col,
		Fill:     fill,
	}}
}

var _ core.TextPainter = (*shotAction)(nil)
