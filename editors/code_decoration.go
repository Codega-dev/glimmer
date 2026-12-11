package editors

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// inlineCodeChipHook, when set, receives every chip rectangle and corner radius
// drawInlineCodeChip paints. Tests use it to compare the painted chip with the
// glyph geometry the editor's caret model reports; nothing sets it in production.
var inlineCodeChipHook func(chip render.Rect, radius int)

// drawInlineCodeChip paints the rounded, cap-height chip behind an inline-code
// run — the one shared inline-code decoration. The editor's paragraph painter
// calls it directly; the theme font card matches it by rendering a real editor
// preview through this same path (rather than re-drawing a look-alike), so the
// two never drift.
//
// glyphL / glyphR are the run slice's left and right x in layer space (the
// glyph-cell span, before any padding); baseline is the text baseline; emPx is
// the run's em size, which sets the chip's cap height. The caller draws the
// run's glyphs on top in the Code role's colour.
//
// The chip is inset horizontally by inlineCodePadX beyond the glyph cells. The
// paragraph painter reserves that inset in the flow (reserveInlineCodeChipPadding)
// so the chip's fill sits in its own margin instead of swallowing the
// inter-word space. The margin after a chip is leading space of the next
// slice: ParagraphNode.Paint starts the slice after a code run padX right of
// the chip's inner edge, so the word after the chip clears it.
func drawInlineCodeChip(layer canvas.Surface, glyphL, glyphR, baseline int, emPx float64) {
	bg, border, _ := themedCode()
	padX := inlineCodePadX()
	capH := int(emPx * inlineCodeCapHeightEm)
	chip := render.Rect{
		X: glyphL - padX,
		Y: baseline - capH - padX,
		W: glyphR - glyphL + 2*padX,
		H: capH + 2*padX,
	}
	// The corner radius equals the inset, so the glyph cells always sit on
	// the chip's straight part and the curve never clips a letter.
	chipR := padX
	if inlineCodeChipHook != nil {
		inlineCodeChipHook(chip, chipR)
	}
	render.DrawRoundedFilled(layer, chip, chipR, bg)
	// Hairline border so the chip reads as a discrete token, not just tinted
	// text — the same edge a code block draws.
	render.DrawRoundedOutline(layer, chip, chipR, 1, border)
}

// codeBlockChrome is the fenced-code-block decoration: a rounded code
// panel, an optional header band carrying the language label over a divider, and
// a hairline border — fill and edge from themedCode, shared with the inline chip. It implements ContainerChrome, so the
// block's surface/header/border are a self-contained, unit-testable unit that a
// CodeBlockNode draws through — the analogue of blockquoteChrome. The block's
// code *text* is not the chrome's concern; the node paints its monospace,
// syntax-highlighted lines inside Inset().
//
// The theme font card's Code Block preview matches the editor by rendering a
// real editor through this same chrome, rather than re-drawing a look-alike.
//
// **invariant:** lang is the fence's info string ("" for a bare fence, which
// suppresses the header); Inset().Top reserves the header height so a bare
// fence keeps the same geometry it had before headers existed.
type codeBlockChrome struct{ lang string }

func (c codeBlockChrome) Kind() string { return "code" }

// headerH is the height of the language-chip band, or 0 for a bare fence. Kept
// identical to codeBlockHeaderH (which the caret math reads) so paint and caret
// never diverge.
func (c codeBlockChrome) headerH() int { return codeBlockHeaderHeight(c.lang) }

func (c codeBlockChrome) Inset() render.Box {
	pad, _ := themedCodeBlockGeom()
	return render.Box{Left: pad, Right: pad, Top: pad + c.headerH(), Bottom: pad}
}

func (c codeBlockChrome) Paint(layer canvas.Surface, bounds render.Rect) {
	pad, radius := themedCodeBlockGeom()
	bg, border, langCol := themedCode()
	render.DrawRoundedFilled(layer, bounds, radius, bg)

	// Header band: the language label sits on the code's text edge (flush
	// with the code below) over a hairline divider. Only fences that
	// declare a language draw it (headerH is 0 for bare fences), so header-less
	// blocks keep their original geometry.
	if h := c.headerH(); h > 0 {
		chipH := render.MainLineHeightAtScale(1.0)
		render.DrawBasicText(layer, c.lang, bounds.X+pad, bounds.Y+(h-chipH)/2+render.MainBaselineAtScale(1.0), langCol)
		render.DrawRoundedFilled(layer, render.Rect{X: bounds.X, Y: bounds.Y + h - 1, W: bounds.W, H: 1}, 0, border)
	}

	// Border last so it frames cleanly over the fills. The code text is inset by
	// Inset() and never overlaps this hairline.
	render.DrawRoundedOutline(layer, bounds, radius, 1, border)
}
