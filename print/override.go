package print

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// PrintVariantName is the catalog variant a widget registers for its
// printer-friendly look. ApplyPrintVariants applies it wherever present;
// widgets without one print as-is. See docs/kb/printing.md for the
// authoring contract.
const PrintVariantName = "Print"

// Builder is implemented by a page whose printed composition differs from
// its screen composition — hidden navigation, an added letterhead, a
// reordered section — rather than just a restyle. The print pipeline calls
// ForPrint before paginating; a page without this keeps its screen tree.
//
// **invariant:** BuildPrint returns a print-dedicated tree and never
// mutates the receiver's screen children — the screen stays interactive
// while the print tree is measured, laid out, and drawn.
type Builder interface {
	BuildPrint() core.Widget
}

// ForPrint returns the tree to paginate: root's BuildPrint when it
// implements Builder, otherwise root itself. A nil root yields nil.
func ForPrint(root core.Widget) core.Widget {
	if root == nil {
		return nil
	}
	if b, ok := root.(Builder); ok {
		if p := b.BuildPrint(); p != nil {
			return p
		}
	}
	return root
}

// ApplyPrintVariants walks root and applies the Print variant wherever the
// widget's catalog base registers one. Best-effort by design: unknown
// types, missing variants, and stale field references are skipped, never
// fatal — a page with no Print variants prints unchanged. Mirrors the
// sourcetrip philosophy that a stale saved reference can't break a render.
func ApplyPrintVariants(root core.Widget) {
	if root == nil {
		return
	}
	if _, ok := catalog.LookupVariant(baseNameOf(root), PrintVariantName); ok {
		_ = catalog.ApplyVariant(root, baseNameOf(root), PrintVariantName)
	}
	for _, c := range root.Children() {
		if c != nil {
			ApplyPrintVariants(c)
		}
	}
}

// baseNameOf derives a widget's catalog base name from its Go type — the
// same derivation sourcetrip's catalogBaseName uses (pointer stripped,
// package qualifier dropped). It is a heuristic for the walk only;
// ApplyVariant re-resolves through Lookup and fails gracefully on mismatch.
func baseNameOf(w core.Widget) string {
	short := strings.TrimPrefix(fmt.Sprintf("%T", w), "*")
	if i := strings.LastIndex(short, "."); i >= 0 {
		short = short[i+1:]
	}
	return short
}
