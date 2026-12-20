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

// numberedBlocks is blocks with the number of its section above each one that
// declares the place of a top-level entry of the contents. The numbers are the
// ones the contents list shows: an entry with no page leaves a gap here too.
func (b Book) numberedBlocks(blocks []core.Widget) []core.Widget {
	section, n := map[string]int{}, 0
	for _, e := range b.Contents {
		if e.Level > 1 {
			continue
		}
		n++
		if _, taken := section[e.Place]; !taken && e.Place != "" {
			section[e.Place] = n
		}
	}
	out := slices.Clone(blocks)
	for i, w := range out {
		a, ok := w.(print.Anchored)
		if !ok {
			continue
		}
		for _, place := range a.PrintAnchors() {
			if n, ok := section[place]; ok {
				out[i] = newNumbered(n, a, b.sheetInks())
				break
			}
		}
	}
	return out
}

// numbered is a block that starts a section, under the section's number: the
// number and a line from it to the edge of the page, then the block.
//
// **invariant:** it breaks as its block does, and its number never leaves the
// block's first line.
type numbered struct {
	*core.BaseWidget
	number int
	label  *inputs.Label
	block  print.Anchored
	in     inks
}

var (
	_ print.Provider = (*numbered)(nil)
	_ print.Splitter = (*numbered)(nil)
	_ print.Fitter   = (*numbered)(nil)
	_ print.Anchored = (*numbered)(nil)
)

// Space from the number to its block, and from the number to its line, in grid
// units.
const (
	numberedGapMult  = 1.5
	numberedLineMult = 3
)

func newNumbered(n int, block print.Anchored, in inks) *numbered {
	w := &numbered{BaseWidget: core.NewBaseWidget("book.section." + strconv.Itoa(n)), number: n, block: block, in: in,
		label: inked("book.section."+strconv.Itoa(n)+".number", strconv.Itoa(n), theme.UITextStyleTitle, in.accent)}
	w.AddChild(w.label)
	w.AddChild(block)
	return w
}

// PrintHint is the block's own.
func (n *numbered) PrintHint() print.BreakHint { return print.DefaultHint(n.block) }

// PrintAnchors are the block's own.
func (n *numbered) PrintAnchors() []string { return n.block.PrintAnchors() }

func (n *numbered) headH() int {
	return n.label.Measure(render.Constraints{}).H + theme.Active().Tokens.Space(numberedGapMult)
}

// Measure is the number above the block.
func (n *numbered) Measure(c render.Constraints) render.Size {
	sz := n.block.Measure(c)
	return render.Size{W: max(sz.W, c.MaxW), H: sz.H + n.headH()}
}

// Layout puts the number above the block.
func (n *numbered) Layout(b render.Rect) {
	n.SetBounds(b)
	sz := n.label.Measure(render.Constraints{})
	n.label.Layout(render.Rect{X: b.X, Y: b.Y, W: sz.W, H: sz.H})
	n.block.Layout(render.Rect{X: b.X, Y: b.Y + n.headH(), W: b.W, H: b.H - n.headH()})
}

// Draw paints the number, its line and the block. A link to the section and
// its bookmark go to the number, not to the heading under it.
func (n *numbered) Draw(s canvas.Surface) {
	b, l := n.Bounds(), n.label.Bounds()
	y := l.Y + l.H/2
	s.FillRect(image.Rect(l.Right()+theme.Active().Tokens.Space(numberedLineMult), y, b.Right(), y+lineW()), n.in.hair)
	n.label.Draw(s)
	a, ok := s.(canvas.Annotator)
	if !ok {
		n.block.Draw(s)
		return
	}
	at := image.Pt(b.X, b.Y)
	for _, place := range n.PrintAnchors() {
		a.Dest(place, at) // the first to name a place keeps it
	}
	n.block.Draw(&numberedSurface{Surface: s, Annotator: a, number: n.number, at: at})
}

// SplitPrint implements print.Splitter: the number stays with the head.
func (n *numbered) SplitPrint(availW, availH int) (head, tail core.Widget, ok bool) {
	s, can := n.block.(print.Splitter)
	if !can {
		return nil, nil, false
	}
	head, tail, ok = s.SplitPrint(availW, availH-n.headH())
	if !ok {
		return nil, nil, false
	}
	first := n.over(head)
	if first == nil {
		return nil, nil, false
	}
	return first, tail, true
}

// FitPrint implements print.Fitter.
func (n *numbered) FitPrint(availW, availH int) core.Widget {
	f, can := n.block.(print.Fitter)
	if !can {
		return nil
	}
	return n.over(f.FitPrint(availW, availH-n.headH()))
}

// over is the same number over another form of the block, nil when it is none.
func (n *numbered) over(w core.Widget) core.Widget {
	if a, ok := w.(print.Anchored); ok {
		return newNumbered(n.number, a, n.in)
	}
	return nil
}

// numberedSurface is the surface a numbered block draws on: its first bookmark
// carries the number and goes to it.
type numberedSurface struct {
	canvas.Surface
	canvas.Annotator
	number int
	at     image.Point
	marked bool
}

// Bookmark implements canvas.Annotator.
func (s *numberedSurface) Bookmark(level int, title string, p image.Point) {
	if !s.marked {
		s.marked = true
		title, p = strconv.Itoa(s.number)+" "+title, s.at
	}
	s.Annotator.Bookmark(level, title, p)
}
