package editors

import (
	"image"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Sizes of the picker, in theme spacing units.
const (
	symbolPickerWidth  = 112
	symbolPickerMinW   = 60
	symbolPickerMinH   = 80
	symbolColorsWidth  = 66 // ten swatches in a row
	symbolCellMinW     = 15
	symbolCellPadUnits = 1
	symbolGlyph        = theme.IconUnitLg
	symbolRowsShown    = 4 // rows of the grid in view
)

// symbolTipFrames is how long the pointer rests on a cell before its name
// shows, as a ToolTip's HoverDelay.
const symbolTipFrames = 30

// symbolGrid draws symbols as cells of a glyph over a name, in as many columns
// as its width has room for. It is one widget however many symbols it holds,
// and draws the rows in view only: the largest emoji group has several hundred.
//
// **invariant:** at and hover are an index into symbols, or -1 for none.
type symbolGrid struct {
	*core.BaseWidget
	symbols []Symbol
	at      int // the symbol the keys are on, and Enter picks
	hover   int // the symbol under the pointer
	rested  int // frames the pointer has been on it
	focused bool

	box     *inputs.Container // scrolls the grid
	loader  func(string) image.Image
	icons   map[string]*imageEmbedRenderer
	onPick  func(Symbol)
	onLeave func()
}

func newSymbolGrid(id string, loader func(string) image.Image) *symbolGrid {
	g := &symbolGrid{BaseWidget: core.NewBaseWidget(id), at: -1, hover: -1, loader: loader}
	g.SetSelf(g)
	g.Focusable = true
	g.OnFocus = func(ev *core.FocusEvent) {
		g.focused = ev.Gained
		g.Repaint()
	}
	g.OnMouseMove = func(ev *core.MouseMoveEvent) { g.setHover(g.cellAt(ev.Pos)) }
	g.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered {
			g.setHover(-1)
		}
	}
	g.OnClick = func(ev *core.MouseEvent) {
		if i := g.cellAt(ev.Pos); i >= 0 {
			g.at = i
			g.pick()
			ev.Handled = true
		}
	}
	g.OnKeyDown = g.keyDown
	return g
}

// show replaces the symbols and scrolls to the top. first highlights the first
// one, which Enter then picks.
func (g *symbolGrid) show(symbols []Symbol, first bool) {
	g.symbols, g.at, g.hover = symbols, -1, -1
	if first && len(symbols) > 0 {
		g.at = 0
	}
	g.icons = map[string]*imageEmbedRenderer{}
	g.box.ScrollTo(0, 0)
	g.Repaint()
}

// enter gives the grid the focus, on the symbol the keys were on or the first.
// It reports false when there is none.
func (g *symbolGrid) enter() bool {
	if len(g.symbols) == 0 {
		return false
	}
	g.move(max(g.at, 0))
	dispatch.SetFocus(g)
	return true
}

// pick gives the symbol the keys are on.
func (g *symbolGrid) pick() {
	if g.at >= 0 && g.at < len(g.symbols) {
		g.onPick(g.symbols[g.at])
	}
}

func (g *symbolGrid) keyDown(ev *core.KeyEvent) {
	n, cols := len(g.symbols), g.cols(g.Bounds().W)
	if n == 0 {
		return
	}
	at, to := max(g.at, 0), 0
	switch ev.Key {
	case core.KeyArrowLeft:
		to = at - 1
	case core.KeyArrowRight:
		to = at + 1
	case core.KeyArrowUp:
		if at < cols {
			g.onLeave()
			ev.Handled = true
			return
		}
		to = at - cols
	case core.KeyArrowDown:
		to = at + cols
		if to >= n && at/cols == (n-1)/cols {
			to = at // the last row
		}
	case core.KeyPageUp:
		to = at - symbolRowsShown*cols
	case core.KeyPageDown:
		to = at + symbolRowsShown*cols
	case core.KeyHome:
		to = 0
	case core.KeyEnd:
		to = n - 1
	case core.KeyEnter, core.KeySpace:
		g.at = at
		g.pick()
		ev.Handled = true
		return
	default:
		return
	}
	g.move(min(max(to, 0), n-1))
	ev.Handled = true
}

// move puts the keys on symbol i and scrolls it into view.
func (g *symbolGrid) move(i int) {
	g.at, g.hover = i, -1
	if view, cell := g.box.Bounds(), g.cell(i); view.H > 0 && cell.H > 0 {
		x, y := g.box.ScrollOffset()
		switch {
		case cell.Y < view.Y:
			g.box.ScrollTo(x, y+cell.Y-view.Y)
		case cell.Bottom() > view.Bottom():
			g.box.ScrollTo(x, y+cell.Bottom()-view.Bottom())
		}
	}
	g.Repaint()
}

func (g *symbolGrid) setHover(i int) {
	if i != g.hover {
		g.hover, g.rested = i, 0
		g.Repaint()
	}
}

// Update counts the frames the pointer rests on a symbol.
func (g *symbolGrid) Update() {
	g.BaseWidget.Update()
	if g.hover >= 0 && g.rested < symbolTipFrames {
		if g.rested++; g.rested == symbolTipFrames {
			g.Repaint()
		}
	}
}

// named is the cell whose full name is to be shown, and the name: that of the
// symbol the pointer rests on, else of the one the keys are on. "" is none.
func (g *symbolGrid) named() (render.Rect, string) {
	i := -1
	switch {
	case g.hover >= 0:
		if g.rested >= symbolTipFrames {
			i = g.hover
		}
	case g.focused:
		i = g.at
	}
	if i < 0 || i >= len(g.symbols) {
		return render.Rect{}, ""
	}
	cell := g.cell(i).Intersect(g.box.Bounds())
	if cell.H <= 0 {
		return render.Rect{}, ""
	}
	return cell, g.caption(i)
}

// Geometry.

func symbolCaption() render.TextAttr { return theme.UIText(theme.UITextStyleCaption) }

// symbolCellH is a cell's height: the glyph, the name, and the space around
// them.
func symbolCellH() int {
	tok := theme.Active().Tokens
	caption, _ := render.RichTextMetrics(symbolCaption())
	return 3*tok.Space(symbolCellPadUnits) + tok.Space(symbolGlyph) + caption
}

func (g *symbolGrid) cols(width int) int {
	return max(1, width/theme.Active().Tokens.Space(symbolCellMinW))
}

// cell is the rect of symbol i.
func (g *symbolGrid) cell(i int) render.Rect {
	b := g.Bounds()
	cols, h := g.cols(b.W), symbolCellH()
	col := i % cols
	x := b.W * col / cols
	return render.Rect{X: b.X + x, Y: b.Y + i/cols*h, W: b.W*(col+1)/cols - x, H: h}
}

// cellAt is the symbol at p, -1 for none.
func (g *symbolGrid) cellAt(p render.Point) int {
	b := g.Bounds()
	if !b.ContainsPoint(p) || !g.box.Bounds().ContainsPoint(p) {
		return -1
	}
	cols := g.cols(b.W)
	i := (p.Y-b.Y)/symbolCellH()*cols + min((p.X-b.X)*cols/max(b.W, 1), cols-1)
	if i >= len(g.symbols) {
		return -1
	}
	return i
}

// Measure is as wide as offered, and as tall as all the rows.
func (g *symbolGrid) Measure(c render.Constraints) render.Size {
	w := c.MaxW
	if w <= 0 {
		w = theme.Active().Tokens.Space(symbolPickerWidth)
	}
	cols := g.cols(w)
	rows := max(1, (len(g.symbols)+cols-1)/cols)
	return render.Size{W: w, H: rows * symbolCellH()}
}

// inView calls fn for each symbol whose cell is in view.
func (g *symbolGrid) inView(fn func(i int, cell render.Rect)) {
	b, view := g.Bounds(), g.box.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	cols, h := g.cols(b.W), symbolCellH()
	first := max(0, (view.Y-b.Y)/h) * cols
	for i := first; i < len(g.symbols); i++ {
		cell := g.cell(i)
		if cell.Y >= view.Bottom() {
			return
		}
		fn(i, cell)
	}
}

// Painting.

// Draw paints the cells in view.
func (g *symbolGrid) Draw(s canvas.Surface) {
	tok := theme.Active().Tokens
	if len(g.symbols) == 0 {
		g.drawText(s, symbolNoMatch, g.Bounds(), theme.UIText(theme.UITextStyleBody))
		return
	}
	g.inView(func(i int, cell render.Rect) {
		radius := theme.ShapeRadius(g.Shape(), cell.W, cell.H)
		if opacity := g.opacity(i); opacity > 0 {
			render.DrawRoundedFilled(s, cell, radius, render.WithOpacity(tok.OnSurface, opacity))
		}
		glyph, name := g.parts(cell)
		g.drawGlyph(s, g.symbols[i], glyph)
		g.drawText(s, g.caption(i), name, symbolCaption())
	})
}

// opacity is the state layer of symbol i's cell.
func (g *symbolGrid) opacity(i int) float64 {
	switch i {
	case g.at:
		return render.StateSelectedOpacity
	case g.hover:
		return render.StateHoverOpacity
	}
	return 0
}

// parts splits a cell into the glyph's box and the name's.
func (g *symbolGrid) parts(cell render.Rect) (glyph, name render.Rect) {
	tok := theme.Active().Tokens
	pad, edge := tok.Space(symbolCellPadUnits), tok.Space(symbolGlyph)
	glyph = render.Rect{X: cell.X + (cell.W-edge)/2, Y: cell.Y + pad, W: edge, H: edge}
	top := glyph.Bottom() + pad
	name = render.Rect{X: cell.X + pad, Y: top, W: cell.W - 2*pad, H: cell.Bottom() - pad - top}
	return glyph, name
}

// caption is the name of symbol i as its cell has it.
func (g *symbolGrid) caption(i int) string { return symbolWords(g.symbols[i]) }

// symbolWords is a symbol's name to read: an icon's without its underscores.
func symbolWords(s Symbol) string {
	if s.Emoji != "" {
		return s.Name
	}
	return strings.ReplaceAll(s.Name, "_", " ")
}

// drawText centres text in box, cut to it.
func (g *symbolGrid) drawText(s canvas.Surface, text string, box render.Rect, attr render.TextAttr) {
	text = render.FitRichTextWithEllipsis(text, box.W, attr)
	h, ascent := render.RichTextMetrics(attr)
	x := box.X + (box.W-render.MeasureRichText(text, attr))/2
	render.DrawRichStyledText(s, text, x, box.Y+(box.H-h)/2+ascent, theme.Active().Tokens.OnSurfaceVariant, attr)
}

// drawGlyph draws a symbol in box: an emoji as text of that size, an icon as
// the document draws an image of its address.
func (g *symbolGrid) drawGlyph(s canvas.Surface, sym Symbol, box render.Rect) {
	if sym.Emoji != "" {
		attr := theme.UIText(theme.UITextStyleBody)
		attr.EmPx = float64(box.H)
		h, ascent := render.RichTextMetrics(attr)
		x := box.X + (box.W-render.MeasureRichText(sym.Emoji, attr))/2
		render.DrawRichStyledText(s, sym.Emoji, x, box.Y+(box.H-h)/2+ascent, theme.Active().Tokens.OnSurface, attr)
		return
	}
	r := g.icons[sym.Address]
	if r == nil {
		r = &imageEmbedRenderer{url: sym.Address, alt: sym.Name, loader: g.loader}
		g.icons[sym.Address] = r
	}
	r.edge, r.maxW, r.maxH = box.H, box.W, box.H
	size := r.Measure()
	r.Paint(s, render.Point{X: box.X + (box.W-size.W)/2, Y: box.Y + (box.H-size.H)/2})
}

// PaintedText reports the names in view. Satisfies core.TextPainter.
func (g *symbolGrid) PaintedText() []core.TextRun {
	tok := theme.Active().Tokens
	run := func(text string, box render.Rect, attr render.TextAttr) core.TextRun {
		h, _ := render.RichTextMetrics(attr)
		return core.TextRun{Text: text, Box: box.Intersect(g.Bounds()), NaturalW: render.MeasureRichText(text, attr), NaturalH: h, Color: tok.OnSurfaceVariant}
	}
	if len(g.symbols) == 0 {
		if g.Bounds().W <= 0 {
			return nil
		}
		return []core.TextRun{run(symbolNoMatch, g.Bounds(), theme.UIText(theme.UITextStyleBody))}
	}
	var runs []core.TextRun
	g.inView(func(i int, cell render.Rect) {
		_, name := g.parts(cell)
		runs = append(runs, run(g.caption(i), name, symbolCaption()))
	})
	return runs
}

var _ core.TextPainter = (*symbolGrid)(nil)
