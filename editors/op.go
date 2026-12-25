package editors

import (
	"fmt"
	"sync/atomic"
)

// Op is a single, replicable mutation. Mutations on the Editor go through Op
// rather than touching the tree directly so that:
//   - Undo / redo work via Inverse + Apply.
//   - A networked OpLog can broadcast Ops without re-deriving them.
//   - Validation / diagnostics observe a single, well-defined mutation event.
//
// Each Op carries its Author (for per-author undo), a Lamport timestamp
// (for ordering across peers), and a version vector Base (highest LTS seen
// from each author when minted — the causality MergeOpLog transforms
// against). LocalOpLog applies Ops directly with no transformation;
// a networked OpLog wraps them in conflict resolution.
//
// **invariant:** Inverse must be called before Apply; an Op's LTS is unique
// within the session (monotone-increasing from the Lamport counter).
type Op interface {
	Type() string
	Author() string
	LTS() uint64
	// Base is the sender's version vector (author → max seen LTS) at mint
	// time. Nil means unknown: transforms consider all history (safe
	// default for hand-built and legacy ops).
	Base() map[string]uint64
	// SetBase installs the version vector. MergeOpLog fills it on the
	// local send path; replayed ops keep the sender's.
	SetBase(map[string]uint64)
	// Epoch is the document epoch at mint time. MergeOpLog stamps it on
	// the local send path; receivers refuse ops from foreign epochs
	// (epoch-on-save compaction). Zero is the pre-epoch / single-user
	// value and interoperates: a log at epoch 0 accepts epoch-0 ops.
	Epoch() uint64
	// SetEpoch installs the document epoch. MergeOpLog stamps it on the
	// local send path; replayed ops keep the sender's.
	SetEpoch(uint64)

	// Apply mutates the tree in place. Returns an error if the op references
	// a node that no longer exists or if state has drifted.
	Apply(doc Node) error
	// Inverse must be called BEFORE Apply: it captures whatever state the
	// inverse needs from the pre-apply tree (deleted text, removed nodes).
	Inverse(doc Node) Op
}

// lamportCounter feeds Op LTS values. Atomic so an Editor can call it from
// any goroutine without coordinating.
var lamportCounter uint64

func nextLamportTS() uint64 {
	return atomic.AddUint64(&lamportCounter, 1)
}

// OpLog is the conduit for mutations. LocalOpLog applies directly; a future
// NetworkedOpLog broadcasts and receives. The interface is intentionally
// small so it can host either CRDT or OT-shaped collab.
//
// **invariant:** History() returns Ops in the order they were applied;
// Close() is idempotent and must be called when the log is no longer needed.
type OpLog interface {
	Apply(op Op) error
	OnRemote(handler func(op Op)) // no-op without a remote source
	History() []Op
	Close()
}

// LocalOpLog is the local implementation: apply locally, append to history,
// never broadcast.
//
// **invariant:** doc is the live document the log mutates; history contains
// every Op applied since construction (or since the last SetDoc call).
type LocalOpLog struct {
	doc     Node
	history []Op
}

func NewLocalOpLog(doc Node) *LocalOpLog { return &LocalOpLog{doc: doc} }

func (l *LocalOpLog) Apply(op Op) error {
	if err := op.Apply(l.doc); err != nil {
		return err
	}
	l.history = append(l.history, op)
	return nil
}

func (l *LocalOpLog) OnRemote(handler func(op Op)) { /* no-op locally */ }
func (l *LocalOpLog) History() []Op                { return l.history }
func (l *LocalOpLog) Close()                       {}

// SetDoc swaps the doc the OpLog operates on. Used when the Editor reparses
// a flavor's source. Not part of the OpLog interface — implementation detail.
func (l *LocalOpLog) SetDoc(doc Node) { l.doc = doc }

// ----- Concrete Op types ------------------------------------------------

// OpInsertText inserts text at a Position inside a leaf node.
type OpInsertText struct {
	NodeID   string
	Offset   int
	Text     string
	AuthorID string
	Stamp    uint64
	// Base is the version vector (see Op). Nil until MergeOpLog fills it
	// on the local send path; replayed ops keep the sender's.
	BaseVec map[string]uint64
	// Epoch is the document epoch (see Op). MergeOpLog stamps it on the
	// local send path; receivers refuse ops from foreign epochs.
	EpochVal uint64
}

func (o *OpInsertText) Type() string                { return "insert-text" }
func (o *OpInsertText) Author() string              { return o.AuthorID }
func (o *OpInsertText) LTS() uint64                 { return o.Stamp }
func (o *OpInsertText) Base() map[string]uint64     { return o.BaseVec }
func (o *OpInsertText) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpInsertText) Epoch() uint64               { return o.EpochVal }
func (o *OpInsertText) SetEpoch(e uint64)           { o.EpochVal = e }

func (o *OpInsertText) Apply(doc Node) error {
	leaf := FindNode(doc, o.NodeID)
	if leaf == nil {
		return fmt.Errorf("insert-text: node %q not found", o.NodeID)
	}
	runes := []rune(leaf.Text())
	if o.Offset < 0 || o.Offset > len(runes) {
		return fmt.Errorf("insert-text: offset %d out of range [0,%d]", o.Offset, len(runes))
	}
	insert := []rune(o.Text)
	out := make([]rune, 0, len(runes)+len(insert))
	out = append(out, runes[:o.Offset]...)
	out = append(out, insert...)
	out = append(out, runes[o.Offset:]...)
	leaf.SetText(string(out))
	return nil
}

func (o *OpInsertText) Inverse(doc Node) Op {
	return &OpDeleteRange{
		Range: Range{
			Anchor: Position{NodeID: o.NodeID, Offset: o.Offset},
			Focus:  Position{NodeID: o.NodeID, Offset: o.Offset + len([]rune(o.Text))},
		},
		AuthorID: o.AuthorID,
		Stamp:    nextLamportTS(),
	}
}

// OpDeleteRange deletes the runes inside Range. The range must be intra-leaf
// in the plain-text model (single TextRunNode); cross-leaf delete is the editor's concern,
// which it implements by issuing a sequence of OpDeleteRange + OpJoinNodes.
//
// **invariant:** deletedText is populated by Inverse (called before Apply)
// and is the exact rune sequence removed; it is empty on a freshly
// constructed Op and must not be read before Inverse has been called.
type OpDeleteRange struct {
	Range    Range
	AuthorID string
	Stamp    uint64

	// Captured for inverse during the Editor's mutation primitive (before
	// Apply). Filled in by the prep helper below.
	deletedText string
	// Base is the version vector (see Op). Nil until MergeOpLog fills it
	// on the local send path; replayed ops keep the sender's.
	BaseVec map[string]uint64
	// Epoch is the document epoch (see Op). MergeOpLog stamps it on the
	// local send path; receivers refuse ops from foreign epochs.
	EpochVal uint64
}

func (o *OpDeleteRange) Type() string                { return "delete-range" }
func (o *OpDeleteRange) Author() string              { return o.AuthorID }
func (o *OpDeleteRange) LTS() uint64                 { return o.Stamp }
func (o *OpDeleteRange) Base() map[string]uint64     { return o.BaseVec }
func (o *OpDeleteRange) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpDeleteRange) Epoch() uint64               { return o.EpochVal }
func (o *OpDeleteRange) SetEpoch(e uint64)           { o.EpochVal = e }

func (o *OpDeleteRange) Apply(doc Node) error {
	if o.Range.Anchor.NodeID != o.Range.Focus.NodeID {
		return fmt.Errorf("delete-range: cross-node range not supported by single op")
	}
	leaf := FindNode(doc, o.Range.Anchor.NodeID)
	if leaf == nil {
		return fmt.Errorf("delete-range: node %q not found", o.Range.Anchor.NodeID)
	}
	a, b := o.Range.Anchor.Offset, o.Range.Focus.Offset
	if a > b {
		a, b = b, a
	}
	runes := []rune(leaf.Text())
	if a < 0 || b > len(runes) {
		return fmt.Errorf("delete-range: range [%d,%d] out of [0,%d]", a, b, len(runes))
	}
	o.deletedText = string(runes[a:b])
	out := make([]rune, 0, len(runes)-(b-a))
	out = append(out, runes[:a]...)
	out = append(out, runes[b:]...)
	leaf.SetText(string(out))
	return nil
}

func (o *OpDeleteRange) Inverse(doc Node) Op {
	// Capture the text we're about to delete so the inverse can put it back.
	leaf := FindNode(doc, o.Range.Anchor.NodeID)
	captured := ""
	if leaf != nil {
		a, b := o.Range.Anchor.Offset, o.Range.Focus.Offset
		if a > b {
			a, b = b, a
		}
		runes := []rune(leaf.Text())
		if a >= 0 && b <= len(runes) && a <= b {
			captured = string(runes[a:b])
		}
	}
	a := o.Range.Anchor.Offset
	if b := o.Range.Focus.Offset; b < a {
		a = b
	}
	return &OpInsertText{
		NodeID:   o.Range.Anchor.NodeID,
		Offset:   a,
		Text:     captured,
		AuthorID: o.AuthorID,
		Stamp:    nextLamportTS(),
	}
}

// OpReplaceRange deletes the runes inside Range and inserts NewText at
// Range's start in one undoable step. Used for type-to-replace: a typed
// character with a live selection runs as a single OpReplaceRange
// rather than separate Delete + Insert ops, so Ctrl+Z reverts the
// whole "type over selection" gesture in one press.
//
// Range must be intra-leaf — the editor's multi-leaf delete primitive
// itself doesn't exist yet, so a cross-leaf type-to-replace falls back
// to the two-op path in OnTextInput.
type OpReplaceRange struct {
	Range    Range
	NewText  string
	AuthorID string
	Stamp    uint64
	// Base is the version vector (see Op). Nil until MergeOpLog fills it
	// on the local send path; replayed ops keep the sender's.
	BaseVec map[string]uint64
	// Epoch is the document epoch (see Op). MergeOpLog stamps it on the
	// local send path; receivers refuse ops from foreign epochs.
	EpochVal uint64
}

func (o *OpReplaceRange) Type() string                { return "replace-range" }
func (o *OpReplaceRange) Author() string              { return o.AuthorID }
func (o *OpReplaceRange) LTS() uint64                 { return o.Stamp }
func (o *OpReplaceRange) Base() map[string]uint64     { return o.BaseVec }
func (o *OpReplaceRange) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpReplaceRange) Epoch() uint64               { return o.EpochVal }
func (o *OpReplaceRange) SetEpoch(e uint64)           { o.EpochVal = e }

func (o *OpReplaceRange) Apply(doc Node) error {
	if o.Range.Anchor.NodeID != o.Range.Focus.NodeID {
		return fmt.Errorf("replace-range: cross-node range not supported by single op")
	}
	leaf := FindNode(doc, o.Range.Anchor.NodeID)
	if leaf == nil {
		return fmt.Errorf("replace-range: node %q not found", o.Range.Anchor.NodeID)
	}
	a, b := o.Range.Anchor.Offset, o.Range.Focus.Offset
	if a > b {
		a, b = b, a
	}
	runes := []rune(leaf.Text())
	if a < 0 || b > len(runes) {
		return fmt.Errorf("replace-range: range [%d,%d] out of [0,%d]", a, b, len(runes))
	}
	insert := []rune(o.NewText)
	out := make([]rune, 0, len(runes)-(b-a)+len(insert))
	out = append(out, runes[:a]...)
	out = append(out, insert...)
	out = append(out, runes[b:]...)
	leaf.SetText(string(out))
	return nil
}

func (o *OpReplaceRange) Inverse(doc Node) Op {
	// Capture the about-to-be-replaced runes so the inverse can put them
	// back. Mirrors OpDeleteRange's pre-apply capture.
	leaf := FindNode(doc, o.Range.Anchor.NodeID)
	captured := ""
	if leaf != nil {
		a, b := o.Range.Anchor.Offset, o.Range.Focus.Offset
		if a > b {
			a, b = b, a
		}
		runes := []rune(leaf.Text())
		if a >= 0 && b <= len(runes) && a <= b {
			captured = string(runes[a:b])
		}
	}
	a := o.Range.Anchor.Offset
	if b := o.Range.Focus.Offset; b < a {
		a = b
	}
	// Inverse replaces [a, a+len(NewText)] (where NewText now lives)
	// with the captured original text.
	return &OpReplaceRange{
		Range: Range{
			Anchor: Position{NodeID: o.Range.Anchor.NodeID, Offset: a},
			Focus:  Position{NodeID: o.Range.Anchor.NodeID, Offset: a + len([]rune(o.NewText))},
		},
		NewText:  captured,
		AuthorID: o.AuthorID,
		Stamp:    nextLamportTS(),
	}
}

// OpSplitNode splits a block node at an inline Position. Used for Enter:
// breaking a paragraph into two. The block whose child is the leaf at NodeID
// is split into two siblings, with everything from Offset onward moved into
// a new block placed immediately after.
type OpSplitNode struct {
	// LeafID is the inline leaf currently containing the caret.
	LeafID string
	Offset int
	// NewBlockID is the ID for the new block created by the split. Stable
	// so undo can address it (OpJoinNodes restores).
	NewBlockID string
	// NewLeafID is the ID for the new leaf at the start of NewBlock.
	NewLeafID string
	// ContinueCheckbox, when true, prepends a fresh unchecked checkbox
	// embed (ID NewEmbedID) as the new block's first child, so pressing
	// Enter on a checkbox line continues the checklist.
	ContinueCheckbox bool
	NewEmbedID       string
	AuthorID         string
	Stamp            uint64
	// Base is the version vector (see Op). Nil until MergeOpLog fills it
	// on the local send path; replayed ops keep the sender's.
	BaseVec map[string]uint64
	// Epoch is the document epoch (see Op). MergeOpLog stamps it on the
	// local send path; receivers refuse ops from foreign epochs.
	EpochVal uint64
}

func (o *OpSplitNode) Type() string                { return "split-node" }
func (o *OpSplitNode) Author() string              { return o.AuthorID }
func (o *OpSplitNode) LTS() uint64                 { return o.Stamp }
func (o *OpSplitNode) Base() map[string]uint64     { return o.BaseVec }
func (o *OpSplitNode) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpSplitNode) Epoch() uint64               { return o.EpochVal }
func (o *OpSplitNode) SetEpoch(e uint64)           { o.EpochVal = e }

func (o *OpSplitNode) Apply(doc Node) error {
	leaf := FindNode(doc, o.LeafID)
	if leaf == nil {
		return fmt.Errorf("split-node: leaf %q not found", o.LeafID)
	}
	// An atomic embed leaf has no text to split (SetText is a no-op on
	// embeds, so splitting here used to mint a text run holding the
	// U+FFFC slot). The editor redirects Enter beside the block before
	// this op is ever built; this is the backstop for replayed ops.
	if _, ok := leaf.(*EmbedNode); ok {
		return fmt.Errorf("split-node: leaf %q is an atomic embed", o.LeafID)
	}
	block := BlockOf(doc, o.LeafID)
	if block == nil || block == doc {
		return fmt.Errorf("split-node: leaf %q has no enclosing block", o.LeafID)
	}
	parent, blockIdx := FindParent(doc, block.NodeID())
	if parent == nil {
		return fmt.Errorf("split-node: block has no parent")
	}
	// Build the new block: for plain text we know the block holds a single
	// TextRunNode and we split its text. For richer flavors with multiple
	// runs we'd need to walk children; this path handles a single TextRunNode.
	leafIdx := -1
	for i, ch := range block.Children() {
		if ch.NodeID() == o.LeafID {
			leafIdx = i
			break
		}
	}
	if leafIdx < 0 {
		return fmt.Errorf("split-node: leaf not direct child of its block")
	}
	runes := []rune(leaf.Text())
	if o.Offset < 0 || o.Offset > len(runes) {
		return fmt.Errorf("split-node: offset out of range")
	}
	leftText := string(runes[:o.Offset])
	rightText := string(runes[o.Offset:])
	leaf.SetText(leftText)

	// Construct new leaf + new block. We hardcode ParagraphNode + TextRunNode
	// here since those are the plain-text block/leaf pair.
	newLeaf := &TextRunNode{BaseNode: BaseNode{id: o.NewLeafID, leaf: true}}
	newLeaf.SetText(rightText)
	if rightText != "" {
		// Both halves of a pending suggestion stay pending.
		for _, k := range suggestAttrs {
			if v := leaf.Attr(k); v != nil {
				newLeaf.SetAttr(k, v)
			}
		}
	}
	newBlock := &ParagraphNode{BaseNode: BaseNode{id: o.NewBlockID, block: true}}
	// Preserve list attributes from the original block when splitting so
	// pressing Enter in a list item continues the list. Heading level is
	// intentionally NOT propagated — every standard rich-text editor
	// (Notion, Google Docs, Typora) exits the heading on Enter: the
	// original block keeps its heading attr, the new block (where the
	// caret lands) is a plain paragraph. The user almost never wants
	// two consecutive heading lines from one Enter press.
	if para, ok := block.(*ParagraphNode); ok {
		if lt, _ := para.Attr("listType").(string); lt != "" {
			newBlock.SetAttr("listType", lt)
		}
	}
	newBlock.AppendChild(newLeaf)
	// What follows the leaf in its block follows the split point too. Left
	// behind, it would end up ahead of the text it came after, and the join
	// that undoes this would put the two back in the wrong order.
	kids := block.Children()
	for _, ch := range kids[leafIdx+1:] {
		newBlock.AppendChild(ch)
	}
	block.SetChildren(append([]Node(nil), kids[:leafIdx+1]...))
	// Continue a checklist: prepend a fresh unchecked checkbox embed so the
	// new block reads as a checkbox item, mirroring how list/heading attrs
	// are copied above.
	if o.ContinueCheckbox && o.NewEmbedID != "" {
		embed := NewEmbedNode(NewCheckboxEmbedRenderer())
		embed.BaseNode.id = o.NewEmbedID
		embed.SetAttr("kind", "checkbox")
		embed.SetAttr("checked", false)
		newBlock.InsertChildAt(0, embed)
	}
	parent.InsertChildAt(blockIdx+1, newBlock)
	return nil
}

func (o *OpSplitNode) Inverse(doc Node) Op {
	return &OpJoinNodes{
		LeftBlockID:  "", // filled at Apply time via lookup
		RightBlockID: o.NewBlockID,
		AuthorID:     o.AuthorID,
		Stamp:        nextLamportTS(),
	}
}

// OpJoinNodes merges RightBlockID into LeftBlockID (predecessor sibling).
// Used as Backspace-at-start and as the inverse of OpSplitNode. When
// LeftBlockID is empty, the previous sibling is used automatically.
//
// **invariant:** rightSplitLeafID, rightSplitOffset, and rightOriginalID
// are populated by Inverse (called before Apply) and must not be read
// before that call; they capture the state needed to reverse the join.
type OpJoinNodes struct {
	LeftBlockID  string
	RightBlockID string
	AuthorID     string
	Stamp        uint64

	// Captured at Inverse time: the leaf-IDs and split offset needed to
	// reverse the join via OpSplitNode.
	rightSplitLeafID string
	rightSplitOffset int
	rightOriginalID  string
	// Base is the version vector (see Op). Nil until MergeOpLog fills it
	// on the local send path; replayed ops keep the sender's.
	BaseVec map[string]uint64
	// Epoch is the document epoch (see Op). MergeOpLog stamps it on the
	// local send path; receivers refuse ops from foreign epochs.
	EpochVal uint64
}

// blockIsAtomic reports whether block holds no editable text: it has at
// least one leaf and every leaf is an EmbedNode (a lone table, image, or
// raw/opaque payload). Splits and merges must go around such blocks,
// never through them — there is no text position inside to split at, and
// folding one's content into a neighbor would inject the embed's U+FFFC
// slot into a text run (or drop the embed). The user removes an atomic
// block by selecting across it (OpRemoveNode), which needs no text.
func blockIsAtomic(block Node) bool {
	if block == nil {
		return false
	}
	leaves := LeavesInOrder(block)
	if len(leaves) == 0 {
		return false
	}
	for _, l := range leaves {
		if _, ok := l.(*EmbedNode); !ok {
			return false
		}
	}
	return true
}

// leadingCheckboxEmbed returns the block's first child when it is a
// checkbox embed, else nil. Used so join/split treat a checkbox line's
// indicator as structural rather than as inline text.
func leadingCheckboxEmbed(block Node) *EmbedNode {
	kids := block.Children()
	if len(kids) == 0 {
		return nil
	}
	eb, ok := kids[0].(*EmbedNode)
	if !ok || eb.Kind() != "checkbox" {
		return nil
	}
	return eb
}

func (o *OpJoinNodes) Type() string                { return "join-nodes" }
func (o *OpJoinNodes) Author() string              { return o.AuthorID }
func (o *OpJoinNodes) LTS() uint64                 { return o.Stamp }
func (o *OpJoinNodes) Base() map[string]uint64     { return o.BaseVec }
func (o *OpJoinNodes) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpJoinNodes) Epoch() uint64               { return o.EpochVal }
func (o *OpJoinNodes) SetEpoch(e uint64)           { o.EpochVal = e }

func (o *OpJoinNodes) Apply(doc Node) error {
	right := FindNode(doc, o.RightBlockID)
	if right == nil {
		return fmt.Errorf("join-nodes: right block %q not found", o.RightBlockID)
	}
	parent, rightIdx := FindParent(doc, right.NodeID())
	if parent == nil || rightIdx <= 0 {
		return fmt.Errorf("join-nodes: right block has no left sibling")
	}
	left := parent.Children()[rightIdx-1]
	if o.LeftBlockID == "" {
		o.LeftBlockID = left.NodeID()
	} else if o.LeftBlockID != left.NodeID() {
		return fmt.Errorf("join-nodes: left sibling %q != expected %q", left.NodeID(), o.LeftBlockID)
	}
	// Append every child of `right` onto `left`. For plain text both blocks
	// have a single TextRunNode, so we concatenate their text into the left
	// run and drop the right block.
	if len(left.Children()) > 0 && len(right.Children()) > 0 {
		leftLeaves := LeavesInOrder(left)
		rightKids := right.Children()
		// A leading checkbox embed is dropped on join: the checkbox line
		// merges into the previous line, losing its indicator.
		startIdx := 0
		if leadingCheckboxEmbed(right) != nil {
			startIdx = 1
		}
		if len(leftLeaves) > 0 && startIdx < len(rightKids) {
			leftLeaf := leftLeaves[len(leftLeaves)-1]
			rightLeaf := rightKids[startIdx]
			if _, ok := leftLeaf.(*EmbedNode); ok {
				// The merge target is atomic: text cannot be appended to
				// it (SetText is a no-op), so every right child moves
				// across whole instead.
				for i := startIdx; i < len(rightKids); i++ {
					left.AppendChild(rightKids[i])
				}
			} else if _, ok := rightLeaf.(*EmbedNode); ok {
				// The incoming child is atomic: folding it in as text
				// would inject its U+FFFC slot into the run, so every
				// right child from here moves across whole instead.
				for i := startIdx; i < len(rightKids); i++ {
					left.AppendChild(rightKids[i])
				}
			} else {
				// Capture splitting metadata for the inverse.
				o.rightSplitLeafID = leftLeaf.NodeID()
				o.rightSplitOffset = len([]rune(leftLeaf.Text()))
				o.rightOriginalID = right.NodeID()
				leftLeaf.SetText(leftLeaf.Text() + rightLeaf.Text())
				// Append remaining right children (none for plain text) to left.
				for i := startIdx + 1; i < len(rightKids); i++ {
					left.AppendChild(rightKids[i])
				}
			}
		}
	} else if len(right.Children()) > 0 {
		for _, ch := range right.Children() {
			left.AppendChild(ch)
		}
	}
	parent.RemoveChildAt(rightIdx)
	return nil
}

func (o *OpJoinNodes) Inverse(doc Node) Op {
	right := FindNode(doc, o.RightBlockID)
	if right == nil {
		return &OpInsertText{} // best effort; should not happen pre-apply
	}
	parent, rightIdx := FindParent(doc, right.NodeID())
	if parent == nil || rightIdx <= 0 {
		return &OpInsertText{}
	}
	left := parent.Children()[rightIdx-1]
	leftLeaves := LeavesInOrder(left)
	if len(leftLeaves) == 0 {
		return &OpInsertText{}
	}
	leftLeaf := leftLeaves[len(leftLeaves)-1]
	rightLeaves := LeavesInOrder(right)
	if len(rightLeaves) == 0 {
		return &OpInsertText{}
	}
	split := &OpSplitNode{
		LeafID:     leftLeaf.NodeID(),
		Offset:     len([]rune(leftLeaf.Text())),
		NewBlockID: right.NodeID(),
		NewLeafID:  rightLeaves[0].NodeID(),
		AuthorID:   o.AuthorID,
		Stamp:      nextLamportTS(),
	}
	// Reverse a checklist-continuation join: re-create the dropped
	// checkbox embed and aim NewLeafID at the first text leaf past it.
	if eb := leadingCheckboxEmbed(right); eb != nil {
		split.ContinueCheckbox = true
		split.NewEmbedID = eb.NodeID()
		if len(rightLeaves) > 1 {
			split.NewLeafID = rightLeaves[1].NodeID()
		}
	}
	return split
}

// OpInsertNode inserts a node as a child of ParentID at index Index.
type OpInsertNode struct {
	ParentID string
	Index    int
	Inserted Node
	AuthorID string
	Stamp    uint64
	// Base is the version vector (see Op). Nil until MergeOpLog fills it
	// on the local send path; replayed ops keep the sender's.
	BaseVec map[string]uint64
	// Epoch is the document epoch (see Op). MergeOpLog stamps it on the
	// local send path; receivers refuse ops from foreign epochs.
	EpochVal uint64
}

func (o *OpInsertNode) Type() string                { return "insert-node" }
func (o *OpInsertNode) Author() string              { return o.AuthorID }
func (o *OpInsertNode) LTS() uint64                 { return o.Stamp }
func (o *OpInsertNode) Base() map[string]uint64     { return o.BaseVec }
func (o *OpInsertNode) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpInsertNode) Epoch() uint64               { return o.EpochVal }
func (o *OpInsertNode) SetEpoch(e uint64)           { o.EpochVal = e }

func (o *OpInsertNode) Apply(doc Node) error {
	parent := FindNode(doc, o.ParentID)
	if parent == nil {
		return fmt.Errorf("insert-node: parent %q not found", o.ParentID)
	}
	parent.InsertChildAt(o.Index, o.Inserted)
	return nil
}

func (o *OpInsertNode) Inverse(doc Node) Op {
	return &OpRemoveNode{
		NodeID:   o.Inserted.NodeID(),
		AuthorID: o.AuthorID,
		Stamp:    nextLamportTS(),
	}
}

// OpRemoveNode removes the node with the given NodeID from its parent.
//
// **invariant:** removed, parentID, and removedIdx are populated by
// Inverse (called before Apply) and capture enough state to reconstruct
// an OpInsertNode that reverses the removal.
type OpRemoveNode struct {
	NodeID   string
	AuthorID string
	Stamp    uint64

	// Captured at Inverse: the removed node and its location.
	removed    Node
	parentID   string
	removedIdx int
	// Base is the version vector (see Op). Nil until MergeOpLog fills it
	// on the local send path; replayed ops keep the sender's.
	BaseVec map[string]uint64
	// Epoch is the document epoch (see Op). MergeOpLog stamps it on the
	// local send path; receivers refuse ops from foreign epochs.
	EpochVal uint64
}

func (o *OpRemoveNode) Type() string                { return "remove-node" }
func (o *OpRemoveNode) Author() string              { return o.AuthorID }
func (o *OpRemoveNode) LTS() uint64                 { return o.Stamp }
func (o *OpRemoveNode) Base() map[string]uint64     { return o.BaseVec }
func (o *OpRemoveNode) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpRemoveNode) Epoch() uint64               { return o.EpochVal }
func (o *OpRemoveNode) SetEpoch(e uint64)           { o.EpochVal = e }

func (o *OpRemoveNode) Apply(doc Node) error {
	parent, idx := FindParent(doc, o.NodeID)
	if parent == nil {
		return fmt.Errorf("remove-node: %q not found", o.NodeID)
	}
	parent.RemoveChildAt(idx)
	return nil
}

func (o *OpRemoveNode) Inverse(doc Node) Op {
	parent, idx := FindParent(doc, o.NodeID)
	if parent == nil {
		return &OpInsertText{}
	}
	return &OpInsertNode{
		ParentID: parent.NodeID(),
		Index:    idx,
		Inserted: parent.Children()[idx].Clone(),
		AuthorID: o.AuthorID,
		Stamp:    nextLamportTS(),
	}
}

// OpSetAttr changes an attribute on a node.
type OpSetAttr struct {
	NodeID    string
	Key       string
	Value     any
	PrevValue any
	HadPrev   bool
	AuthorID  string
	Stamp     uint64
	// Base is the version vector (see Op). Nil until MergeOpLog fills it
	// on the local send path; replayed ops keep the sender's.
	BaseVec map[string]uint64
	// Epoch is the document epoch (see Op). MergeOpLog stamps it on the
	// local send path; receivers refuse ops from foreign epochs.
	EpochVal uint64
}

func (o *OpSetAttr) Type() string                { return "set-attr" }
func (o *OpSetAttr) Author() string              { return o.AuthorID }
func (o *OpSetAttr) LTS() uint64                 { return o.Stamp }
func (o *OpSetAttr) Base() map[string]uint64     { return o.BaseVec }
func (o *OpSetAttr) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpSetAttr) Epoch() uint64               { return o.EpochVal }
func (o *OpSetAttr) SetEpoch(e uint64)           { o.EpochVal = e }

func (o *OpSetAttr) Apply(doc Node) error {
	n := FindNode(doc, o.NodeID)
	if n == nil {
		return fmt.Errorf("set-attr: node %q not found", o.NodeID)
	}
	n.SetAttr(o.Key, o.Value)
	return nil
}

func (o *OpSetAttr) Inverse(doc Node) Op {
	n := FindNode(doc, o.NodeID)
	prev := any(nil)
	had := false
	if n != nil {
		if v, ok := n.Attrs()[o.Key]; ok {
			prev = v
			had = true
		}
	}
	return &OpSetAttr{
		NodeID:    o.NodeID,
		Key:       o.Key,
		Value:     prev,
		PrevValue: o.Value,
		HadPrev:   had,
		AuthorID:  o.AuthorID,
		Stamp:     nextLamportTS(),
	}
}
