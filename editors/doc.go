// Package editors provides a structured document editor widget. The Editor
// widget hosts a document tree (Node hierarchy) managed through Ops (atomic
// mutations). Flavors (Flavor interface) supply language-specific behavior:
// parsing, serialization, syntax highlighting, and key bindings. The
// host selects behavior through flavor-backed catalog variants
// (see catalog_register.go); the variant names the configuration while the
// flavor implements it — variant documentation lives in the knowledge
// base, flavor contracts live on the types here.
//
// Meta (meta.go, meta_yaml.go) models a document's front-matter block on its
// own, with no editor wiring yet: ParseFrontMatter cuts it off a source string
// by the same rule omni's wiki uses, and edits rewrite one key's lines only.
//
// **invariant:** every Op is applied via the OpLog (never by mutating the
// document tree directly); Op.Inverse is always called before Op.Apply so
// that undo history is captured from the pre-apply state.
// **invariant:** a Meta never loses a byte it did not edit: ParseFrontMatter's
// block plus body is its input, and an invalid or TOML block is kept raw.
package editors
