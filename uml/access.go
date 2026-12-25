package uml

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
)

// readOnlyNow reports whether the diagram is effectively read-only: its own
// ReadOnly flag, or an ancestor's AccessRead. Access never writes ReadOnly
// and never calls the inner graph's SetReadOnly.
func (d *Diagram) readOnlyNow() bool {
	return d.ReadOnly || core.EffectiveAccess(d) == core.AccessRead
}

// syncRead rebuilds node widgets and package flags when the effective read
// state has changed since the last build, in either direction. It is called
// first by Measure, Layout, Draw and the drop handlers.
func (d *Diagram) syncRead() {
	if eff := d.readOnlyNow(); eff != d.builtRead {
		d.rebuildRead(eff)
	}
}

// rebuildRead applies the read mode eff to the FAB, the graph's FitWidth
// and every class and package. It never touches d.ReadOnly or the inner
// graph's ReadOnly; callers that change those do so themselves.
func (d *Diagram) rebuildRead(eff bool) {
	d.builtRead = eff
	d.graph.FitWidth = eff
	if eff {
		if d.isChild(d.fab) {
			d.DetachChild(d.fab)
		}
	} else if !d.isChild(d.fab) {
		if d.panel != nil {
			d.DetachChild(d.panel)
		}
		d.AddChild(d.fab)
		if d.panel != nil {
			d.AddChild(d.panel)
		}
	}
	for id, c := range d.classes {
		d.resizeClass(id, *c)
	}
	for id, p := range d.packages {
		if n := d.graph.Node(id); n != nil {
			n.W, n.H = d.packageSize()
			n.ZBack, n.Container = eff, eff
			d.graph.SetNodeWidget(id, d.packageWidget(*p))
			d.graph.InvalidateNodeSize(id)
		}
	}
	d.Repaint()
}

func (d *Diagram) isChild(w core.Widget) bool {
	for _, ch := range d.Children() {
		if ch == w {
			return true
		}
	}
	return false
}

// Draw syncs the read state, then draws as the base widget.
func (d *Diagram) Draw(s canvas.Surface) {
	d.syncRead()
	d.BaseWidget.Draw(s)
}
