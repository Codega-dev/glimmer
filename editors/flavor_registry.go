package editors

import (
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Location identifies a point or span inside a document URI. It is the
// editors-local counterpart to the LSP Location: the editor routes a
// flavor's cross-file definition result through OnGoToDefinition and the
// host application opens the target file. Keeping this type in editors
// (instead of importing lsp here) keeps the base editor package
// free of the language-server client: LSP-backed flavors live in
// editors/lsp and convert to this type at the boundary.
//
// Line and Character are zero-based; Character counts UTF-16 code units
// per the LSP spec. The editor's own caret math stays in document
// Positions (node IDs + rune offsets); translation happens in the
// LSP-backed flavor, which owns the doc-line layout.
//
// **invariant:** the zero Location names no target: URI is empty and the
// span is collapsed at line 0.
type Location struct {
	URI            string
	StartLine      int
	StartCharacter int
	EndLine        int
	EndCharacter   int
}

// flavorKindFactories overrides the built-in FlavorForKind switch. Leaf
// flavor packages (golang, docx) register their kind's default flavor
// here from their init, so the base editors package never imports their
// heavy dependencies (x/tools/go/analysis, archive/zip, x/image codecs).
// A kind with no registration falls back to PlainTextFlavor, so a stale
// persisted kind degrades to an editable buffer rather than failing.
//
// **invariant:** factories take no arguments and capture no host state:
// the returned Flavor parses and serializes with no filesystem, network,
// or subprocess access. Host-owned capabilities are attached in code
// after the kind is selected, never stored in the kind.
var flavorKindFactories = map[EditorFlavorKind]func() Flavor{}

// RegisterFlavorKind installs the default Flavor factory for kind,
// overriding the built-in. Called by leaf flavor packages from their
// init so importing them opts the catalog and the kind switch back in.
// A nil factory is ignored. Registering the same kind twice keeps the
// last registration.
func RegisterFlavorKind(k EditorFlavorKind, factory func() Flavor) {
	if factory == nil {
		return
	}
	flavorKindFactories[k] = factory
}

// flavorFactoryForKind returns the registered factory for k, or nil when
// the corresponding leaf package is not imported.
func flavorFactoryForKind(k EditorFlavorKind) func() Flavor {
	return flavorKindFactories[k]
}

// ByteToRune converts a byte offset into s to a rune offset. Returns -1
// on out-of-range. Exported for the leaf flavor packages (golang maps
// go/scanner byte offsets into editor runes); the base parser uses the
// same helper.
func ByteToRune(s string, byteOff int) int {
	return byteToRune(s, byteOff)
}

// FinishParse renumbers a freshly parsed tree and returns it. Flavors
// call it on every Parse return path (including empty-doc shortcuts) so
// all replicas share IDs for identical content. Exported for the leaf
// flavor packages.
func FinishParse(doc Node) Node {
	return finishParse(doc)
}

// GotoDefinitionAt resolves the symbol at pos to its declaration and
// navigates there, following the same path as F12: a same-document
// LocalDefiner match moves the caret, otherwise a flavor exposing
// Definition hands the first Location to OnGoToDefinition. Exported for
// leaf keymaps; see gotoDefinitionAt for the full contract.
func (e *Editor) GotoDefinitionAt(pos Position) bool {
	return e.gotoDefinitionAt(pos)
}

// MoveAndCollapse moves the caret to p and collapses the selection
// there. Exported for leaf flavor packages that navigate the caret
// (definition jumps); see moveAndCollapse for the positioning rules.
func (e *Editor) MoveAndCollapse(p Position) {
	e.moveAndCollapse(p)
}

// ExtendFocus moves only the selection focus to p, leaving the anchor in
// place. Exported for leaf keymaps (shift-extended navigation); see
// extendFocus for the clamping rules.
func (e *Editor) ExtendFocus(p Position) {
	e.extendFocus(p)
}

// MovePositionVertical moves p one visual line up (dir < 0) or down
// (dir > 0), preserving the preferred column across short lines.
// Exported for leaf keymaps; see movePositionVertical for the layout
// fallback when no cache entry exists yet.
func (e *Editor) MovePositionVertical(p Position, dir int) Position {
	return e.movePositionVertical(p, dir)
}

// ResetCaretBlink restarts the caret blink cycle. Leaf flavors call it
// after structural edits (newline + auto-indent) so the caret paints
// solid immediately instead of mid-blink.
func (e *Editor) ResetCaretBlink() {
	e.blinkCounter = 0
}

// PointForPosition returns the content-space point of doc position p,
// used by hosts to anchor popups and menus at the caret. Exported for
// leaf flavor packages and host code; see pointForPosition for the
// coordinate contract.
func (e *Editor) PointForPosition(p Position) render.Point {
	return e.pointForPosition(p)
}

// EffFill, EffText, EffBorderColor and EffBorderWidth report the chrome
// colors the property panel edits: the explicit field when set, otherwise the
// theme default. Exported for the leaf catalog registrations, which
// read them through the same closures the base registration used;
// see effFill for the resolution order.
func (e *Editor) EffFill() theme.ColorValue        { return e.effFill() }
func (e *Editor) EffText() theme.ColorValue        { return e.effText() }
func (e *Editor) EffBorderColor() theme.ColorValue { return e.effBorderColor() }
func (e *Editor) EffBorderWidth() theme.DimValue   { return e.effBorderWidth() }

// InvalidateChromeStyle drops the cached chrome style so the next Draw
// rebuilds it from the current Fill / TextColor / Border fields.
// Exported for the leaf catalog registrations, which set a style field
// and then invalidate, mirroring the base registration.
func (e *Editor) InvalidateChromeStyle() { e.chromeStyle = nil }

// Suggestion attribute keys and values. Tracked-change runs (Word
// revisions, suggest mode) mark leaves with the SuggestAttr key holding
// SuggestIns or SuggestDel, plus optional SuggestByAttr (author),
// SuggestAtAttr (unix provenance timestamp) and SuggestIDAttr (the id the
// suggestion is saved under; ExtractReview derives one when it is absent). Exported for the docx leaf,
// which round-trips w:ins/w:del through the same marks; see suggest.go
// for the suggestion lifecycle.
const (
	SuggestAttr   = suggestAttr
	SuggestByAttr = suggestByAttr
	SuggestAtAttr = suggestAtAttr
	SuggestIDAttr = suggestIDAttr
	SuggestIns    = suggestIns
	SuggestDel    = suggestDel
)

// FenceInfoAttr is the embed-leaf attribute holding a fence's info string
// (the language word plus any trailing arguments). Exported for the docx
// leaf, which reads live fence embeds back; see embed_fence.go for the
// fence embed lifecycle.
const FenceInfoAttr = fenceInfoAttr

// FenceBodyAttr is the embed-leaf attribute holding a fence's code body.
// RawDataAttr is the embed-leaf attribute holding a raw embed's foreign
// payload (e.g. raw HTML). Exported for the docx leaf, which persists
// live embeds as code; see embed_fence.go and embed_raw.go.
const FenceBodyAttr = fenceBodyAttr
const RawDataAttr = rawDataAttr

// NewFenceEmbed builds the live embed leaf for a fenced block whose info
// string names a registered builder, or nil when no builder is
// registered (the caller keeps a plain code block). Exported for the
// docx leaf, which materializes fences under the same rule as the
// markdown front-end; see newFenceEmbed for the durable attrs.
func NewFenceEmbed(info, body string) *EmbedNode {
	build := fenceEmbedBuilderFor(info)
	if build == nil {
		return nil
	}
	return newFenceEmbed(info, body, build)
}

// NewBlockquoteNode returns a container node with the blockquote chrome:
// the quote bar the markdown front-end uses for `>` lines. Exported for
// the docx leaf, which maps Word quote styles onto the same container.
func NewBlockquoteNode() *ContainerNode {
	return NewContainerNode(blockquoteChrome{})
}

// TableCell is one table-embed cell for the docx leaf: Plain is the
// display/edit text, MD the cell's source — the durable value, never ""
// once normalised for a cell with content. An edit replaces the source;
// an untouched cell keeps its bytes.
type TableCell struct {
	Plain string
	MD    string
}

// Markdown returns the cell's serialize form: its source.
func (c TableCell) Markdown() string {
	return c.MD
}

// NewTableEmbedCells builds a table embed leaf from header and row
// cells, with no column alignment. Exported for the docx leaf, which
// maps Word tables onto the same embed; see newTableEmbedCells.
func NewTableEmbedCells(headers []TableCell, rows [][]TableCell) *EmbedNode {
	gh := make([]gridCell, len(headers))
	for i, h := range headers {
		gh[i] = gridCell{plain: h.Plain, md: h.MD}
	}
	gr := make([][]gridCell, len(rows))
	for i, row := range rows {
		gr[i] = make([]gridCell, len(row))
		for j, c := range row {
			gr[i][j] = gridCell{plain: c.Plain, md: c.MD}
		}
	}
	return newTableEmbedCells(gh, gr, nil)
}

// TableGridOf decodes a table embed's grid attr into header and row
// cells. Missing or ragged attrs decode to padded empties, never an
// error; a non-table embed yields no headers. Exported for the docx
// leaf, which renders tables back to Word; see decodeGrid.
func TableGridOf(eb *EmbedNode) (headers []TableCell, rows [][]TableCell) {
	grid, _ := eb.Attr(tableGridAttr).(map[string]any)
	g := decodeGrid(grid)
	for _, h := range g.headers {
		headers = append(headers, TableCell{Plain: h.plain, MD: h.md})
	}
	for _, row := range g.rows {
		var out []TableCell
		for _, c := range row {
			out = append(out, TableCell{Plain: c.plain, MD: c.md})
		}
		rows = append(rows, out)
	}
	return headers, rows
}

// RangeLeaves returns the text leaves intersecting r in document order,
// skipping embeds and empty intersections. Exported for the docx leaf,
// which maps comment ranges onto leaves; see leavesInRange.
func RangeLeaves(doc Node, r Range) []Node {
	var out []Node
	for _, sp := range leavesInRange(doc, r) {
		out = append(out, sp.leaf)
	}
	return out
}

// RangeSpan is one leaf's slice of a highlight range: the leaf ID plus
// the covered rune offsets within it.
type RangeSpan struct {
	ID         string
	Start, End int
}

// SpansOfRange splits r into per-leaf spans in document order, clamping
// both ends into their leaves; stale endpoints resolve empty. Exported
// for the docx leaf, which verifies comment anchor coverage; see
// spansOfRange.
func (e *Editor) SpansOfRange(r Range) []RangeSpan {
	var out []RangeSpan
	for _, sp := range e.spansOfRange(r) {
		out = append(out, RangeSpan{ID: sp.id, Start: sp.start, End: sp.end})
	}
	return out
}

// LeadingCheckboxEmbed returns the block's first child when it is a
// checkbox embed, else nil. Exported for the docx leaf, which treats a
// checkbox line's indicator as structural; see leadingCheckboxEmbed.
func LeadingCheckboxEmbed(block Node) *EmbedNode {
	return leadingCheckboxEmbed(block)
}

// NewRawEmbed builds an opaque leaf holding data verbatim. format names
// the payload ("html", …) for future renderers. Exported for the docx
// leaf tests, which persist raw payloads as code; see newRawEmbed.
func NewRawEmbed(format, data string) *EmbedNode {
	return newRawEmbed(format, data)
}

// EnsureNonEmptyPara appends an empty text run when para has no children,
// so the caret always has a leaf to land in. Exported for the docx leaf,
// which builds paragraphs run by run; see ensureNonEmptyPara.
func EnsureNonEmptyPara(para *ParagraphNode) {
	ensureNonEmptyPara(para)
}

// NewImageEmbed constructs the image EmbedNode for url/alt through the
// flavor's OnLoadImage loader. Exported for the docx leaf, which serves
// archive media through the same embed; see newImageEmbed.
func (f MarkdownFlavor) NewImageEmbed(url, alt string) *EmbedNode {
	return f.newImageEmbed(url, alt)
}
