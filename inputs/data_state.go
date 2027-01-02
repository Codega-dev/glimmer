package inputs

import (
	"image"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// DataErrorText is the line every widget with a source shows when its fetch
// fails. DataRetryLabel is the label of the button that asks the source
// again. Widgets with room for a line show both; widgets without room show
// only the compact icon form, whose hover text is DataErrorText.
const (
	DataErrorText   = "Could not load data."
	DataRetryLabel  = "Try again"
	DataLoadingText = "Loading"
)

// fetchWaiting reports whether f is in the waiting state with no data held
// yet — the first-answer wait, where a waiting picture belongs. A reload
// keeps the held rows painted, so it never qualifies.
func fetchWaiting(f *data.FetchState) bool {
	st, _ := f.Get()
	return st == data.StateWaiting
}

// fetchFailed reports whether f's last fetch answered with an error.
func fetchFailed(f *data.FetchState) bool {
	st, _ := f.Get()
	return st == data.StateFailed
}

// DataError is the shared failed-fetch widget: the error line and a
// "Try again" button. Widgets with room for a line own one and paint it in
// their body; widgets without room use its compact icon form instead. Its
// Build (data_error.glimmer.go) declares the two children; wire attaches
// the error tone, the hover text and the retry publication.
//
// **invariant:** the label shows DataErrorText and the button
// DataRetryLabel; the button's tooltip carries the fetch error's text.
type DataError struct {
	*core.BaseWidget

	label    *Label
	retry    *Button
	icon     *Button
	retryPub core.Publisher[struct{}]
}

// NewDataError builds a DataError. Its Build declares the line and the
// retry button; wire resolves them and attaches the error tone and the
// click publication.
func NewDataError(id string) *DataError {
	d := &DataError{BaseWidget: core.NewBaseWidget(id)}
	d.Build()
	d.wire()
	return d
}

// wire resolves the parts Build declared, applies the error tone, and
// attaches the retry publication.
func (d *DataError) wire() {
	d.label, _ = core.FindByID(d, d.ID()+"-line").(*Label)
	d.retry, _ = core.FindByID(d, d.ID()+"-retry").(*Button)
	d.icon, _ = core.FindByID(d, d.ID()+"-icon").(*Button)
	if d.label != nil {
		d.label.Typography = theme.UITextStyleBody
		d.label.TextColor = theme.TokenColor(theme.ColorError)
	}
	if d.retry != nil {
		d.retry.SubscribeClicked(func() { d.retryPub.Publish(struct{}{}) })
	}
	if d.icon != nil {
		d.icon.SubscribeClicked(func() { d.retryPub.Publish(struct{}{}) })
	}
	if d.icon != nil {
		d.icon.SetVariant(theme.ButtonIcon)
		d.icon.SetStartIcon(theme.IconError)
		d.icon.SetVisible(false)
	}
	d.SetLayout(layout.NewHorizontalLayout(0))
}

// SetText sets the line's text. The default is DataErrorText.
func (d *DataError) SetText(s string) {
	if d.label != nil {
		d.label.SetText(s)
	}
}

// SetError sets the button's tooltip to the fetch error's text, and the
// compact icon's hover text to the same. A nil error clears the tooltip.
func (d *DataError) SetError(err error) {
	if err == nil {
		if d.retry != nil {
			d.retry.SetTooltip("")
		}
		if d.icon != nil {
			d.icon.SetTooltip("")
		}
		return
	}
	if d.retry != nil {
		d.retry.SetTooltip(err.Error())
	}
	if d.icon != nil {
		d.icon.SetTooltip(err.Error())
	}
}

// SetIconTooltip sets the compact icon's hover text. The default is
// DataErrorText.
func (d *DataError) SetIconTooltip(s string) {
	if d.icon != nil {
		d.icon.SetTooltip(s)
	}
}

// SubscribeRetry registers fn to run each time the retry button is
// clicked. Returns a handle that unsubscribes fn when called.
func (d *DataError) SubscribeRetry(fn func()) func() {
	return d.retryPub.Subscribe(func(struct{}) { fn() })
}

// Draw paints the line and the retry button, laid out in the bounds the
// owner gave it. The compact icon is drawn separately by owners without
// room for a line.
func (d *DataError) Draw(s canvas.Surface) {
	d.BaseWidget.Draw(s)
}

// DrawIcon paints only the compact error icon, at the icon's laid-out
// bounds.
func (d *DataError) DrawIcon(s canvas.Surface) {
	if d.icon != nil {
		d.icon.Draw(s)
	}
}

// LayoutIcon lays the compact icon out in r and shows it.
func (d *DataError) LayoutIcon(r render.Rect) {
	if d.icon != nil {
		d.icon.SetVisible(true)
		d.icon.Layout(r)
	}
}

// HideIcon hides the compact icon again.
func (d *DataError) HideIcon() {
	if d.icon != nil {
		d.icon.SetVisible(false)
	}
}

// RetryButton returns the "Try again" button, for owners and tests that
// drive the retry through the control itself.
func (d *DataError) RetryButton() *Button { return d.retry }

// ErrorLabel returns the error line label, for owners that read the line.
func (d *DataError) ErrorLabel() *Label { return d.label }

// IconWidget returns the compact icon button, for owners that list it
// in their own Children.
func (d *DataError) IconWidget() *Button { return d.icon }

// bindDataError builds a DataError parented to parent and wires its retry
// (both the button and the compact icon) to retry. It is a package-level
// helper so widgets that own one build it without a NewDataError call in a
// method of their own type — the composition gate counts those.
func bindDataError(parent core.Widget, id string, retry func()) *DataError {
	d := NewDataError(id)
	d.SetParent(parent)
	d.SubscribeRetry(retry)
	return d
}

// IconBounds returns the compact icon's laid-out bounds.
func (d *DataError) IconBounds() render.Rect {
	if d.icon == nil {
		return render.Rect{}
	}
	return d.icon.Bounds()
}

// Children reports the line, the retry button and the compact icon, so
// the owner that lists this DataError in its own Children paints them
// through BaseWidget.Draw. Owners that lay the icon out themselves
// (compact form) keep it out of their Children and draw it directly.
func (d *DataError) Children() []core.Widget {
	return d.BaseWidget.Children()
}

// DrawDataSkeletonBar fills r with one skeleton bar, in the Skeleton
// widget's tone and motion at tick. Shared by the list-shaped widgets'
// waiting pictures.
func DrawDataSkeletonBar(s canvas.Surface, r render.Rect, tick int) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	s.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H), skeletonBarColor(theme.Active().Tokens, tick))
}

// DrawDataSkeletonRows fills area with up to count skeleton bars, one
// per rowH pitch, each barW wide starting at x, in the Skeleton tone.
// It is the shape every list-shaped waiting picture shares.
func DrawDataSkeletonRows(s canvas.Surface, area render.Rect, rowH, barW, count, tick int) {
	if rowH < 1 || count < 1 || barW <= 0 {
		return
	}
	for i := 0; i < count; i++ {
		y := area.Y + i*rowH
		if y+rowH > area.Y+area.H {
			break
		}
		DrawDataSkeletonBar(s, render.Rect{X: area.X, Y: y, W: barW, H: rowH}, tick+i*12)
	}
}
