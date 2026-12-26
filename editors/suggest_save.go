package editors

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
)

// SavePoint is an editor's content at one moment: the text, and the review
// state that belongs beside it. A host sends both and hands the SavePoint back
// to MarkSavedAt when the save is done.
//
// **invariant:** pending is the pending suggestions of the document Source was
// written from, so MarkSavedAt compares like with like.
type SavePoint struct {
	Source  string
	Review  Review
	pending string
}

// SavePoint captures the text and review state to save. Review holds the
// threads of Comments, the pending suggestions, and whatever LoadReview could
// not place.
func (e *Editor) SavePoint() SavePoint {
	return SavePoint{
		Source:  e.Source(),
		Review:  ExtractReview(e.Doc, e.Comments, e.heldReview),
		pending: e.pendingState(),
	}
}

// MarkSavedAt records p as the saved baseline, for a host that stored both its
// text and its review state. An edit or a suggestion made since p was taken
// leaves the editor dirty.
func (e *Editor) MarkSavedAt(p SavePoint) {
	e.savedPending = p.pending
	e.MarkSavedAs(p.Source)
}

// LoadReview puts saved review state on the document the editor has just
// loaded, and makes the result the saved baseline. The threads become
// Comments. It returns what found no place (see ApplyReview); the editor keeps
// that too and writes it into the next SavePoint.
//
// Call it right after Reload or SetSource, before any edit and before a shared
// document goes live: it is not an edit, so it is not undoable and sends
// peers nothing. Every peer loads the same text and review instead. In a document
// that ops have changed already it does what SyncReview does.
func (e *Editor) LoadReview(r Review) Review {
	if l, ok := e.OpLog.(*MergeOpLog); ok && l.state != nil {
		// Others are in the document already: what they wrote is not saved.
		return e.SyncReview(r)
	}
	e.Comments, e.heldReview = ApplyReview(e.Doc, r)
	if l, ok := e.OpLog.(*MergeOpLog); ok {
		l.SetDoc(e.Doc)
	}
	first := FirstPosition(e.Doc)
	e.Selection = Range{Anchor: first, Focus: first}
	e.invalidateLayout()
	e.MarkSaved()
	e.Repaint()
	return e.heldReview
}

// pendingState identifies the pending suggestions of the document, for
// IsDirty. It is empty when there are none, and for a flavor whose Source()
// holds the marked text anyway, or when the host tracks them (ReviewApart).
func (e *Editor) pendingState() string { return e.pendingStateOf(e.Doc) }

func (e *Editor) pendingStateOf(doc Node) string {
	if _, apart := e.Flavor.(interface{ leavesOutSuggestions() }); !apart || e.ReviewApart || doc == nil || !hasSuggestions(doc) {
		return ""
	}
	h := fnv.New64a()
	at := 0 // runes of settled text so far
	for _, l := range LeavesInOrder(doc) {
		marks := suggestMarks(l)
		if len(marks) > 0 && l.Text() != "" {
			fmt.Fprintf(h, "%d %v %q %v\n", at, marks, l.Text(), map[string]any(runMarks(l)))
		}
		if suggestKind(l) != suggestIns {
			at += l.RuneCount()
		}
	}
	return fmt.Sprintf("%016x", h.Sum64())
}

// flattenedSource is Source with every pending edit's text in it, inserted
// and deleted alike, for a reader that takes the text without its marks.
func (e *Editor) flattenedSource(root Node) string {
	if hasSuggestions(root) {
		root = root.Clone()
		clearSuggestions(root)
	}
	return e.Flavor.Serialize(root)
}

// dropHeld forgets the held copies of suggestions a gesture has settled.
func (e *Editor) dropHeld(r Range) {
	if len(e.heldReview.Suggestions) == 0 {
		return
	}
	settled := map[string]bool{}
	for _, sp := range leavesInRange(e.Doc, r) {
		for _, m := range suggestMarks(sp.leaf) {
			settled[m.ID] = true
		}
	}
	var kept []ReviewSuggestion
	for _, s := range e.heldReview.Suggestions {
		if !settled[s.ID] {
			kept = append(kept, s)
		}
	}
	e.heldReview.Suggestions = kept
}

// suggestionsIn returns the pending suggestions inside the given top-level
// blocks, to put back once ApplyIncoming has replaced those blocks. A
// suggestion that also has text in a block that stays gets a new id here, so
// the two parts do not pass for one.
func (e *Editor) suggestionsIn(blocks map[string]bool) []ReviewSuggestion {
	if !hasSuggestions(e.Doc) {
		return nil
	}
	x := newExtractor(e.Doc, Review{})
	stays := map[string]bool{}
	gone := map[Node]bool{}
	for _, b := range e.Doc.Children() {
		walkNodes(b, func(n Node) bool {
			if blocks[b.NodeID()] {
				gone[n] = true
			} else if n.IsLeaf() {
				for _, m := range suggestMarks(n) {
					stays[m.ID] = true
				}
			}
			return true
		})
	}
	var out []ReviewSuggestion
	for i, s := range x.items {
		if !gone[x.from[i]] {
			continue
		}
		if stays[s.ID] {
			s.ID = newReviewID("s")
		}
		out = append(out, s)
	}
	return out
}

// restoreSuggestions puts suggestions back on the live document through ops.
// It returns the ones with no place, and the ids of the top-level blocks it
// added.
func (e *Editor) restoreSuggestions(sugs []ReviewSuggestion) (unplaced []ReviewSuggestion, added map[string]bool) {
	added = map[string]bool{}
	if len(sugs) == 0 {
		return nil, added
	}
	work := e.Doc.Clone()
	unplaced = applySuggestions(work, sugs)
	form := func(n Node) string {
		j, _ := json.Marshal(encodeNode(n))
		return string(j)
	}
	remove := func(id string) {
		_ = e.applyOp(&OpRemoveNode{NodeID: id, AuthorID: e.Author, Stamp: nextLamportTS()})
	}
	want := map[string]bool{}
	for _, w := range work.Children() {
		want[w.NodeID()] = true
	}
	for _, b := range append([]Node(nil), e.Doc.Children()...) {
		if !want[b.NodeID()] {
			remove(b.NodeID())
		}
	}
	for i, w := range work.Children() {
		had := false
		if kids := e.Doc.Children(); i < len(kids) && kids[i].NodeID() == w.NodeID() {
			if form(kids[i]) == form(w) {
				continue
			}
			had = true
			remove(w.NodeID())
		}
		fresh := w.CloneFresh()
		if !had {
			added[fresh.NodeID()] = true
		}
		_ = e.applyOp(&OpInsertNode{
			ParentID: e.Doc.NodeID(), Index: i, Inserted: fresh,
			AuthorID: e.Author, Stamp: nextLamportTS(),
		})
	}
	return unplaced, added
}
