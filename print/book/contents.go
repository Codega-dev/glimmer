package book

import (
	"image"
	"slices"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// coverEntries is the most top-level entries a contents list on the cover has.
const coverEntries = 8

// fromLevelOne is entries moved up so that the shallowest are at level 1: a
// document whose headings start at the second level has top-level sections too.
func fromLevelOne(entries []Entry) []Entry {
	out := slices.Clone(entries)
	for i := range out {
		out[i].Level = max(1, out[i].Level)
	}
	if len(out) == 0 {
		return out
	}
	top := slices.MinFunc(out, func(a, b Entry) int { return a.Level - b.Level }).Level
	for i := range out {
		out[i].Level -= top - 1
	}
	return out
}

// topLevel is how many entries are at level 1.
func topLevel(entries []Entry) int {
	n := 0
	for _, e := range entries {
		if e.Level <= 1 {
			n++
		}
	}
	return n
}

// contentsOnCover reports whether the cover takes the whole contents list. It
// is settled before any page number is known, so it cannot change with one.
func (b Book) contentsOnCover(spec print.PageSpec) bool {
	n := topLevel(b.Contents)
	return n > 0 && n <= coverEntries && newCover(b, spec, b.rows(noPage)).holds()
}

// noPage is a print.PageOf that knows no place.
func noPage(string) int { return 0 }

// rows is the contents list, a row per entry.
func (b Book) rows(page print.PageOf) []*contentsRow {
	in := b.sheetInks()
	n, sectionW := 0, 0
	out := make([]*contentsRow, len(b.Contents))
	for i, e := range b.Contents {
		out[i] = newContentsRow(i, e, page(e.Place))
		out[i].afterSub = i > 0 && b.Contents[i-1].Level > 1
		if b.Numbered && e.Level <= 1 {
			n++
			s := inked(out[i].ID()+".section", strconv.Itoa(n), theme.UITextStyleStrong, in.accent)
			sectionW = max(sectionW, s.Measure(render.Constraints{}).W)
			out[i].section = s
			out[i].AddChild(s)
		}
	}
	if sectionW > 0 {
		sp := theme.Active().Tokens.Space
		for _, r := range out {
			r.sectionW = max(sp(contentsIndentMult), sectionW+sp(contentsSectionMult))
		}
	}
	return out
}

// contents builds the contents section: its heading, then a row per entry, in
// two columns when that takes fewer sheets.
func (b Book) contents(spec print.PageSpec, page print.PageOf) []core.Widget {
	head := text("book.contents", b.Words.Contents, theme.UITextStyleDisplaySmall, theme.ColorPrimary)
	var rows []core.Widget
	for _, r := range b.rows(page) {
		rows = append(rows, r)
	}
	w := spec.ContentW()
	sizing := print.PageContext{Page: 1, Total: 1, ContentW: w}
	h := spec.ContentH()
	for _, chrome := range []core.Widget{b.header(sizing), b.footer(sizing)} {
		h -= chrome.Measure(render.Constraints{MaxW: w}).H
	}
	one := append([]core.Widget{head}, rows...)
	two := append([]core.Widget{head}, inColumns(rows, w, h, head.Measure(render.Constraints{MaxW: w}).H+columnsTop())...)
	if len(print.Paginate(two, nil, w, h)) < len(print.Paginate(one, nil, w, h)) {
		return two
	}
	return one
}

// Contents row geometry in grid units: the indent of a level, the space above
// a chapter and above any other row, the room kept for a page number, so the
// number never changes how a title wraps, the space after a section number,
// and the padding of a chapter and of any other row on the cover.
const (
	contentsIndentMult     = 4
	contentsChapterMult    = 4
	contentsRowMult        = 1.25
	contentsNumberMult     = 10
	contentsSectionMult    = 2.5
	contentsColumnGapMult  = 10
	contentsCoverMult      = 1.75
	contentsCoverInnerMult = 0.5
)

// contentsRow is one entry: its section number, its title, a leader of dots
// and its page number, the whole row a link. A long title wraps; the page
// number stays on its last line. On the cover a line stands above each chapter
// instead of the leaders.
//
// **invariant:** its height does not depend on the page number.
type contentsRow struct {
	*core.BaseWidget
	entry    Entry
	section  *inputs.Label // nil for none
	sectionW int           // the column section numbers stand in, 0 for none
	title    *inputs.Label
	number   *inputs.Label
	cover    bool
	afterSub bool // the entry before it is not a chapter
	hair     theme.ColorValue
}

func newContentsRow(i int, e Entry, page int) *contentsRow {
	role, col := theme.UITextStyleBody, theme.ColorOnSurface
	if e.Level <= 1 {
		role, col = theme.UITextStyleStrong, theme.ColorPrimary
	}
	id := "book.entry." + strconv.Itoa(i)
	number := ""
	if page > 0 { // no page declares the place: the entry stands without one
		number = strconv.Itoa(page)
	}
	r := &contentsRow{BaseWidget: core.NewBaseWidget(id), entry: e, hair: theme.TokenColor(theme.ColorOutlineVariant),
		title: text(id+".title", e.Title, role, col), number: text(id+".page", number, role, col)}
	r.title.Wrap = true
	r.AddChild(r.title)
	r.AddChild(r.number)
	return r
}

// onCover gives the row the cover's colours and lines.
func (r *contentsRow) onCover(in inks) {
	r.cover, r.hair = true, theme.LiteralColor(in.hair)
	title, role := in.ink, theme.UITextStyleSubtitle
	if r.entry.Level > 1 {
		title, role = in.quiet, theme.UITextStyleBody
	}
	r.title.Typography, r.title.TextColor = role, theme.LiteralColor(title)
	r.number.Typography, r.number.TextColor = role, theme.LiteralColor(in.accent)
	if r.section != nil {
		r.section.Typography, r.section.TextColor = role, theme.LiteralColor(in.accent)
	}
}

// PrintHint keeps a chapter with its first entry.
func (r *contentsRow) PrintHint() print.BreakHint {
	gap := contentsRowMult
	if r.entry.Level <= 1 {
		gap = contentsChapterMult
	}
	return print.BreakHint{KeepTogether: true, KeepWithNext: r.entry.Level <= 1, SpaceBefore: theme.Active().Tokens.Space(gap)}
}

// pad is the space above and below the title on the cover.
func (r *contentsRow) pad() int {
	if !r.cover {
		return 0
	}
	if r.entry.Level <= 1 {
		return theme.Active().Tokens.Space(contentsCoverMult)
	}
	return theme.Active().Tokens.Space(contentsCoverInnerMult)
}

// lead is the space above a chapter's line on the cover, where the rows of the
// chapter before it have less of their own.
func (r *contentsRow) lead() int {
	if !r.cover || !r.afterSub || r.entry.Level > 1 {
		return 0
	}
	return theme.Active().Tokens.Space(contentsCoverMult - contentsCoverInnerMult)
}

// indent is the entry's inset, never more than a third of the sheet, and the
// width its title wraps at in w. Beside section numbers the second level lines
// up with the first one's titles.
func (r *contentsRow) indent(w int) (x, titleW int) {
	sp := theme.Active().Tokens.Space
	steps := max(0, r.entry.Level-1)
	if r.sectionW > 0 {
		steps = max(0, steps-1)
	}
	x = min(r.sectionW+sp(contentsIndentMult)*steps, w/3)
	return x, max(1, w-x-sp(contentsNumberMult))
}

// Measure is the wrapped title's height across the whole width.
func (r *contentsRow) Measure(c render.Constraints) render.Size {
	_, tw := r.indent(c.MaxW)
	return render.Size{W: c.MaxW, H: r.title.Measure(render.Constraints{MaxW: tw}).H + 2*r.pad() + r.lead()}
}

// Layout places the title at its level's indent, the section number before it
// and the page number at the right.
func (r *contentsRow) Layout(b render.Rect) {
	r.SetBounds(b)
	x, tw := r.indent(b.W)
	sz := r.title.Measure(render.Constraints{MaxW: tw})
	top := b.Y + r.lead() + r.pad()
	r.title.Layout(render.Rect{X: b.X + x, Y: top, W: min(sz.W, tw), H: sz.H})
	if r.section != nil {
		s := r.section.Measure(render.Constraints{})
		r.section.Layout(render.Rect{X: b.X, Y: top, W: s.W, H: s.H})
	}
	n := r.number.Measure(render.Constraints{})
	r.number.Layout(render.Rect{X: b.Right() - n.W, Y: b.Bottom() - r.pad() - n.H, W: n.W, H: n.H})
}

// Draw paints the texts and the leader, and makes the row a link.
func (r *contentsRow) Draw(s canvas.Surface) {
	b := r.Bounds()
	tk := theme.Active().Tokens
	if a, ok := s.(canvas.Annotator); ok {
		a.LinkDest(rect(b), r.entry.Place)
	}
	for _, ch := range r.Children() {
		ch.Draw(s)
	}
	hair := r.hair.Resolve(tk)
	if r.cover {
		if r.entry.Level <= 1 {
			s.FillRect(image.Rect(b.X, b.Y+r.lead(), b.Right(), b.Y+r.lead()+lineW()), hair)
		}
		return
	}
	if r.entry.Level <= 1 || r.number.Text == "" || r.title.Bounds().H >= 2*r.number.Bounds().H {
		return // a chapter stands alone, and a wrapped title reaches the number
	}
	step, dot := max(1, tk.Space(1)), lineW()*2
	n := r.number.Bounds()
	y := n.Bottom() - n.H/3
	// Dots sit on one grid across all rows, so the leaders line up.
	from, to := r.title.Bounds().Right()+tk.Space(1.5), n.X-tk.Space(1.5)
	for x := b.Right() - ((b.Right()-to)/step+1)*step; x > from; x -= step {
		s.FillRect(image.Rect(x, y-dot, x+dot, y), hair)
	}
}

// inColumns sets rows in two columns on sheets of w by h, the first of them
// under a heading that takes head of its height: one block per sheet.
func inColumns(rows []core.Widget, w, h, head int) []core.Widget {
	gap := theme.Active().Tokens.Space(contentsColumnGapMult)
	colW := (w - gap) / 2
	var out []core.Widget
	for room := h - head; len(rows) > 0; room = h {
		cols := print.Paginate(rows, nil, colW, room)
		if len(cols) == 0 {
			return rows // no room for columns
		}
		cols = cols[:min(2, len(cols))]
		out = append(out, newColumns(cols, colW+gap, w, len(out) > 0))
		for _, c := range cols {
			rows = rows[len(c.Items):]
		}
	}
	return out
}

// columns is one sheet of a contents list in two columns.
type columns struct {
	*core.BaseWidget
	cols  []print.Page
	pitch int // from one column's left edge to the next
	size  render.Size
	fresh bool // starts a sheet
}

// columnsTop is the space between the heading of the list and its columns.
func columnsTop() int { return theme.Active().Tokens.Space(contentsChapterMult) }

func newColumns(cols []print.Page, pitch, w int, fresh bool) *columns {
	c := &columns{BaseWidget: core.NewBaseWidget("book.columns"), cols: cols, pitch: pitch, size: render.Size{W: w}, fresh: fresh}
	for _, col := range cols {
		for _, it := range col.Items {
			c.AddChild(it.Widget)
			c.size.H = max(c.size.H, it.Bounds.Bottom())
		}
	}
	return c
}

// PrintHint starts every sheet of columns but the first on a fresh one.
func (c *columns) PrintHint() print.BreakHint {
	return print.BreakHint{KeepTogether: true, BreakBefore: c.fresh, SpaceBefore: columnsTop()}
}

// Measure is the width of the sheet and the height of the longer column.
func (c *columns) Measure(render.Constraints) render.Size { return c.size }

// Layout puts the rows where they were paginated.
func (c *columns) Layout(b render.Rect) {
	c.SetBounds(b)
	for i, col := range c.cols {
		for _, it := range col.Items {
			r := it.Bounds
			it.Widget.Layout(render.Rect{X: b.X + i*c.pitch + r.X, Y: b.Y + r.Y, W: r.W, H: r.H})
		}
	}
}

// Draw paints the rows.
func (c *columns) Draw(s canvas.Surface) {
	for _, ch := range c.Children() {
		ch.Draw(s)
	}
}
