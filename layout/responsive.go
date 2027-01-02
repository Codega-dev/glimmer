package layout

import (
	"sort"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// Responsive picks one child subtree based on the constraint width supplied to
// Measure. Configure it with Below(maxWidth, child) entries and a Default
// child. At measurement time the first entry whose maxWidth >= c.MaxW wins;
// if none match (or c.MaxW is 0/unbounded), the default child is used. Only
// the active child appears in Children(), so the dispatcher and renderer only
// see the active subtree for the current frame.
//
// **invariant:** active is first set by Measure or Layout; after the first
// Layout only Layout changes it. measuredFor equals the MaxW from the most
// recent Measure, or -1 before any Measure has run.
type Responsive struct {
	*core.BaseWidget
	cases       []responsiveCase
	fallback    core.Widget
	active      core.Widget
	measuredFor int // last MaxW used to resolve active; -1 = none
	laidOut     bool
}

type responsiveCase struct {
	maxWidth int
	child    core.Widget
}

func NewResponsive(id string) *Responsive {
	r := &Responsive{
		BaseWidget:  core.NewBaseWidget(id),
		measuredFor: -1,
	}
	return r
}

// Below registers child as the chosen subtree when c.MaxW is less than or
// equal to maxWidth. Calls are chainable and order-independent: entries are
// kept sorted ascending by maxWidth so resolution is deterministic.
func (r *Responsive) Below(maxWidth int, child core.Widget) *Responsive {
	if child == nil {
		return r
	}
	child.SetParent(r)
	r.cases = append(r.cases, responsiveCase{maxWidth: maxWidth, child: child})
	sort.SliceStable(r.cases, func(i, j int) bool {
		return r.cases[i].maxWidth < r.cases[j].maxWidth
	})
	r.invalidateActive()
	return r
}

// Default registers the child to use when no Below entry matches the current
// constraint width.
func (r *Responsive) Default(child core.Widget) *Responsive {
	if r.fallback != nil {
		r.fallback.SetParent(nil)
	}
	r.fallback = child
	if child != nil {
		child.SetParent(r)
	}
	r.invalidateActive()
	return r
}

// AddChild on a Responsive is a no-op. Use Below or Default instead so the
// container can decide which subtree is active.
func (r *Responsive) AddChild(_ core.Widget) {}

// RemoveChild on a Responsive is a no-op for the same reason.
func (r *Responsive) RemoveChild(_ core.Widget) {}

// Children returns the currently-active subtree (or nothing if unresolved).
// The dispatcher and the default Draw walk only this slice, so inactive
// subtrees do not receive events or get painted.
func (r *Responsive) Children() []core.Widget {
	if r.active == nil {
		return nil
	}
	return []core.Widget{r.active}
}

// AllChildren returns every registered subtree, so that [core.FindByID] and
// unmount reach the inactive ones. The active one comes first: when two
// subtrees use the same id, a lookup finds the one that shows.
func (r *Responsive) AllChildren() []core.Widget {
	all := r.Children()
	for _, c := range r.cases {
		if c.child != r.active {
			all = append(all, c.child)
		}
	}
	if r.fallback != nil && r.fallback != r.active {
		all = append(all, r.fallback)
	}
	return all
}

// Active returns the currently selected child. May be nil before the first
// Measure pass.
func (r *Responsive) Active() core.Widget { return r.active }

// resolve picks the appropriate child for the supplied MaxW and returns it.
// Selection rule: first case whose maxWidth >= maxW wins (cases are sorted
// ascending). A maxW of 0 (unbounded) always falls through to fallback.
func (r *Responsive) resolve(maxW int) core.Widget {
	if maxW > 0 {
		for _, c := range r.cases {
			if c.maxWidth >= maxW {
				return c.child
			}
		}
	}
	return r.fallback
}

func (r *Responsive) invalidateActive() {
	r.measuredFor = -1
	r.laidOut = false
	r.Repaint()
}

func (r *Responsive) setActive(w core.Widget) {
	if r.active == w {
		return
	}
	r.active = w
	r.Repaint()
}

func (r *Responsive) Measure(c render.Constraints) render.Size {
	chosen := r.resolve(c.MaxW)
	if !r.laidOut {
		r.setActive(chosen)
		r.measuredFor = c.MaxW
	} else if r.active != nil {
		chosen = r.active
	}
	if chosen == nil {
		return r.ClampToHints(render.Size{}, c)
	}
	return chosen.Measure(c)
}

func (r *Responsive) Layout(rect render.Rect) {
	r.SetBounds(rect)
	r.laidOut = true
	// Re-resolve in case Layout is called without a fresh Measure pass.
	if r.active == nil || r.measuredFor != rect.W {
		r.setActive(r.resolve(rect.W))
		r.measuredFor = rect.W
	}
	if r.active != nil {
		r.active.Layout(rect)
	}
}

func (r *Responsive) Draw(s canvas.Surface) {
	if r.active == nil {
		return
	}
	r.active.Draw(s)
}
