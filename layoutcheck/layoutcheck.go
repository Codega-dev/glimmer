package layoutcheck

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// Tolerance is the largest vertical-centre difference, in pixels, that still
// counts as aligned. A difference above it is a finding.
const Tolerance = 2

// maxItemH is the tallest alignment box the rule judges: above it, a row's
// items are no longer "a single item" beside another single item.
const maxItemH = 64

// Finding is one misaligned pair: two single items in a horizontal row whose
// alignment-box centres differ by more than Tolerance.
type Finding struct {
	Parent    core.Widget
	First     core.Widget
	Second    core.Widget
	FirstBox  render.Rect
	SecondBox render.Rect
	Distance  int
}

// MisalignedRows walks the laid-out tree under root and reports every pair of
// single-line items in a horizontal row whose alignment-box centres differ by
// more than Tolerance pixels.
//
// The alignment box of an item is:
//   - a button's frame (its bounds);
//   - a field's bounds less its core.AlignBoxer insets;
//   - a TextPainter's single painted line: the run's Box shrunk to its
//     NaturalH, centred in the Box;
//   - any other widget's bounds.
//
// Skipped: text of more than one line, stacked text (icon-above labels),
// items taller than maxItemH, invisible widgets, and any widget on a
// diagram or graph canvas.
func MisalignedRows(root core.Widget) []Finding {
	if root == nil {
		return nil
	}
	var out []Finding
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if w == nil {
			return
		}
		if isCanvasWidget(w) {
			return
		}
		if isHorizontalRow(w) {
			out = append(out, rowFindings(w)...)
		}
		for _, c := range w.Children() {
			walk(c)
		}
	}
	walk(root)
	return out
}

// isCanvasWidget reports whether w is a diagram or graph canvas widget.
// The canvas owners are identified by their Go type: graphs.Graph and
// uml.Diagram, and the diagram/view drawing widgets (package name "view",
// whose type names are unexported). Those trees place shapes by canvas
// coordinates, not by row alignment, so nothing inside them is judged.
func isCanvasWidget(w core.Widget) bool {
	t := fmt.Sprintf("%T", w)
	switch {
	case strings.HasPrefix(t, "*graphs."), strings.HasPrefix(t, "*uml."), strings.HasPrefix(t, "*view."):
		return true
	}
	// A diagram/view sheet is a plain BaseWidget whose rows hold
	// *view.shapeNode widgets; the row is a canvas sheet, not a UI row.
	for _, c := range w.Children() {
		if strings.HasPrefix(fmt.Sprintf("%T", c), "*view.") {
			return true
		}
	}
	return false
}

func isHorizontalRow(w core.Widget) bool {
	_, ok := w.Base().LayoutEngine().(*layout.HorizontalLayout)
	return ok
}

func rowFindings(parent core.Widget) []Finding {
	kids := visibleChildren(parent)
	if len(kids) < 2 {
		return nil
	}
	for _, k := range kids {
		if isCanvasWidget(k) {
			return nil
		}
	}
	boxes := make([]*measured, len(kids))
	for i, k := range kids {
		boxes[i] = measureItem(k)
	}
	var out []Finding
	for i := 0; i < len(kids); i++ {
		if boxes[i] == nil {
			continue
		}
		for j := i + 1; j < len(kids); j++ {
			if boxes[j] == nil {
				continue
			}
			d := centre(boxes[i].box) - centre(boxes[j].box)
			if d < 0 {
				d = -d
			}
			if d > Tolerance {
				out = append(out, Finding{
					Parent:    parent,
					First:     kids[i],
					Second:    kids[j],
					FirstBox:  boxes[i].box,
					SecondBox: boxes[j].box,
					Distance:  d,
				})
			}
		}
	}
	return out
}

type measured struct{ box render.Rect }

func visibleChildren(w core.Widget) []core.Widget {
	var out []core.Widget
	for _, c := range w.Children() {
		if c != nil && c.Base().IsVisible() {
			out = append(out, c)
		}
	}
	return out
}

func centre(r render.Rect) int { return r.Y + r.H/2 }

// measureItem returns the alignment box for a single item, or nil when the
// item is not a single-line item the rule judges.
func measureItem(w core.Widget) *measured {
	b := w.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return nil
	}
	// Stacked text (icon above text) is not a single line.
	if stacked, ok := w.(*inputs.Label); ok && stacked.IconAbove {
		return nil
	}
	if btn, ok := w.(*inputs.Button); ok && btn.IconAbove {
		return nil
	}
	// A button (including Chip, RecordButton and FAB, which embed
	// Button) is judged by its frame, not its painted text line.
	switch fmt.Sprintf("%T", w) {
	case "*inputs.Button", "*inputs.Chip", "*inputs.RecordButton", "*inputs.FAB":
		if b.H > maxItemH {
			return nil
		}
		return &measured{box: b}
	}
	// A field with label/helper rows is judged by its box less its
	// AlignBoxer insets. Every widget implements AlignBoxer through
	// BaseWidget, so only non-zero insets mark a field here.
	if ab, ok := w.(core.AlignBoxer); ok {
		if top, bottom := ab.AlignInsets(b.W); top > 0 || bottom > 0 {
			box := render.Rect{X: b.X, Y: b.Y + top, W: b.W, H: b.H - top - bottom}
			if box.H <= 0 || box.H > maxItemH {
				return nil
			}
			return &measured{box: box}
		}
	}
	// An avatar is an icon: judged by its frame, not its initials.
	if _, ok := w.(*inputs.Avatar); ok {
		if b.H > maxItemH {
			return nil
		}
		return &measured{box: b}
	}
	// A container with a vertical layout stacks its children: with two
	// or more visible children it is stacked text, not a single item. A
	// column holding exactly one visible child is a transparent wrapper
	// and is judged by that child's own line. (A horizontal-layout
	// container is a row itself and is judged by its bounds, below.)
	if _, ok := w.Base().LayoutEngine().(*layout.VerticalLayout); ok {
		if kids := visibleChildren(w); len(kids) == 1 {
			return measureItem(kids[0])
		}
		return nil
	}
	// Text is judged by its own painted line.
	if tp, ok := w.(core.TextPainter); ok {
		if box, multi, ok := textBox(tp); ok {
			if box.H > maxItemH {
				return nil
			}
			return &measured{box: box}
		} else if multi {
			return nil
		}
		// No usable runs (e.g. an icon avatar): fall through to bounds.
	}
	if b.H > maxItemH {
		return nil
	}
	return &measured{box: b}
}

// textBox returns the alignment box for a TextPainter's single painted
// line: the run's Box shrunk to NaturalH, centred in the Box. multi
// reports that the painter paints more than one line of text.
func textBox(tp core.TextPainter) (box render.Rect, multi bool, ok bool) {
	runs := tp.PaintedText()
	if len(runs) == 0 {
		return render.Rect{}, false, false
	}
	if len(runs) != 1 {
		return render.Rect{}, true, false
	}
	r := runs[0]
	if r.NaturalH <= 0 || r.Box.W <= 0 || r.Box.H <= 0 {
		return render.Rect{}, false, false
	}
	// More than one line: the text holds a line break, or it is wider than
	// its box and the box is tall enough to wrap it. A single line in a
	// tall box is still one line, judged by its own painted line.
	if strings.Contains(r.Text, "\n") || (r.NaturalW > r.Box.W && r.Box.H >= 2*r.NaturalH) {
		return render.Rect{}, true, false
	}
	y := r.Box.Y + (r.Box.H-r.NaturalH)/2
	return render.Rect{X: r.Box.X, Y: y, W: r.Box.W, H: r.NaturalH}, false, true
}
