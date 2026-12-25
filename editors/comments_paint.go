package editors

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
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

// paintMarkHighlights tints every host highlight's background. Mirrors
// paintFindMatches: per-leaf rects from the layout cache, clamped to the
// leaf, skipped off-screen — under the doc text, under the selection.
func (e *Editor) paintMarkHighlights(layer canvas.Surface) {
	if len(e.markHighlights) == 0 {
		return
	}
	for _, m := range e.markHighlights {
		if m.Color.A == 0 || m.Range.Anchor.NodeID == "" {
			continue
		}
		for _, span := range e.spansOfRange(m.Range) {
			leaf := FindNode(e.Doc, span.id)
			if leaf == nil {
				continue
			}
			lo, ok := e.layoutCache[span.id]
			if !ok {
				continue
			}
			runes := []rune(leaf.Text())
			a, b := span.start, span.end
			if a < 0 {
				a = 0
			}
			if b > len(runes) {
				b = len(runes)
			}
			if a >= b {
				continue
			}
			startX := lo.Origin.X + render.MeasureTextWidth(string(runes[:a]))
			endX := lo.Origin.X + render.MeasureTextWidth(string(runes[:b]))
			y := lo.Origin.Y - e.offsetY
			fillRect(layer, float64(startX), float64(y), float64(endX-startX), float64(render.BasicTextHeight), m.Color)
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
