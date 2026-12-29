package editors

import (
	"bytes"
	"slices"
	"strings"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

// InsertBlocks puts blocks, taken from another document, at the caret, in place of
// what is selected, as one step to undo. A single paragraph of text goes into the
// line. Of several, the first goes on the line the caret is in when it is text, and
// what followed the caret comes after the last. A list pasted into a list of its kind
// gives its items to it. In a code block their text goes in, and nothing else.
//
// While Suggesting is on, their text is one suggestion for each block. Pictures,
// tables and code cannot be one (see SuggestingNote) and go in as they are.
//
// **Ensures:** what goes in are copies of blocks, with ids of their own (those of a
// parsed text are counted from one, so they may be this document's too); the caret is behind what was put in; one Undo takes it out.
// **On a read-only editor, or no blocks:** nothing happens.
func (e *Editor) InsertBlocks(blocks []Node) {
	if !e.effectiveEditable() || len(blocks) == 0 {
		return
	}
	blocks = slices.Clone(blocks)
	for i, b := range blocks {
		blocks[i] = b.CloneFresh()
	}
	e.beginUndoGroup()
	defer e.endUndoGroup()
	if !e.Selection.IsCollapsed() {
		e.DeleteRange(e.Selection)
	}
	if e.inCodeBlock(e.Selection.Focus.NodeID) {
		doc := NewDocNode()
		doc.SetChildren(blocks)
		e.InsertText(e.Selection.Focus, PlainTextFlavor{}.Serialize(doc))
		return
	}
	if e.Suggesting {
		markInserted(blocks, e.Author)
	}
	if len(blocks) == 1 && isPlainParagraph(blocks[0]) && !blockIsAtomic(blocks[0]) {
		e.insertRuns(blocks[0].Children())
		return
	}

	here := e.caretBlock()
	if here == nil {
		return
	}
	// The line is cut where the caret is, unless one side of it is empty.
	before, after := here, Node(nil)
	switch {
	case blockIsAtomic(here):
		if e.Selection.Focus.Offset == 0 {
			before, after = nil, here
		}
	case blockIsEmpty(here):
	case e.caretAtEdge(here, false):
		before, after = nil, here
	case !e.caretAtEdge(here, true):
		e.splitKeepingLook(e.Selection.Focus)
		after = e.caretBlock()
	}
	// first and last meet the text on their side of the caret.
	if before != nil && !blockIsEmpty(before) && !blockIsAtomic(before) && len(blocks) > 1 && isPlainParagraph(blocks[0]) && !blockIsAtomic(blocks[0]) {
		e.caretToEnd(before)
		e.insertRuns(blocks[0].Children())
		blocks = blocks[1:]
	}

	anchor, side := before, 1
	if anchor == nil {
		anchor, side = after, 0
	}
	parent, at := FindParent(e.Doc, anchor.NodeID())
	if parent == nil {
		return
	}
	empty := before != nil && blockIsEmpty(before)
	item, inItem := parent.(*ListItemNode)
	last := blocks[len(blocks)-1]
	if l, ok := blocks[0].(*ListNode); ok && inItem && len(blocks) == 1 && at+1 >= len(item.Children())-boolInt(after != nil) {
		// The items join the list around the caret.
		if outer, row := FindParent(e.Doc, item.NodeID()); outer != nil {
			if around, ok := outer.(*ListNode); ok && around.Ordered() == l.Ordered() {
				items := slices.Clone(l.Children())
				for i, it := range items {
					e.insertNode(outer, row+side+i, it)
				}
				if after != nil && before != nil { // the rest of the line is an item too
					rest := NewListItemNode()
					if item.Task() != "" {
						rest.SetAttr("task", "unchecked")
					}
					_ = e.applyOp(&OpRemoveNode{NodeID: after.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
					rest.AppendChild(after)
					e.insertNode(outer, row+1+len(items), rest)
				}
				if empty {
					_ = e.applyOp(&OpRemoveNode{NodeID: item.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
				}
				e.caretToEnd(items[len(items)-1])
				return
			}
		}
	}
	for i, n := range blocks {
		e.insertNode(parent, at+side+i, n)
	}
	if empty && !(inItem && at == 0 && !isPlainParagraph(blocks[0])) { // an item keeps its first paragraph
		_ = e.applyOp(&OpRemoveNode{NodeID: before.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
	}
	e.caretToEnd(last)
	// A page that ends with a picture or a table leaves no line to go on writing in.
	if blockIsAtomic(last) && after == nil {
		e.insertParagraphBeside(last, false)
	}
}

// splitKeepingLook is SplitNode for a run with a look (bold, a link): OpSplitNode makes
// a plain run of what follows p, so the run is cut there first and its second half
// moves on as it is.
func (e *Editor) splitKeepingLook(p Position) {
	leaf := FindNode(e.Doc, p.NodeID)
	if isTextRun(leaf) && p.Offset > 0 && p.Offset < leaf.RuneCount() && !sameLook(leaf, NewTextRunNode("")) && !e.splitRun(leaf, p.Offset, nextNodeID()) {
		return
	}
	e.SplitNode(p)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (e *Editor) insertNode(parent Node, at int, n Node) {
	_ = e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: at, Inserted: n, AuthorID: e.Author, Stamp: nextLamportTS()})
}

// isPlainParagraph reports whether n is a paragraph of text and no heading.
func isPlainParagraph(n Node) bool {
	p, ok := n.(*ParagraphNode)
	lvl, _ := n.Attr("headerLevel").(int)
	return ok && p != nil && lvl == 0
}

// caretBlock is the paragraph or other innermost block the caret is in.
func (e *Editor) caretBlock() Node {
	if b := BlockOf(e.Doc, e.Selection.Focus.NodeID); b != nil && b != e.Doc {
		return b
	}
	return nil
}

// caretAtEdge reports whether nothing of block is after the caret, or before it.
func (e *Editor) caretAtEdge(block Node, end bool) bool {
	leaves := LeavesInOrder(block)
	i := slices.IndexFunc(leaves, func(l Node) bool { return l.NodeID() == e.Selection.Focus.NodeID })
	if i < 0 {
		return false
	}
	rest, off := leaves[:i], e.Selection.Focus.Offset == 0
	if end {
		rest, off = leaves[i+1:], e.Selection.Focus.Offset >= leaves[i].RuneCount()
	}
	return off && !slices.ContainsFunc(rest, func(l Node) bool { return l.RuneCount() > 0 })
}

func (e *Editor) caretToEnd(n Node) {
	leaves := LeavesInOrder(n)
	if len(leaves) == 0 {
		return
	}
	l := leaves[len(leaves)-1]
	at := Position{NodeID: l.NodeID(), Offset: l.RuneCount()}
	e.Selection = Range{Anchor: at, Focus: at}
}

// insertRuns puts runs, pictures and line breaks in the line at the caret.
func (e *Editor) insertRuns(nodes []Node) {
	nodes = slices.DeleteFunc(slices.Clone(nodes), func(n Node) bool { return isTextRun(n) && n.Text() == "" })
	block := e.caretBlock()
	if len(nodes) == 0 || block == nil {
		return
	}
	if blockIsAtomic(block) {
		// Beside a picture or a table there is no line; it needs one of its own.
		e.insertParagraphBeside(block, e.Selection.Focus.Offset == 0)
		block = e.caretBlock()
	}
	at := e.Selection.Focus
	i := slices.IndexFunc(block.Children(), func(n Node) bool { return n.NodeID() == at.NodeID })
	if i < 0 {
		return
	}
	leaf := block.Children()[i]
	switch {
	case at.Offset <= 0:
	case at.Offset < leaf.RuneCount() && isTextRun(leaf):
		if !e.splitRun(leaf, at.Offset, nextNodeID()) {
			return
		}
		i++
	default:
		i++
	}
	if lvl, _ := block.Attr("headerLevel").(int); lvl > 2 { // see glfm.md: only the first two levels can hold a break
		for k, n := range nodes {
			if isHardBreak(n) {
				nodes[k] = NewTextRunNode(" ")
			}
		}
	}
	for k, n := range nodes {
		e.insertNode(block, i+k, n)
	}
	last := nodes[len(nodes)-1]
	if !isTextRun(last) || last.Attr("linkURL") != nil {
		// What is typed next is neither the picture's nor the link's.
		if kids := block.Children(); i+len(nodes) >= len(kids) || !isTextRun(kids[i+len(nodes)]) {
			run := NewTextRunNode("")
			e.insertNode(block, i+len(nodes), run)
		}
		next := block.Children()[i+len(nodes)]
		e.Selection = collapsedSelection(Position{NodeID: next.NodeID()})
		return
	}
	if kids := block.Children(); leaf.Text() == "" && isTextRun(leaf) && slices.Contains(kids, leaf) {
		// It stood for the empty line.
		_ = e.applyOp(&OpRemoveNode{NodeID: leaf.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
	}
	e.Selection = collapsedSelection(Position{NodeID: last.NodeID(), Offset: last.RuneCount()})
}

// markInserted makes the text of blocks insertions that by suggests, one for each
// block that holds text.
func markInserted(blocks []Node, by string) {
	now := suggestNow()
	for _, b := range blocks {
		walkNodes(b, func(n Node) bool {
			if _, code := n.(*CodeBlockNode); code {
				return false
			}
			if p, ok := n.(*ParagraphNode); ok {
				attrs := markAttrs([]suggestMark{{Kind: suggestIns, ID: newReviewID("s"), By: by, At: now, Updated: now}})
				for _, l := range p.Children() {
					if isTextRun(l) && l.Text() != "" {
						setAttrs(l, attrs)
					}
				}
			}
			return true
		})
	}
}

// pasteHTML pastes what another program put on the clipboard as HTML, with its
// structure. It reports false, and does nothing, when there is no more in it than in
// the clipboard's plain text, or when the document has no form for it.
//
// Pictures go to the host like any other (OnInsertImage, ImageImporter), each from its
// place in the text. One of another site that the host cannot get does not stay: it
// would show for whoever may see that site, and for nobody else.
func (e *Editor) pasteHTML(src string) bool {
	if !isMarkdownFamilyFlavor(e.Flavor) || e.inCodeBlock(e.Selection.Focus.NodeID) {
		return false
	}
	f, ok := e.Flavor.(imageEmbedFlavor)
	if !ok {
		return false
	}
	doc, pictures := readHTML(src, f)
	if doc == nil {
		return false
	}
	// Written and read once, it is what the page will be when it is opened again.
	blocks := e.Flavor.Parse(e.Flavor.Serialize(doc)).Children()
	if len(blocks) == 0 || isPlainLine(blocks) {
		return false
	}
	e.beginUndoGroup()
	e.InsertBlocks(blocks)
	e.settlePastedPictures(pictures)
	e.endUndoGroup()
	return true
}

// pastePlain pastes the clipboard's text and nothing else of it: no formatting, no
// structure, no picture. It is the key's Run, and has always handled it.
func (e *Editor) pastePlain() bool {
	if !e.effectiveEditable() {
		return true
	}
	if text, err := clipboard.GetClipboard(); err == nil && text != "" {
		e.pasteText(text)
	}
	return true
}

// pasteText puts text in at the caret, or in place of the selection, as one step to undo.
func (e *Editor) pasteText(text string) {
	e.beginUndoGroup()
	defer e.endUndoGroup()
	if !e.Selection.IsCollapsed() {
		e.DeleteRange(e.Selection)
	}
	insertWithNewlines(e, text) // a line at a time
}

// settlePastedPictures hands the pictures of a paste, by their addresses, to the host.
func (e *Editor) settlePastedPictures(pictures []string) {
	seen := map[string]bool{}
	for _, src := range pictures {
		if seen[src] {
			continue
		}
		seen[src] = true
		if isRemoteImageURL(src) {
			if e.ImageImporter == nil {
				e.changeImages(src, "")
				continue
			}
			doc := e.Doc
			e.ImageImporter.ImportImage(src, func(stored string, err error) {
				if e.Doc != doc {
					return // another text has been loaded meanwhile
				}
				if err != nil {
					stored = ""
				}
				e.changeImages(src, stored)
			})
			continue
		}
		if data, ext, ok := parseImageDataURI(src); ok {
			// A host that stores it later finds it by its address.
			if stored, err := e.storeImage(data, ext); err == nil {
				e.changeImages(src, stored)
			}
		}
	}
}

// SettleImageAddress gives every image at the address old the address new, where the
// host has stored it, and returns how many there were. It belongs to the step that
// brought the image in: undoing that takes the image out, and no step brings the old
// address back. To change an address as an edit of its own, use ReplaceImageAddress.
func (e *Editor) SettleImageAddress(old, new string) int {
	if old == "" || new == "" || old == new {
		return 0
	}
	return e.changeImages(old, new)
}

// ImageAddresses answers the address of every image of the document, those in the cells
// of tables too, each once and in order. A host that stores images looks here for the
// ones that hold their data (data:) and for those of other sites.
func (e *Editor) ImageAddresses() []string {
	var out []string
	add := func(url string) {
		if url != "" && !slices.Contains(out, url) {
			out = append(out, url)
		}
	}
	for _, leaf := range LeavesInOrder(e.Doc) {
		eb, ok := leaf.(*EmbedNode)
		if !ok {
			continue
		}
		if grid, ok := eb.Attr(tableGridAttr).(map[string]any); ok {
			g := decodeGrid(grid)
			for _, row := range append([][]gridCell{g.headers}, g.rows...) {
				for _, c := range row {
					for _, url := range sourceImages(c.md) {
						add(url)
					}
				}
			}
			continue
		}
		if url, _ := eb.Attr("url").(string); eb.Kind() == "image" {
			add(url)
		}
	}
	return out
}

// sourceImages are the addresses of the images in markdown source, `![alt](address)`.
func sourceImages(md string) (out []string) {
	for {
		i := strings.Index(md, "![")
		if i < 0 {
			return out
		}
		md = md[i:]
		_, rest, ok := strings.Cut(md, "](")
		if !ok {
			return out
		}
		if end := strings.IndexAny(rest, " )"); end >= 0 {
			out = append(out, rest[:end])
		}
		md = rest
	}
}

// changeImages gives the images at the address old the address new, or takes them out
// when new is "", in the text and in the cells of tables. It returns how many.
func (e *Editor) changeImages(old, new string) int {
	n := 0
	for _, leaf := range LeavesInOrder(e.Doc) {
		eb, ok := leaf.(*EmbedNode)
		if !ok {
			continue
		}
		if grid, ok := eb.Attr(tableGridAttr).(map[string]any); ok {
			if next, k := changeCellImages(grid, old, new); k > 0 {
				e.applySettled(&OpSetAttr{NodeID: eb.NodeID(), Key: tableGridAttr, Value: next, AuthorID: e.Author, Stamp: nextLamportTS()})
				n += k
			}
			continue
		}
		if eb.Kind() != "image" || eb.Attr("url") != old {
			continue
		}
		n++
		if new != "" {
			e.applySettled(&OpSetAttr{NodeID: eb.NodeID(), Key: "url", Value: new, AuthorID: e.Author, Stamp: nextLamportTS()})
			continue
		}
		if parent, _ := FindParent(e.Doc, eb.NodeID()); parent != nil && len(parent.Children()) == 1 {
			// The line it was alone on stays, for the caret may be there.
			e.applySettled(&OpInsertNode{ParentID: parent.NodeID(), Index: 1, Inserted: NewTextRunNode(""), AuthorID: e.Author, Stamp: nextLamportTS()})
		}
		e.applySettled(&OpRemoveNode{NodeID: eb.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
	}
	if new == "" && n > 0 {
		e.clampSelectionToDoc()
	}
	return n
}

// changeCellImages does what changeImages does to the cells of a table's grid. An
// address there is part of the cell's source.
func changeCellImages(grid map[string]any, old, new string) (map[string]any, int) {
	g, n := decodeGrid(grid), 0
	change := func(cells []gridCell) {
		for i, c := range cells {
			if md, k := changeSourceImages(c.md, old, new); k > 0 {
				cells[i] = normalizeCell(gridCell{md: md})
				n += k
			}
		}
	}
	change(g.headers)
	for _, row := range g.rows {
		change(row)
	}
	if n == 0 {
		return grid, 0
	}
	return encodeGrid(g), n
}

// changeSourceImages does it to markdown source: `![alt](old "title")`.
func changeSourceImages(md, old, new string) (string, int) {
	n, from := 0, 0
	for {
		i := strings.Index(md[from:], "]("+old)
		if i < 0 {
			return md, n
		}
		i += from
		end := i + len("](") + len(old)
		start := strings.LastIndex(md[:i], "![")
		tail := strings.IndexByte(md[end:], ')')
		if start < 0 || tail < 0 || tail > 0 && md[end] != ' ' { // a longer address, or a link
			from = end
			continue
		}
		n++
		if new == "" {
			md, from = md[:start]+md[end+tail+1:], start
			continue
		}
		md, from = md[:i+2]+new+md[end:], i+2+len(new)
	}
}

// applySettled applies an op that completes an earlier step and is none of its own.
func (e *Editor) applySettled(op Op) {
	if e.undoGroupDepth > 0 {
		_ = e.applyOp(op) // that step is still being made
		return
	}
	inverse := op.Inverse(e.Doc)
	if e.OpLog.Apply(op) != nil {
		return
	}
	if l, ok := e.OpLog.(*MergeOpLog); ok {
		l.noted(inverse)
	}
	e.refreshAfterMutation()
}

// pasteCopied pastes text that an editor of this program copied last, with its
// structure and its pictures as they are: they are addresses of this host's already.
// It reports whether text is that.
func (e *Editor) pasteCopied(text string) bool {
	if text == "" || text != lastCopied || !isMarkdownFamilyFlavor(e.Flavor) || e.inCodeBlock(e.Selection.Focus.NodeID) {
		return false
	}
	blocks := e.Flavor.Parse(text).Children()
	if !strings.Contains(text, "\n") && isPlainLine(blocks) {
		insertWithNewlines(e, text) // it takes the look of the text around it
		return true
	}
	e.InsertBlocks(blocks)
	return true
}

// isPlainLine reports whether blocks are one paragraph of text without any look.
func isPlainLine(blocks []Node) bool {
	return len(blocks) == 1 && isPlainParagraph(blocks[0]) && !slices.ContainsFunc(blocks[0].Children(), func(n Node) bool {
		return !isTextRun(n) || isCodeRun(n) || leafMarks(n) != 0 || n.Attr("linkURL") != nil
	})
}

// htmlFromMarkdown is the HTML form of copied markdown, for programs that paste
// formatted text. "" when it cannot be made; the text is on the clipboard anyway.
func htmlFromMarkdown(src string) string {
	var out bytes.Buffer
	if goldmark.New(goldmark.WithExtensions(extension.GFM)).Convert([]byte(src), &out) != nil {
		return ""
	}
	return out.String()
}
