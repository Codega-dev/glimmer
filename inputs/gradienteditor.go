package inputs

import (
	"image/color"
	"math"
	"sort"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const (
	gradientPreviewSizeMult = 14 // preview square edge
	gradientStopWMult       = 11 // stop swatch width
	gradientStopHMult       = 7  // stop swatch height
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

// stopRow is one stop's row in the editor: the stop swatch, an offset field
// (0–100 percent) and a remove button. Rows live in the editor sorted by
// offset; their widgets are built once in Go (wire() / SetGradient) and
// reused across reorders, so a focused field survives its row moving.
type stopRow struct {
	stop   render.GradientStop
	widget *core.BaseWidget
	swatch *core.BaseWidget
	offset *NumberInput
	remove *Button
}

// GradientEditor edits a linear render.Gradient: a sorted list of colour
// stops — each a swatch (clicking it opens the [ColorPickerDialog] for that
// stop), an offset field and a remove button — an "Add stop" button that
// inserts a midpoint stop, and an angle field (0–359 degrees, wrapping)
// beside the Vertical/Horizontal presets (180/90), above a live preview.
// There is no inline colour wheel.
//
// It is exactly as expressive as render.Gradient — linear, any number of
// stops, any angle — and reads/writes the classic two-stop Start/End +
// Direction shorthand whenever the state is one. MUI has no gradient
// control, so this is glimmer's own; the host property panel composes it for
// the Background "gradient" mode.
//
// **invariant:** the rows are always sorted by offset (stable, so equal
// offsets keep their order), and the Gradient returned by Gradient() — and
// the value carried by every Changed publication — always reflects the
// current stops and angle. An edit that leaves the gradient unchanged
// publishes nothing.
type GradientEditor struct {
	*core.BaseWidget

	rows  []*stopRow // sorted by stop.Offset, stable
	angle float64    // degrees, wrapped to [0, 360)

	// startSw/endSw are handles to the first/last row's swatch — the
	// two-stop shorthand's endpoints, kept for the paint regressions.
	startSw *core.BaseWidget
	endSw   *core.BaseWidget

	rowsWidget *core.BaseWidget
	addBtn     *Button
	dir        *ButtonGroup
	angleField *NumberInput
	preview    *gradientSwatch
	picker     *ColorPickerDialog
	rowSeq     int

	loading bool // suppresses Changed while SetGradient loads a value
	syncing bool // suppresses field handlers while the UI is re-synced from the model
	last    render.Gradient
	changed core.Publisher[render.Gradient]
}

// NewGradientEditor builds the editor seeded with a theme-derived gradient
// from Build() (the gradient_editor.glimmer.go declaration) and wires its
// behaviour. Call SetGradient to load an existing value.
func NewGradientEditor(id string) *GradientEditor {
	tok := theme.Active().Tokens
	g := &GradientEditor{BaseWidget: core.NewBaseWidget(id)}
	g.rows = []*stopRow{
		{stop: render.GradientStop{Offset: 0, Color: tok.Primary}},
		{stop: render.GradientStop{Offset: 1, Color: tok.SurfaceHighest}},
	}
	g.angle = 180
	g.SetSelf(g)
	g.Build()
	g.wire()
	g.commit()
	return g
}

// wire resolves the widgets Build() declared — by their fixed ids — into
// the struct's fields, joins the custom-drawn preview and the stop rows
// Build() cannot declare, and attaches the behaviour.
func (g *GradientEditor) wire() {
	id := g.ID()
	g.preview = newGradientSwatch(id + "_preview")
	g.InsertChild(g.preview, 0)

	g.rowsWidget = core.FindByID(g, id+"_stops").(*core.BaseWidget)
	g.buildRowWidgets()

	g.addBtn = core.FindByID(g, id+"_add").(*Button)
	g.addBtn.SubscribeClicked(func() { g.addStop() })

	g.dir = core.FindByID(g, id+"_dir").(*ButtonGroup)
	g.dir.AllowNone = true
	g.dir.SubscribeChanged(g.dirChanged)

	g.angleField = core.FindByID(g, id+"_angle").(*NumberInput)
	g.angleField.SubscribeChanged(func(v float64) {
		if g.syncing {
			return
		}
		g.setAngle(v)
	})
	g.syncAngleUI()
}

// buildRowWidgets creates the row widgets for the current stops, fills the
// rows container and syncs the remove-button visibility.
func (g *GradientEditor) buildRowWidgets() {
	for _, r := range g.rows {
		g.newStopRow(r)
		g.rowsWidget.AddChild(r.widget)
	}
	g.syncRemoveVisibility()
	g.syncStopHandles()
}

// syncStopHandles repoints the startSw/endSw shorthand handles at the
// first/last row's swatch.
func (g *GradientEditor) syncStopHandles() {
	if len(g.rows) == 0 {
		g.startSw, g.endSw = nil, nil
		return
	}
	g.startSw = g.rows[0].swatch
	g.endSw = g.rows[len(g.rows)-1].swatch
}

// newStopRow builds one stop's row — swatch, offset field, remove button —
// and styles the swatch. The row's widgets belong to r from here on.
func (g *GradientEditor) newStopRow(r *stopRow) {
	id := g.ID() + "_row" + strconv.Itoa(g.rowSeq)
	g.rowSeq++
	row := core.NewBaseWidget(id)
	row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	row.SetLayoutCrossAlign(core.AlignCenter)

	sw := g.newStopSwatch(id+"_swatch", r)
	row.AddChild(sw)

	off := NewNumberInput(id + "_offset")
	off.SetRange(0, 100)
	off.SetSuffix("%")
	off.SetSize(theme.TextInputSizeSmall)
	off.SetValue(r.stop.Offset * 100)
	off.SubscribeChanged(func(v float64) {
		if g.syncing {
			return
		}
		g.setStopOffset(r, v/100)
	})
	row.AddChild(off)

	rm := NewButton(id+"_remove", "")
	catalog.ApplyVariant(rm, "Button", "Icon")
	rm.SetIconName("close")
	rm.SetSize(theme.ButtonSizeSmall)
	rm.SubscribeClicked(func() { g.removeStop(r) })
	row.AddChild(rm)

	r.widget, r.swatch, r.offset, r.remove = row, sw, off, rm
	g.styleSwatch(sw, r.stop.Color)
}

// newStopSwatch builds a clickable stop swatch; clicking opens the colour
// picker dialog for that stop.
func (g *GradientEditor) newStopSwatch(id string, r *stopRow) *core.BaseWidget {
	s := core.NewBaseWidget(id)
	s.SetSelf(s)
	s.SetFixedSize(gradientStopW(), gradientStopH())
	s.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft {
			return
		}
		g.openStopPicker(r)
		ev.Handled = true
	}
	return s
}

// openStopPicker shows the colour picker seeded to the stop's current colour
// and, on OK, commits the chosen colour to that stop. Gradient stops are
// literal colours (render.Gradient carries no token), so token linking is
// disabled.
func (g *GradientEditor) openStopPicker(r *stopRow) {
	if g.picker == nil {
		g.picker = NewColorPickerDialog(g.ID() + "_picker")
		g.picker.AllowLink = false
	}
	g.picker.Open(g, r.stop.Color, func(c color.RGBA) { g.commitStopColor(r, c) })
}

// commitStopColor commits a stop colour (from the picker), repaints its
// swatch and publishes when the gradient changed.
func (g *GradientEditor) commitStopColor(r *stopRow, c color.RGBA) {
	r.stop.Color = c
	g.styleSwatch(r.swatch, c)
	g.commit()
}

// setStop commits a colour to the first (start) or last (end) stop — the
// two-stop shorthand's entry point, for callers that address stops by
// position rather than by row.
func (g *GradientEditor) setStop(end bool, c color.RGBA) {
	if len(g.rows) == 0 {
		return
	}
	r := g.rows[0]
	if end {
		r = g.rows[len(g.rows)-1]
	}
	g.commitStopColor(r, c)
}

// styleSwatch paints one stop swatch from its colour.
func (g *GradientEditor) styleSwatch(sw *core.BaseWidget, col color.RGBA) {
	tk := theme.Active().Tokens
	bg := col
	border := tk.OutlineVariant
	radius := theme.ShapeRadius(sw.Shape(), gradientStopW(), gradientStopH())
	sw.SetDerivedStyle(&render.Style{BackgroundColor: &bg, BorderColor: &border, BorderWidth: 1, BorderRadius: radius})
}

// setStopOffset moves a stop to a new offset (0–1), re-sorts the rows
// (stable) and publishes when the gradient changed.
func (g *GradientEditor) setStopOffset(r *stopRow, off float64) {
	if off < 0 {
		off = 0
	}
	if off > 1 {
		off = 1
	}
	r.stop.Offset = off
	g.sortRows()
	g.syncStopHandles()
	g.syncRowOrder()
	g.commit()
}

// sortRows keeps the rows sorted by offset, stably: equal offsets keep
// their relative order.
func (g *GradientEditor) sortRows() {
	sort.SliceStable(g.rows, func(i, j int) bool {
		return g.rows[i].stop.Offset < g.rows[j].stop.Offset
	})
}

// syncRowOrder re-orders the row widgets inside the rows container to match
// the sorted rows. The widgets are reused, not rebuilt.
func (g *GradientEditor) syncRowOrder() {
	// Detach, not clear: the row widgets are reused below, not rebuilt.
	g.rowsWidget.DetachChildren()
	for _, r := range g.rows {
		g.rowsWidget.AddChild(r.widget)
	}
}

// addStop inserts a stop halfway between the last two stops, with their
// midpoint colour, and publishes when the gradient changed.
func (g *GradientEditor) addStop() {
	if len(g.rows) < 2 {
		return
	}
	a := g.rows[len(g.rows)-2].stop
	b := g.rows[len(g.rows)-1].stop
	r := &stopRow{stop: render.GradientStop{
		Offset: (a.Offset + b.Offset) / 2,
		Color:  mixGradientColors(a.Color, b.Color),
	}}
	g.rows = append(g.rows, r)
	g.sortRows()
	g.newStopRow(r)
	g.syncStopHandles()
	g.syncRowOrder()
	g.syncRemoveVisibility()
	g.commit()
}

// removeStop removes a stop's row. It is a no-op while only two stops
// remain — the remove buttons are hidden then, and the editor never drops
// below the two-stop shorthand.
func (g *GradientEditor) removeStop(r *stopRow) {
	if len(g.rows) <= 2 {
		return
	}
	g.rowsWidget.RemoveChild(r.widget)
	for i, x := range g.rows {
		if x == r {
			g.rows = append(g.rows[:i], g.rows[i+1:]...)
			break
		}
	}
	g.syncStopHandles()
	g.syncRemoveVisibility()
	g.commit()
}

// syncRemoveVisibility hides the remove buttons while only two stops remain
// (contributing.md "No dead controls") and shows them otherwise.
func (g *GradientEditor) syncRemoveVisibility() {
	hide := len(g.rows) <= 2
	for _, r := range g.rows {
		r.remove.SetVisible(!hide)
	}
}

// dirChanged maps the Vertical/Horizontal presets to 180/90 degrees. A -1
// arrival is a re-click clearing the AllowNone rail: heal it to the preset
// the current angle selects — nothing changes, nothing publishes.
func (g *GradientEditor) dirChanged(idx int) {
	if g.syncing {
		return
	}
	switch idx {
	case 0:
		g.setAngle(180)
	case 1:
		g.setAngle(90)
	default:
		g.syncSegments()
	}
}

// setAngle sets the gradient angle (wrapped to 0–359), re-syncs the UI and
// publishes when the gradient changed.
func (g *GradientEditor) setAngle(a float64) {
	a = wrapGradientAngle(a)
	if a == g.angle {
		return
	}
	g.angle = a
	g.syncAngleUI()
	g.commit()
}

// syncAngleUI re-syncs the presets and the angle field from the model angle.
func (g *GradientEditor) syncAngleUI() {
	g.syncSegments()
	g.syncing = true
	g.angleField.SetValue(g.angle)
	g.syncing = false
}

// syncSegments selects the preset the angle names: 180 → Vertical, 90 →
// Horizontal, anything else → none.
func (g *GradientEditor) syncSegments() {
	switch {
	case g.angle == 180:
		g.dir.SetActive(0)
	case g.angle == 90:
		g.dir.SetActive(1)
	default:
		g.dir.SetActive(-1)
	}
}

// wrapGradientAngle wraps an angle into [0, 360) degrees.
func wrapGradientAngle(a float64) float64 {
	a = math.Mod(a, 360)
	if a < 0 {
		a += 360
	}
	return a
}

// Gradient assembles the current editor state into a render.Gradient. Two
// stops at offsets 0 and 1 with a 180/90 degree angle come back as the
// two-stop shorthand (Start/End/Direction, no Stops) so existing consumers
// see the values they always have; anything else carries the stop list and
// the angle (Start/End mirror the first/last stop).
func (g *GradientEditor) Gradient() render.Gradient {
	stops := make([]render.GradientStop, len(g.rows))
	for i, r := range g.rows {
		stops[i] = r.stop
	}
	if len(stops) == 2 && stops[0].Offset == 0 && stops[1].Offset == 1 {
		if g.angle == 180 {
			return render.Gradient{Start: stops[0].Color, End: stops[1].Color, Direction: "vertical"}
		}
		if g.angle == 90 {
			return render.Gradient{Start: stops[0].Color, End: stops[1].Color, Direction: "horizontal"}
		}
	}
	return render.Gradient{
		Start: stops[0].Color,
		End:   stops[len(stops)-1].Color,
		Stops: stops,
		Angle: g.angle,
	}
}

// SetGradient loads grad into the editor without emitting Changed (it's a
// load, not a user edit). A gradient carrying Stops loads that stop list
// (sorted, stable) and its angle; the shorthand loads as Start@0, End@1 with
// the direction's angle (vertical 180, horizontal 90).
func (g *GradientEditor) SetGradient(grad render.Gradient) {
	g.loading = true
	stops := grad.Stops
	if len(stops) == 0 {
		stops = []render.GradientStop{
			{Offset: 0, Color: grad.Start},
			{Offset: 1, Color: grad.End},
		}
		g.angle = 180
		if grad.Direction == "horizontal" {
			g.angle = 90
		}
	} else {
		loaded := make([]render.GradientStop, len(stops))
		copy(loaded, stops)
		stops = loaded
		g.angle = wrapGradientAngle(grad.Angle)
	}
	for _, r := range g.rows {
		if r.widget != nil {
			g.rowsWidget.RemoveChild(r.widget)
		}
	}
	g.rows = nil
	for _, s := range stops {
		g.rows = append(g.rows, &stopRow{stop: s})
	}
	g.sortRows()
	g.buildRowWidgets()
	g.syncAngleUI()
	g.loading = false
	g.last = g.Gradient()
	g.refreshPreview()
}

// SubscribeChanged registers fn for gradient-change notifications. Returns
// an unsubscribe handle.
func (g *GradientEditor) SubscribeChanged(fn func(render.Gradient)) func() {
	return g.changed.Subscribe(fn)
}

// commit refreshes the preview and publishes the assembled gradient when it
// differs from the last published (or loaded) value. An edit that leaves the
// gradient unchanged publishes nothing.
func (g *GradientEditor) commit() {
	g.refreshPreview()
	if g.loading {
		return
	}
	next := g.Gradient()
	if gradientsEqual(next, g.last) {
		return
	}
	g.last = next
	g.changed.Publish(next)
}

// gradientsEqual compares two gradients by value: render.Gradient carries a
// slice, so == is not enough.
func gradientsEqual(a, b render.Gradient) bool {
	if a.Start != b.Start || a.End != b.End || a.Direction != b.Direction || a.Angle != b.Angle {
		return false
	}
	if len(a.Stops) != len(b.Stops) {
		return false
	}
	for i := range a.Stops {
		if a.Stops[i].Offset != b.Stops[i].Offset || a.Stops[i].Color != b.Stops[i].Color {
			return false
		}
	}
	return true
}

// mixGradientColors averages two stop colours channel-wise.
func mixGradientColors(a, b color.RGBA) color.RGBA {
	return color.RGBA{
		R: (a.R + b.R) / 2,
		G: (a.G + b.G) / 2,
		B: (a.B + b.B) / 2,
		A: (a.A + b.A) / 2,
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
