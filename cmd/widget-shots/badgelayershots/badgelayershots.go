// Package badgelayershots provides BadgeLayer shot factories for the
// widget-shots binary. BadgeLayer annotates widgets it does not own, so a
// useful shot needs a scene with several differently-sized targets — some
// marked, some deliberately not.
package badgelayershots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one BadgeLayer configuration.
type Shot struct {
	Name string
	W, H int
	Make func() core.Widget
}

// placed is a fixed-position host: children sit at the rects given, relative to
// the host's origin. The layer's placement is what's under test, so the scene
// beneath it must be exactly reproducible rather than at the mercy of a layout
// algorithm. Local to this suite, like badgeshots' paddedWrap.
type placed struct {
	*core.BaseWidget
	kids  []core.Widget
	rects []render.Rect
}

func newPlaced() *placed {
	return &placed{BaseWidget: core.NewBaseWidget("scene")}
}

func (p *placed) add(w core.Widget, r render.Rect) core.Widget {
	w.SetParent(p)
	p.kids = append(p.kids, w)
	p.rects = append(p.rects, r)
	return w
}

func (p *placed) Children() []core.Widget { return p.kids }

func (p *placed) Measure(c render.Constraints) render.Size {
	return render.Size{W: c.MaxW, H: c.MaxH}
}

func (p *placed) Layout(r render.Rect) {
	p.SetBounds(r)
	for i, k := range p.kids {
		q := p.rects[i]
		k.Layout(render.Rect{X: r.X + q.X, Y: r.Y + q.Y, W: q.W, H: q.H})
	}
}

func (p *placed) Draw(s canvas.Surface) {
	for _, k := range p.kids {
		k.Draw(s)
	}
}

func count(id string, n int) *inputs.Badge {
	b := inputs.NewBadge(id)
	b.SetCount(n)
	return b
}

func dot(id string) *inputs.Badge {
	b := inputs.NewBadge(id)
	b.SetDot()
	return b
}

// scene builds the standard demo: five targets, four of them marked, covering a
// single-digit count, a two-digit count (which widens the pill), a dot, an
// unmarked control, and a mark close enough to the right edge to prove the
// badge still lands inside the layer.
//
// pillFirst marks the Pill-shaped chip first, so the hover shot outlines a
// stadium rather than a rounded rectangle — that is what proves the outline
// follows each target's own shape role instead of a fixed one.
func scene(pillFirst bool) *inputs.BadgeLayer {
	p := newPlaced()

	saveBtn := inputs.NewButton("save", "Save")
	saveBtn.SetVariant(theme.ButtonFilled)
	save := p.add(saveBtn, render.Rect{X: 24, Y: 24, W: 120, H: 36})
	exportBtn := inputs.NewButton("export", "Export")
	exportBtn.SetVariant(theme.ButtonFilled)
	p.add(exportBtn, render.Rect{X: 24, Y: 84, W: 120, H: 36})
	chip := p.add(inputs.NewChip("chip", "spacing"), render.Rect{X: 24, Y: 148, W: 110, H: 32})
	panel := p.add(inputs.NewContainer("panel"), render.Rect{X: 210, Y: 24, W: 150, H: 84})
	edgeBtn := inputs.NewButton("edge", "Edge")
	edgeBtn.SetVariant(theme.ButtonFilled)
	edge := p.add(edgeBtn, render.Rect{X: 376, Y: 196, W: 120, H: 36})

	l := inputs.NewBadgeLayer("badgelayer", p)
	if pillFirst {
		l.Mark(chip, count("b-chip", 12), nil)
		l.Mark(save, count("b-save", 1), nil)
	} else {
		l.Mark(save, count("b-save", 1), nil)
		l.Mark(chip, count("b-chip", 12), nil)
	}
	l.Mark(panel, dot("b-panel"), nil)
	l.Mark(edge, count("b-edge", 3), nil)
	return l
}

// All returns every BadgeLayer shot.
func All() []Shot {
	return []Shot{
		{Name: "badgelayer", W: 520, H: 260, Make: func() core.Widget { return scene(false) }},
		// The hover outline is the affordance that ties a badge to its subject,
		// so it needs its own shot — it is invisible in the resting state.
		{Name: "badgelayer-hover", W: 520, H: 260, Make: func() core.Widget {
			l := scene(false)
			l.SetShotState(catalog.ShotHover)
			return l
		}},
		// Same affordance on a Pill target: the outline must trace a stadium,
		// not the rounded rectangle a fixed shape role would give it.
		{Name: "badgelayer-hover-pill", W: 520, H: 260, Make: func() core.Widget {
			l := scene(true)
			l.SetShotState(catalog.ShotHover)
			return l
		}},
	}
}
