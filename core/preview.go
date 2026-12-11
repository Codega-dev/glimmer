package core

// Previewable is implemented by widgets that can fill themselves with
// representative sample data for design-time rendering — so the host (and
// the validation harness) can see, and check, a data-driven widget as it will
// appear once bound, rather than as an empty skeleton. It is a deliberately
// opt-in seam: the vast majority of library widgets are content-agnostic and
// never implement it. The data-driven ones (Tree and its Table/List kin) do.
//
// **invariant:** Preview is a design-time-only affordance and idempotent —
// calling it on a widget that already holds data is a no-op, and the generated
// production app never calls it (it binds real data through Build/bindData).
// It mutates only the widget's own display state; it writes nothing back to
// the document model and emits nothing into saved source.
type Previewable interface {
	Preview()
}

// PreviewTree populates every Previewable widget in the tree rooted at w with
// its sample data. A parent is populated before its children are visited, so a
// widget whose Preview builds new children has those children walked too.
// Widgets that don't implement Previewable are passed through untouched. Safe
// to call more than once — Preview is idempotent per its invariant.
func PreviewTree(w Widget) {
	if w == nil {
		return
	}
	if p, ok := w.(Previewable); ok {
		p.Preview()
	}
	for _, c := range w.Children() {
		PreviewTree(c)
	}
}
