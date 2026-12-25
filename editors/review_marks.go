package editors

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"sync/atomic"
)

// Suggestion marks: the attributes a text run or hard break carries while it
// is a pending suggested edit, and the tree operations that read, split and
// strip them. The gestures that make them are Editor methods in suggest.go.

const (
	suggestAttr   = "suggest"
	suggestByAttr = "suggestBy"
	suggestAtAttr = "suggestAt"
	// suggestIDAttr names the suggestion a run belongs to. Every run of one
	// gesture shares it, and being an attribute it follows the run through
	// splits, undo, Clone and collaboration ops.
	suggestIDAttr = "suggestId"
	// suggestUpdatedAttr is the saved Updated time when it is not suggestAt.
	suggestUpdatedAttr = "suggestUpdated"
	// suggestAlsoAttr lists further deletions of the same run, as JSON: two
	// people who suggest deleting overlapping text each keep their own.
	suggestAlsoAttr = "suggestAlso"

	suggestIns = "ins"
	suggestDel = "del"
)

// suggestAttrs is every attribute of a suggestion mark.
var suggestAttrs = []string{
	suggestAttr, suggestByAttr, suggestAtAttr, suggestIDAttr, suggestUpdatedAttr, suggestAlsoAttr, clashAttr,
}

// clashAttr marks a run as part of a clash ApplyIncoming made, valued with the
// clash's id. It rides the same runs as the suggestion marks, so it splits,
// undoes and clones with them, and counts only while the run is still a
// suggestion.
const clashAttr = "suggestClash"

func isSuggestAttr(key string) bool {
	for _, k := range suggestAttrs {
		if k == key {
			return true
		}
	}
	return false
}

// reviewSession and reviewCounter mint review ids: random per process, so two
// people's ids never meet, and counted within it, so they sort as made.
var (
	reviewSession = mintReviewSession()
	reviewCounter uint64
)

func mintReviewSession() string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return processAuthorID
	}
	return hex.EncodeToString(b[:])
}

func newReviewID(prefix string) string {
	return fmt.Sprintf("%s_%s-%05d", prefix, reviewSession, atomic.AddUint64(&reviewCounter, 1))
}

// suggestMark is one suggestion's claim on a run.
type suggestMark struct {
	Kind    string `json:"-"`
	ID      string `json:"id"`
	By      string `json:"by"`
	At      int64  `json:"at"`
	Updated int64  `json:"updated"`
}

// suggestKind is the pending mark on a leaf: suggestIns, suggestDel or "".
// Only text runs and hard breaks carry one. An embed never does, whatever a
// reader stamped on it, and neither does a code block's text, which must stay
// one run.
func suggestKind(leaf Node) string {
	if !isTextRun(leaf) && !isHardBreak(leaf) {
		return ""
	}
	switch k, _ := leaf.Attr(suggestAttr).(string); k {
	case suggestIns, suggestDel:
		return k
	}
	return ""
}

// attrInt reads a whole number the way the op codec and undo may hand it back.
func attrInt(v any) int64 {
	switch t := v.(type) {
	case int64:
		return t
	case int:
		return int64(t)
	case float64:
		return int64(t)
	}
	return 0
}

// suggestMarks returns the marks on a leaf, the run's own first.
func suggestMarks(leaf Node) []suggestMark {
	kind := suggestKind(leaf)
	if kind == "" {
		return nil
	}
	m := suggestMark{Kind: kind, At: attrInt(leaf.Attr(suggestAtAttr))}
	m.ID, _ = leaf.Attr(suggestIDAttr).(string)
	m.By, _ = leaf.Attr(suggestByAttr).(string)
	m.Updated = max(m.At, attrInt(leaf.Attr(suggestUpdatedAttr)))
	out := []suggestMark{m}
	if also, _ := leaf.Attr(suggestAlsoAttr).(string); also != "" && kind == suggestDel {
		var more []suggestMark
		if json.Unmarshal([]byte(also), &more) == nil {
			for _, o := range more {
				o.Kind = kind
				out = append(out, o)
			}
		}
	}
	return out
}

// markAttrs is the attributes that put marks on a run. Every suggestion
// attribute has an entry; nil clears it.
func markAttrs(marks []suggestMark) map[string]any {
	out := make(map[string]any, len(suggestAttrs))
	for _, k := range suggestAttrs {
		out[k] = nil
	}
	if len(marks) == 0 {
		return out
	}
	m := marks[0]
	out[suggestAttr], out[suggestIDAttr], out[suggestByAttr], out[suggestAtAttr] = m.Kind, m.ID, m.By, m.At
	if m.Updated != m.At {
		out[suggestUpdatedAttr] = m.Updated
	}
	if len(marks) > 1 {
		if j, err := json.Marshal(marks[1:]); err == nil {
			out[suggestAlsoAttr] = string(j)
		}
	}
	return out
}

// sameSuggestion reports whether two leaves carry the same suggestion marks,
// or both none.
func sameSuggestion(a, b Node) bool {
	ma, mb := suggestMarks(a), suggestMarks(b)
	if len(ma) != len(mb) {
		return false
	}
	for i := range ma {
		if ma[i] != mb[i] {
			return false
		}
	}
	return true
}

func sortMarks(marks []suggestMark) {
	sort.SliceStable(marks, func(i, j int) bool {
		if marks[i].At != marks[j].At {
			return marks[i].At < marks[j].At
		}
		return marks[i].ID < marks[j].ID
	})
}

// setAttrs writes attrs onto a leaf, deleting the keys whose value is nil.
func setAttrs(n Node, attrs map[string]any) {
	for k, v := range attrs {
		if v == nil {
			delete(n.Attrs(), k)
			continue
		}
		n.SetAttr(k, v)
	}
}

// splitTextRun cuts a text run at the rune offsets [a,b) into up to three new
// runs with the run's attributes, override added to the middle one (a nil
// value clears the key). left and right are nil when empty; mid is nil when
// [a,b) is.
func splitTextRun(leaf Node, a, b int, override map[string]any) (left, mid, right Node) {
	runes := []rune(leaf.Text())
	a, b = max(a, 0), min(b, len(runes))
	if b <= a {
		return nil, nil, nil
	}
	piece := func(from, to int, extra map[string]any) Node {
		n := NewTextRunNode(string(runes[from:to]))
		for k, v := range leaf.Attrs() {
			n.SetAttr(k, v)
		}
		setAttrs(n, extra)
		return n
	}
	if a > 0 {
		left = piece(0, a, nil)
	}
	mid = piece(a, b, override)
	if b < len(runes) {
		right = piece(b, len(runes), nil)
	}
	return left, mid, right
}

// hasSuggestions reports whether anything in the tree is a pending suggestion.
func hasSuggestions(root Node) bool {
	found := false
	walkNodes(root, func(n Node) bool {
		if found {
			return false
		}
		if n.IsLeaf() && (n.Attr(suggestAttr) != nil) {
			found = true
		}
		return !found
	})
	return found
}

// clearSuggestions takes every suggestion mark off the tree, keeping all text:
// the flattened form, holding both sides of every pending edit.
func clearSuggestions(root Node) {
	none := markAttrs(nil)
	walkNodes(root, func(n Node) bool {
		if n.IsLeaf() && n.Attrs() != nil {
			setAttrs(n, none)
		}
		return true
	})
}

// StripReview returns a copy of doc as it reads when every pending suggestion
// is declined: pending insertions are gone and pending deletions are plain
// text. A paragraph, list item, list or quote that only pending insertions
// filled is gone too. Runs a suggestion had cut apart are joined again, so the
// copy is the tree the document had before anyone suggested anything.
//
// An embed and the text of a code block never count as suggested; both stay.
// The node ids of what remains are kept, and doc is not changed.
func StripReview(doc Node) Node {
	if doc == nil {
		return nil
	}
	out := doc.Clone()
	if !hasSuggestions(out) {
		return out
	}
	stripBlocks(out)
	if len(out.Children()) == 0 {
		p := NewParagraphNode()
		p.AppendChild(NewTextRunNode(""))
		out.AppendChild(p)
	}
	return out
}

// stripBlocks strips the blocks under parent and removes the ones only
// pending insertions had filled.
func stripBlocks(parent Node) {
	kids := parent.Children()
	kept := make([]Node, 0, len(kids))
	for _, ch := range kids {
		if pendingOnly(ch) {
			continue
		}
		if holdsLeaves(ch) {
			stripLeaves(ch)
		} else {
			stripBlocks(ch)
		}
		kept = append(kept, ch)
	}
	parent.SetChildren(kept)
}

// holdsLeaves reports whether a block's children are inline content.
func holdsLeaves(block Node) bool {
	kids := block.Children()
	return len(kids) > 0 && kids[0].IsLeaf()
}

// pendingOnly reports whether a block is there only because of pending
// insertions: a paragraph with one and nothing else that a saved document
// would keep, or a container holding such blocks and otherwise only blank
// paragraphs.
func pendingOnly(block Node) bool {
	pending, solid := false, false
	walkNodes(block, func(n Node) bool {
		if solid {
			return false
		}
		if !n.IsLeaf() {
			// A code block, or a block with nothing in it (a thematic break,
			// an empty container), stands on its own.
			if _, code := n.(*CodeBlockNode); code || len(n.Children()) == 0 {
				solid = true
			}
			return !solid
		}
		switch {
		case suggestKind(n) == suggestIns:
			pending = pending || n.Text() != ""
		case !isBlankLeaf(n):
			solid = true
		}
		return true
	})
	return pending && !solid
}

// isBlankLeaf reports whether a leaf adds nothing to a paragraph that holds no
// other content: white space that is not code, or a hard break.
func isBlankLeaf(n Node) bool {
	if isHardBreak(n) {
		return true
	}
	if !isTextRun(n) {
		return false
	}
	if code, _ := n.Attr("code").(bool); code && n.Text() != "" {
		return false
	}
	for _, r := range n.Text() {
		if !isQuoteSpace(r) {
			return false
		}
	}
	return true
}

// stripLeaves strips one block of inline content.
func stripLeaves(block Node) {
	none := markAttrs(nil)
	if _, ok := block.(*CodeBlockNode); ok {
		kids := block.Children()
		text := ""
		for _, l := range kids {
			text += l.Text()
		}
		kids[0].SetText(text)
		setAttrs(kids[0], none)
		block.SetChildren(kids[:1])
		return
	}
	var out []Node
	// seam is true while the next run was apart from the last one only because
	// of a suggestion.
	seam := false
	for _, l := range block.Children() {
		switch suggestKind(l) {
		case suggestIns:
			seam = true
			continue
		case suggestDel:
			setAttrs(l, none)
			out = appendRun(out, l, true)
			seam = true
			continue
		}
		if l.Attrs() != nil {
			setAttrs(l, none)
		}
		out = appendRun(out, l, seam)
		seam = false
	}
	if len(out) == 0 {
		out = append(out, NewTextRunNode(""))
	}
	block.SetChildren(out)
	if p, ok := block.(*ParagraphNode); ok {
		EnsureHardBreakRuns(p)
	}
}

// appendRun adds a leaf to a block's children, joining it onto the last run
// when join is set and the two differ in nothing but text.
func appendRun(out []Node, l Node, join bool) []Node {
	if join && len(out) > 0 && isTextRun(l) {
		if last := out[len(out)-1]; isTextRun(last) && sameRunAttrs(last, l) {
			last.SetText(last.Text() + l.Text())
			return out
		}
	}
	return append(out, l)
}

// sameRunAttrs compares two runs' attributes, taking an absent attribute and a
// zero one as the same.
func sameRunAttrs(a, b Node) bool {
	ma, mb := runMarks(a), runMarks(b)
	if len(ma) != len(mb) {
		return false
	}
	for k, v := range ma {
		if mb[k] != v {
			return false
		}
	}
	return true
}

// runMarks is a run's formatting: its string, bool and number attributes that
// are set, without the suggestion marks. Nil when there is none.
func runMarks(leaf Node) ReviewAttrs {
	out := plainAttrs(leaf.Attrs())
	for k, v := range out {
		if v == "" || v == false {
			delete(out, k)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// plainAttrs is the attributes a saved review can hold: strings, bools and
// numbers, without the suggestion marks.
func plainAttrs(attrs map[string]any) ReviewAttrs {
	var out ReviewAttrs
	for k, v := range attrs {
		if isSuggestAttr(k) {
			continue
		}
		switch t := v.(type) {
		case string, bool, int, float64:
		case int64:
			v = int(t)
		default:
			continue
		}
		if out == nil {
			out = ReviewAttrs{}
		}
		out[k] = v
	}
	return out
}

// EqualContent reports whether two documents have the same content once their
// pending suggestions are set aside: whether both would be saved as the same
// markdown, front matter included. It strips copies, so neither is changed. A
// host uses it to tell a save that only comments or suggests from one that
// edits.
func EqualContent(a, b Node) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return MetaOf(a).Block() == MetaOf(b).Block() &&
		serializeGLFM(StripReview(a)) == serializeGLFM(StripReview(b))
}
