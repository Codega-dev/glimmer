package core

// PrintExpander is implemented by scrollable widgets (notably
// inputs.Container and inputs.Tree) that can switch to a full-content
// print form: unclipped, unscrolled to the top, without scrollbars, and
// with any fixed viewport sizing lifted so Measure reports the whole
// content extent.
//
// The print pipeline (print ExpandForPrint, called internally by
// RenderPages) expands every expander before paginating and invokes the
// restore afterwards, so scrolled content prints in full instead of just
// its viewport. Callers paginating manually call ExpandForPrint
// themselves.
//
// **invariant:** ExpandForPrint is fully reversible: invoking the returned
// restore reinstates the exact screen form (overflow modes, size hints,
// scroll offsets), restore is idempotent, and expansion never mutates
// children — only the widget's own scroll and sizing state.
type PrintExpander interface {
	Widget
	// ExpandForPrint switches the widget to its full-content print form
	// and returns a restore func reinstating the screen form.
	ExpandForPrint() (restore func())
}
