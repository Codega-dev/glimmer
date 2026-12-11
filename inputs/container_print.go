package inputs

import (
	"github.com/ricochet2200/glimmer/core"
)

// ExpandForPrint implements core.PrintExpander: the container drops into
// its full-content print form — every axis whose EFFECTIVE mode absorbs
// (scrolls or clips; EffectiveOverflowX / EffectiveOverflowY, so a fixed axis
// left at OverflowDefault expands too) goes OverflowVisible, fixed viewport
// pins on those axes are lifted so Measure reports the whole content extent,
// and scroll offsets reset to the top. Layout then arranges the full content
// and Draw paints it unclipped with no scrollbars (an axis with nothing to
// scroll shows none).
//
// The returned restore reinstates the exact screen form — the raw overflow
// fields (OverflowDefault stays Default), the full Hints struct, the
// content-min bookkeeping Measure maintains, and both scroll offsets — and is
// idempotent. Only the container's own scroll and sizing state is touched;
// children are never mutated.
func (c *Container) ExpandForPrint() (restore func()) {
	ox, oy := c.OverflowX, c.OverflowY
	hints := c.Hints
	authored, published := c.authoredMin, c.publishedMin
	offX, offY := c.scroll.OffsetX, c.scroll.OffsetY
	// Resolve both before touching the hints: lifting one axis's pins must not
	// change what the other resolves to.
	absorbX, absorbY := c.EffectiveOverflowX().absorbs(), c.EffectiveOverflowY().absorbs()

	if absorbX {
		c.OverflowX = OverflowVisible
		c.Hints.Min.W, c.Hints.Max.W = 0, 0
		c.scroll.OffsetX = 0
	}
	if absorbY {
		c.OverflowY = OverflowVisible
		c.Hints.Min.H, c.Hints.Max.H = 0, 0
		c.scroll.OffsetY = 0
	}
	c.Repaint()

	restored := false
	return func() {
		if restored {
			return
		}
		restored = true
		c.OverflowX, c.OverflowY = ox, oy
		c.Hints = hints
		c.authoredMin, c.publishedMin = authored, published
		c.scroll.OffsetX, c.scroll.OffsetY = offX, offY
		c.Repaint()
	}
}

// compile-time assertion that Container satisfies the print contract.
var _ core.PrintExpander = (*Container)(nil)
