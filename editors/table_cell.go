package editors

import (
	"slices"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// cellTextAttr marks a paragraph of a table cell on screen: it is set in the
// UI's body text, like the plain cells beside it. It is never part of a parsed
// document.
const cellTextAttr = "cellText"

func (n *ParagraphNode) isCellText() bool {
	v, _ := n.Attr(cellTextAttr).(bool)
	return v
}

// cellPictureEms is the width, in ems of cell text, that a column makes room
// for a picture in before it scales the picture down.
const cellPictureEms = 8

// tableCell is one cell of a table: a Label, which it is while it is edited
// and while its text has no marks, and otherwise the cell's inline content as
// the document's own paragraphs draw it, on screen as on paper.
//
// **invariant:** what it shows follows the renderer's source for the cell; it
// holds nothing of its own that a save would miss.
// **invariant:** the Label selects and copies its own text only while it is
// the Label that shows; otherwise pick does, on the paragraphs.
type tableCell struct {
	*inputs.Label
	r   *tableEmbedRenderer
	key inputs.RowKey
	col int

	src   string // the source the Label was last filled from
	links []linkRegion
	drawn bool // the paragraphs show, and the handlers are theirs
	pick  cellSelection

	pointed pointedLink // see Editor.pointed

	// The table measures every cell on every layout, at one or two widths.
	sizes [2]measuredCell
}

// measuredCell is the size of a drawn cell, and what it depends on.
type measuredCell struct {
	src   string
	maxW  int
	em    float64
	theme *theme.Theme
	size  render.Size
}

// cellSelection is what a person has selected in a drawn cell: runes of its
// lines, joined by line breaks.
type cellSelection struct {
	anchor, head int
	dragging     bool
}

func (s cellSelection) bounds() (from, to int) {
	return min(s.anchor, s.head), max(s.anchor, s.head)
}

func (r *tableEmbedRenderer) newCell(node *inputs.TreeNode, col int, id string) *tableCell {
	c := &tableCell{Label: inputs.NewLabel(id, ""), r: r, key: r.table.RowKeyOf(node), col: col}
	c.SetSelf(c)
	c.fill(r.cellSourceAt(c.key, col))
	c.Wrap = true
	c.Editable = true
	c.SubscribeEdited(func(v string) {
		r.table.Mutator.UpdateCell(node, col, v)
		c.fill(r.cellSourceAt(c.key, col))
	})
	return c
}

func (c *tableCell) fill(src string) {
	c.src, c.pick = src, cellSelection{}
	c.SetEditValue(cellEditValue(src))
	c.SetText(c.r.labelText(src))
	c.Repaint()
}

// labelText is what a Label shows for the cell source src: nothing when there
// is nothing to see, so that a cell of only line breaks is one line high.
func (r *tableEmbedRenderer) labelText(src string) string {
	if r.cellLines(src); r.parsed[src].blank {
		return ""
	}
	return cellDisplayText(src)
}

// lines is the content to draw, nil when the Label shows it.
func (c *tableCell) lines() []Node {
	if c.IsEditing() {
		return nil
	}
	if src := c.r.cellSourceAt(c.key, c.col); src != c.src {
		c.fill(src)
	}
	lines := c.r.cellLinesAt(c.key, c.col, c.src)
	if c.drawn != (lines != nil) {
		c.drawn = lines != nil
		c.SetSelectable(!c.drawn)
		if c.drawn {
			c.wire()
		}
		c.Repaint()
	}
	return lines
}

// wire installs the handlers of a drawn cell.
func (c *tableCell) wire() {
	c.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft || c.IsEditing() {
			return
		}
		if href := c.linkAt(ev.Pos); href != "" && (c.r.reading() || ev.Modifiers.Primary()) {
			c.r.open(href)
			ev.Handled = true
			return
		}
		at := c.runeAt(ev.Pos)
		if from, to := c.pick.bounds(); !ev.Modifiers.Has(core.ModShift) || from == to {
			c.pick.anchor = at
		}
		c.pick.head, c.pick.dragging = at, true
		c.Repaint()
	}
	c.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if c.pick.dragging = c.pick.dragging && ev.Buttons.IsPressed(core.MouseButtonLeft); c.pick.dragging {
			c.pick.head = c.runeAt(ev.Pos)
			c.Repaint()
			return
		}
		if c.r.reading() && c.linkAt(ev.Pos) != "" {
			core.SetCursorShape(core.CursorShapePointer)
			ev.Handled = true // the table and the editor would set it back
		}
		c.pointAt(ev.Pos)
	}
	c.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered && c.pointed.href != "" {
			c.pointed = pointedLink{}
			c.Repaint()
		}
	}
	c.OnMouseUp = func(*core.MouseEvent) { c.pick.dragging = false }
	c.OnKeyDown = func(ev *core.KeyEvent) {
		if !ev.Modifiers.Primary() {
			return
		}
		switch from, to := c.pick.bounds(); ev.Key {
		case core.KeyA:
			c.pick = cellSelection{head: len(cellRunes(c.lines()))}
			c.Repaint()
			ev.Handled = true
		case core.KeyC:
			if from != to { // else the table copies the cell
				text := string(cellRunes(c.lines())[from:to])
				_ = clipboard.SetClipboard(strings.ReplaceAll(text, embedReplacementChar, ""))
				ev.Handled = true
			}
		}
	}
	c.OnFocus = func(ev *core.FocusEvent) {
		if !ev.Gained {
			c.pick = cellSelection{}
			c.Repaint()
		}
	}
}

func (c *tableCell) ctx(w int) *RenderCtx {
	return &RenderCtx{Theme: theme.Active(), MaxW: max(1, w), Flavor: c.r.flavor, pointed: c.pointed}
}

// pointAt is Editor.pointAt for the links of the cell.
func (c *tableCell) pointAt(pos render.Point) {
	if !theme.Active().Editor.LinkUnderlineOnHover {
		return
	}
	b := c.Bounds()
	next := pointedLink{href: c.linkAt(pos), at: render.Point{X: pos.X - b.X, Y: pos.Y - b.Y}}
	if next.href != c.pointed.href {
		c.Repaint()
	}
	c.pointed = next
}

// IsTreeText has the table pad the cell's row as it does for text.
func (c *tableCell) IsTreeText() bool { return true }

func (c *tableCell) Measure(k render.Constraints) render.Size {
	lines := c.lines()
	if lines == nil {
		return c.Label.Measure(k)
	}
	c.Hints.Min = render.Size{} // the Label's
	want := measuredCell{src: c.src, maxW: k.MaxW, em: render.UIEm(), theme: theme.Active()}
	for _, m := range c.sizes {
		if want.size = m.size; m == want && m.size.H > 0 {
			return m.size
		}
	}
	ctx := c.ctx(k.MaxW)
	var sz render.Size
	for _, l := range lines {
		s := l.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx)
		sz.W, sz.H = max(sz.W, s.W), sz.H+s.H
		if len(l.(*ParagraphNode).wrappedLines(ctx)) > 1 {
			// The table lays the cell out at the width it asks for: a width
			// it would wrap at in another way.
			sz.W = ctx.MaxW
		}
	}
	want.size = sz
	c.sizes = [2]measuredCell{want, c.sizes[0]}
	return sz
}

// lineX is where a line w wide starts in a cell of width in.
func (c *tableCell) lineX(w, in int) int {
	if cols := c.r.table.Columns(); c.col < len(cols) {
		switch cols[c.col].Align {
		case inputs.ColumnAlignRight:
			return in - w
		case inputs.ColumnAlignCenter:
			return (in - w) / 2
		}
	}
	return 0
}

func (c *tableCell) Draw(s canvas.Surface) {
	lines := c.lines()
	if lines == nil {
		c.Label.Draw(s)
		return
	}
	c.DrawCachedSelf(s, func(layer canvas.Surface) {
		c.links = c.links[:0]
		ctx := c.ctx(c.Bounds().W)
		if st := c.ResolveStyle(nil); st != nil && st.TextColor != nil {
			ctx.TextColor = *st.TextColor
		}
		ctx.OnPaintLinkRun = func(href string, r render.Rect) {
			c.links = append(c.links, linkRegion{rect: r, href: href})
		}
		from, to := c.pick.bounds()
		for _, row := range c.rows() {
			if a, b := max(from, row.first)-row.first, min(to-row.first, len(row.xs)-1); a < b {
				fillRect(layer, float64(row.xs[a]), float64(row.y), float64(row.xs[b]-row.xs[a]), float64(row.h), theme.Active().Editor.Selection)
			}
		}
		y := 0
		for _, l := range lines {
			sz := l.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx)
			l.Paint(layer, render.Point{X: c.lineX(sz.W, ctx.MaxW), Y: y}, ctx)
			y += sz.H
		}
	})
}

// cellRow is one line of a drawn cell as it is wrapped.
type cellRow struct {
	first int   // its first rune, of cellRunes
	xs    []int // the left edge of each rune, and the right edge of the last
	y, h  int
}

// rows is the drawn cell's lines from the top, in the cell's own coordinates.
func (c *tableCell) rows() []cellRow {
	ctx := c.ctx(c.Bounds().W)
	m := metricsFor(ctx.Flavor)
	var out []cellRow
	first, y := 0, 0
	for _, l := range c.lines() {
		p := l.(*ParagraphNode)
		wrapped, offs := p.wrappedLines(ctx), p.paragraphRuneOffsets(ctx)
		heights := paragraphLineHeights(wrapped, p.paragraphSpans(), p.paragraphHeaderScale()*m.docScale(), m, p.lineSpacingFactor())
		x := c.lineX(p.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx).W, ctx.MaxW)
		for i, w := range wrapped {
			row := cellRow{first: first + w.RuneStart, y: y, h: heights[i]}
			for _, o := range offs[w.RuneStart : w.RuneEnd+1] {
				row.xs = append(row.xs, x+o-offs[w.RuneStart])
			}
			out = append(out, row)
			y += heights[i]
		}
		first += len(offs) // the runes, and the line break
	}
	return out
}

// runeAt is the rune boundary of cellRunes nearest to pos.
func (c *tableCell) runeAt(pos render.Point) int {
	x, y := pos.X-c.Bounds().X, pos.Y-c.Bounds().Y
	at := 0
	for i, row := range c.rows() {
		if i > 0 && y < row.y {
			break
		}
		at = row.first
		for k := 1; k < len(row.xs) && x >= (row.xs[k-1]+row.xs[k])/2; k++ {
			at = row.first + k
		}
	}
	return at
}

// cellRunes is the text of a drawn cell: its lines, joined by line breaks.
func cellRunes(lines []Node) []rune {
	var out []rune
	for i, l := range lines {
		if i > 0 {
			out = append(out, '\n')
		}
		out = append(out, []rune(l.(*ParagraphNode).paragraphText())...)
	}
	return out
}

// linkAt is the address of the link drawn at pos, "" for none.
func (c *tableCell) linkAt(pos render.Point) string {
	b := c.Bounds()
	for _, l := range c.links {
		if l.rect.ContainsPoint(render.Point{X: pos.X - b.X, Y: pos.Y - b.Y}) {
			return l.href
		}
	}
	return ""
}

// The rest is inputs.GridCellEditor: the Label edits, and the row gets the
// height that needs.
var _ inputs.GridCellEditor = (*tableCell)(nil)

// BeginEdit starts editing the source. The Label sets its handlers here and
// drops them when the edit ends; a key can reach them without the grid.
func (c *tableCell) BeginEdit() {
	c.resizing(c.Label.BeginEdit)
	if !c.IsEditing() {
		return
	}
	c.pick = cellSelection{}
	key, input, focus := c.OnKeyDown, c.OnTextInput, c.OnFocus
	c.OnKeyDown = func(ev *core.KeyEvent) { c.resizing(func() { key(ev) }) }
	c.OnTextInput = func(r rune) { c.resizing(func() { input(r) }) }
	c.OnFocus = func(ev *core.FocusEvent) { c.resizing(func() { focus(ev) }) }
}

func (c *tableCell) CommitEdit() { c.resizing(c.Label.CommitEdit) }
func (c *tableCell) CancelEdit() { c.resizing(c.Label.CancelEdit) }

func (c *tableCell) GridKey(ev *core.KeyEvent) bool { return inputs.LabelGridKey(c.Label, ev) }

func (c *tableCell) GridTextInput(r rune) {
	if c.OnTextInput != nil {
		c.OnTextInput(r)
	}
}

func (c *tableCell) GridValue() string { return cellEditValue(c.r.cellSourceAt(c.key, c.col)) }

// resizing runs fn, which may start or end an edit, and lays the table out
// again if the cell needs another height then.
func (c *tableCell) resizing(fn func()) {
	k := render.Constraints{MaxW: max(1, c.r.table.CellRect(0, c.col).W-2*c.r.table.CellPadPx())}
	before, editing := c.Measure(k).H, c.IsEditing()
	fn()
	if editing && !c.IsEditing() {
		if was := c.drawn; c.lines() != nil && was {
			c.wire() // the Label dropped the handlers
		}
		c.Repaint()
	}
	if c.Measure(k).H != before {
		c.r.table.CellsResized()
		if c.r.onResize != nil {
			c.r.onResize()
		}
	}
}

// parsedCell is what cellLines found in a cell source.
type parsedCell struct {
	lines []Node
	blank bool // there is nothing to see
}

// cellLines is the cell content of src as paragraphs, one for each of its
// lines, or nil when a Label shows it as well: plain text, or nothing at all.
//
// **Ensures:** a result that is not nil has a line.
func (r *tableEmbedRenderer) cellLines(src string) []Node {
	fl, ok := r.flavor.(cellFlavor)
	if !ok || !strings.ContainsAny(src, "*_~`[<&:@") && !strings.Contains(src, "www.") {
		return nil
	}
	if c, ok := r.parsed[src]; ok {
		return c.lines
	}
	lines := fl.parseCell(src)
	blank, marked := len(lines) == 0, false
	var text []string
	for _, l := range lines {
		var b strings.Builder
		for _, leaf := range l.Children() {
			switch leaf := leaf.(type) {
			case *EmbedNode:
				if _, ok := leaf.Renderer.(*imageEmbedRenderer); ok {
					marked = true
				}
				data, _ := leaf.Attr(rawDataAttr).(string)
				b.WriteString(data)
			default:
				a := textAttrFromNode(leaf)
				marked = marked || a.Bold || a.Italic || a.Strikethrough || isCodeRun(leaf) || linkOf(leaf) != ""
				b.WriteString(leaf.Text())
			}
		}
		text = append(text, b.String())
		dressCellLine(l)
	}
	if blank || !marked && strings.Join(text, "\n") == cellDisplayText(src) {
		lines = nil
	}
	if r.parsed == nil {
		r.parsed = map[string]parsedCell{}
	}
	r.parsed[src] = parsedCell{lines: lines, blank: blank}
	return lines
}

// dressCellLine makes a line of parseCell ready to draw in a cell.
func dressCellLine(line Node) {
	line.SetAttr(cellTextAttr, true)
	for _, leaf := range line.Children() {
		if eb, ok := leaf.(*EmbedNode); ok {
			if img, ok := eb.Renderer.(*imageEmbedRenderer); ok {
				img.inCell = true
			}
		}
	}
	collapseSpaces(line)
}

// cellLinesAt is cellLines of the cell at key and col, or what a comparison
// shows there. Like cellLines it has none before the flavor is known, which
// tells the size of text.
func (r *tableEmbedRenderer) cellLinesAt(key inputs.RowKey, col int, src string) []Node {
	if row := r.changed[key]; r.flavor != nil && col < len(row) && row[col] != nil {
		return row[col]
	}
	return r.cellLines(src)
}

// linkOf is the address a leaf links to, "" for none.
func linkOf(leaf Node) string {
	source, _ := leaf.Attr("linkURL").(string)
	return linkAddress(source)
}

// measureLines is the size of a cell drawn as paragraphs. A picture counts
// whole for the line and little for the longest word: it can shrink.
func measureLines(lines []Node, fl Flavor) cellSize {
	var sz cellSize
	picture := int(cellPictureEms * render.UIEm())
	for _, l := range lines {
		p := l.(*ParagraphNode)
		fitPictures(p.kids, 0)
		runes, widths := p.paragraphRuneWidths(&RenderCtx{Flavor: fl})
		line, word := 0, 0
		for i, w := range widths {
			line += w
			if runes[i] == ' ' || string(runes[i]) == embedReplacementChar {
				word = 0
			}
			if string(runes[i]) == embedReplacementChar {
				sz.word = max(sz.word, min(w, picture))
			} else if runes[i] != ' ' {
				word += w
				sz.word = max(sz.word, word)
			}
		}
		sz.lines = append(sz.lines, line)
	}
	return sz
}

// cellLink is a link in a cell and the words it is on.
type cellLink struct{ text, href string }

// cellLinks is the links of a cell in reading order.
func (r *tableEmbedRenderer) cellLinks(src string) []cellLink {
	var out []cellLink
	for _, l := range r.cellLines(src) {
		same := false // the leaf before is part of the same link
		for _, leaf := range l.Children() {
			href, text := linkOf(leaf), leaf.Text()
			if eb, ok := leaf.(*EmbedNode); ok {
				text, _ = eb.Attr("alt").(string)
				if img, ok := eb.Renderer.(*imageEmbedRenderer); ok && href == "" {
					if c := img.card(); c != nil {
						href, text = c.cards[0].href, c.cards[0].title
					}
				}
			}
			if n := len(out); href != "" && same && out[n-1].href == href {
				out[n-1].text += text
			} else if href != "" {
				out = append(out, cellLink{text: text, href: href})
			}
			same = href != ""
		}
	}
	for i := range out {
		if out[i].text = strings.TrimSpace(out[i].text); out[i].text == "" {
			out[i].text = out[i].href
		}
	}
	return out
}

// reading reports that a plain click follows a link, as in the document's text.
func (r *tableEmbedRenderer) reading() bool {
	return r.canEdit != nil && !r.canEdit() || core.EffectiveAccess(r.table) == core.AccessRead
}

func (r *tableEmbedRenderer) open(href string) {
	if r.follow != nil {
		r.follow(href)
	}
}

// openCursorLink opens the link of the cell under the cursor, or a menu of
// them when there are several. It reports whether there was one.
func (r *tableEmbedRenderer) openCursorLink() bool {
	for _, w := range r.table.Children() {
		if c, ok := w.(*tableCell); ok && c.IsEditing() {
			return false
		}
	}
	row, col := r.table.CellCursor()
	nodes := r.table.VisibleNodes()
	if row < 0 || row >= len(nodes) || col < 0 {
		return false
	}
	links := r.cellLinks(r.cellSourceAt(r.table.RowKeyOf(nodes[row]), col))
	links = slices.CompactFunc(links, func(a, b cellLink) bool { return a == b })
	switch len(links) {
	case 0:
		return false
	case 1:
		r.open(links[0].href)
		return true
	}
	items := make([]menus.MenuItem, len(links))
	for i, l := range links {
		items[i] = menus.MenuItem{Label: l.text, OnClick: func() { r.open(l.href) }}
	}
	if r.linkMenu == nil {
		r.linkMenu = inputs.NewMenu(r.table.ID()+"-link-menu", items)
	} else {
		r.linkMenu.Items = items
	}
	at := r.table.CellRect(row, col)
	r.linkMenu.Show(render.Point{X: at.X, Y: at.Bottom()})
	return true
}
