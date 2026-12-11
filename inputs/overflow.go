package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// overflowTip owns "fit this single line to availW with an ellipsis,
// remember whether anything was dropped, and show the full text in a plain
// ToolTip while the anchor is hovered". It builds on
// render.FitUITextWithEllipsis and ToolTip — no new painting, no second
// ellipsis fitter. Label and TextInput both route their resting ellipsis
// through here, so there is exactly one ellipsis-and-hover implementation
// in inputs.
//
// **invariant:** tip is nil until the first dropped string — a widget whose
// text fits never creates one.
// **invariant:** tip.Text always equals the most recent full string while
// dropped; fitted/sync never edit the widget's value, only the drawn copy.
// **invariant:** visibility is driven solely by the anchor's hover wiring
// (AttachToolTip) and the tooltip's own Update; fitted/sync never show the
// tip directly, only hide it when the text fits again.
// **invariant:** a non-empty declared text (Button.Tooltip, via declare)
// wins: tip.Text is declared and the fit paths neither retrack nor hide it,
// so one tooltip shows at a time. With declared empty the tip is muted
// whenever nothing is dropped — hovering a fitting, undeclared anchor shows
// nothing.
type overflowTip struct {
	tip      *ToolTip
	full     string
	dropped  bool
	declared string
}

// declare installs text as the anchor's own hover text, overriding the
// overflow text while non-empty. A non-empty text lazily creates the tip the
// same way a first dropped string does; an empty text never creates one and
// hands a live tip back to the overflow rule (the full string while dropped,
// muted otherwise).
func (o *overflowTip) declare(anchor core.Widget, text string) {
	o.declared = text
	if o.tip == nil {
		if text == "" {
			return
		}
		o.tip = AttachToolTip(anchor, text)
		anchor.AddChild(o.tip)
	}
	o.retrack()
}

// retrack points a live tip at what it should show now: the declared text
// when set, else the full string, muted (and closed) unless it was dropped.
func (o *overflowTip) retrack() {
	if o.tip == nil {
		return
	}
	if o.declared != "" {
		o.tip.Text = o.declared
		o.tip.muted = false
		return
	}
	o.tip.Text = o.full
	o.tip.muted = !o.dropped
	if o.tip.muted {
		o.tip.Close()
	}
}

// fittedWith is fitted with an explicit ellipsis fitter: it returns full fitted
// to availW with fit, remembering whether anything was dropped. fitted routes
// through it with the default UI-face fitter; labels with a text style pass a
// face-aware fitter so the trimmed string matches the face that paints it.
// See fitted for the tooltip and width contract.
func (o *overflowTip) fittedWith(anchor core.Widget, full string, availW int, fit func(string, int) string) string {
	if availW <= 0 {
		o.sync(full)
		return full
	}
	fitted := fit(full, availW)
	o.full = full
	o.dropped = fitted != full
	if o.dropped && o.tip == nil {
		o.tip = AttachToolTip(anchor, full)
		anchor.AddChild(o.tip)
	}
	o.retrack()
	return fitted
}

// fitted returns full fitted to availW, remembering whether anything was
// dropped. The first dropped string lazily creates the tooltip via
// AttachToolTip and hosts it beneath the anchor (the way AttachToolTip's
// callers host theirs); later calls only retrack its text. A fitting string
// hides and mutes a live tooltip — hovering a fitting widget must show
// nothing — unless a declared text owns it (see declare), but
// never detaches it. A non-positive availW proves nothing about the fit, so
// it reports the full string as fitting rather than dropping everything on
// a widget with no width yet.
func (o *overflowTip) fitted(anchor core.Widget, full string, availW int) string {
	return o.fittedWith(anchor, full, availW, render.FitUITextWithEllipsis)
}

// sync records full as fitting: after the widget's text changed outside the
// draw path (SetText / SetPlaceholder), and on the draw path when a
// composer's own content (chips) shows everything. The tooltip — when one
// exists — follows the new text and hides, so a stale full string is never
// shown on hover. It never creates a tooltip; only fitted() or noteDropped()
// may do that, once something is known to be hidden.
func (o *overflowTip) sync(full string) {
	o.full = full
	o.dropped = false
	o.retrack()
}

// noteDropped records an externally-composed full string as dropped without
// fitting it against availW — for a composer whose value area is filled by
// its own content (ComboBox ChipDisplay chips) that already overflowed the
// box, leaving no width to fit against. An empty full clears back to
// fitting, the way sync does.
func (o *overflowTip) noteDropped(anchor core.Widget, full string) {
	if full == "" {
		o.sync(full)
		return
	}
	o.full = full
	o.dropped = true
	if o.tip == nil {
		o.tip = AttachToolTip(anchor, full)
		anchor.AddChild(o.tip)
	}
	o.retrack()
}

// droppedNow reports whether the last fitted/sync call dropped text.
func (o *overflowTip) droppedNow() bool { return o.dropped }
