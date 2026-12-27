package editors

import (
	"maps"
	"slices"
	"strings"
)

// The pending suggestions of a document as a person deals with them: one at a
// time, by name, in document order.

// Suggestion is one pending change as a reader sees it. A deletion with the
// insertion that takes its place, by the same person, is one Suggestion.
//
// IDs name its parts in the saved review. Range covers its text in the document
// and is zero when Lost: the text it was about is gone, so it can only be
// rejected.
type Suggestion struct {
	IDs            []string
	Insert, Delete string
	// Restyled: Insert is Delete's text in another format or with another link.
	Restyled bool
	By       string
	At       int64
	Range    Range
	Lost     bool
	// Before and After are the text around it.
	Before, After string
}

// ID names the suggestion: the first of its IDs.
func (s Suggestion) ID() string { return s.IDs[0] }

// Suggestions lists the pending suggestions in document order, then those that
// have lost their place.
func (e *Editor) Suggestions() []Suggestion {
	if e.Doc == nil {
		return nil
	}
	var out []Suggestion
	one := func(s ReviewSuggestion) Suggestion {
		v := Suggestion{IDs: []string{s.ID}, By: s.By, At: s.At, Before: s.Anchor.Before, After: s.Anchor.After}
		if s.Kind == ReviewDelete {
			v.Delete = s.Anchor.Quote
		} else {
			v.Insert = s.Text
		}
		return v
	}
	if hasSuggestions(e.Doc) {
		x := newExtractor(e.Doc, e.heldReview)
		pos := leafOrder(e.Doc)
		type placed struct {
			Suggestion
			block Node
		}
		var list []placed
		for i, s := range x.items {
			in := x.in[i]
			first, last := in[0], in[len(in)-1]
			v := one(s)
			v.Range = Range{Anchor: Position{NodeID: first.NodeID()}, Focus: Position{NodeID: last.NodeID(), Offset: last.RuneCount()}}
			list = append(list, placed{v, x.from[i]})
		}
		slices.SortStableFunc(list, func(a, b placed) int {
			return pos[a.Range.Anchor.NodeID] - pos[b.Range.Anchor.NodeID]
		})
		for i, s := range list {
			if i > 0 && s.block == list[i-1].block {
				p := &out[len(out)-1]
				halves := p.Insert == "" && s.Delete == "" || p.Delete == "" && s.Insert == ""
				if halves && p.By == s.By && touching(s.block, p.Range.Focus.NodeID, s.Range.Anchor.NodeID) {
					p.IDs = append(p.IDs, s.IDs...)
					p.Insert, p.Delete, p.After, p.At = p.Insert+s.Insert, p.Delete+s.Delete, s.After, max(p.At, s.At)
					p.Restyled = p.Insert == p.Delete
					p.Range.Focus = s.Range.Focus
					continue
				}
			}
			out = append(out, s.Suggestion)
		}
	}
	for _, s := range e.heldReview.Suggestions {
		v := one(s)
		v.Lost = true
		out = append(out, v)
	}
	return out
}

// leafOrder is the place of each leaf in the document, by its id.
func leafOrder(doc Node) map[string]int {
	pos := map[string]int{}
	for i, l := range LeavesInOrder(doc) {
		pos[l.NodeID()] = i
	}
	return pos
}

// touching reports whether leaf b of block follows leaf a, with nothing but
// empty runs between.
func touching(block Node, a, b string) bool {
	after := false
	for _, l := range block.Children() {
		switch {
		case l.NodeID() == b:
			return after
		case l.NodeID() == a:
			after = true
		case after && l.RuneCount() > 0:
			return false
		}
	}
	return false
}

// SuggestionAt is the suggestion the caret is in or beside.
func (e *Editor) SuggestionAt(p Position) (Suggestion, bool) {
	leaf := FindNode(e.Doc, p.NodeID)
	if leaf == nil || !hasSuggestions(e.Doc) {
		return Suggestion{}, false
	}
	near := []string{p.NodeID}
	if p.Offset == 0 {
		if n := e.suggestNeighbor(leaf, -1); n != nil {
			near = append(near, n.NodeID())
		}
	}
	if p.Offset >= leaf.RuneCount() {
		if n := e.suggestNeighbor(leaf, 1); n != nil {
			near = append(near, n.NodeID())
		}
	}
	list := e.Suggestions()
	for _, id := range near {
		for _, s := range list {
			if !s.Lost && slices.ContainsFunc(e.suggestionLeaves(s.IDs), func(l suggestedLeaf) bool { return l.id == id }) {
				return s, true
			}
		}
	}
	return Suggestion{}, false
}

type suggestedLeaf struct {
	id    string
	block Node
	ids   map[string]bool // the suggestion marks to settle on it
}

// suggestionLeaves are the leaves the named suggestions are written on.
func (e *Editor) suggestionLeaves(ids []string) []suggestedLeaf {
	x := newExtractor(e.Doc, e.heldReview)
	var out []suggestedLeaf
	for i, s := range x.items {
		if !slices.Contains(ids, s.ID) {
			continue
		}
		for _, l := range x.in[i] {
			if j := slices.IndexFunc(out, func(o suggestedLeaf) bool { return o.id == l.NodeID() }); j >= 0 {
				out[j].ids[s.ID] = true
				continue
			}
			out = append(out, suggestedLeaf{l.NodeID(), x.from[i], map[string]bool{s.ID: true}})
		}
	}
	return out
}

// AcceptSuggestion makes the named suggestions part of the text, in one undo
// step, and reports whether any of them was there to accept.
func (e *Editor) AcceptSuggestion(ids ...string) bool { return e.settleSuggestion(ids, true) }

// RejectSuggestion takes the named suggestions back, in one undo step, and
// reports whether there were any. The text is then what it was before they were
// made. One that has lost its place is forgotten, which undo does not bring
// back.
func (e *Editor) RejectSuggestion(ids ...string) bool { return e.settleSuggestion(ids, false) }

func (e *Editor) settleSuggestion(ids []string, accept bool) bool {
	if !e.effectiveEditable() || len(ids) == 0 {
		return false
	}
	done := false
	if !accept {
		n := len(e.heldReview.Suggestions)
		e.heldReview.Suggestions = slices.DeleteFunc(slices.Clone(e.heldReview.Suggestions), func(s ReviewSuggestion) bool { return slices.Contains(ids, s.ID) })
		done = len(e.heldReview.Suggestions) < n
	}
	leaves := e.suggestionLeaves(ids)
	if len(leaves) == 0 {
		if done {
			e.publishDirty()
			e.Repaint()
		}
		return done
	}
	saved := e.Suggesting
	e.Suggesting = false
	defer func() { e.Suggesting = saved }()
	e.beginUndoGroup()
	defer e.endUndoGroup()
	alone := map[Node]bool{}
	for _, l := range leaves {
		alone[l.block] = alone[l.block] || pendingOnly(l.block)
	}
	for _, l := range leaves {
		n := FindNode(e.Doc, l.id)
		if n == nil {
			continue
		}
		kind := suggestKind(n)
		if (kind == suggestIns) == accept {
			// The text stays, without its mark. A deletion others suggest too
			// keeps theirs.
			var rest []suggestMark
			if marks := suggestMarks(n); len(marks) > 1 {
				rest = slices.DeleteFunc(marks, func(m suggestMark) bool { return m.isOneOf(l.ids) })
			}
			attrs := markAttrs(rest)
			for _, k := range slices.Sorted(maps.Keys(attrs)) {
				if v := attrs[k]; n.Attr(k) != nil || v != nil {
					_ = e.applyOp(&OpSetAttr{NodeID: l.id, Key: k, Value: v, AuthorID: e.Author, Stamp: nextLamportTS()})
				}
			}
			continue
		}
		at := Position{NodeID: l.id}
		if isHardBreak(n) {
			e.removeInlineLeaf(l.id)
			continue
		}
		_ = e.applyOp(&OpDeleteRange{Range: Range{Anchor: at, Focus: Position{NodeID: l.id, Offset: n.RuneCount()}}, AuthorID: e.Author, Stamp: nextLamportTS()})
	}
	if !accept {
		for block := range alone {
			if alone[block] {
				e.removeEmptied(block)
			}
		}
	}
	e.clampSelectionToDoc()
	return true
}

// removeEmptied takes a block out that only a suggestion had filled, with the
// containers that held nothing else.
func (e *Editor) removeEmptied(block Node) {
	if FindNode(e.Doc, block.NodeID()) == nil {
		return
	}
	for _, l := range LeavesInOrder(block) {
		if l.Text() != "" {
			return
		}
	}
	for {
		parent, at := FindParent(e.Doc, block.NodeID())
		if parent == nil || parent == e.Doc && len(parent.Children()) == 1 {
			return
		}
		if parent != e.Doc && len(parent.Children()) == 1 {
			block = parent
			continue
		}
		if FindNode(block, e.Selection.Focus.NodeID) != nil {
			beside := at - 1
			if beside < 0 {
				beside = at + 1
			}
			if kids := LeavesInOrder(parent.Children()[beside]); len(kids) > 0 {
				l := kids[len(kids)-1]
				p := Position{NodeID: l.NodeID(), Offset: l.RuneCount()}
				if beside > at {
					p = Position{NodeID: kids[0].NodeID()}
				}
				e.Selection = Range{Anchor: p, Focus: p}
			}
		}
		_ = e.applyOp(&OpRemoveNode{NodeID: block.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
		return
	}
}

// GoToSuggestion selects the text of a suggestion and scrolls to it, reporting
// whether it has a place.
func (e *Editor) GoToSuggestion(id string) bool {
	for _, s := range e.Suggestions() {
		if !slices.Contains(s.IDs, id) || s.Lost {
			continue
		}
		e.GoTo(s.Range)
		return true
	}
	return false
}

// GoTo selects r and scrolls to it.
func (e *Editor) GoTo(r Range) {
	e.Selection = r
	e.revealCaret()
	e.Repaint()
}

// NextSuggestion goes to the suggestion after the caret, or with step -1 to the
// one before it, going round at the end. It reports whether there is one.
func (e *Editor) NextSuggestion(step int) bool {
	var list []Suggestion
	for _, s := range e.Suggestions() {
		if !s.Lost {
			list = append(list, s)
		}
	}
	if len(list) == 0 {
		return false
	}
	pos := leafOrder(e.Doc)
	before := func(a, b Position) bool {
		return pos[a.NodeID] < pos[b.NodeID] || a.NodeID == b.NodeID && a.Offset < b.Offset
	}
	start, end := e.Selection.Start(e.Doc), e.Selection.End(e.Doc)
	next := -1
	if step < 0 {
		for i, s := range list {
			if before(s.Range.Anchor, start) {
				next = i
			}
		}
		if next < 0 {
			next = len(list) - 1
		}
	} else {
		next = max(0, slices.IndexFunc(list, func(s Suggestion) bool {
			return !before(s.Range.Anchor, end) && s.Range != e.Selection
		}))
	}
	return e.GoToSuggestion(list[next].ID())
}

// isOneOf reports whether the mark is written as one of the ids: its own, or
// one ExtractReview made from it for a second place.
func (m suggestMark) isOneOf(ids map[string]bool) bool {
	for id := range ids {
		if m.ID == "" || id == m.ID || strings.HasPrefix(id, m.ID+".") {
			return true
		}
	}
	return false
}

// SetSuggesting switches between editing the text and suggesting changes to it.
func (e *Editor) SetSuggesting(on bool) {
	if e.Suggesting == on {
		return
	}
	e.Suggesting = on
	e.suggestingChanged.Publish(on)
	e.Repaint()
}

// SubscribeSuggestingChanged registers fn to be called when SetSuggesting
// switches. Returns a handle that unsubscribes fn.
func (e *Editor) SubscribeSuggestingChanged(fn func(bool)) func() {
	return e.suggestingChanged.Subscribe(fn)
}
