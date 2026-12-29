package theme

import "github.com/ricochet2200/glimmer/render"

// With runs fn with t as the active theme and uiScale as the UI scale, and then
// puts both back. It is for drawing one thing in a look of its own inside a
// window that keeps its theme: a slide is ink on white in a dark app, and a
// page preview is laid out at the scale of paper.
//
// No theme hook runs, since nothing in the window changes. fn must build and
// draw what it needs before it returns; a widget of the window must not be
// laid out in it, or it would keep sizes of the other scale. t should have been
// built at uiScale (themes build at render.UIScale), which With lets a caller
// do too.
func With(t *Theme, uiScale float64, fn func()) {
	prev, scale := activeTheme, render.UIScale()
	defer func() {
		render.SetUIScale(scale)
		activeTheme = prev
		bindUITextSizes(prev)
	}()
	render.SetUIScale(uiScale)
	activeTheme = t
	bindUITextSizes(t)
	fn()
}
