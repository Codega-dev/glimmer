// Package editors provides a structured document editor widget. The Editor
// widget hosts a document tree (Node hierarchy) managed through Ops (atomic
// mutations). Flavors (Flavor interface) supply language-specific behavior:
// parsing, serialization, syntax highlighting, and key bindings. The
// host selects behavior through flavor-backed catalog variants
// (see catalog_register.go); the variant names the configuration while the
// flavor implements it — variant documentation lives in the knowledge
// base, flavor contracts live on the types here.
//
// **invariant:** every Op is applied via the OpLog (never by mutating the
// document tree directly); Op.Inverse is always called before Op.Apply so
// that undo history is captured from the pre-apply state.
package editors
