package editors

import (
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// editorRowBounds is one variant's row policy: how many body-text rows the
// editor reserves when the document is shorter than that, and how many it
// grows to before the internal viewport (scroll.go) takes over. A zero Max
// means unbounded — the editor's natural height is the whole document's, and
// whatever hosts it does the scrolling.
type editorRowBounds struct{ Min, Max int }

// variantRowBounds is the typed per-variant table Editor.MinRows / MaxRows
// default from, mirroring how chromeStyles() resolves the chrome. The two
// variants want opposite policies, which is why the row bounds are a variant
// default rather than one framework-wide constant:
//
//   - Field is a form control sitting among other fields. It must stop
//     growing at some point or a long document pushes the rest of the form
//     off-screen, so it caps and scrolls internally — the multi-line MUI
//     TextField's minRows/maxRows behaviour, and the same policy
//     inputs.TextInput implements for its own multiline mode.
//   - Page IS the document (a reader, a chat message body). Capping it would
//     put a scroll region inside a page that already scrolls, so it grows
//     with its content and leaves the scrolling to its host.
func variantRowBounds(v theme.EditorVariant) editorRowBounds {
	switch v {
	case theme.EditorPage:
		return editorRowBounds{Min: 1, Max: 0}
	default:
		return editorRowBounds{Min: 3, Max: 12}
	}
}

// rowBounds resolves the effective row policy: an explicitly set MinRows /
// MaxRows wins over the variant's default, which is what a zero field falls
// back to. A Max below Min is raised to Min so the two can't invert.
func (e *Editor) rowBounds() editorRowBounds {
	b := variantRowBounds(e.variant)
	if e.MinRows > 0 {
		b.Min = e.MinRows
	}
	if e.MaxRows > 0 {
		b.Max = e.MaxRows
	}
	if b.Max > 0 && b.Max < b.Min {
		b.Max = b.Min
	}
	return b
}

// rowHeight is the pixel height of one body-text row for the current flavor:
// the proportional document line height at the editor's document scale, or
// the monospace line height for a code flavor. Headings and block spacing
// make a markdown row taller than this, so the row bounds are a height
// policy measured in body rows, not an exact line count.
func (e *Editor) rowHeight() int {
	m := metricsFor(e.Flavor)
	h := m.lineHeight(m.docScale())
	if h <= 0 {
		h = render.BasicTextHeight
	}
	return h
}

// variantStretch is the stretch weight each variant is constructed with. A
// Field is a form control: it sizes to its content between the row bounds and
// must not eat a form's vertical slack, or the cap never binds and the row
// policy is decorative. A Page IS the pane it lives in, so it fills and scrolls
// internally. Horizontal stretch is 1 either way — an editor wraps to the width
// it is given.
func variantStretch(v theme.EditorVariant) (h, vert int) {
	switch v {
	case theme.EditorPage:
		return 1, 1
	default:
		return 1, 0
	}
}

// rowLimitsPx converts the row policy into height limits, with chrome (the
// style's vertical padding) added to both. A zero maxH means unbounded.
//
// A vertical stretch weight suppresses the cap: stretch is an explicit "fill
// the parent" instruction — the Page variant's default, or an author's
// override on a Field — and the row cap only bounds growth from CONTENT. Left
// in place the two would fight, with stretch silently winning at layout time
// (distributeStretch clamps at Hints.Max.H, which is where the cap lands).
func (e *Editor) rowLimitsPx(chrome int) (minH, maxH int) {
	b := e.rowBounds()
	rh := e.rowHeight()
	minH = b.Min*rh + chrome
	if b.Max > 0 && e.Hints.StretchV <= 0 {
		maxH = b.Max*rh + chrome
	}
	return minH, maxH
}

// heightPinnedByCaller reports whether something OUTSIDE the editor fixed its
// height in pixels — SetFixedSize / SetMinSize / SetMaxSize — rather than
// leaving it to the row policy. Rows and pixels are ONE control (rows resolve
// to Min.H / Max.H), so exactly one of them owns the height: a pinned height
// wins and the rows go quiet.
//
// Measure writes those same hint fields itself, so a non-zero Min/Max is not
// proof a caller set it; ownedMinH / ownedMaxH record what Measure last
// published, and anything else is the caller's. Both zero means "auto", which
// also lets a caller hand the height back to the rows by clearing the hint.
func (e *Editor) heightPinnedByCaller() bool {
	if e.Hints.Min.H == 0 && e.Hints.Max.H == 0 {
		return false
	}
	if !e.rowHintsPublished {
		return true
	}
	return e.Hints.Min.H != e.ownedMinH || e.Hints.Max.H != e.ownedMaxH
}

// publishRowHints writes the resolved row policy into the intrinsic size hints,
// which is what makes the ceiling as real as the floor: the layout pass reads
// Hints (not Measure's return value), clamping a stretch share at Max.H and a
// squeeze at Min.H. Without this the cap bounded only the natural size and any
// parent with slack sailed straight past it.
//
// Rows stay the stored value and pixels are re-derived every Measure — never
// the reverse. A row count survives a theme, font-size, or flavor change; a
// pixel height frozen at set time does not, and reading it back as a row count
// would round-drift the authored number on every save/load cycle.
func (e *Editor) publishRowHints(minH, maxH int) {
	e.Hints.Min.H = minH
	e.Hints.Max.H = maxH
	e.ownedMinH, e.ownedMaxH = minH, maxH
	e.rowHintsPublished = true
}
