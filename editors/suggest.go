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
// attr (`ins`/`del`) plus `suggestBy`/`suggestAt` provenance rides text runs
// like bold/italic do, so splitting, undo, clone, and the DOCX ins/del
// mapping all work through existing machinery. Markdown export ignores the
// marks (flatten: all text kept, suggestion state dropped — text-safe and
// documented); DOCX carries them as w:ins/w:del. Embed leaves never carry
// suggestion marks: suggesting a deletion across an image leaves the image
// (safe over surprising, documented).

const (
	suggestAttr   = "suggest"
	suggestByAttr = "suggestBy"
	suggestAtAttr = "suggestAt"

	suggestIns = "ins"
	suggestDel = "del"
)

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
// already carrying the same kind keep their original provenance. It
// returns the range mapped into the post-split tree (splits retire leaf
// IDs), so callers can re-anchor carets and follow-up edits.
func (e *Editor) stampSuggestionRange(r Range, kind string) (Position, Position) {
	return e.stampSuggestionRangeAs(r, kind, e.Author)
}

// stampSuggestionRangeAs is stampSuggestionRange with the provenance's author
// named, for a suggestion that someone other than the editing user made (an
// incoming change). The undo group still belongs to e.Author.
func (e *Editor) stampSuggestionRangeAs(r Range, kind, by string) (Position, Position) {
	return e.stampSuggestionRangeWith(r, kind, by, nil)
}

// stampSuggestionRangeWith is stampSuggestionRangeAs that also sets extra on
// every run it marks.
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
	for _, sp := range spans {
		if v, _ := sp.leaf.Attr(suggestAttr).(string); v == kind {
			if first {
				mappedStart = Position{NodeID: sp.leaf.NodeID(), Offset: sp.a}
				first = false
			}
			mappedEnd = Position{NodeID: sp.leaf.NodeID(), Offset: sp.b}
			continue
		}
		over := map[string]any{
			suggestAttr:   kind,
			suggestByAttr: by,
			suggestAtAttr: now,
		}
		for k, v := range extra {
			over[k] = v
		}
		midID := e.splitLeafForAttrs(sp.leaf, sp.a, sp.b, over)
		if midID == "" {
			continue
		}
		if first {
			mappedStart = Position{NodeID: midID, Offset: 0}
			first = false
		}
		mappedEnd = Position{NodeID: midID, Offset: sp.b - sp.a}
	}
	return mappedStart, mappedEnd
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
	runes := []rune(leaf.Text())
	if a < 0 {
		a = 0
	}
	if b > len(runes) {
		b = len(runes)
	}
	if b <= a {
		return ""
	}
	makeRun := func(text string, override map[string]any) Node {
		n := &TextRunNode{BaseNode: BaseNode{id: nextNodeID(), leaf: true, text: text}}
		if leaf.Attrs() != nil {
			for k, v := range leaf.Attrs() {
				n.SetAttr(k, v)
			}
		}
		for k, v := range override {
			n.SetAttr(k, v)
		}
		return n
	}
	if err := e.applyOp(&OpRemoveNode{
		NodeID:   leaf.NodeID(),
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return ""
	}
	insertAt := idx
	if a > 0 {
		l := makeRun(string(runes[:a]), nil)
		if err := e.applyOp(&OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    insertAt,
			Inserted: l,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}); err == nil {
			insertAt++
		}
	}
	mid := makeRun(string(runes[a:b]), override)
	_ = e.applyOp(&OpInsertNode{
		ParentID: parent.NodeID(),
		Index:    insertAt,
		Inserted: mid,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
	insertAt++
	if b < len(runes) {
		rr := makeRun(string(runes[b:]), nil)
		_ = e.applyOp(&OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    insertAt,
			Inserted: rr,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
	}
	return mid.NodeID()
}

// AcceptSuggestions accepts suggestions intersecting r: inserted text goes
// plain, deletion-marked text is really deleted. One undo group.
func (e *Editor) AcceptSuggestions(r Range) {
	if !e.effectiveEditable() {
		return
	}
	saved := e.Suggesting
	e.Suggesting = false
	defer func() { e.Suggesting = saved }()
	e.beginUndoGroup()
	defer e.endUndoGroup()
	for _, sp := range leavesInRange(e.Doc, r) {
		kind, _ := sp.leaf.Attr(suggestAttr).(string)
		switch kind {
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
	saved := e.Suggesting
	e.Suggesting = false
	defer func() { e.Suggesting = saved }()
	e.beginUndoGroup()
	defer e.endUndoGroup()
	for _, sp := range leavesInRange(e.Doc, r) {
		kind, _ := sp.leaf.Attr(suggestAttr).(string)
		switch kind {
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
	e.splitLeafForAttrs(sp.leaf, sp.a, sp.b, map[string]any{
		suggestAttr:   nil,
		suggestByAttr: nil,
		suggestAtAttr: nil,
		clashAttr:     nil,
	})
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
