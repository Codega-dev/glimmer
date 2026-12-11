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
//  2. A block taller than contentH takes its own page with Overflow set.
//  3. A block that fits the remaining space is placed.
//  4. Otherwise the block moves to a fresh page; when it implements
//     Splitter and KeepTogether is false, the head stays and the tail is
//     re-queued (the tail may split again across further pages).
//  5. BreakAfter (except on the final block) opens a fresh page after.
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

	heightOf := func(w core.Widget) int {
		return w.Measure(render.Constraints{MaxW: contentW}).H
	}

	var pages []Page
	var cur Page
	remaining := contentH
	y := 0

	// splitGuard bounds re-queued tails: a Splitter that returns its input
	// as the tail (no progress) would otherwise loop forever. The contract
	// requires a strictly smaller tail; the pointer check enforces the
	// common case and the round cap is the backstop.
	splitRounds := 0
	const maxSplitRounds = 4096

	flush := func() {
		if len(cur.Items) > 0 {
			pages = append(pages, cur)
			cur = Page{}
		}
		remaining = contentH
		y = 0
	}

	place := func(w core.Widget, h int, overflow bool) {
		sz := w.Measure(render.Constraints{MaxW: contentW})
		cur.Items = append(cur.Items, Placed{
			Widget:   w,
			Bounds:   render.Rect{X: 0, Y: y, W: sz.W, H: h},
			Overflow: overflow,
		})
		y += h
		remaining -= h
	}

	for i := 0; i < len(blocks); i++ {
		w := blocks[i]
		h := hint(w)
		natural := heightOf(w)

		if h.BreakBefore && len(cur.Items) > 0 {
			flush()
		}

		switch {
		case natural > contentH:
			// Oversize: never clip. Flush any pending page, then try a
			// split once so a splittable giant still fills pages; an
			// atomic giant (or a declined split) takes its own page.
			flush()
			if s, ok := w.(Splitter); ok && !h.KeepTogether {
				if head, tail, splitOK := s.SplitPrint(contentW, contentH); splitOK && head != nil && tail != nil && tail != w && splitRounds < maxSplitRounds {
					splitRounds++
					hh := heightOf(head)
					if hh <= contentH {
						place(head, hh, false)
						flush()
						// The head is placed; reprocess the tail in place.
						// Its BreakBefore is harmless: the page is fresh.
						blocks[i] = tail
						i--
						continue
					}
				}
			}
			place(w, natural, true)
			flush()
		case natural <= remaining:
			place(w, natural, false)
		default:
			// Doesn't fit the remainder: split when eligible, else carry
			// the whole block to a fresh page.
			if s, ok := w.(Splitter); ok && !h.KeepTogether {
				if head, tail, splitOK := s.SplitPrint(contentW, remaining); splitOK && head != nil && tail != nil && tail != w && splitRounds < maxSplitRounds {
					splitRounds++
					place(head, heightOf(head), false)
					flush()
					blocks[i] = tail
					i--
					continue
				}
			}
			flush()
			place(w, natural, false)
		}

		if h.BreakAfter && i < len(blocks)-1 {
			flush()
		}
	}
	flush()
	return pages
}
