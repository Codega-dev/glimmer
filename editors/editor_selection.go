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
// nodes inside r — start/end leaves are trimmed to the selection's rune
// offsets, embed leaves are included whole, and block-level attrs
// (headerLevel, listType, etc.) are carried onto the fragment block so
// flavor.Serialize can re-emit them. The fragment is detached from the
// source document; callers may mutate freely.
func extractFragment(root Node, r Range) Node {
	out := NewDocNode()
	if r.IsCollapsed() {
		return out
	}
	start := r.Start(root)
	end := r.End(root)
	inSel := false
	done := false
	for _, block := range root.Children() {
		if done {
			break
		}
		var fragLeaves []Node
		for _, leaf := range LeavesInOrder(block) {
			id := leaf.NodeID()
			if !inSel {
				if id != start.NodeID {
					continue
				}
				inSel = true
			}
			cl := leaf.Clone()
			if _, isEmbed := leaf.(*EmbedNode); !isEmbed {
				runes := []rune(cl.Text())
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
				if lo > hi {
					lo = hi
				}
				cl.SetText(string(runes[lo:hi]))
			}
			fragLeaves = append(fragLeaves, cl)
			if id == end.NodeID {
				done = true
				break
			}
		}
		if len(fragLeaves) > 0 {
			fb := NewParagraphNode()
			for k, v := range block.Attrs() {
				fb.SetAttr(k, v)
			}
			for _, lf := range fragLeaves {
				fb.AppendChild(lf)
			}
			out.AppendChild(fb)
		}
	}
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
