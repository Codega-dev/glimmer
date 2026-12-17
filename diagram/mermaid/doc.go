// Package mermaid is the Mermaid codec of package diagram: it reads Mermaid
// text into a [diagram.Doc] and registers itself as the "mermaid" codec.
//
// Mermaid has no formal specification. Its grammar files and the database
// code beside them decide what text means, and they change between releases,
// so this package follows one pinned release, Mermaid 12.4.1 (jison grammars
// under packages/mermaid/src/diagrams, the detectors, and the preprocessing in
// preprocess.ts and Diagram.fromText). Where the documentation and the
// grammar disagree the grammar wins, down to its bugs: the jison lexer
// compiles `=(?!=)` to a pattern that never matches, so `=` is not an id
// character, and this reader reproduces that rather than the intent.
//
// # Reading
//
// Parse runs the framing Mermaid runs (front matter, directives, comment
// lines, CRLF, entity codes, the trailing newline), tracking where every byte
// came from. Detect picks the kind with Mermaid's detectors in their order.
// A kind with a reader (one registered with registerReader from its own
// file's init) is parsed; any other kind, and every kind glimmer does not
// draw, gives [diagram.KindUnsupported] with the body kept as one raw
// statement. The flowchart reader is a hand-written jison lexer emulation
// (an ordered rule table over a stack of start conditions, first match wins)
// and a recursive-descent parser over its tokens.
//
// # The source map
//
// Doc.Source covers the text with no gap. Each statement spans from the first
// byte of its line's indentation to and including its terminator (a newline
// or `;`). What lies between statements becomes statements of its own, with
// these kinds: "frontmatter", "directive", "comment", "blank" and "glimmer"
// (a `%% glimmer:` line, see meta.go). A statement the reader could not read
// is "raw" and is also listed in Doc.Raw. A trailing `%%` comment on a
// statement's own line belongs to that statement.
//
// Flowchart statement kinds, and the refs (element, part) each declares:
//
//	header        graph/flowchart line         doc/direction
//	node          a vertex statement           node:ID/decl, label, shape, data, classes
//	edge-chain    vertices joined by links     the node refs, and edge:eN/decl, label
//	style         style ID ...                 node:ID/decl, style
//	classDef      classDef NAMES ...           class:NAME/style
//	class         class IDS NAME               node:ID/classes (edge:, group: likewise)
//	linkStyle     linkStyle N ...              edge:eN/style, interpolate; doc/linkstyle-default
//	click         click ID ...                 node:ID/link, tooltip
//	subgraph      the header line              group:ID/decl, label
//	subgraph-end  the end line                 group:ID/end
//	direction     direction XX in a subgraph   group:ID/direction
//	accTitle, accDescr                         doc/accTitle, accDescr
//
// A statement's Group is the subgraph whose body holds it; a subgraph-end
// line counts as inside its own body. An id that is also a subgraph's is the
// group: its refs say group:ID.
//
// # Metadata
//
// `%% glimmer:` comment lines carry glimmer's own facts (today only
// `pos ID X,Y`); see meta.go. Mermaid reads them as comments.
//
// # Writing
//
// Write returns the text a document was parsed from. Re-emitting edited
// statements is the writer's job and lands in its own step.
//
// **invariant:** Parse is total: for every input it returns a non-nil Doc, never
// panics, and its Source covers the input exactly (Source.Check holds).
// **invariant:** Write(Parse(s)) == s for every string s.
// **invariant:** the readers hold no package state beyond the immutable lexer
// tables and the reader registry filled at init, so Parse is safe for
// concurrent use.
// **invariant:** a statement the grammar rejects, or whose meaning Mermaid's
// database rejects (an unknown shape, a linkStyle index past the last edge, a
// subgraph with no end), changes nothing in the model and is a raw statement.
package mermaid
