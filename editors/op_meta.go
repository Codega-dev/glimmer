package editors

import (
	"errors"
	"fmt"
)

// ErrUnknownOpType is wrapped by UnmarshalOp when the envelope names an op
// type this build does not know. A peer on an older glimmer returns it for
// "set-meta" and "set-meta-block"; a host can tell it apart from a corrupt
// payload (errors.Is) and decide to resync rather than drop the op quietly.
var ErrUnknownOpType = errors.New("opcodec: unknown op type")

// metaDocNode finds the DocNode a metadata op addresses. An empty id means
// the root, so an op minted against a document whose root was renumbered
// still lands.
func metaDocNode(doc Node, id string) (*DocNode, error) {
	if id != "" {
		if d, ok := FindNode(doc, id).(*DocNode); ok {
			return d, nil
		}
	}
	if d, ok := doc.(*DocNode); ok && (id == "" || id == d.NodeID()) {
		return d, nil
	}
	return nil, fmt.Errorf("set-meta: document root %q not found", id)
}

// putSeg installs seg for its key: in place when the key exists, else at
// index (clamped), with a negative index meaning "after the last non-blank
// segment", where Set puts a new key.
func (m *Meta) putSeg(seg metaSeg, index int) {
	if i := m.find(seg.key); i >= 0 {
		m.segs[i] = seg
		return
	}
	at := len(m.segs)
	if index < 0 {
		for at > 0 && m.segs[at-1].key == "" && isBlankRun(m.segs[at-1].raw) {
			at--
		}
	} else {
		at = min(index, len(m.segs))
	}
	m.segs = append(m.segs, metaSeg{})
	copy(m.segs[at+1:], m.segs[at:])
	m.segs[at] = seg
}

// OpSetMeta sets or removes one top-level key of the document's front matter.
//
// Raw is the exact segment text to install ("title: \"x\"\n"), rendered once
// by the sender, so every replica installs identical bytes whatever its own
// writer would have produced. Index is where a key that is not present goes
// (negative: after the last non-blank segment, like Meta.Set); an existing
// key is always replaced in place. Remove deletes the key, a no-op when
// absent. DropEmpty (set only on the inverse of an edit that created the
// block) deletes the whole block when the removal leaves it with no text.
//
// Applying to a document with no front matter creates an empty YAML block
// first; applying to a block that is not valid YAML fails, since a key edit
// never rewrites raw text.
//
// **invariant:** the op touches only the one key's segment; every other byte of the block is unchanged.
// **invariant:** (LTS, Author) decides concurrent edits of the same key; see MergeOpLog.
type OpSetMeta struct {
	NodeID    string
	Key       string
	Raw       string
	Remove    bool
	Index     int
	DropEmpty bool
	AuthorID  string
	Stamp     uint64
	// BaseVec is the version vector (see Op).
	BaseVec map[string]uint64
	// EpochVal is the document epoch (see Op).
	EpochVal uint64

	// appended marks a copy transform placed at an explicit Index although the
	// sender asked for "append"; it is never encoded.
	appended bool

	// run marks an inverse that restores a plain value (not a removal), so
	// EditorHistory may fold a typing run of one key into one undo step.
	run bool
}

func (o *OpSetMeta) Type() string                { return "set-meta" }
func (o *OpSetMeta) Author() string              { return o.AuthorID }
func (o *OpSetMeta) LTS() uint64                 { return o.Stamp }
func (o *OpSetMeta) Base() map[string]uint64     { return o.BaseVec }
func (o *OpSetMeta) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpSetMeta) Epoch() uint64               { return o.EpochVal }
func (o *OpSetMeta) SetEpoch(e uint64)           { o.EpochVal = e }

func (o *OpSetMeta) Apply(doc Node) error {
	d, err := metaDocNode(doc, o.NodeID)
	if err != nil {
		return err
	}
	if o.Key == "" {
		return errors.New("set-meta: empty key")
	}
	m := d.Meta()
	if o.Remove {
		if m == nil {
			return nil
		}
		if !m.Valid() {
			return errors.New("set-meta: metadata block is not editable YAML")
		}
		m.Remove(o.Key)
		if o.DropEmpty && m.Text() == "" {
			d.SetMeta(nil)
		}
		return nil
	}
	segs, msg := parseYAMLInner(o.Raw)
	if msg != "" {
		return errors.New("set-meta: " + msg)
	}
	if len(segs) != 1 || segs[0].key != o.Key {
		return fmt.Errorf("set-meta: raw text is not exactly the key %q", o.Key)
	}
	if m == nil {
		m = NewMeta()
	} else if !m.Valid() {
		return errors.New("set-meta: metadata block is not editable YAML")
	}
	m.putSeg(segs[0], o.Index)
	d.SetMeta(m)
	return nil
}

func (o *OpSetMeta) Inverse(doc Node) Op {
	d, err := metaDocNode(doc, o.NodeID)
	inv := &OpSetMeta{NodeID: o.NodeID, Key: o.Key, AuthorID: o.AuthorID, Stamp: nextLamportTS(), run: !o.Remove}
	if err != nil {
		inv.Remove = true
		return inv
	}
	m := d.Meta()
	switch {
	case m == nil:
		// The edit creates the block, so undoing it takes the block away.
		inv.Remove, inv.DropEmpty = true, true
	case !m.Valid():
		// Apply will fail; restore the same bytes.
		return newSetMetaBlock(o, m.Block())
	default:
		if i := m.find(o.Key); i >= 0 {
			inv.Raw, inv.Index = m.segs[i].raw, i
		} else {
			inv.Remove = true
		}
	}
	return inv
}

// OpSetMetaBlock replaces the document's whole front-matter block, or
// removes it. Block is the text exactly as it sits in the file (BOM,
// delimiters, inner text, gap) and nil means no block. It is the op behind a
// YAML view edit, "add page settings" and "remove page settings".
//
// **invariant:** Block parses, through ParseFrontMatter, to a block and an empty body.
type OpSetMetaBlock struct {
	NodeID   string
	Block    *string
	AuthorID string
	Stamp    uint64
	// BaseVec is the version vector (see Op).
	BaseVec map[string]uint64
	// EpochVal is the document epoch (see Op).
	EpochVal uint64

	// typing marks an edit typed into a YAML view and run marks the inverse
	// of one, so EditorHistory may fold a typing run into one undo step.
	// Neither is encoded: a replica does not need them.
	typing, run bool
}

func (o *OpSetMetaBlock) Type() string                { return "set-meta-block" }
func (o *OpSetMetaBlock) Author() string              { return o.AuthorID }
func (o *OpSetMetaBlock) LTS() uint64                 { return o.Stamp }
func (o *OpSetMetaBlock) Base() map[string]uint64     { return o.BaseVec }
func (o *OpSetMetaBlock) SetBase(b map[string]uint64) { o.BaseVec = b }
func (o *OpSetMetaBlock) Epoch() uint64               { return o.EpochVal }
func (o *OpSetMetaBlock) SetEpoch(e uint64)           { o.EpochVal = e }

func (o *OpSetMetaBlock) Apply(doc Node) error {
	d, err := metaDocNode(doc, o.NodeID)
	if err != nil {
		return err
	}
	if o.Block == nil {
		d.SetMeta(nil)
		return nil
	}
	m, body := ParseFrontMatter(*o.Block)
	if m == nil || body != "" {
		return errors.New("set-meta-block: text is not exactly one front-matter block")
	}
	d.SetMeta(m)
	return nil
}

func (o *OpSetMetaBlock) Inverse(doc Node) Op {
	var inv *OpSetMetaBlock
	if d, err := metaDocNode(doc, o.NodeID); err == nil {
		if m := d.Meta(); m != nil {
			inv = newSetMetaBlock(o, m.Block())
		}
	}
	if inv == nil {
		inv = newSetMetaBlock(o, "")
	}
	inv.run = o.typing
	return inv
}

// newSetMetaBlock builds the inverse of src that installs block, where ""
// means no block (a block is never empty text: it has delimiters).
func newSetMetaBlock(src Op, block string) *OpSetMetaBlock {
	inv := &OpSetMetaBlock{AuthorID: src.Author(), Stamp: nextLamportTS()}
	switch s := src.(type) {
	case *OpSetMeta:
		inv.NodeID = s.NodeID
	case *OpSetMetaBlock:
		inv.NodeID = s.NodeID
	}
	if block != "" {
		inv.Block = &block
	}
	return inv
}

// isMetaOp reports whether op can change the front matter.
func isMetaOp(op Op) bool {
	switch op.(type) {
	case *OpSetMeta, *OpSetMetaBlock:
		return true
	}
	return false
}

// coalesceMetaRun folds two consecutive undo entries of one key into the
// older, whose restore state is the one before the whole typing run.
func coalesceMetaRun(prev, next Op) Op {
	if a, ok := prev.(*OpSetMetaBlock); ok {
		b, ok := next.(*OpSetMetaBlock)
		if !ok || !a.run || !b.run || a.NodeID != b.NodeID {
			return nil
		}
		merged := *a
		merged.Stamp = b.Stamp
		return &merged
	}
	a, ok := prev.(*OpSetMeta)
	if !ok || !a.run {
		return nil
	}
	b, ok := next.(*OpSetMeta)
	if !ok || !b.run || a.Key != b.Key || a.NodeID != b.NodeID {
		return nil
	}
	merged := *a
	merged.Stamp = b.Stamp
	return &merged
}

// metaReplay re-applies the key edits a block op must not have erased: ops
// ordered after it that its sender had not seen. It is what makes a late
// arriving block op converge with Converge's total-order replay.
func (l *MergeOpLog) metaReplay(b *OpSetMetaBlock) {
	l.metaTail = map[string]mergeTomb{}
	for _, p := range l.sortedHistory() {
		k, ok := p.(*OpSetMeta)
		if !ok || seen(b, p) || opOrder(p.LTS(), p.Author(), b.LTS(), b.Author()) <= 0 {
			continue
		}
		cp := *k
		if cp.appended || cp.Index < 0 {
			cp.Index = -1 // the block reset the layout; re-place in stamp order
		}
		_ = l.metaApply(&cp)
	}
}

// metaLoses reports whether self, a metadata op, is overridden by an op in
// hist that outranks it by (LTS, Author) and that its sender had not seen:
// a block op beats everything, and a key op beats the same key only.
func metaLoses(self Op, hist []Op) bool {
	key, isKey := "", false
	if k, ok := self.(*OpSetMeta); ok {
		key, isKey = k.Key, true
	}
	for _, p := range hist {
		if seen(self, p) || opOrder(p.LTS(), p.Author(), self.LTS(), self.Author()) <= 0 {
			continue
		}
		switch t := p.(type) {
		case *OpSetMetaBlock:
			return true
		case *OpSetMeta:
			if isKey && t.Key == key {
				return true
			}
		}
	}
	return false
}

// metaPlace turns a "append a new key" op (negative Index) into one at the
// position every replica agrees on. Keys appended concurrently sort by their
// ops' (LTS, Author), so arrival order never decides the layout: the op slides
// left past trailing appended keys whose ops outrank it and that its sender
// had not seen. Any other op is returned unchanged.
func (l *MergeOpLog) metaPlace(o *OpSetMeta) *OpSetMeta {
	m := MetaOf(l.doc)
	if o.Remove || o.Index >= 0 || !m.Valid() || m.find(o.Key) >= 0 {
		return o
	}
	at := len(m.segs)
	for at > 0 && m.segs[at-1].key == "" && isBlankRun(m.segs[at-1].raw) {
		at--
	}
	for at > 0 {
		k := m.segs[at-1].key
		st, ok := l.metaTail[k]
		if k == "" || !ok || opOrder(st.hlc, st.author, o.LTS(), o.Author()) <= 0 || seenEntry(o.Base(), st.hlc, st.author) {
			break
		}
		at--
	}
	cp := *o
	cp.Index, cp.appended = at, true
	return &cp
}

// metaApply applies a key op and books which keys were appended, for metaPlace.
func (l *MergeOpLog) metaApply(o *OpSetMeta) error {
	m := MetaOf(l.doc)
	wasNew := !o.Remove && (m == nil || m.find(o.Key) < 0)
	if err := o.Apply(l.doc); err != nil {
		return err
	}
	switch {
	case o.Remove:
		delete(l.metaTail, o.Key)
	case wasNew && (o.Index < 0 || o.appended):
		l.metaTail[o.Key] = mergeTomb{hlc: o.LTS(), author: o.Author()}
	}
	return nil
}
