package slides

import (
	"fmt"
	"slices"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Geometry of a filmstrip row, in grid units.
const (
	filmPadUnits = 2 // around the picture and the name
)

// Filmstrip lists the slides of a Show from top to bottom: a small picture of
// each with its number and name. Clicking one, or moving with the arrow keys,
// Home and End, selects it and reports it to SubscribeSelected.
//
// It is as tall as its slides; put it in a scrolling Container, which it asks to
// keep the selected slide in view.
//
// **invariant:** there is one row for each slide, in order, and Selected is a row
// or 0 when there is none.
type Filmstrip struct {
	*core.BaseWidget
	show     *Show
	picked   core.Publisher[int]
	rows     []*filmRow
	selected int
}

// filmRow is one slide of a filmstrip.
//
// **invariant:** its children are the picture and the name, in that order.
type filmRow struct {
	*core.BaseWidget
	strip   *Filmstrip
	index   int
	picture *Slide
	name    *inputs.Label
	hovered bool
}

// NewFilmstrip returns the filmstrip of show with its first slide selected.
func NewFilmstrip(id string, show *Show) *Filmstrip {
	f := &Filmstrip{BaseWidget: core.NewBaseWidget(id), show: show}
	f.SetSelf(f)
	f.Focusable = true
	f.SetMinSize(96, 0)
	f.OnKeyDown = f.key
	f.OnFocus = func(*core.FocusEvent) { f.Repaint() }
	f.AddUnmountCancel(show.Subscribe(f.sync))
	f.sync()
	return f
}

// sync gives the strip a row for each slide.
func (f *Filmstrip) sync() {
	n := f.show.Len()
	for len(f.rows) < n {
		f.rows = append(f.rows, newFilmRow(f, len(f.rows)))
	}
	if len(f.rows) > n {
		for _, r := range f.rows[n:] {
			core.FireUnmount(r)
		}
		f.rows = slices.Delete(f.rows, n, len(f.rows))
	}
	for i, r := range f.rows {
		r.name.SetText(fmt.Sprintf("%d  %s", i+1, f.show.Name(i)))
	}
	f.selected = max(0, min(f.selected, n-1))
	f.Repaint()
}

func newFilmRow(f *Filmstrip, i int) *filmRow {
	r := &filmRow{BaseWidget: core.NewBaseWidget(fmt.Sprintf("%s-%d", f.ID(), i+1)), strip: f, index: i}
	r.SetSelf(r)
	r.SetParent(f)
	r.Build()
	r.picture = core.FindByID(r, r.ID()+"-slide").(*Slide)
	r.name = core.FindByID(r, r.ID()+"-name").(*inputs.Label)
	r.OnHover = func(e *core.HoverEvent) { r.hovered = e.Entered; r.Repaint() }
	r.OnClick = func(e *core.MouseEvent) { e.Handled = true; f.pick(r.index) }
	return r
}

// SubscribeSelected calls fn when the reader picks a slide; SetSelected does not.
func (f *Filmstrip) SubscribeSelected(fn func(i int)) func() { return f.picked.Subscribe(fn) }

// Selected is the selected slide.
func (f *Filmstrip) Selected() int { return f.selected }

// SetSelected selects slide i and scrolls to it, without reporting it.
func (f *Filmstrip) SetSelected(i int) {
	i = max(0, min(i, len(f.rows)-1))
	if i == f.selected {
		return
	}
	f.selected = i
	f.Repaint()
	f.reveal()
}

func (f *Filmstrip) pick(i int) {
	if i < 0 || i >= len(f.rows) {
		return
	}
	f.SetSelected(i)
	f.picked.Publish(i)
}

// reveal asks the containers around the strip to scroll to the selected row.
func (f *Filmstrip) reveal() {
	if f.selected >= len(f.rows) {
		return
	}
	var child core.Widget = f.rows[f.selected]
	for w := f.Parent(); w != nil; w = w.Parent() {
		if r, ok := w.(core.Revealer); ok {
			r.RevealChild(child)
			return
		}
	}
}

func (f *Filmstrip) key(e *core.KeyEvent) {
	to := f.selected
	switch e.Key {
	case core.KeyArrowUp:
		to--
	case core.KeyArrowDown:
		to++
	case core.KeyHome:
		to = 0
	case core.KeyEnd:
		to = len(f.rows) - 1
	default:
		return
	}
	e.Handled = true
	f.pick(to)
}

// Children are the rows.
func (f *Filmstrip) Children() []core.Widget {
	out := make([]core.Widget, len(f.rows))
	for i, r := range f.rows {
		out[i] = r
	}
	return out
}

// Measure is every row at the width there is.
func (f *Filmstrip) Measure(c render.Constraints) render.Size {
	w := c.MaxW
	if w <= 0 {
		w = theme.Active().Tokens.Space(48)
	}
	h := 0
	for _, r := range f.rows {
		h += r.height(w)
	}
	return f.ClampToHints(render.Size{W: w, H: h}, c)
}

// Layout stacks the rows.
func (f *Filmstrip) Layout(b render.Rect) {
	f.SetBounds(b)
	y := b.Y
	for _, r := range f.rows {
		h := r.height(b.W)
		r.Layout(render.Rect{X: b.X, Y: y, W: b.W, H: h})
		y += h
	}
}

// Draw paints the rows that show.
func (f *Filmstrip) Draw(s canvas.Surface) {
	core.DrawChildrenClipped(s, f.Bounds(), f.Children())
}

// height is a row's: the picture, the name and the space around them.
func (r *filmRow) height(w int) int {
	pad := theme.Active().Tokens.Space(filmPadUnits)
	return heightFor(w-2*pad) + r.name.Measure(render.Constraints{MaxW: w - 2*pad}).H + 3*pad
}

func (r *filmRow) Measure(c render.Constraints) render.Size {
	return render.Size{W: c.MaxW, H: r.height(c.MaxW)}
}

func (r *filmRow) Layout(b render.Rect) {
	r.SetBounds(b)
	pad := theme.Active().Tokens.Space(filmPadUnits)
	w := max(1, b.W-2*pad)
	h := heightFor(w)
	r.picture.Layout(render.Rect{X: b.X + pad, Y: b.Y + pad, W: w, H: h})
	r.name.Layout(render.Rect{X: b.X + pad, Y: b.Y + 2*pad + h, W: w, H: max(1, b.H-h-3*pad)})
}

// Draw paints the row's wash and its children. The selected row is marked by
// its fill alone.
func (r *filmRow) Draw(s canvas.Surface) {
	tk := theme.Active().Tokens
	b := r.Bounds()
	radius := theme.ShapeRadius(render.Soft, b.W, b.H)
	switch {
	case r.index == r.strip.selected:
		render.DrawRoundedFilled(s, b, radius, render.ApplyStateLayer(tk.Surface, tk.Primary, render.StateSelectedOpacity))
	case r.hovered:
		render.DrawRoundedFilled(s, b, radius, render.HoverColor(tk.Surface))
	}
	core.DrawChildrenClipped(s, b, r.Children())
}
