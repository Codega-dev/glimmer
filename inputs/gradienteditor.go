package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const (
	gradientPreviewSizeMult = 14 // preview square edge
	gradientStopWMult       = 11 // start/end stop swatch width
	gradientStopHMult       = 7  // start/end stop swatch height
)

// gradientSwatch is the GradientEditor's live preview: a rounded rectangle
// filled with the current gradient. Unexported — it has no use outside the
// editor.
type gradientSwatch struct {
	*core.BaseWidget
	grad render.Gradient
}

func newGradientSwatch(id string) *gradientSwatch {
	s := &gradientSwatch{BaseWidget: core.NewBaseWidget(id)}
	s.SetSelf(s)
	s.SetFixedSize(gradientPreviewSize(), gradientPreviewSize())
	return s
}

func (s *gradientSwatch) Draw(scr canvas.Surface) {
	b := s.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	g := s.grad
	st := &render.Style{BackgroundGradient: &g, BorderRadius: theme.ShapeRadius(s.Shape(), b.W, b.H)}
	render.DrawBackgroundBorder(scr, st, b)
}

// GradientEditor edits a linear render.Gradient: two colour stops (Start / End)
// and a Vertical / Horizontal direction toggle, above a live preview. Clicking a
// stop swatch opens the [ColorPickerDialog] to edit that stop's colour — there is
// no inline colour wheel. It publishes the assembled Gradient whenever a stop
// colour or the direction changes.
//
// It is exactly as expressive as render.Gradient — linear, two stops, vertical
// or horizontal. MUI has no gradient control, so this is glimmer's own; the
// the host property panel composes it for the Background "gradient" mode.
//
// **invariant:** the Gradient returned by Gradient() — and the value carried by
// every Changed publication — always reflects the current stop colours and the
// selected direction.
type GradientEditor struct {
	*core.BaseWidget

	startCol color.RGBA
	endCol   color.RGBA

	startSw *core.BaseWidget
	endSw   *core.BaseWidget
	dir     *ButtonGroup
	preview *gradientSwatch
	picker  *ColorPickerDialog

	loading bool // suppresses Changed while SetGradient loads a value
	changed core.Publisher[render.Gradient]
}

// NewGradientEditor builds the editor seeded with a theme-derived gradient
// from Build() (the gradient_editor.glimmer.go declaration) and wires its
// behaviour. Call SetGradient to load an existing value.
func NewGradientEditor(id string) *GradientEditor {
	tok := theme.Active().Tokens
	g := &GradientEditor{
		BaseWidget: core.NewBaseWidget(id),
		startCol:   tok.Primary,
		endCol:     tok.SurfaceHighest,
	}
	g.SetSelf(g)
	g.Build()
	g.wire()
	g.applyStopStyles()
	g.sync()
	return g
}

// wire resolves the widgets Build() declared — by their fixed ids — into
// the struct's fields, joins the custom-drawn preview and the per-stop
// swatches Build() cannot declare, and attaches the behaviour.
func (g *GradientEditor) wire() {
	id := g.ID()
	g.preview = newGradientSwatch(id + "_preview")
	g.InsertChild(g.preview, 0)

	g.startSw = g.newStopSwatch(id+"_start", false)
	g.endSw = g.newStopSwatch(id+"_end", true)
	stopRow := core.FindByID(g, id+"_stops").(*core.BaseWidget)
	stopRow.AddChild(g.startSw)
	stopRow.AddChild(g.endSw)

	g.dir = core.FindByID(g, id+"_dir").(*ButtonGroup)
	g.dir.SetActive(0)
	g.dir.SubscribeChanged(func(int) { g.sync() })
}

// newStopSwatch builds a clickable stop swatch; clicking opens the colour picker
// dialog for that stop.
func (g *GradientEditor) newStopSwatch(id string, end bool) *core.BaseWidget {
	s := core.NewBaseWidget(id)
	s.SetSelf(s)
	s.SetFixedSize(gradientStopW(), gradientStopH())
	s.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft {
			return
		}
		g.openStopPicker(end)
		ev.Handled = true
	}
	return s
}

// openStopPicker shows the colour picker seeded to the selected stop and, on OK,
// commits the chosen colour to that stop. Gradient stops are literal colours
// (render.Gradient carries no token), so token linking is disabled.
func (g *GradientEditor) openStopPicker(end bool) {
	if g.picker == nil {
		g.picker = NewColorPickerDialog(g.ID() + "_picker")
		g.picker.AllowLink = false
	}
	cur := g.startCol
	if end {
		cur = g.endCol
	}
	g.picker.Open(g, cur, func(c color.RGBA) { g.setStop(end, c) })
}

// setStop commits a stop colour (from the picker), repaints the swatches, and
// publishes the new gradient.
func (g *GradientEditor) setStop(end bool, c color.RGBA) {
	if end {
		g.endCol = c
	} else {
		g.startCol = c
	}
	g.applyStopStyles()
	g.sync()
}

// applyStopStyles repaints both stop swatches from their colours.
func (g *GradientEditor) applyStopStyles() {
	tk := theme.Active().Tokens
	style := func(sw *core.BaseWidget, col color.RGBA) {
		bg := col
		border := tk.OutlineVariant
		radius := theme.ShapeRadius(sw.Shape(), gradientStopW(), gradientStopH())
		sw.SetDerivedStyle(&render.Style{BackgroundColor: &bg, BorderColor: &border, BorderWidth: 1, BorderRadius: radius})
	}
	style(g.startSw, g.startCol)
	style(g.endSw, g.endCol)
}

// Gradient assembles the current editor state into a render.Gradient.
func (g *GradientEditor) Gradient() render.Gradient {
	return render.Gradient{
		Start:     g.startCol,
		End:       g.endCol,
		Direction: g.direction(),
	}
}

func (g *GradientEditor) direction() string {
	if g.dir.Active() == 1 {
		return "horizontal"
	}
	return "vertical"
}

// SetGradient loads grad into the editor without emitting Changed (it's a load,
// not a user edit).
func (g *GradientEditor) SetGradient(grad render.Gradient) {
	g.loading = true
	g.startCol = grad.Start
	g.endCol = grad.End
	idx := 0
	if grad.Direction == "horizontal" {
		idx = 1
	}
	g.dir.SetActive(idx)
	g.applyStopStyles()
	g.loading = false
	g.refreshPreview()
}

// SubscribeChanged registers fn for gradient-change notifications. Returns an
// unsubscribe handle.
func (g *GradientEditor) SubscribeChanged(fn func(render.Gradient)) func() {
	return g.changed.Subscribe(fn)
}

// sync refreshes the preview and publishes the new gradient (unless loading).
func (g *GradientEditor) sync() {
	g.refreshPreview()
	if !g.loading {
		g.changed.Publish(g.Gradient())
	}
}

func (g *GradientEditor) refreshPreview() {
	g.preview.grad = g.Gradient()
	g.preview.RepaintSelf()
}

var _ core.Widget = (*GradientEditor)(nil)

func gradientPreviewSize() int { return theme.Active().Tokens.Space(gradientPreviewSizeMult) }
func gradientStopW() int       { return theme.Active().Tokens.Space(gradientStopWMult) }
func gradientStopH() int       { return theme.Active().Tokens.Space(gradientStopHMult) }
