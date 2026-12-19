package book

import (
	"image"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// contents builds the contents section: its heading, then a row per entry.
func (b Book) contents(page print.PageOf) []core.Widget {
	head := text("book.contents", b.Words.Contents, theme.UITextStyleDisplaySmall, theme.ColorPrimary)
	out := []core.Widget{head}
	for i, e := range b.Contents {
		out = append(out, newContentsRow(i, e, page(e.Place)))
	}
	return out
}

// Contents row geometry in grid units: the indent of a level, the space above
// a chapter and above any other row, and the room kept for a page number, so
// the number never changes how a title wraps.
const (
	contentsIndentMult  = 4
	contentsChapterMult = 4
	contentsRowMult     = 1.25
	contentsNumberMult  = 10
)

// contentsRow is one entry: its title, a leader of dots and its page number,
// the whole row a link. A long title wraps; the number stays on its last line.
//
// **invariant:** its height does not depend on the page number.
type contentsRow struct {
	*core.BaseWidget
	entry  Entry
	title  *inputs.Label
	number *inputs.Label
	first  bool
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
	r := &contentsRow{BaseWidget: core.NewBaseWidget(id), entry: e, first: i == 0,
		title: text(id+".title", e.Title, role, col), number: text(id+".page", number, role, col)}
	r.title.Wrap = true
	r.AddChild(r.title)
	r.AddChild(r.number)
	return r
}

// PrintHint keeps a chapter with its first entry.
func (r *contentsRow) PrintHint() print.BreakHint {
	gap := contentsRowMult
	if r.entry.Level <= 1 {
		gap = contentsChapterMult
	}
	return print.BreakHint{KeepTogether: true, KeepWithNext: r.entry.Level <= 1, SpaceBefore: theme.Active().Tokens.Space(gap)}
}

// indent is the entry's inset, never more than a third of the sheet, and the
// width its title wraps at in w.
func (r *contentsRow) indent(w int) (x, titleW int) {
	sp := theme.Active().Tokens.Space
	x = min(sp(contentsIndentMult)*max(0, r.entry.Level-1), w/3)
	return x, max(1, w-x-sp(contentsNumberMult))
}

// Measure is the wrapped title's height across the whole width.
func (r *contentsRow) Measure(c render.Constraints) render.Size {
	_, tw := r.indent(c.MaxW)
	return render.Size{W: c.MaxW, H: r.title.Measure(render.Constraints{MaxW: tw}).H}
}

// Layout places the title at its level's indent and the number at the right.
func (r *contentsRow) Layout(b render.Rect) {
	r.SetBounds(b)
	x, tw := r.indent(b.W)
	sz := r.title.Measure(render.Constraints{MaxW: tw})
	r.title.Layout(render.Rect{X: b.X + x, Y: b.Y, W: min(sz.W, tw), H: sz.H})
	n := r.number.Measure(render.Constraints{})
	r.number.Layout(render.Rect{X: b.Right() - n.W, Y: b.Bottom() - n.H, W: n.W, H: n.H})
}

// Draw paints the texts and the leader, and makes the row a link.
func (r *contentsRow) Draw(s canvas.Surface) {
	b := r.Bounds()
	tk := theme.Active().Tokens
	if a, ok := s.(canvas.Annotator); ok {
		a.LinkDest(image.Rect(b.X, b.Y, b.Right(), b.Bottom()), r.entry.Place)
	}
	r.title.Draw(s)
	r.number.Draw(s)
	if r.entry.Level <= 1 || r.number.Text == "" || r.title.Bounds().H >= 2*r.number.Bounds().H {
		return // a chapter stands alone, and a wrapped title reaches the number
	}
	step, dot := max(1, tk.Space(1)), lineW()*2
	n := r.number.Bounds()
	y := n.Bottom() - n.H/3
	// Dots sit on one grid across all rows, so the leaders line up.
	from, to := r.title.Bounds().Right()+tk.Space(1.5), n.X-tk.Space(1.5)
	for x := b.Right() - ((b.Right()-to)/step+1)*step; x > from; x -= step {
		s.FillRect(image.Rect(x, y-dot, x+dot, y), tk.OutlineVariant)
	}
}
