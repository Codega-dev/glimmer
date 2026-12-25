package editors

import (
	"github.com/ricochet2200/glimmer/clock"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Suggested edits (track-changes): content mutations recorded as leaf marks
// instead of applied directly, so accept/reject decide later.
//
// Representation is deliberately mark-shaped, not a side log: a `suggest`
// attr (`ins`/`del`) plus `suggestId`, `suggestBy` and `suggestAt` rides text
// runs like bold/italic do, so splitting, undo, clone, collaboration ops and
// the DOCX ins/del mapping all work through existing machinery. Markdown
// export writes the text as if every pending suggestion were declined (see
// StripReview); ExtractReview saves the suggestions beside it. DOCX carries
// them as w:ins/w:del.
//
// What a mark cannot carry is edited directly even while suggesting: block
// structure (Enter, headings, lists, quotes), hard breaks, table cells and the
// text of a code block. Embed leaves never carry suggestion marks: suggesting
// a deletion across an image leaves the image (safe over surprising,
// documented).

// suggestNow is one gesture's provenance timestamp.
func suggestNow() int64 { return clock.Now().Unix() }

// suggestSpan is one leaf's intersection with a suggestion range.
type suggestSpan struct {
	leaf Node
	a, b int
}

// leavesInRange returns the TextRunNode leaves intersecting r in document
// order with intra-leaf bounds. Embed and empty intersections are skipped.
func leavesInRange(doc Node, r Range) []suggestSpan {
	start := r.Start(doc)
	end := r.End(doc)
	var out []suggestSpan
	inRange := false
	for _, leaf := range LeavesInOrder(doc) {
		if _, ok := leaf.(*TextRunNode); !ok {
			if leaf.NodeID() == start.NodeID {
				inRange = true
			}
			if leaf.NodeID() == end.NodeID {
				break
			}
			continue
		}
		id := leaf.NodeID()
		n := leaf.RuneCount()
		switch {
		case id == start.NodeID && id == end.NodeID:
			a, b := start.Offset, end.Offset
			if a > b {
				a, b = b, a
			}
			out = append(out, clampSpan(leaf, a, b, n)...)
			return out
		case id == start.NodeID:
			inRange = true
			out = append(out, clampSpan(leaf, start.Offset, n, n)...)
		case id == end.NodeID:
			out = append(out, clampSpan(leaf, 0, end.Offset, n)...)
			return out
		default:
			if inRange {
				out = append(out, suggestSpan{leaf: leaf, a: 0, b: n})
			}
		}
	}
	return out
}

// clampSpan bounds [a,b] into [0,n], dropping empties.
func clampSpan(leaf Node, a, b, n int) []suggestSpan {
	if a < 0 {
		a = 0
	}
	if b > n {
		b = n
	}
	if b <= a {
		return nil
	}
	return []suggestSpan{{leaf: leaf, a: a, b: b}}
}

// stampSuggestionRange marks every intersecting run with kind (ins/del)
// plus provenance, splitting leaves at boundaries. One undo group. Runs
// already carrying the same kind keep their original provenance, and a pending
// insertion never becomes a deletion: its text is not in the document yet.
// It returns the range mapped into the post-split tree (splits retire leaf
// IDs), so callers can re-anchor carets and follow-up edits.
func (e *Editor) stampSuggestionRange(r Range, kind string) (Position, Position) {
	return e.stampSuggestionRangeWith(r, kind, e.Author, nil)
}

// stampSuggestionRangeWith is stampSuggestionRange with the provenance's author
// named, for a suggestion that someone other than the editing user made (an
// incoming change), and extra set on every run it marks. The undo group still
// belongs to e.Author.
//
// Each unbroken stretch of marked runs in one block is one suggestion with one
// id. A stretch that touches a suggestion of the same kind and author joins
// it, so deleting a word key by key makes one suggestion; one with extra never
// does.
func (e *Editor) stampSuggestionRangeWith(r Range, kind, by string, extra map[string]any) (Position, Position) {
	start, end := r.Start(e.Doc), r.End(e.Doc)
	spans := leavesInRange(e.Doc, r)
	if !e.effectiveEditable() || len(spans) == 0 {
		return start, end
	}
	now := suggestNow()
	e.beginUndoGroup()
	defer e.endUndoGroup()
	mappedStart, mappedEnd := start, end
	first := true
	id, last := "", ""
	for _, sp := range spans {
		have := suggestKind(sp.leaf)
		if have == kind || (have == suggestIns && kind == suggestDel) || e.inCodeBlock(sp.leaf.NodeID()) {
			if first {
				mappedStart = Position{NodeID: sp.leaf.NodeID(), Offset: sp.a}
				first = false
			}
			mappedEnd = Position{NodeID: sp.leaf.NodeID(), Offset: sp.b}
			id, last = "", sp.leaf.NodeID()
			if have == kind && extra == nil {
				if m := suggestMarks(sp.leaf)[0]; m.By == by && sp.b == sp.leaf.RuneCount() {
					id = m.ID
				}
			}
			continue
		}
		prev := e.suggestNeighbor(sp.leaf, -1)
		if sp.a > 0 || prev == nil || prev.NodeID() != last {
			id = ""
		}
		if id == "" && extra == nil {
			if sp.a == 0 {
				id = touchingID(prev, kind, by)
			}
			if id == "" && sp.b == sp.leaf.RuneCount() {
				id = touchingID(e.suggestNeighbor(sp.leaf, 1), kind, by)
			}
		}
		if id == "" {
			id = newReviewID("s")
		}
		over := markAttrs([]suggestMark{{Kind: kind, ID: id, By: by, At: now, Updated: now}})
		for k, v := range extra {
			over[k] = v
		}
		midID := e.splitLeafForAttrs(sp.leaf, sp.a, sp.b, over)
		if midID == "" {
			continue
		}
		last = midID
		if first {
			mappedStart = Position{NodeID: midID, Offset: 0}
			first = false
		}
		mappedEnd = Position{NodeID: midID, Offset: sp.b - sp.a}
	}
	return mappedStart, mappedEnd
}

// suggestNeighbor is the leaf beside leaf in its block, skipping empty runs.
func (e *Editor) suggestNeighbor(leaf Node, step int) Node {
	parent, idx := FindParent(e.Doc, leaf.NodeID())
	if parent == nil {
		return nil
	}
	kids := parent.Children()
	for i := idx + step; i >= 0 && i < len(kids); i += step {
		if !isTextRun(kids[i]) || kids[i].Text() != "" {
			return kids[i]
		}
	}
	return nil
}

// touchingID is the id a new suggestion takes over from the leaf beside it,
// or "".
func touchingID(n Node, kind, by string) string {
	if n == nil || suggestKind(n) != kind || n.Attr(clashAttr) != nil {
		return ""
	}
	if m := suggestMarks(n)[0]; m.By == by {
		return m.ID
	}
	return ""
}

// inCodeBlock reports whether a leaf is the text of a code block, which is one
// run by invariant and so cannot hold a mark on part of it.
func (e *Editor) inCodeBlock(leafID string) bool {
	_, ok := BlockOf(e.Doc, leafID).(*CodeBlockNode)
	return ok
}

// suggesting reports whether a text edit at p is recorded as a suggestion.
func (e *Editor) suggesting(p Position) bool {
	return e.Suggesting && !e.inCodeBlock(p.NodeID)
}

// rangeInCodeBlock reports whether r lies in one code block's text.
func (e *Editor) rangeInCodeBlock(r Range) bool {
	return r.Anchor.NodeID == r.Focus.NodeID && e.inCodeBlock(r.Anchor.NodeID)
}

// suggestDeletion records the deletion of r and returns where the caret goes.
// Text that is the author's own pending insertion is taken back outright;
// another author's stays for its own accept or reject.
func (e *Editor) suggestDeletion(r Range) Position {
	start, end := r.Start(e.Doc), r.End(e.Doc)
	e.beginUndoGroup()
	defer e.endUndoGroup()
	for _, sp := range leavesInRange(e.Doc, r) {
		id := sp.leaf.NodeID()
		if suggestKind(sp.leaf) != suggestIns || suggestMarks(sp.leaf)[0].By != e.Author || e.inCodeBlock(id) {
			continue
		}
		if err := e.applyOp(&OpDeleteRange{
			Range:    Range{Anchor: Position{NodeID: id, Offset: sp.a}, Focus: Position{NodeID: id, Offset: sp.b}},
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}); err != nil {
			continue
		}
		if end.NodeID == id {
			end.Offset = sp.a
		}
	}
	if start == end {
		return start
	}
	start, _ = e.stampSuggestionRange(Range{Anchor: start, Focus: end}, suggestDel)
	return start
}

// suggestMark records a formatting change of r. Pending insertions take the
// mark as they are. Text already in the document is suggested for deletion and
// a formatted copy of it for insertion, so declining gives back exactly what
// was there. It returns the range of the formatted text.
func (e *Editor) suggestMark(r Range, mark string, value bool) Range {
	e.beginUndoGroup()
	defer e.endUndoGroup()
	var out Range
	cover := func(from, to Position) {
		if out.Anchor.NodeID == "" {
			out.Anchor = from
		}
		out.Focus = to
	}
	now := suggestNow()
	// copies wait until the stretch of deletions they replace ends.
	var copies []Node
	after := ""
	flush := func() {
		parent, idx := FindParent(e.Doc, after)
		if parent != nil {
			for i, c := range copies {
				if e.applyOp(&OpInsertNode{
					ParentID: parent.NodeID(), Index: idx + 1 + i, Inserted: c,
					AuthorID: e.Author, Stamp: nextLamportTS(),
				}) != nil {
					break
				}
				cover(Position{NodeID: c.NodeID()}, Position{NodeID: c.NodeID(), Offset: c.RuneCount()})
			}
		}
		copies, after = nil, ""
	}
	insID := ""
	for _, sp := range leavesInRange(e.Doc, r) {
		if sp.a >= sp.b {
			continue
		}
		id := sp.leaf.NodeID()
		if prev := e.suggestNeighbor(sp.leaf, -1); sp.a > 0 || prev == nil || prev.NodeID() != after {
			flush()
			insID = ""
		}
		cur, _ := sp.leaf.Attr(mark).(bool)
		switch {
		case suggestKind(sp.leaf) == suggestDel || e.inCodeBlock(id):
			continue
		case cur == value:
			flush()
			cover(Position{NodeID: id, Offset: sp.a}, Position{NodeID: id, Offset: sp.b})
			continue
		case suggestKind(sp.leaf) == suggestIns:
			flush()
			if mid := e.splitLeafForAttrs(sp.leaf, sp.a, sp.b, map[string]any{mark: value}); mid != "" {
				cover(Position{NodeID: mid}, Position{NodeID: mid, Offset: sp.b - sp.a})
			}
			continue
		}
		if insID == "" {
			insID = newReviewID("s")
		}
		over := markAttrs([]suggestMark{{Kind: suggestIns, ID: insID, By: e.Author, At: now, Updated: now}})
		over[mark] = value
		_, dup, _ := splitTextRun(sp.leaf, sp.a, sp.b, over)
		_, to := e.stampSuggestionRange(Range{Anchor: Position{NodeID: id, Offset: sp.a}, Focus: Position{NodeID: id, Offset: sp.b}}, suggestDel)
		copies, after = append(copies, dup), to.NodeID
	}
	flush()
	if out.Anchor.NodeID == "" {
		return Range{Anchor: r.Start(e.Doc), Focus: r.Start(e.Doc)}
	}
	return out
}

// splitLeafForAttrs replaces leaf with up-to-three runs split at [a,b]
// (clamped), stamping the middle with override (nil values clear). The
// outer runs preserve the leaf's attrs. All steps route through applyOp.
// Returns the middle run's NodeID, or "" when nothing changed.
func (e *Editor) splitLeafForAttrs(leaf Node, a, b int, override map[string]any) string {
	parent, idx := FindParent(e.Doc, leaf.NodeID())
	if parent == nil {
		return ""
	}
	left, mid, right := splitTextRun(leaf, a, b, override)
	if mid == nil {
		return ""
	}
	if err := e.applyOp(&OpRemoveNode{
		NodeID:   leaf.NodeID(),
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return ""
	}
	insertAt := idx
	for _, n := range []Node{left, mid, right} {
		if n == nil {
			continue
		}
		if err := e.applyOp(&OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    insertAt,
			Inserted: n,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}); err == nil {
			insertAt++
		}
	}
	return mid.NodeID()
}

// suggestedBreaks returns the hard breaks in r that carry a suggestion of
// kind. The editor never marks one, but a Word file or a saved review can.
func suggestedBreaks(doc Node, r Range, kind string) []string {
	start, end := r.Start(doc), r.End(doc)
	var out []string
	in := false
	for _, l := range LeavesInOrder(doc) {
		in = in || l.NodeID() == start.NodeID
		if in && isHardBreak(l) && suggestKind(l) == kind {
			out = append(out, l.NodeID())
		}
		if l.NodeID() == end.NodeID {
			break
		}
	}
	return out
}

// settleBreaks finishes an accept or reject for the hard breaks in it: the
// ones in remove go, and the ones in clear lose their mark.
func (e *Editor) settleBreaks(remove, clear []string) {
	for _, id := range clear {
		for k, v := range markAttrs(nil) {
			if n := FindNode(e.Doc, id); n != nil && n.Attr(k) != nil {
				_ = e.applyOp(&OpSetAttr{NodeID: id, Key: k, Value: v, AuthorID: e.Author, Stamp: nextLamportTS()})
			}
		}
	}
	for _, id := range remove {
		e.removeInlineLeaf(id)
	}
}

// AcceptSuggestions accepts suggestions intersecting r: inserted text goes
// plain, deletion-marked text is really deleted. One undo group.
func (e *Editor) AcceptSuggestions(r Range) {
	if !e.effectiveEditable() {
		return
	}
	e.dropHeld(r)
	saved := e.Suggesting
	e.Suggesting = false
	defer func() { e.Suggesting = saved }()
	e.beginUndoGroup()
	defer e.endUndoGroup()
	defer e.settleBreaks(suggestedBreaks(e.Doc, r, suggestDel), suggestedBreaks(e.Doc, r, suggestIns))
	for _, sp := range leavesInRange(e.Doc, r) {
		switch suggestKind(sp.leaf) {
		case suggestDel:
			e.DeleteRange(Range{
				Anchor: Position{NodeID: sp.leaf.NodeID(), Offset: sp.a},
				Focus:  Position{NodeID: sp.leaf.NodeID(), Offset: sp.b},
			})
		case suggestIns:
			e.clearSuggestAttrsSingle(sp)
		}
	}
}

// RejectSuggestions rejects suggestions intersecting r: inserted text is
// deleted, deletion-marked text goes plain. One undo group.
func (e *Editor) RejectSuggestions(r Range) {
	if !e.effectiveEditable() {
		return
	}
	e.dropHeld(r)
	saved := e.Suggesting
	e.Suggesting = false
	defer func() { e.Suggesting = saved }()
	e.beginUndoGroup()
	defer e.endUndoGroup()
	defer e.settleBreaks(suggestedBreaks(e.Doc, r, suggestIns), suggestedBreaks(e.Doc, r, suggestDel))
	for _, sp := range leavesInRange(e.Doc, r) {
		switch suggestKind(sp.leaf) {
		case suggestIns:
			e.DeleteRange(Range{
				Anchor: Position{NodeID: sp.leaf.NodeID(), Offset: sp.a},
				Focus:  Position{NodeID: sp.leaf.NodeID(), Offset: sp.b},
			})
		case suggestDel:
			e.clearSuggestAttrsSingle(sp)
		}
	}
}

// clearSuggestAttrsSingle clears one already-located span without regrouping
// (the caller holds the group).
func (e *Editor) clearSuggestAttrsSingle(sp suggestSpan) {
	if _, ok := sp.leaf.Attr(suggestAttr).(string); !ok {
		return
	}
	e.splitLeafForAttrs(sp.leaf, sp.a, sp.b, markAttrs(nil))
}

// SuggestionHighlights tints suggested runs for the host layer: insertions
// in Success, deletions in Error. Hosts feed the result to
// SetMarkHighlights.
func (e *Editor) SuggestionHighlights() []MarkHighlight {
	if e.Doc == nil {
		return nil
	}
	tok := theme.Active().Tokens
	ins := render.WithOpacity(tok.Success, render.SelectionWashOpacity)
	del := render.WithOpacity(tok.Error, render.SelectionWashOpacity)
	var out []MarkHighlight
	for _, leaf := range LeavesInOrder(e.Doc) {
		kind, _ := leaf.Attr(suggestAttr).(string)
		switch kind {
		case suggestIns:
			out = append(out, MarkHighlight{
				Range: Range{
					Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
					Focus:  Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()},
				},
				Color: ins,
			})
		case suggestDel:
			out = append(out, MarkHighlight{
				Range: Range{
					Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
					Focus:  Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()},
				},
				Color: del,
			})
		}
	}
	return out
}
