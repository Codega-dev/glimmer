// Package conditions evaluates a widget-level field's ordered condition → value
// list against page context and writes the winning value through the field's
// catalog setter. It is the runtime half of a property panel field that "takes
// conditions": the host authors []catalog.Conditional for a field, the
// host builds a Resolver over whatever the conditions may read (other widgets'
// values, a bound record), and calls Eval whenever any of that changes.
//
// Per-row fields (catalog FieldSpec.PerRow) are not evaluated here — the
// widget evaluates them itself, per row, through catalog.RowConditionalHost.
//
// **invariant:** after Eval, the field holds the value of the first condition
// that matches, or — when none does — the value it held when Bind ran (the
// "otherwise" value), so adding conditions never changes a field until one of
// them matches.
// **invariant:** Eval writes the field only when the winning value changes, so
// re-evaluating on every upstream change never re-applies (or repaints) an
// unchanged field.
package conditions
