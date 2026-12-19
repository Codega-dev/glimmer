package print

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// Placed is one block assigned to a page. Bounds is page-local: X is
// relative to the content origin (0 = content left edge), Y accumulates
// from the content top edge. W is always the measured width; H the
// measured height.
//
// Overflow marks a block taller than the full content height. It is placed
// alone — never clipped to fit — so the caller can decide: shrink, scale,
// or warn. Pagination reports overflow; it does not hide it.
type Placed struct {
	Widget   core.Widget
	Bounds   render.Rect
	Overflow bool
}

// Page is one printed page of content blocks in document order.
type Page struct {
	Items []Placed
}

// Paginate flows children (a page root's top-level blocks, in document
// order) across pages of contentW x contentH. Each child is measured once
// with Constraints{MaxW: contentW} and unbounded height; Measure is pure,
// so the screen tree is untouched.
//
// Flow rules, in order per block:
//  1. BreakBefore on a non-empty page opens a fresh page first.
//  2. KeepWithNext on a non-empty page opens a fresh page first when the next
//     block cannot start on this one below it, unless all that is above is
//     held the same way and would be left behind.
//  3. A block that fits the remaining space, with its SpaceBefore, is placed.
//  4. Otherwise, when it implements Splitter and KeepTogether is false, the
//     head stays and the tail is re-queued (the tail may split again across
//     further pages); else the block moves to a fresh page.
//  5. A block that still does not fit a fresh page, or the rest of one that
//     holds only the headings above it, is asked to shrink (Fitter); one that
//     cannot moves to a page of its own, with Overflow set when it is taller
//     than contentH.
//  6. BreakAfter (except on the final block) opens a fresh page after.
//
// An empty input yields no pages. hint may be nil, meaning DefaultHint.
func Paginate(children []core.Widget, hint HintFunc, contentW, contentH int) []Page {
	if hint == nil {
		hint = DefaultHint
	}
	// Drop nils up front so indexing below never guards.
	blocks := make([]core.Widget, 0, len(children))
	for _, c := range children {
		if c != nil {
			blocks = append(blocks, c)
		}
	}
	if len(blocks) == 0 || contentW <= 0 || contentH <= 0 {
		return nil
	}

	f := &flow{hint: hint, w: contentW, h: contentH, blocks: blocks, left: contentH}
	for i := 0; i < len(f.blocks); i++ {
		w := f.blocks[i]
		h := hint(w)
		if len(f.cur.Items) > 0 && (h.BreakBefore || (h.KeepWithNext && !f.held && !f.nextStarts(i, f.left))) {
			f.flush()
		}
		gap := f.gap(h)
		natural := f.height(w)
		if natural > f.left-gap {
			if head, tail, ok := f.split(w, h, f.left-gap); ok {
				f.place(head, gap, f.height(head), false, false)
				f.flush()
				f.blocks[i] = tail
				i--
				continue
			}
			if len(f.cur.Items) == 0 || f.held {
				if small := f.shrink(w, f.left-gap); small != nil {
					f.blocks[i] = small
					i-- // it fits, or splits, where it stands
					continue
				}
			}
			if len(f.cur.Items) > 0 {
				f.flush()
				i-- // retried against a whole page
				continue
			}
			f.place(w, 0, natural, true, false)
			f.flush()
			continue
		}
		f.place(w, gap, natural, false, h.KeepWithNext)
		if h.BreakAfter && i < len(f.blocks)-1 {
			f.flush()
		}
	}
	f.flush()
	return f.pages
}

// maxSplitRounds bounds re-queued tails: a Splitter that returns its input as
// the tail (no progress) would otherwise loop forever. The contract requires a
// strictly smaller tail; the pointer check in split enforces the common case
// and this cap is the backstop.
const maxSplitRounds = 1 << 16

// flow is the state of one Paginate run.
type flow struct {
	hint   HintFunc
	w, h   int // content size
	blocks []core.Widget
	pages  []Page
	cur    Page
	y      int
	left   int
	held   bool // cur holds only KeepWithNext blocks, and at least one
	rounds int
}

func (f *flow) height(w core.Widget) int {
	return w.Measure(render.Constraints{MaxW: f.w}).H
}

// gap is the block's SpaceBefore where it stands: none on an empty page.
func (f *flow) gap(h BreakHint) int {
	if len(f.cur.Items) == 0 {
		return 0
	}
	return h.SpaceBefore
}

func (f *flow) flush() {
	if len(f.cur.Items) > 0 {
		f.pages = append(f.pages, f.cur)
		f.cur = Page{}
	}
	f.left, f.y, f.held = f.h, 0, false
}

func (f *flow) place(w core.Widget, gap, h int, overflow, keepWithNext bool) {
	f.held = keepWithNext && (f.held || len(f.cur.Items) == 0)
	f.cur.Items = append(f.cur.Items, Placed{
		Widget:   w,
		Bounds:   render.Rect{X: 0, Y: f.y + gap, W: w.Measure(render.Constraints{MaxW: f.w}).W, H: h},
		Overflow: overflow,
	})
	f.y += gap + h
	f.left -= gap + h
}

// split divides w for availH when it may and can make progress.
func (f *flow) split(w core.Widget, h BreakHint, availH int) (head, tail core.Widget, ok bool) {
	s, can := w.(Splitter)
	if !can || h.KeepTogether || availH <= 0 || f.rounds >= maxSplitRounds {
		return nil, nil, false
	}
	head, tail, ok = s.SplitPrint(f.w, availH)
	if !ok || head == nil || tail == nil || tail == w || f.height(head) > availH {
		return nil, nil, false
	}
	f.rounds++
	return head, tail, true
}

// shrink asks w for a form that fits availH, or splits there; nil when it has
// none. Less than half a sheet is not worth a smaller picture: the headings
// above it stay behind then.
func (f *flow) shrink(w core.Widget, availH int) core.Widget {
	ft, ok := w.(Fitter)
	if !ok || availH < f.h/2 {
		return nil
	}
	small := ft.FitPrint(f.w, availH)
	if small == nil {
		return nil
	}
	if f.height(small) > availH {
		if _, _, ok := f.split(small, f.hint(small), availH); !ok {
			return nil
		}
	}
	return small
}

// nextStarts reports whether the run of KeepWithNext blocks from i fits left
// together with the start of the block after it.
func (f *flow) nextStarts(i, left int) bool {
	for ; i < len(f.blocks); i++ {
		w := f.blocks[i]
		h := f.hint(w)
		left -= f.gap(h)
		need := f.height(w)
		if !h.KeepWithNext {
			if need <= left {
				return true
			}
			_, _, ok := f.split(w, h, left)
			return ok
		}
		if left -= need; left < 0 {
			return false
		}
		if i+1 < len(f.blocks) && f.hint(f.blocks[i+1]).BreakBefore {
			return true
		}
	}
	return true
}
