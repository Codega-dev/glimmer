package print

import (
	"github.com/ricochet2200/glimmer/core"
)

// BreakHint is a block's pagination contract with the print engine. The
// zero value is the safe default: an atomic block with no forced breaks.
type BreakHint struct {
	// BreakBefore starts a fresh page before this block when the current
	// page already holds content.
	BreakBefore bool
	// BreakAfter starts a fresh page after this block (except when it is
	// the last block — a trailing break never emits an empty page).
	BreakAfter bool
	// KeepTogether marks the block atomic: it is never split, even when a
	// Splitter is available. Clear it only on a block whose widget
	// implements Splitter to declare it eligible for division.
	KeepTogether bool
	// KeepWithNext holds the block on the sheet where the next block starts:
	// a heading never ends a sheet. A run of such blocks moves as one.
	KeepWithNext bool
	// SpaceBefore is the gap above the block in pixels, dropped at the top of
	// a sheet, where the margin already separates it.
	SpaceBefore int
}

// HintFunc resolves a block's BreakHint at pagination time. Pass DefaultHint
// for the zero-config flow, or a closure reading per-instance metadata
// (e.g. a host's persisted props) with DefaultHint as the fallback.
type HintFunc func(w core.Widget) BreakHint

// Provider is implemented by a widget that declares its own pagination
// contract. The paginator prefers it over the HintFunc default.
//
// **invariant:** PrintHint is pure — it reports the contract without
// mutating the widget or its children.
type Provider interface {
	PrintHint() BreakHint
}

// DefaultHint returns w's own contract when it implements Provider,
// otherwise the atomic default (KeepTogether) plus any Tier-1 pagination
// flags authored on the widget (BaseWidget.PrintBreakBefore/After — the
// host persists these through the normal Tier-1 round-trip).
func DefaultHint(w core.Widget) BreakHint {
	if p, ok := w.(Provider); ok {
		return p.PrintHint()
	}
	h := BreakHint{KeepTogether: true}
	if w != nil {
		if b := w.Base(); b != nil {
			h.BreakBefore = b.PrintBreakBefore
			h.BreakAfter = b.PrintBreakAfter
		}
	}
	return h
}

// Splitter is implemented by a block that can divide itself across a page
// boundary — a long paragraph at a word boundary, a table at a row boundary
// with its header repeated. The paginator calls it only when the block
// does not fit the remaining space, KeepTogether is false, and (availW,
// availH) is the free rect on the current sheet.
//
// head holds the leading content (fitting availW x availH); tail carries
// the remainder for the following sheet. ok=false declines the split —
// the paginator then moves the whole block to a fresh sheet.
//
// **invariant:** neither head nor tail aliases the receiver's child list:
// splitting never mutates the screen tree the paginator measured.
// **invariant:** a returned head fits availW x availH as the paginator
// will measure it; an oversized head is placed as Overflow, never clipped,
// but that wastes the sheet the split was meant to save.
type Splitter interface {
	core.Widget
	SplitPrint(availW, availH int) (head, tail core.Widget, ok bool)
}

// Fitter is implemented by a block that can make itself smaller for paper: an
// image or a diagram taller than a sheet. The paginator asks only when the
// block declined to split and does not fit a whole sheet, or the rest of one
// under the headings that introduce it.
//
// **invariant:** FitPrint does not change the receiver. What it returns fits
// availW x availH or splits there; it returns nil when it has no such form,
// and anything else is ignored.
type Fitter interface {
	core.Widget
	FitPrint(availW, availH int) core.Widget
}

// Anchored is implemented by a block that names places on the sheet it lands
// on, so a contents list can give their page numbers (see Section.Build). The
// names are the ones it passes to canvas.Annotator.Dest when it draws.
//
// **invariant:** PrintAnchors is pure, and a split block names a place on one
// half only.
type Anchored interface {
	core.Widget
	PrintAnchors() []string
}
