package editors

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
)

// MarkHighlight is one host-supplied background tint over a range: the
// generic seam comment highlights (and future range treatments) paint
// through. Zero colors never paint.
type MarkHighlight struct {
	Range Range
	Color color.RGBA
}

// SetMarkHighlights replaces the editor's host highlight layer. Ranges
// may span leaves; each covered leaf paints its slice. Stale node IDs and
// fully-transparent colors skip at paint.
func (e *Editor) SetMarkHighlights(marks []MarkHighlight) {
	e.markHighlights = marks
	e.Repaint()
}

// paintMarkHighlights tints every host highlight's background as
// paintFindMatches does its matches, under the doc text and the selection.
func (e *Editor) paintMarkHighlights(layer canvas.Surface) {
	if len(e.markHighlights) == 0 {
		return
	}
	for _, m := range e.markHighlights {
		if m.Color.A == 0 || m.Range.Anchor.NodeID == "" {
			continue
		}
		for _, span := range e.spansOfRange(m.Range) {
			e.paintRunBand(layer, span.id, span.start, span.end, m.Color)
		}
	}
}

// markSpan is one leaf's slice of a highlight range.
type markSpan struct {
	id         string
	start, end int
}

// spansOfRange splits a range into per-leaf spans in document order,
// clamping both ends into their leaves. Stale endpoints resolve empty.
func (e *Editor) spansOfRange(r Range) []markSpan {
	if e.Doc == nil {
		return nil
	}
	start := r.Start(e.Doc)
	end := r.End(e.Doc)
	var out []markSpan
	inRange := false
	for _, leaf := range LeavesInOrder(e.Doc) {
		id := leaf.NodeID()
		if id == start.NodeID {
			inRange = true
			a := start.Offset
			if a < 0 {
				a = 0
			}
			if id == end.NodeID {
				b := end.Offset
				if b > leaf.RuneCount() {
					b = leaf.RuneCount()
				}
				if b > a {
					out = append(out, markSpan{id: id, start: a, end: b})
				}
				break
			}
			if a < leaf.RuneCount() {
				out = append(out, markSpan{id: id, start: a, end: leaf.RuneCount()})
			}
			continue
		}
		if id == end.NodeID && inRange {
			b := end.Offset
			if b > leaf.RuneCount() {
				b = leaf.RuneCount()
			}
			if b > 0 {
				out = append(out, markSpan{id: id, start: 0, end: b})
			}
			break
		}
		if inRange {
			if leaf.RuneCount() > 0 {
				out = append(out, markSpan{id: id, start: 0, end: leaf.RuneCount()})
			}
		}
	}
	return out
}
