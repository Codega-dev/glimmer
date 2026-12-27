package editors

import (
	"errors"
	"fmt"
)

// What an op must be to be folded. The mutation primitives write no others, so
// these checks are for what comes from outside, and for the host that calls
// OpLog.Apply itself.

// checkPlace refuses a local op that names a place its leaf does not have, or a
// node to change that the document does not: the mutation primitives go by that,
// with a log of any kind, to skip what an earlier step of theirs took along.
func checkPlace(doc Node, op Op) error {
	var id string
	var from, to int
	switch o := op.(type) {
	case *OpInsertText:
		id, from, to = o.NodeID, o.Offset, o.Offset
	case *OpDeleteRange:
		id, from, to = o.Range.Anchor.NodeID, o.Range.Anchor.Offset, o.Range.Focus.Offset
	case *OpReplaceRange:
		id, from, to = o.Range.Anchor.NodeID, o.Range.Anchor.Offset, o.Range.Focus.Offset
	case *OpSplitNode:
		id, from, to = o.LeafID, o.Offset, o.Offset
	case *OpSplitRun:
		id, from, to = o.LeafID, o.Offset, o.Offset
	case *OpRemoveNode:
		return checkStands(doc, op, o.NodeID)
	case *OpSetAttr:
		return checkStands(doc, op, o.NodeID)
	case *OpInsertNode:
		return checkStands(doc, op, o.ParentID)
	default:
		return nil
	}
	leaf := FindNode(doc, id)
	if leaf == nil {
		return nil // the fold knows whether it was ever there
	}
	if n := leaf.RuneCount(); min(from, to) < 0 || max(from, to) > n {
		return fmt.Errorf("%s: [%d,%d] out of [0,%d]", op.Type(), from, to, n)
	}
	return nil
}

func checkStands(doc Node, op Op, id string) error {
	if FindNode(doc, id) == nil {
		return fmt.Errorf("%s: %q not found", op.Type(), id)
	}
	return nil
}

// saneStamp refuses a time that no peer can have come to: before something it had
// seen, or more than 2^40 ops after all of it. An op of the second kind would put
// everything written later behind the end of the range. All replicas judge alike, by
// the op alone.
func saneStamp(op Op) bool {
	var seen uint64
	for who, at := range op.Base() {
		if !(opStamp{at, who}).before(stampOf(op)) {
			return false
		}
		seen = max(seen, at)
	}
	const step, end = 1 << 40, 1 << 62
	return op.LTS() < end && op.LTS()-seen <= step
}

// deepestInsert bounds how deep a tree one op can bring: every walk over the document
// is recursive.
const deepestInsert = 200

// wellFormed refuses an op that would leave a tree no editor makes, whatever
// document it meets: a node without an id, two with one id, the document inside
// itself. doc is the id of the document. What hangs on the state, the fold checks.
func wellFormed(op Op, doc string) error {
	bad := func(why string) error { return fmt.Errorf("%s: %s", op.Type(), why) }
	apart := func(ids ...string) error {
		for i, id := range ids {
			if id == "" {
				return bad("a node without an id")
			}
			if id == doc {
				return bad("the document itself")
			}
			for _, o := range ids[:i] {
				if o == id {
					return bad(fmt.Sprintf("%q twice", id))
				}
			}
		}
		return nil
	}
	switch o := op.(type) {
	case *OpSplitNode:
		if o.ContinueCheckbox && o.NewEmbedID != "" {
			return apart(o.LeafID, o.NewBlockID, o.NewLeafID, o.NewEmbedID)
		}
		return apart(o.LeafID, o.NewBlockID, o.NewLeafID)
	case *OpSplitRun:
		return apart(o.LeafID, o.NewLeafID)
	case *OpJoinNodes:
		return apart(o.LeftBlockID, o.RightBlockID)
	case *OpJoinRuns:
		return apart(o.LeftID, o.RightID)
	case *OpRemoveNode:
		return apart(o.NodeID)
	case *OpInsertNode:
		if o.Inserted == nil || o.ParentID == "" {
			return bad("no node, or no place for it")
		}
		seen := map[string]bool{doc: true, "": true, o.ParentID: true}
		var walk func(n Node, depth int) error
		walk = func(n Node, depth int) error {
			if id := n.NodeID(); seen[id] {
				return bad(fmt.Sprintf("%q cannot stand here", id))
			}
			seen[n.NodeID()] = true
			if depth > deepestInsert {
				return bad("too deep")
			}
			for _, k := range n.Children() {
				if !fits(n, k) {
					return bad(fmt.Sprintf("a %s in a %s", k.Type(), n.Type()))
				}
				if err := walk(k, depth+1); err != nil {
					return err
				}
			}
			return nil
		}
		return walk(o.Inserted, 0)
	}
	return nil
}

// fits reports whether kid can be a child of parent: blocks stand in the document,
// list items and containers, items in lists, and leaves in the rest.
func fits(parent, kid Node) bool {
	_, item := kid.(*ListItemNode)
	_, doc := kid.(*DocNode)
	switch parent.(type) {
	case *DocNode, *ListItemNode, *ContainerNode:
		return !doc && !item && kid.IsBlock()
	case *ListNode:
		return item
	}
	return !parent.IsLeaf() && kid.IsLeaf()
}

var errMisplaced = errors.New("a node of that kind cannot stand there")

// nodeKind is what a node can hold and stand in, as fits has it.
type nodeKind byte

const (
	kindUnknown nodeKind = iota
	kindDoc
	kindList
	kindItem
	kindContainer
	kindLeafBlock // a block that is a leaf, like a rule
	kindHolder    // a block of leaves
	kindRun
	kindLeaf
)

func kindOf(n Node) nodeKind {
	switch n.(type) {
	case *DocNode:
		return kindDoc
	case *ListNode:
		return kindList
	case *ListItemNode:
		return kindItem
	case *ContainerNode:
		return kindContainer
	case *TextRunNode:
		return kindRun
	}
	switch {
	case n.IsBlock() && n.IsLeaf():
		return kindLeafBlock
	case n.IsBlock():
		return kindHolder
	}
	return kindLeaf
}

func (m *mergeState) kind(id string) nodeKind {
	if k := m.opened[id]; k != kindUnknown {
		return k
	}
	return m.kinds[id]
}

// learn notes of what kind the nodes are that op brings, and refuses an op that takes
// a node for what it is not. A node is of one kind for good, also when it is gone, so
// an op that says otherwise is made up; everything after this goes by the ids.
func (m *mergeState) learn(op Op) error {
	want := map[string]nodeKind{}
	switch o := op.(type) {
	case *OpSplitNode:
		want[o.LeafID], want[o.NewBlockID], want[o.NewLeafID] = kindRun, kindHolder, kindRun
		if o.ContinueCheckbox && o.NewEmbedID != "" {
			want[o.NewEmbedID] = kindLeaf
		}
	case *OpSplitRun:
		want[o.LeafID], want[o.NewLeafID] = kindRun, kindRun
	case *OpJoinRuns:
		want[o.LeftID], want[o.RightID] = kindRun, kindRun
	case *OpJoinNodes:
		want[o.LeftBlockID], want[o.RightBlockID] = kindHolder, kindHolder
	case *OpInsertNode:
		walkNodes(o.Inserted, func(n Node) bool { want[n.NodeID()] = kindOf(n); return true })
		top, ok := kindOf(o.Inserted), true
		switch m.kind(o.ParentID) {
		case kindUnknown:
		case kindDoc, kindItem, kindContainer:
			ok = o.Inserted.IsBlock() && top != kindItem && top != kindDoc
		case kindList:
			ok = top == kindItem
		case kindHolder:
			ok = o.Inserted.IsLeaf()
		default:
			ok = false
		}
		if !ok {
			return errMisplaced
		}
	default:
		return nil
	}
	for id, k := range want {
		if is := m.kind(id); is != kindUnknown && is != k {
			return errMisplaced
		}
	}
	for id, k := range want {
		if m.opened[id] == kindUnknown {
			m.kinds[id] = k
		}
	}
	return nil
}

// standsIn reports whether node id is one of those in n, or stands in one of them.
func (m *mergeState) standsIn(id string, n Node) bool {
	in := map[string]bool{}
	walkNodes(n, func(x Node) bool { in[x.NodeID()] = true; return true })
	root := m.rootOf(id)
	for id != "" && !in[id] {
		p, _ := FindParent(root, id)
		if p == nil {
			return false
		}
		id = p.NodeID()
	}
	return id != ""
}
