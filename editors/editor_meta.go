package editors

// metaState is a comparable snapshot of the document's front matter, taken
// around an edit to tell whether it changed.
type metaState struct {
	present bool
	block   string
}

func (e *Editor) metaState() metaState {
	m := MetaOf(e.Doc)
	if m == nil {
		return metaState{}
	}
	return metaState{present: true, block: m.Block()}
}

// metaWatch is a deferred "did the front matter change" check. The zero
// value never fires, which is what body-only edits get, so they never pay for
// a snapshot.
type metaWatch struct {
	on     bool
	before metaState
}

// watchMetaFor starts a metaWatch when group holds a metadata op.
func (e *Editor) watchMetaFor(group undoGroup) metaWatch {
	for _, op := range group {
		if isMetaOp(op) {
			return metaWatch{on: true, before: e.metaState()}
		}
	}
	return metaWatch{}
}

// publishMetaIfChanged fires the metadata publisher once when the front
// matter differs from before.
func (e *Editor) publishMetaIfChanged(w metaWatch) {
	if w.on && e.metaState() != w.before {
		e.metaChanged.Publish(struct{}{})
	}
}

// SubscribeMetaChanged registers fn to be called once after every change to
// the document's front matter: a local edit, a remote op, an undo or redo of
// either, and any Reload or SetSource, which replace the document so a panel
// can rebind. It does not fire for body edits. Returns a handle that
// unsubscribes fn.
func (e *Editor) SubscribeMetaChanged(fn func()) func() {
	return e.metaChanged.Subscribe(func(struct{}) { fn() })
}

// Meta returns a copy of the document's front matter, or nil when it has
// none (always nil when the flavor does not read front matter). Editing the copy does not edit the document; use the Set methods.
func (e *Editor) Meta() *Meta { return MetaOf(e.Doc).Clone() }

// frontMatterFlavor is the optional Flavor seam that says whether the flavor
// reads and writes front matter. Without it a metadata edit would change a
// tree that Serialize never writes, so it would be dropped at save.
type frontMatterFlavor interface{ readsFrontMatter() bool }

// metaEditable reports whether metadata edits are allowed: the editor is
// editable and its flavor serializes front matter.
func (e *Editor) metaEditable() bool {
	if !e.effectiveEditable() {
		return false
	}
	f, ok := e.Flavor.(frontMatterFlavor)
	return ok && f.readsFrontMatter()
}

// metaTarget is the DocNode id the metadata ops address.
func (e *Editor) metaTarget() string { return e.Doc.NodeID() }

// SetMetaValue sets one top-level key of the front matter, creating the
// block when there is none. It reports whether the document changed: false
// when the editor is read-only or its flavor does not read front matter, the key is empty, the block is TOML or not
// valid YAML (use SetMetaText), or the key already holds those exact bytes.
// A run of edits to one key undoes in one step.
func (e *Editor) SetMetaValue(key string, v MetaValue) bool {
	m := MetaOf(e.Doc)
	if !e.metaEditable() || key == "" || (m != nil && !m.Valid()) {
		return false
	}
	eol := "\n"
	if m != nil {
		eol = m.eol
	}
	raw := renderMetaPair(key, v, eol)
	if m != nil {
		if i := m.find(key); i >= 0 && m.segs[i].raw == raw {
			return false
		}
	}
	ok := e.applyOp(&OpSetMeta{
		NodeID: e.metaTarget(), Key: key, Raw: raw, Index: -1,
		AuthorID: e.Author, Stamp: nextLamportTS(),
	}) == nil
	if ok {
		e.ResolveMetaClash(key)
	}
	return ok
}

// RemoveMetaKey deletes one top-level key. It reports whether the document
// changed; false for a read-only editor, an absent key or a block that is not
// valid YAML.
func (e *Editor) RemoveMetaKey(key string) bool {
	m := MetaOf(e.Doc)
	if !e.metaEditable() || m == nil || !m.Valid() || m.find(key) < 0 {
		return false
	}
	ok := e.applyOp(&OpSetMeta{
		NodeID: e.metaTarget(), Key: key, Remove: true,
		AuthorID: e.Author, Stamp: nextLamportTS(),
	}) == nil
	if ok {
		e.ResolveMetaClash(key)
	}
	return ok
}

// SetMetaText replaces the text between the delimiters, for a YAML view. The
// block is created when there is none. Text that is not a YAML mapping is
// kept as raw text (Meta.Valid false) rather than refused. It reports false
// for a read-only editor, text that would close the block early (a line of
// just "---" or "+++"), or when nothing changes. Consecutive calls undo in one
// step, so typing in a YAML view is one entry on the history until some
// other edit intervenes.
func (e *Editor) SetMetaText(text string) bool {
	if !e.metaEditable() {
		return false
	}
	m := MetaOf(e.Doc).Clone()
	if m == nil {
		m = NewMeta()
	}
	m.SetText(text)
	ok := e.setMetaBlock(m, true)
	if ok {
		e.metaClashes = nil
	}
	return ok
}

// CreateMeta adds a YAML block holding entries, in order, when the document
// has none. It reports false when a block exists, the editor is read-only, or
// an entry's key is empty or repeated.
func (e *Editor) CreateMeta(entries []MetaPair) bool {
	if !e.metaEditable() || MetaOf(e.Doc) != nil {
		return false
	}
	m := NewMeta()
	for _, p := range entries {
		if p.Key == "" || m.find(p.Key) >= 0 || !m.Set(p.Key, p.Value) {
			return false
		}
	}
	return e.setMetaBlock(m, false)
}

// RemoveMeta deletes the whole block, whatever its syntax. It reports false
// for a read-only editor or a document with no block.
func (e *Editor) RemoveMeta() bool {
	if !e.metaEditable() || MetaOf(e.Doc) == nil {
		return false
	}
	ok := e.applyOp(&OpSetMetaBlock{
		NodeID: e.metaTarget(), AuthorID: e.Author, Stamp: nextLamportTS(),
	}) == nil
	if ok {
		e.metaClashes = nil
	}
	return ok
}

// setMetaBlock mints OpSetMetaBlock for m's block text, after checking that
// it reads back as exactly one block so replicas can all apply it. typing
// marks a YAML-view edit that folds into the previous one on the history.
func (e *Editor) setMetaBlock(m *Meta, typing bool) bool {
	block := m.Block()
	if cur := MetaOf(e.Doc); cur != nil && cur.Block() == block {
		return false
	}
	if back, body := ParseFrontMatter(block); back == nil || body != "" || back.Block() != block {
		return false
	}
	return e.applyOp(&OpSetMetaBlock{
		NodeID: e.metaTarget(), Block: &block, typing: typing,
		AuthorID: e.Author, Stamp: nextLamportTS(),
	}) == nil
}
