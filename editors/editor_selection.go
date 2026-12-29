package editors

import (
	"strings"
)

// SelectedSerialized returns the source text for the current selection,
// produced by extracting a fragment subtree and calling Flavor.Serialize
// on it. Use this for Ctrl+C / Ctrl+X so embeds round-trip to their
// flavor-specific text form (e.g. `![alt](url)` for markdown images)
// rather than the in-editor U+FFFC placeholder.
//
// Empty when the selection is collapsed or doesn't resolve.
func (e *Editor) SelectedSerialized() string {
	if e.Selection.IsCollapsed() {
		return ""
	}
	frag := extractFragment(e.Doc, e.Selection)
	if frag == nil || len(frag.Children()) == 0 {
		return ""
	}
	if e.Flavor == nil {
		return ""
	}
	if text, ok := plainFragment(frag); ok {
		return text
	}
	// The clipboard takes what is selected on screen: the text of pending
	// insertions and deletions alike, without the marks.
	return e.flattenedSource(frag)
}

// extractFragment returns a fresh DocNode containing copies of just the
// nodes inside r. Start and end leaves are trimmed to the selection's rune
// offsets, embed leaves are included whole, and lists, quotes and headings keep
// their structure, so that a selection of several blocks pastes as it was. What
// lies in one paragraph is text: a word of a heading or of a list item takes
// neither along, unless it is all of the heading. The fragment is detached from
// the source document; callers may mutate freely.
func extractFragment(root Node, r Range) Node {
	out := NewDocNode()
	if r.IsCollapsed() {
		return out
	}
	start, end := r.Start(root), r.End(root)
	inSel, done := false, false
	var texts []Node // the paragraphs and code blocks of the copy
	whole := true    // whether the last of them is a whole one
	var pick func(n Node) Node
	pick = func(n Node) Node {
		if done {
			return nil
		}
		if n.IsLeaf() {
			id := n.NodeID()
			lo, hi := 0, n.RuneCount()
			if !inSel {
				if id != start.NodeID {
					return nil
				}
				inSel = true
				lo = min(max(start.Offset, 0), hi)
			}
			if id == end.NodeID {
				done = true
				hi = min(max(end.Offset, lo), hi)
			}
			cl := n.Clone()
			if _, isEmbed := n.(*EmbedNode); !isEmbed {
				runes := []rune(n.Text())
				whole = whole && hi-lo == len(runes)
				cl.SetText(string(runes[lo:hi]))
			}
			return cl
		}
		var kids []Node
		first, text := -1, false
		whole = true
		for i, k := range n.Children() {
			if c := pick(k); c != nil {
				if first < 0 {
					first = i
				}
				text = text || k.IsLeaf()
				kids = append(kids, c)
			}
		}
		if len(kids) == 0 {
			return nil
		}
		// Clone copies the children too; the copy's are the ones picked.
		cl := n.Clone()
		cl.SetChildren(kids)
		if l, ok := cl.(*ListNode); ok && l.Ordered() && first > 0 {
			l.SetAttr("start", l.Start()+first)
		}
		if text {
			whole = whole && len(kids) == len(n.Children())
			texts = append(texts, cl)
		}
		return cl
	}
	var blocks []Node
	for _, block := range root.Children() {
		if c := pick(block); c != nil {
			blocks = append(blocks, c)
		}
	}
	if len(texts) == 1 {
		blocks = texts
		if p, ok := texts[0].(*ParagraphNode); ok && !whole {
			delete(p.Attrs(), "headerLevel")
		}
	}
	out.SetChildren(blocks)
	return out
}

// selectedText returns the text inside the current selection. Walks every
// leaf from the selection's start to its end in document order, slicing the
// start/end leaves and taking interior leaves whole, with '\n' inserted
// between leaves that live in different blocks — matching the flavor-level
// "blocks joined by newline" serialization. Returns "" for a collapsed
// selection or a selection whose endpoints don't both resolve to leaves.
func (e *Editor) selectedText() string {
	if e.Selection.IsCollapsed() {
		return ""
	}
	start := e.Selection.Start(e.Doc)
	end := e.Selection.End(e.Doc)
	if start.NodeID == end.NodeID {
		leaf := FindNode(e.Doc, start.NodeID)
		if leaf == nil {
			return ""
		}
		runes := []rune(leaf.Text())
		a, b := start.Offset, end.Offset
		if a < 0 {
			a = 0
		}
		if b > len(runes) {
			b = len(runes)
		}
		return string(runes[a:b])
	}
	var out strings.Builder
	prevBlockID := ""
	inRange := false
	for _, leaf := range LeavesInOrder(e.Doc) {
		id := leaf.NodeID()
		if !inRange {
			if id != start.NodeID {
				continue
			}
			inRange = true
		}
		blockID := ""
		if b := BlockOf(e.Doc, id); b != nil {
			blockID = b.NodeID()
		}
		if prevBlockID != "" && blockID != prevBlockID {
			out.WriteByte('\n')
		}
		prevBlockID = blockID

		runes := []rune(leaf.Text())
		lo, hi := 0, len(runes)
		if id == start.NodeID {
			lo = start.Offset
		}
		if id == end.NodeID {
			hi = end.Offset
		}
		if lo < 0 {
			lo = 0
		}
		if hi > len(runes) {
			hi = len(runes)
		}
		if lo < hi {
			out.WriteString(string(runes[lo:hi]))
		}
		if id == end.NodeID {
			break
		}
	}
	return out.String()
}
