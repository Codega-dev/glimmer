package editors

import "strings"

// LinkSpan describes one link in the document: its destination, title, plain
// text, and the leaf range that carries it.
//
// **invariant:** Target is non-empty and equals linkURL on every linkable leaf
// between Start's leaf and End's leaf; Start is offset 0 of the first leaf and
// End is the end offset of the last leaf of that stretch.
type LinkSpan struct {
	Target, Title, Text string   // linkURL, linkTitle, and the span's plain text
	Start, End          Position // offset 0 of the first leaf; the end offset of the last leaf
}

// LinkSpanAt reports the link span containing p. It returns false when p names
// no leaf or that leaf carries no non-empty linkURL.
func (e *Editor) LinkSpanAt(p Position) (LinkSpan, bool) {
	leaf := FindNode(e.Doc, p.NodeID)
	if leaf == nil || !leaf.IsLeaf() {
		return LinkSpan{}, false
	}
	url, _ := leaf.Attr("linkURL").(string)
	if url == "" {
		return LinkSpan{}, false
	}
	parent, idx := FindParent(e.Doc, leaf.NodeID())
	if parent == nil || idx < 0 || idx >= len(parent.Children()) {
		return LinkSpan{}, false
	}
	children := parent.Children()
	start, end := linkStretch(children, idx)
	if start >= end {
		return LinkSpan{}, false
	}
	title, _ := children[start].Attr("linkTitle").(string)
	var text strings.Builder
	for _, l := range children[start:end] {
		if tr, ok := l.(*TextRunNode); ok {
			text.WriteString(tr.Text())
			continue
		}
		if data, ok := l.Attr(rawDataAttr).(string); ok {
			text.WriteString(data)
		}
	}
	last := children[end-1]
	return LinkSpan{
		Target: url,
		Title:  title,
		Text:   text.String(),
		Start:  Position{NodeID: children[start].NodeID(), Offset: 0},
		End:    Position{NodeID: last.NodeID(), Offset: last.RuneCount()},
	}, true
}

// CanLink reports whether SetLink can turn r into a link: the editor must be
// editable, both ends must sit in the same parent, every leaf between them must
// be a text run or a raw-HTML leaf, and none may carry the code mark. A
// collapsed range checks its caret leaf; a table, image, checkbox or fence
// embed, a range across blocks, or a range holding an image all refuse.
func (e *Editor) CanLink(r Range) bool {
	if !e.effectiveEditable() {
		return false
	}
	parentA, ia := FindParent(e.Doc, r.Anchor.NodeID)
	parentF, ib := FindParent(e.Doc, r.Focus.NodeID)
	if parentA == nil || parentF == nil || parentA.NodeID() != parentF.NodeID() {
		return false
	}
	children := parentA.Children()
	if ia < 0 || ib < 0 || ia >= len(children) || ib >= len(children) {
		return false
	}
	lo, hi := ia, ib
	if lo > hi {
		lo, hi = hi, lo
	}
	for _, l := range children[lo : hi+1] {
		switch n := l.(type) {
		case *TextRunNode:
		case *EmbedNode:
			if n.Kind() != "raw" {
				return false
			}
		default:
			return false
		}
		if v, _ := l.Attr("code").(bool); v {
			return false
		}
	}
	return true
}

// SetLink links the range r with label text and destination target, returning
// false and changing nothing when CanLink refuses. target is trimmed and its
// spaces, parentheses and angle brackets are percent-encoded because the
// canonical writer emits the destination bare. An empty target unlinks the
// span at r.Focus. A collapsed caret inside an existing span edits that span;
// a collapsed caret elsewhere inserts a link leaf; a non-collapsed range links
// (or re-links) just its leaves, splitting leaves at the range ends. All of
// the work lands in one undo step.
func (e *Editor) SetLink(r Range, text, target string) bool {
	if !e.CanLink(r) {
		return false
	}
	target = encodeLinkTarget(target)
	if target == "" {
		if _, ok := e.LinkSpanAt(r.Focus); !ok {
			return false
		}
		e.beginUndoGroup()
		ok := e.unlinkSpanAt(r.Focus)
		e.endUndoGroup()
		return ok
	}
	e.beginUndoGroup()
	defer e.endUndoGroup()
	if r.IsCollapsed() {
		if span, ok := e.LinkSpanAt(r.Focus); ok {
			newText := text
			if newText == "" {
				newText = span.Text
			}
			// An autolink's visible label is its destination; retargeting
			// it must update the label too or the writer brackets a link
			// whose text no longer names its target.
			if was := linkAddress(span.Target); newText == span.Text && (newText == was || was == "mailto:"+newText) {
				newText = strings.TrimPrefix(target, "mailto:")
			}
			return e.linkEditSpan(span, newText, target)
		}
		return e.insertLinkAt(r.Focus, text, target)
	}
	return e.linkSelection(r, text, target)
}

// Unlink clears the link attributes on the span containing p, keeping its text
// and marks, as one undo step. It returns false on a read-only editor or when
// p is not in a link.
func (e *Editor) Unlink(p Position) bool {
	if !e.effectiveEditable() {
		return false
	}
	if _, ok := e.LinkSpanAt(p); !ok {
		return false
	}
	e.beginUndoGroup()
	ok := e.unlinkSpanAt(p)
	e.endUndoGroup()
	return ok
}

// encodeLinkTarget trims s and percent-encodes the characters the canonical
// bare-destination writer cannot carry unescaped.
func encodeLinkTarget(s string) string {
	s = strings.TrimSpace(s)
	return strings.NewReplacer(
		" ", "%20",
		"(", "%28",
		")", "%29",
		"<", "%3C",
		">", "%3E",
	).Replace(s)
}

// unlinkSpanAt clears linkURL and linkTitle on every leaf of the span
// containing p. The caller has verified that such a span exists.
func (e *Editor) unlinkSpanAt(p Position) bool {
	leaf := FindNode(e.Doc, p.NodeID)
	if leaf == nil {
		return false
	}
	parent, idx := FindParent(e.Doc, leaf.NodeID())
	if parent == nil {
		return false
	}
	children := parent.Children()
	start, end := linkStretch(children, idx)
	if start >= end {
		return false
	}
	spanned := append([]Node(nil), children[start:end]...)
	for _, l := range spanned {
		_ = e.applyOp(&OpSetAttr{NodeID: l.NodeID(), Key: "linkURL", Value: "", AuthorID: e.Author, Stamp: nextLamportTS()})
		_ = e.applyOp(&OpSetAttr{NodeID: l.NodeID(), Key: "linkTitle", Value: "", AuthorID: e.Author, Stamp: nextLamportTS()})
	}
	return true
}

// linkEditSpan rewrites the leaves of an existing span as a link to target,
// keeping the span's title. newText is the link's new plain label.
func (e *Editor) linkEditSpan(span LinkSpan, newText, target string) bool {
	parent, startIdx := FindParent(e.Doc, span.Start.NodeID)
	_, endIdx := FindParent(e.Doc, span.End.NodeID)
	if parent == nil || endIdx < startIdx {
		return false
	}
	children := parent.Children()
	si, so, ei, eo, ok := prepareLinkRange(children, startIdx, span.Start.Offset, endIdx, span.End.Offset)
	if !ok {
		return false
	}
	return e.linkLeaves(parent, si, so, ei, eo, span.Text, newText, target, span.Title)
}

// linkSelection links the non-collapsed range r in document order, keeping the
// leaves' shared title only when every leaf in the range carries the same
// non-empty linkURL and linkTitle.
func (e *Editor) linkSelection(r Range, text, target string) bool {
	parent, ia := FindParent(e.Doc, r.Anchor.NodeID)
	_, ib := FindParent(e.Doc, r.Focus.NodeID)
	if parent == nil || ib < 0 {
		return false
	}
	si, ei := ia, ib
	so, eo := r.Anchor.Offset, r.Focus.Offset
	if si > ei || (si == ei && so > eo) {
		si, ei = ei, si
		so, eo = eo, so
	}
	children := parent.Children()
	si, so, ei, eo, ok := prepareLinkRange(children, si, so, ei, eo)
	if !ok {
		return false
	}
	oldText := rangePlainText(children, si, so, ei, eo)
	title := sharedLinkTitle(children, si, ei)
	newText := text
	if newText == "" {
		newText = oldText
	}
	return e.linkLeaves(parent, si, so, ei, eo, oldText, newText, target, title)
}

// insertLinkAt inserts a new linked text run at the collapsed caret p,
// splitting a text caret leaf so the link lands exactly at the caret. The new
// run inherits only the caret leaf's bold, italic, strike and underline marks.
func (e *Editor) insertLinkAt(p Position, text, target string) bool {
	leaf := FindNode(e.Doc, p.NodeID)
	if leaf == nil {
		return false
	}
	parent, idx := FindParent(e.Doc, leaf.NodeID())
	if parent == nil {
		return false
	}
	newText := text
	if newText == "" {
		newText = strings.TrimPrefix(target, "mailto:")
	}
	newRun := NewTextRunNode(newText)
	for _, mark := range [...]string{"bold", "italic", "strike", "underline"} {
		if v, _ := leaf.Attr(mark).(bool); v {
			newRun.SetAttr(mark, true)
		}
	}
	newRun.SetAttr("linkURL", target)

	if tr, ok := leaf.(*TextRunNode); ok {
		runes := []rune(tr.Text())
		off := p.Offset
		if off < 0 {
			off = 0
		}
		if off > len(runes) {
			off = len(runes)
		}
		var leftNode, rightNode *TextRunNode
		if off > 0 {
			leftNode = cloneTextRunWithText(leaf, string(runes[:off]))
		}
		if off < len(runes) {
			rightNode = cloneTextRunWithText(leaf, string(runes[off:]))
		}
		_ = e.applyOp(&OpRemoveNode{NodeID: leaf.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
		cur := idx
		if leftNode != nil {
			_ = e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: cur, Inserted: leftNode, AuthorID: e.Author, Stamp: nextLamportTS()})
			cur++
		}
		_ = e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: cur, Inserted: newRun, AuthorID: e.Author, Stamp: nextLamportTS()})
		cur++
		if rightNode != nil {
			_ = e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: cur, Inserted: rightNode, AuthorID: e.Author, Stamp: nextLamportTS()})
		}
	} else {
		// Raw leaves are atomic: land before or after the leaf, never inside.
		insIdx := idx
		if p.Offset > 0 {
			insIdx = idx + 1
		}
		_ = e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: insIdx, Inserted: newRun, AuthorID: e.Author, Stamp: nextLamportTS()})
	}
	end := Position{NodeID: newRun.NodeID(), Offset: len([]rune(newText))}
	e.Selection = Range{Anchor: end, Focus: end}
	return true
}

// prepareLinkRange clamps the offsets and trims zero-width boundary leaves so
// the range starts and ends on selected content. Offsets are in the original
// children; callers split boundary text runs afterwards.
func prepareLinkRange(children []Node, si, so, ei, eo int) (int, int, int, int, bool) {
	if si < 0 || ei < 0 || si >= len(children) || ei >= len(children) || si > ei {
		return 0, 0, 0, 0, false
	}
	clamp := func(l Node, off int) int {
		n := l.RuneCount()
		if off < 0 {
			return 0
		}
		if off > n {
			return n
		}
		return off
	}
	so = clamp(children[si], so)
	eo = clamp(children[ei], eo)
	for si < ei && so >= children[si].RuneCount() {
		si++
		so = 0
	}
	for ei > si && eo == 0 {
		ei--
		eo = children[ei].RuneCount()
	}
	if si > ei || (si == ei && so >= eo) {
		return 0, 0, 0, 0, false
	}
	return si, so, ei, eo, true
}

// rangePlainText concatenates the selected text between the boundaries: the
// text runs' selected runes and each raw leaf's payload.
func rangePlainText(children []Node, si, so, ei, eo int) string {
	var b strings.Builder
	for j := si; j <= ei; j++ {
		l := children[j]
		switch n := l.(type) {
		case *TextRunNode:
			runes := []rune(n.Text())
			a, z := 0, len(runes)
			if j == si {
				a = so
			}
			if j == ei {
				z = eo
			}
			if a < 0 {
				a = 0
			}
			if z > len(runes) {
				z = len(runes)
			}
			if a > z {
				a = z
			}
			b.WriteString(string(runes[a:z]))
		case *EmbedNode:
			if n.Kind() == "raw" {
				if data, ok := n.Attr(rawDataAttr).(string); ok {
					b.WriteString(data)
				}
			}
		}
	}
	return b.String()
}

// sharedLinkTitle returns the linkTitle shared by every leaf when all carry
// the same non-empty linkURL and the same non-empty linkTitle, else "".
func sharedLinkTitle(children []Node, si, ei int) string {
	if si < 0 || ei >= len(children) || si > ei {
		return ""
	}
	url, _ := children[si].Attr("linkURL").(string)
	title, _ := children[si].Attr("linkTitle").(string)
	if url == "" || title == "" {
		return ""
	}
	for j := si + 1; j <= ei; j++ {
		u, _ := children[j].Attr("linkURL").(string)
		t, _ := children[j].Attr("linkTitle").(string)
		if u != url || t != title {
			return ""
		}
	}
	return title
}

// cloneTextRunWithText builds a fresh text run with text and every attr of src.
func cloneTextRunWithText(src Node, text string) *TextRunNode {
	out := NewTextRunNode(text)
	for k, v := range src.Attrs() {
		out.SetAttr(k, v)
	}
	return out
}

// splitLeafAt replaces a text run with its two pieces at off, keeping every
// attr on both. Caller guarantees 0 < off < rune count.
func (e *Editor) splitLeafAt(parent Node, idx int, leaf *TextRunNode, off int) {
	runes := []rune(leaf.Text())
	left := cloneTextRunWithText(leaf, string(runes[:off]))
	right := cloneTextRunWithText(leaf, string(runes[off:]))
	_ = e.applyOp(&OpRemoveNode{NodeID: leaf.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
	_ = e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: idx, Inserted: left, AuthorID: e.Author, Stamp: nextLamportTS()})
	_ = e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: idx + 1, Inserted: right, AuthorID: e.Author, Stamp: nextLamportTS()})
}

// linkLeaves applies the link to the normalized leaf range [si..ei] whose
// plain text is oldText. Splitting at the ends keeps every attr; equal text
// just retags the leaves in place, changed text replaces them with one run
// carrying the first text run's marks.
func (e *Editor) linkLeaves(parent Node, si, so, ei, eo int, oldText, newText, target, title string) bool {
	children := parent.Children()
	if si < 0 || ei >= len(children) || si > ei {
		return false
	}
	// Split the start boundary, tracking the end leaf across the insertion.
	if tr, ok := children[si].(*TextRunNode); ok && so > 0 && so < len([]rune(tr.Text())) {
		e.splitLeafAt(parent, si, tr, so)
		if ei == si {
			ei = si + 1
			eo -= so
		} else {
			ei++
		}
		si++
		so = 0
		children = parent.Children()
	}
	// Split the end boundary so the working range ends at the left piece.
	if ei >= si && ei < len(children) {
		if tr, ok := children[ei].(*TextRunNode); ok && eo > 0 && eo < len([]rune(tr.Text())) {
			e.splitLeafAt(parent, ei, tr, eo)
			children = parent.Children()
		}
	}
	if si < 0 || ei >= len(children) || si > ei {
		return false
	}
	working := append([]Node(nil), children[si:ei+1]...)
	if newText == oldText {
		for _, l := range working {
			_ = e.applyOp(&OpSetAttr{NodeID: l.NodeID(), Key: "linkURL", Value: target, AuthorID: e.Author, Stamp: nextLamportTS()})
			_ = e.applyOp(&OpSetAttr{NodeID: l.NodeID(), Key: "linkTitle", Value: title, AuthorID: e.Author, Stamp: nextLamportTS()})
		}
		last := working[len(working)-1]
		end := Position{NodeID: last.NodeID(), Offset: last.RuneCount()}
		e.Selection = Range{Anchor: end, Focus: end}
		return true
	}
	newRun := NewTextRunNode(newText)
	for _, l := range working {
		if tr, ok := l.(*TextRunNode); ok {
			for _, mark := range [...]string{"bold", "italic", "strike", "underline"} {
				if v, _ := tr.Attr(mark).(bool); v {
					newRun.SetAttr(mark, true)
				}
			}
			break
		}
	}
	newRun.SetAttr("linkURL", target)
	if title != "" {
		newRun.SetAttr("linkTitle", title)
	}
	for _, l := range working {
		_ = e.applyOp(&OpRemoveNode{NodeID: l.NodeID(), AuthorID: e.Author, Stamp: nextLamportTS()})
	}
	_ = e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: si, Inserted: newRun, AuthorID: e.Author, Stamp: nextLamportTS()})
	end := Position{NodeID: newRun.NodeID(), Offset: len([]rune(newText))}
	e.Selection = Range{Anchor: end, Focus: end}
	return true
}
