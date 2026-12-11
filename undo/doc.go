// Package undo provides a generic Op/Inverse undo/redo framework. Consumers
// (a document model, a widget tree, a config object) define their own Op
// types satisfying the Op interface; the History stack captures inverses
// before applying and replays them on Undo / Redo.
//
// Single-author by design. The per-author/collab story is kept inside
// editors.
//
// **invariant:** History.Apply(op) captures op.Inverse(state) BEFORE
// invoking op.Apply, so the inverse sees the pre-mutation state.
// **invariant:** every method on *History is safe to call on a nil receiver
// (no-ops; Can* and Undo/Redo return false). Callers may unconditionally
// route mutations through a History pointer that may be nil.
// **invariant:** a fresh Apply (not arising from Redo) clears the redo
// stack — once the user makes a new edit, prior redos are no longer
// reachable.
package undo
