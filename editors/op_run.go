package editors

import (
	"fmt"
	"maps"
	"slices"
)

// OpSplitRun cuts a text run in two where it stands, inside its paragraph: what is
// behind Offset goes to the new run NewLeafID, right behind it and with the same
// attributes. A mark on part of a run is two of these and an OpSetAttr on what is
// between them.
//
// The characters stay the same characters. Taking the run out and putting three new
// ones in, which reads the same, would lose what somebody types in that run at the
// same moment, and give the text twice when two people do it.
type OpSplitRun struct {
	LeafID    string
	Offset    int
	NewLeafID string
	AuthorID  string
	Stamp     uint64
	// Base is the version vector (see Op).
	BaseVec map[string]uint64
	// Origin names the document the op is for (see Op).
	OriginVal uint64
}

func (o *OpSplitRun) Type() string                { return "split-run" }
func (o *OpSplitRun) Author() string              { return o.AuthorID }
func (o *OpSplitRun) LTS() uint64                 { return o.Stamp }
func (o *OpSplitRun) Base() map[string]uint64     { return o.BaseVec }
func (o *OpSplitRun) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpSplitRun) Origin() uint64              { return o.OriginVal }
func (o *OpSplitRun) SetOrigin(id uint64)         { o.OriginVal = id }

func (o *OpSplitRun) Apply(doc Node) error {
	leaf := FindNode(doc, o.LeafID)
	if leaf == nil {
		return fmt.Errorf("split-run: node %q not found", o.LeafID)
	}
	parent, at := FindParent(doc, o.LeafID)
	if parent == nil || !isTextRun(leaf) {
		return fmt.Errorf("split-run: %q is no text run in a paragraph", o.LeafID)
	}
	text := []rune(leaf.Text())
	if o.Offset < 0 || o.Offset > len(text) {
		return fmt.Errorf("split-run: offset %d out of [0,%d]", o.Offset, len(text))
	}
	tail := leaf.Clone()
	baseOf(tail).id = o.NewLeafID
	tail.SetText(string(text[o.Offset:]))
	leaf.SetText(string(text[:o.Offset]))
	parent.InsertChildAt(at+1, tail)
	return nil
}

func (o *OpSplitRun) Inverse(Node) Op {
	return &OpJoinRuns{LeftID: o.LeafID, RightID: o.NewLeafID, AuthorID: o.AuthorID, Stamp: nextLamportTS()}
}

// OpJoinRuns puts the text of the run RightID at the end of the run LeftID, right
// ahead of it, and takes the empty run out. It undoes an OpSplitRun, and is for runs
// with the same attributes: what RightID looked like is gone.
type OpJoinRuns struct {
	LeftID   string
	RightID  string
	AuthorID string
	Stamp    uint64
	// Base is the version vector (see Op).
	BaseVec map[string]uint64
	// Origin names the document the op is for (see Op).
	OriginVal uint64
}

func (o *OpJoinRuns) Type() string                { return "join-runs" }
func (o *OpJoinRuns) Author() string              { return o.AuthorID }
func (o *OpJoinRuns) LTS() uint64                 { return o.Stamp }
func (o *OpJoinRuns) Base() map[string]uint64     { return o.BaseVec }
func (o *OpJoinRuns) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpJoinRuns) Origin() uint64              { return o.OriginVal }
func (o *OpJoinRuns) SetOrigin(id uint64)         { o.OriginVal = id }

func (o *OpJoinRuns) Apply(doc Node) error {
	parent, at := FindParent(doc, o.RightID)
	if parent == nil || at == 0 {
		return fmt.Errorf("join-runs: %q has nothing ahead of it", o.RightID)
	}
	left, right := parent.Children()[at-1], parent.Children()[at]
	if left.NodeID() != o.LeftID || !isTextRun(left) || !isTextRun(right) {
		return fmt.Errorf("join-runs: %q and %q are not two runs side by side", o.LeftID, o.RightID)
	}
	left.SetText(left.Text() + right.Text())
	parent.RemoveChildAt(at)
	return nil
}

func (o *OpJoinRuns) Inverse(doc Node) Op {
	at := 0
	if left := FindNode(doc, o.LeftID); left != nil {
		at = left.RuneCount()
	}
	return &OpSplitRun{LeafID: o.LeftID, Offset: at, NewLeafID: o.RightID, AuthorID: o.AuthorID, Stamp: nextLamportTS()}
}

// cutRun makes the characters [a,b) of leaf, a text run, a run of their own, and
// returns it: leaf itself when they are all of it. Nil means that there are none.
func (e *Editor) cutRun(leaf Node, a, b int) Node {
	n := leaf.RuneCount()
	a, b = max(a, 0), min(b, n)
	if b <= a {
		return nil
	}
	if b < n && !e.splitRun(leaf, b, nextNodeID()) {
		return nil
	}
	if a > 0 {
		id := nextNodeID()
		if !e.splitRun(leaf, a, id) {
			return nil
		}
		return FindNode(e.Doc, id)
	}
	return leaf
}

func (e *Editor) splitRun(leaf Node, at int, newID string) bool {
	return e.applyOp(&OpSplitRun{LeafID: leaf.NodeID(), Offset: at, NewLeafID: newID, AuthorID: e.Author, Stamp: nextLamportTS()}) == nil
}

// setLook sets attributes of the node id, those with a nil value to nothing.
func (e *Editor) setLook(id string, attrs map[string]any) {
	for _, k := range slices.Sorted(maps.Keys(attrs)) {
		n := FindNode(e.Doc, id)
		if n == nil || attrs[k] == nil && n.Attr(k) == nil {
			continue
		}
		_ = e.applyOp(&OpSetAttr{NodeID: id, Key: k, Value: attrs[k], AuthorID: e.Author, Stamp: nextLamportTS()})
	}
}
