package editors

import (
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// Comment anchors, threads, and the host seams for margin UI.
//
// Anchors are context quotes, not offsets (see the collab plan): an anchor
// carries a block hint plus up-to-40-char leading/trailing quotes cut at
// word boundaries. Resolution is lazy — recomputed on demand, never
// migrated per keystroke — and exact-match in v1: zero or ambiguous matches
// orphan the thread (retained, quotes displayed) rather than guessing.
// Matching is raw and case-sensitive; whitespace edits inside an anchor
// orphan it. Non-text targets (images, atomic blocks) and whole-block
// comments attach by node identity instead of quotes.

// commentQuoteLen bounds each quote side in runes.
const commentQuoteLen = 40

// AnchorStatus is the outcome of resolving a thread against a document.
type AnchorStatus int

const (
	// AnchorAttached resolved to a live range.
	AnchorAttached AnchorStatus = iota
	// AnchorOrphaned found zero or ambiguous matches; the thread is
	// retained and its quotes still display where it belongs.
	AnchorOrphaned
	// AnchorDocLevel is a whole-document thread: no range by design.
	AnchorDocLevel
)

// CommentAnchor locates a thread: a block hint plus context quotes. Empty
// quotes with a hint attach whole-block; a hint resolving to the document
// root attaches document-level (see AnchorForDoc).
type CommentAnchor struct {
	BlockHint             string
	Before, Target, After string
}

// CommentReply is one follow-up post on a thread.
type CommentReply struct {
	Author, Text string
	At           int64 // unix seconds; 0 when unknown
}

// CommentThread is one discussion: an opening post plus replies, anchored
// by quotes (or by identity for blocks/embeds, or document-level).
//
// **invariant:** ID is unique within its store; Replies never holds the
// opening post (Author/Text carry that); Anchor is resolved lazily and
// never mutated by resolution.
type CommentThread struct {
	ID           string
	Anchor       CommentAnchor
	Open         bool
	Author, Text string
	At           int64
	Replies      []CommentReply
}

// CommentStore holds threads keyed by ID in insertion order. It carries no
// document state: resolution takes the doc each call, so one store can
// serve successive revisions and concurrent replicas alike.
//
// **invariant:** order lists every key of threads exactly once, in
// insertion order; Get on a missing ID returns nil.
type CommentStore struct {
	threads map[string]*CommentThread
	order   []string
}

// NewCommentStore returns an empty thread store.
func NewCommentStore() *CommentStore {
	return &CommentStore{threads: map[string]*CommentThread{}}
}

// Add opens a thread on anchor, returning it. The ID mints process-unique
// like NodeIDs.
func (s *CommentStore) Add(anchor CommentAnchor, author, text string) *CommentThread {
	t := &CommentThread{
		ID:     "c" + nextNodeID(),
		Anchor: anchor,
		Open:   true,
		Author: author,
		Text:   text,
	}
	if s.threads == nil {
		s.threads = map[string]*CommentThread{}
	}
	s.threads[t.ID] = t
	s.order = append(s.order, t.ID)
	return t
}

// Get returns the thread, or nil.
func (s *CommentStore) Get(id string) *CommentThread { return s.threads[id] }

// Remove drops a thread, reporting whether it existed.
func (s *CommentStore) Remove(id string) bool {
	if _, ok := s.threads[id]; !ok {
		return false
	}
	delete(s.threads, id)
	for i, k := range s.order {
		if k == id {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	return true
}

// Threads returns every thread in insertion order.
func (s *CommentStore) Threads() []*CommentThread {
	out := make([]*CommentThread, 0, len(s.order))
	for _, k := range s.order {
		if t, ok := s.threads[k]; ok {
			out = append(out, t)
		}
	}
	return out
}

// Reply appends a follow-up post. It is a no-op on a missing thread.
func (s *CommentStore) Reply(id, author, text string, at int64) {
	if t, ok := s.threads[id]; ok {
		t.Replies = append(t.Replies, CommentReply{Author: author, Text: text, At: at})
	}
}

// SetOpen flips a thread's resolved state. No-op on a missing thread.
func (s *CommentStore) SetOpen(id string, open bool) {
	if t, ok := s.threads[id]; ok {
		t.Open = open
	}
}

// AnchorForDoc returns a document-level anchor for doc: no range by
// design, resolving AnchorDocLevel.
func AnchorForDoc(doc Node) CommentAnchor {
	if doc == nil {
		return CommentAnchor{}
	}
	return CommentAnchor{BlockHint: doc.NodeID()}
}

// AnchorForBlock returns a whole-block identity anchor: no quotes, so the
// thread follows the block itself rather than text within it.
func AnchorForBlock(blockID string) CommentAnchor {
	return CommentAnchor{BlockHint: blockID}
}

// AnchorForRange quotes the range for later resolution. The range maps
// into its start block only (multi-block selections anchor to the first
// block's tail); atomic blocks and empty ranges collapse to identity or
// point anchors per the rules below.
func AnchorForRange(doc Node, r Range) CommentAnchor {
	if doc == nil {
		return CommentAnchor{}
	}
	start := r.Start(doc)
	block := BlockOf(doc, start.NodeID)
	if block == nil {
		return CommentAnchor{}
	}
	// Atomic blocks (lone images, tables, raw payloads) have no quotable
	// text: attach by identity.
	if blockIsAtomic(block) {
		return AnchorForBlock(block.NodeID())
	}
	text, leaves := blockLeavesText(block)
	runes := []rune(text)
	s, ok := locateInLeaves(leaves, start)
	if !ok {
		return AnchorForBlock(block.NodeID())
	}
	base := leafBaseOffset(leaves, s.NodeID) + s.Offset
	end := r.End(doc)
	e, ok := locateInLeaves(leaves, end)
	endOff := len(runes)
	if ok {
		if leafBaseOffset(leaves, e.NodeID)+e.Offset < endOff {
			endOff = leafBaseOffset(leaves, e.NodeID) + e.Offset
		}
	}
	// A range reaching past its start block still anchors here: target
	// runs to the block end, with no trailing quote.
	if base < 0 {
		base = 0
	}
	if endOff < base {
		endOff = base
	}
	if base > len(runes) {
		base = len(runes)
	}
	if endOff > len(runes) {
		endOff = len(runes)
	}
	return CommentAnchor{
		BlockHint: block.NodeID(),
		Before:    cutBefore(runes, base),
		Target:    string(runes[base:endOff]),
		After:     cutAfter(runes, endOff),
	}
}

// cutBefore returns up to commentQuoteLen runes ending at `at`, trimmed
// to a word start when cut (keeping at least 8 runes, else a hard cut).
func cutBefore(runes []rune, at int) string {
	lo := at - commentQuoteLen
	if lo <= 0 {
		return string(runes[:at])
	}
	s := runes[lo:at]
	for i := 0; i < len(s) && i < 12; i++ {
		if isQuoteSpace(s[i]) {
			if len(s)-i-1 >= 8 {
				return string(s[i+1:])
			}
			break
		}
	}
	return string(s)
}

// cutAfter returns up to commentQuoteLen runes starting at `at`, trimmed
// to a word end when cut.
func cutAfter(runes []rune, at int) string {
	hi := at + commentQuoteLen
	if hi >= len(runes) {
		return string(runes[at:])
	}
	s := runes[at:hi]
	for i := len(s) - 1; i >= 0 && len(s)-1-i < 12; i-- {
		if isQuoteSpace(s[i]) {
			if i >= 8 {
				return string(s[:i])
			}
			break
		}
	}
	return string(s)
}

func isQuoteSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\n' }

// blockLeavesText concatenates a block's leaf texts in order, returning
// the text and the leaves (parallel to locateInLeaves/leafBaseOffset —
// the same walk feeds quotes and offset mapping, so they agree).
func blockLeavesText(block Node) (string, []Node) {
	var b strings.Builder
	var leaves []Node
	for _, leaf := range LeavesInOrder(block) {
		// Only leaves actually under this block (LeavesInOrder walks the
		// subtree, which for a block is exactly its inline content).
		b.WriteString(leaf.Text())
		leaves = append(leaves, leaf)
	}
	return b.String(), leaves
}

// leafBaseOffset returns the block-rune offset where the leaf starts.
func leafBaseOffset(leaves []Node, id string) int {
	base := 0
	for _, l := range leaves {
		if l.NodeID() == id {
			return base
		}
		base += len([]rune(l.Text()))
	}
	return -1
}

// locateInLeaves maps a Position to itself when its leaf is present.
func locateInLeaves(leaves []Node, p Position) (Position, bool) {
	for _, l := range leaves {
		if l.NodeID() == p.NodeID {
			if p.Offset < 0 {
				p.Offset = 0
			}
			if max := l.RuneCount(); p.Offset > max {
				p.Offset = max
			}
			return p, true
		}
	}
	return Position{}, false
}

// Resolve locates the thread against doc: hint block first, then the whole
// document, requiring exactly one match of Before+Target+After. Identity
// anchors (no quotes) attach to their block; doc-root hints are doc-level.
func (s *CommentStore) Resolve(t *CommentThread, doc Node) (Range, AnchorStatus) {
	if t == nil || doc == nil {
		return Range{}, AnchorOrphaned
	}
	a := t.Anchor
	if a.BlockHint == "" {
		return Range{}, AnchorOrphaned
	}
	if node := FindNode(doc, a.BlockHint); node == nil {
		return Range{}, AnchorOrphaned
	} else if node == doc {
		return Range{}, AnchorDocLevel
	}
	if a.Before == "" && a.Target == "" && a.After == "" {
		return s.resolveIdentity(a.BlockHint, doc)
	}
	needle := a.Before + a.Target + a.After
	if needle == "" {
		return Range{}, AnchorOrphaned
	}
	// Hint fast path: exactly one match inside the hinted block.
	if block := s.hintBlock(doc, a.BlockHint); block != nil {
		if r, ok := matchInBlock(block, a, needle); ok {
			// Ambiguity check: a second match anywhere orphans.
			if countMatches(doc, needle) == 1 {
				return r, AnchorAttached
			}
			return Range{}, AnchorOrphaned
		}
	}
	// Whole-document search across every block in order.
	var found Range
	hits := 0
	for _, block := range docBlocks(doc) {
		if r, n := matchInBlockCount(block, a, needle); n > 0 {
			hits += n
			if hits == 1 {
				found = r
			}
		}
		if hits > 1 {
			break
		}
	}
	if hits == 1 {
		return found, AnchorAttached
	}
	return Range{}, AnchorOrphaned
}

// hintBlock returns the hinted block when the hint names a block.
func (s *CommentStore) hintBlock(doc Node, id string) Node {
	n := FindNode(doc, id)
	if n == nil || n == doc {
		return nil
	}
	if n.IsBlock() {
		return n
	}
	return BlockOf(doc, id)
}

// resolveIdentity attaches a quoteless anchor to its whole block: first
// leaf start through last leaf end.
func (s *CommentStore) resolveIdentity(blockID string, doc Node) (Range, AnchorStatus) {
	n := FindNode(doc, blockID)
	if n == nil {
		return Range{}, AnchorOrphaned
	}
	block := n
	if !block.IsBlock() {
		block = BlockOf(doc, blockID)
	}
	if block == nil {
		return Range{}, AnchorOrphaned
	}
	leaves := LeavesInOrder(block)
	if len(leaves) == 0 {
		return Range{}, AnchorOrphaned
	}
	first, last := leaves[0], leaves[len(leaves)-1]
	return Range{
		Anchor: Position{NodeID: first.NodeID(), Offset: 0},
		Focus:  Position{NodeID: last.NodeID(), Offset: last.RuneCount()},
	}, AnchorAttached
}

// matchInBlock finds needle once in the block, mapping the target part
// back to a Range. ok is false when the count differs from one.
func matchInBlock(block Node, a CommentAnchor, needle string) (Range, bool) {
	r, n := matchInBlockCount(block, a, needle)
	return r, n == 1
}

// matchInBlockCount maps every needle occurrence in the block; the target
// bounds of the first are returned with the total count.
func matchInBlockCount(block Node, a CommentAnchor, needle string) (Range, int) {
	text, leaves := blockLeavesText(block)
	idx := strings.Index(text, needle)
	if idx < 0 {
		return Range{}, 0
	}
	count := strings.Count(text, needle)
	// Map the target span (after Before) back to leaf positions. idx is a
	// byte offset; convert the prefix to runes first.
	startOff := len([]rune(text[:idx])) + len([]rune(a.Before))
	endOff := startOff + len([]rune(a.Target))
	start, ok1 := offsetToPosition(leaves, startOff)
	end, ok2 := offsetToPosition(leaves, endOff)
	if !ok1 || !ok2 {
		return Range{}, 0
	}
	return Range{Anchor: start, Focus: end}, count
}

// offsetToPosition maps a block-rune offset to a leaf Position, clamping
// onto leaf edges (an occurrence ending exactly at a leaf seam lands at
// the next leaf's start when possible, keeping ranges coverable).
func offsetToPosition(leaves []Node, off int) (Position, bool) {
	if off < 0 {
		off = 0
	}
	base := 0
	for i, l := range leaves {
		n := len([]rune(l.Text()))
		if off < base+n || (off == base+n && i == len(leaves)-1) {
			at := off - base
			if at < 0 {
				at = 0
			}
			if at > n {
				at = n
			}
			return Position{NodeID: l.NodeID(), Offset: at}, true
		}
		// A seam offset prefers the next leaf's start.
		if off == base+n {
			next := leaves[i+1]
			return Position{NodeID: next.NodeID(), Offset: 0}, true
		}
		base += n
	}
	if len(leaves) == 0 {
		return Position{}, false
	}
	last := leaves[len(leaves)-1]
	return Position{NodeID: last.NodeID(), Offset: last.RuneCount()}, true
}

// countMatches counts needle occurrences across every block.
func countMatches(doc Node, needle string) int {
	n := 0
	for _, block := range docBlocks(doc) {
		text, _ := blockLeavesText(block)
		n += strings.Count(text, needle)
		if n > 1 {
			break
		}
	}
	return n
}

// docBlocks collects every block node in document order, descending into
// lists and containers.
func docBlocks(doc Node) []Node {
	var out []Node
	walkNodes(doc, func(n Node) bool {
		if n != doc && n.IsBlock() {
			out = append(out, n)
		}
		return true
	})
	return out
}

// CommentHighlight is one attached thread's range for margin painting:
// the host maps these onto MarkHighlight with its own palette.
type CommentHighlight struct {
	ThreadID string
	Range    Range
	Open     bool
}

// Highlights resolves every thread and returns the attached OPEN ranges
// in insertion order: exactly the paint feed. Orphaned, resolved, and
// document-level threads are skipped — callers surface those through the
// thread list, not the text.
func (s *CommentStore) Highlights(doc Node) []CommentHighlight {
	var out []CommentHighlight
	for _, t := range s.Threads() {
		if !t.Open {
			continue
		}
		if r, st := s.Resolve(t, doc); st == AnchorAttached {
			out = append(out, CommentHighlight{ThreadID: t.ID, Range: r, Open: t.Open})
		}
	}
	return out
}

// MarkHighlight is one host-supplied background tint over a range: the
// generic seam comment highlights (and future range treatments) paint
// through. Zero colors never paint.
type MarkHighlight struct {
	Range Range
	Color color.RGBA
}

// SetMarkHighlights replaces the editor's host highlight layer. Ranges
// may span leaves; each covered leaf paints its slice. Stale node IDs and
// fully-transparent colors skip at paint.
func (e *Editor) SetMarkHighlights(marks []MarkHighlight) {
	e.markHighlights = marks
	e.Repaint()
}

// paintMarkHighlights tints every host highlight's background. Mirrors
// paintFindMatches: per-leaf rects from the layout cache, clamped to the
// leaf, skipped off-screen — under the doc text, under the selection.
func (e *Editor) paintMarkHighlights(layer canvas.Surface) {
	if len(e.markHighlights) == 0 {
		return
	}
	for _, m := range e.markHighlights {
		if m.Color.A == 0 || m.Range.Anchor.NodeID == "" {
			continue
		}
		for _, span := range e.spansOfRange(m.Range) {
			leaf := FindNode(e.Doc, span.id)
			if leaf == nil {
				continue
			}
			lo, ok := e.layoutCache[span.id]
			if !ok {
				continue
			}
			runes := []rune(leaf.Text())
			a, b := span.start, span.end
			if a < 0 {
				a = 0
			}
			if b > len(runes) {
				b = len(runes)
			}
			if a >= b {
				continue
			}
			startX := lo.Origin.X + render.MeasureTextWidth(string(runes[:a]))
			endX := lo.Origin.X + render.MeasureTextWidth(string(runes[:b]))
			y := lo.Origin.Y - e.offsetY
			fillRect(layer, float64(startX), float64(y), float64(endX-startX), float64(render.BasicTextHeight), m.Color)
		}
	}
}

// markSpan is one leaf's slice of a highlight range.
type markSpan struct {
	id         string
	start, end int
}

// spansOfRange splits a range into per-leaf spans in document order,
// clamping both ends into their leaves. Stale endpoints resolve empty.
func (e *Editor) spansOfRange(r Range) []markSpan {
	if e.Doc == nil {
		return nil
	}
	start := r.Start(e.Doc)
	end := r.End(e.Doc)
	var out []markSpan
	inRange := false
	for _, leaf := range LeavesInOrder(e.Doc) {
		id := leaf.NodeID()
		if id == start.NodeID {
			inRange = true
			a := start.Offset
			if a < 0 {
				a = 0
			}
			if id == end.NodeID {
				b := end.Offset
				if b > leaf.RuneCount() {
					b = leaf.RuneCount()
				}
				if b > a {
					out = append(out, markSpan{id: id, start: a, end: b})
				}
				break
			}
			if a < leaf.RuneCount() {
				out = append(out, markSpan{id: id, start: a, end: leaf.RuneCount()})
			}
			continue
		}
		if id == end.NodeID && inRange {
			b := end.Offset
			if b > leaf.RuneCount() {
				b = leaf.RuneCount()
			}
			if b > 0 {
				out = append(out, markSpan{id: id, start: 0, end: b})
			}
			break
		}
		if inRange {
			if leaf.RuneCount() > 0 {
				out = append(out, markSpan{id: id, start: 0, end: leaf.RuneCount()})
			}
		}
	}
	return out
}
