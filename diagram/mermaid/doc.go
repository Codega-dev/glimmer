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
// The state diagram's statement kinds are node (a state, with its descriptions),
// edge (a transition), note, subgraph and subgraph-end (a composite's header
// and `}`, and the `--` that ends a region), direction, accTitle, accDescr,
// classDef, style and class; docs/kb/diagrams/state.md has the refs and the
// model. The state lexer is a jison rule table (state_lex.go) in the same
// scanner, and its grammar needs no separator, so statements can share a line.
//
// The entity relationship diagram's statement kinds are node (an entity with no
// block), entity (the header of an attribute block), attribute (one per
// attribute) and subgraph-end (the `}` of a block, and a subgraph's `end`), edge
// (a relationship), subgraph, direction, accTitle, accDescr, classDef, style and
// class; docs/kb/diagrams/er.md has the refs and the model. The attributes and
// the `}` of a block have a Group of their own, whose name starts with a NUL, so
// a brace on the line of its header does not set the body's indentation.
//
// The class diagram's statement kinds are class, subgraph and subgraph-end (a
// namespace's header and `}`, and the header and `}` of a class with a body),
// member (a line of a body, or `Class : text`), annotation, edge (a relation),
// note, style, cssClass, classDef, click (`click`, `link` and `callback`),
// direction, accTitle and accDescr; docs/kb/diagrams/class.md has the refs and
// the model. A member line, and the `}` that ends its body, have as Group a
// pseudo group named for the class, so a member added to a class goes before
// that `}`. Its lexer is a jison rule table (class_lex.go) in the same scanner,
// and its grammar wants a line break between statements.
//
// The sequence diagram's statement kinds are participant, create, destroy,
// message, note, activate, deactivate, autonumber, links, link, properties,
// details, title, accTitle, accDescr, subgraph (the header of a fragment or a
// box), branch (an else, and or option line) and subgraph-end; its lexer is a
// jison rule table (sequence_lex.go) in the same scanner, a statement ends with
// a line break or a `;`, and `#` starts a comment. A fragment's key and a box's
// id are the Group of what they hold; docs/kb/diagrams/sequence.md has the refs
// and the model.
//
// The C4 diagram's statement kinds are header, title, accTitle, accDescr, element (a Person,
// System, Container or Component), subgraph and subgraph-end (a boundary's header with its
// brace, and its `}`), rel, update (UpdateElementStyle and UpdateRelStyle) and layout; its lexer
// is a jison rule table (c4_lex.go) in the same scanner, and its grammar wants a line break
// between statements. A part of an element is declared by the last statement that set it;
// docs/kb/diagrams/c4.md has the refs and the model.
//
// The chart kinds are line-based and have no groups. The pie diagram's statement kinds are
// header, title, accTitle, accDescr and slice; the XY chart's are header, title, accTitle,
// accDescr, xaxis, yaxis and series; the sankey diagram's are header and link. A `;` with no
// statement before it is a comment. docs/kb/diagrams/charts.md has the refs and the models.
// The XY chart's lexer is a jison rule table (xychart_lex.go) in the same scanner.
//
// The gantt chart's statement kinds are header, dateFormat, axisFormat, tickInterval,
// todayMarker, includes, excludes, weekday, weekend, inclusiveEndDates, title, accTitle,
// accDescr, section, task and click; its lexer is a jison rule table (gantt_lex.go) in the
// same scanner, and a task's start and end are kept as written, since the dates are worked out
// by diagram.Gantt.Schedule. docs/kb/diagrams/gantt.md has the refs and the model.
//
// The mindmap's statement kinds are header, node, icon and class. Its lexer is a jison rule
// table (mindmap_lex.go) in the same scanner, run one token at a time so that, after a
// statement the grammar rejects, it can start again at the next line; a node's parent is the
// last node before it with less indentation, as mindmapDb.ts says, and the tree is the
// graph's edges. docs/kb/diagrams/mindmap.md has the refs and the model.
//
// The block diagram's statement kinds are header, columns, space, node (a block), edge (two
// blocks and the link between them), subgraph and subgraph-end (a nested block's header and its
// `end`), classDef, class and style. Its lexer is a jison rule table (block_lex.go) in the same
// scanner, run one token at a time like the mindmap's; the grammar has no separator, so statements
// share a line, and no line break reaches the grammar. A nested block is the Group of the
// statements it holds, and a block with no id has the id "block:N", a `space` "space:N". The
// reader follows blockDB.ts to the letter where an id comes twice or a `class` names an id
// before it exists, and keeps raw what the database garbles or ignores. docs/kb/diagrams/block.md
// has the refs, the model and the edits.
//
// The architecture diagram's statement kinds are header, title, accTitle, accDescr, group, service,
// junction, edge and align. It is a Langium grammar, so its lexer (architecture_lex.go) is Chevrotain's
// token order and not a jison rule table: keywords first, then the terminals in the grammar's order, and
// the first match wins, which splits an id that starts with L, R, T or B. The database applies the
// statements in its own order (groups, services, junctions, edges, alignments), and the reader does the
// same to decide which are raw; a statement is a line (the header's own line may hold one), and an
// element's parts (icon, title, `in`, a side, an arrowhead, `{group}`) are tokens the writer patches
// one by one. diagram.ArchSpatial works out the placement the database derives from the edges.
// docs/kb/diagrams/architecture.md has the refs, the model, the edits and what Mermaid's renderer does.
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
// Write copies the text a document was parsed from. When the model changed it
// compares the facets of each element with Source.Orig, copies every statement
// none of whose refs changed, re-emits the others from the model, and adds
// canonical statements for what no statement says. The engine (write.go) is
// the same for every kind; a kind registers a kindWriter from its own file's
// init saying how to value its facets, how to spell its statements, and what
// to add. The flowchart's is flowchart_write.go and flowchart_chain.go, and
// the canonical spellings are in emit.go; docs/kb/diagrams/mermaid.md lists
// them.
//
// The spliced text is read back with Parse and compared with the model (the
// facets the writer owns). If they differ the document is written canonically
// instead, with the statements the model cannot say (raw ones, unknown
// `%% glimmer:` records) kept verbatim; the splice is the rule and this is the
// net under it, and write reports when it was used.
//
// The positions block (meta.go) is rewritten when any position changed: the
// first `pos` record is replaced by one line per positioned node, the other
// `pos` records, stale ones included, are dropped, and unknown records stay.
//
// **invariant:** Parse is total: for every input it returns a non-nil Doc, never
// panics, and its Source covers the input exactly (Source.Check holds).
// **invariant:** Write(Parse(s)) == s for every string s.
// **invariant:** an edited document's text reads back as the edited model, in the
// facets the writer owns (nodes, edges, groups, classes, direction, titles for
// accessibility): by splicing where it can, canonically where it cannot.
// **invariant:** a statement the reader marked raw is in the output of every Write.
// **invariant:** the readers hold no package state beyond the immutable lexer
// tables and the reader registry filled at init, so Parse is safe for
// concurrent use.
// **invariant:** a statement the grammar rejects, or whose meaning Mermaid's
// database rejects (an unknown shape, a linkStyle index past the last edge, a
// subgraph with no end), changes nothing in the model and is a raw statement.
package mermaid
