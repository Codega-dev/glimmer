package inputs

// RowMutator commits row edits for whichever data mode is active, so the
// Tree's editing UI (cell edit, inline add, delete) is mode-agnostic. A static
// (SetRoot) Tree installs the built-in staticMutator, which mutates
// root.Children directly; a source-backed Tree gets a mutator from its host —
// e.g. a GraphQL-backed table's binding maps these to Create/Update/Delete,
// and an in-memory SliceSource-backed one maps them to Append/Update/Remove.
//
// **invariant:** each method mutates the Tree's backing rows; the mutator (or
// the Tree, on the done callback) refreshes the visible list afterwards.
type RowMutator interface {
	// InsertRow commits a new row from per-column cell text (index = column),
	// reporting the outcome via done — false rolls back an optimistic row. It
	// may resolve synchronously (a static append) or asynchronously (a server
	// insert); the Tree shows an optimistic pending row until done fires.
	InsertRow(cells []string, done func(ok bool))
	// UpdateCell commits an edit to one cell of an existing row.
	UpdateCell(node *TreeNode, col int, text string)
	// DeleteRow removes an existing row.
	DeleteRow(node *TreeNode)
}

// FieldUpdater is the optional Field-keyed half of RowMutator. A commit on a
// column that declares a TreeColumn.Field goes to UpdateField when the active
// mutator implements it, and to UpdateCell(node, index, text) otherwise, so a
// column moved at run time still writes the field it reads.
//
// **invariant:** field is the column's TreeColumn.Field and is never empty;
// the call writes that field of the row and nothing else; a field the
// implementation cannot write is a no-op that leaves the row unchanged.
type FieldUpdater interface {
	UpdateField(node *TreeNode, field string, text string)
}

// HierarchicalInserter is the optional parent-aware half of RowMutator:
// InsertChildRow commits a new row as the last child of parent (nil
// parent means the root, same as InsertRow). A tree whose draft resolved
// a parent prefers this when the active mutator implements it and falls
// back to root-level InsertRow otherwise — so source-backed mutators
// keep working unchanged until a parent-field mapping exists for their
// schema (nesting a server row needs the parent id in fields, which only
// the schema owner can name).
//
// **invariant:** a nil parent means the root; done fires exactly once, with
// false meaning nothing was committed.
type HierarchicalInserter interface {
	InsertChildRow(parent *TreeNode, cells []string, done func(ok bool))
}

// SetMutator installs the RowMutator that commits row edits (insert / cell
// update / delete). Passing nil clears it: a static Tree falls back to its
// built-in staticMutator, and a source-backed Tree to the source's own
// writer when it has one.
func (tt *Tree) SetMutator(m RowMutator) { tt.Mutator = m }

// activeMutator returns the RowMutator the editing UI should drive: a
// host-installed Mutator wins; otherwise a static Tree falls back to the
// built-in staticMutator. A source-backed Tree with no host mutator returns nil
// — editing is disabled until the binding supplies one.
func (tt *Tree) activeMutator() RowMutator {
	if tt.Mutator != nil {
		return tt.Mutator
	}
	if tt.source == nil {
		return staticMutator{tt}
	}
	// A source that writes for itself (ChainedSource) is its own mutator.
	if m, ok := tt.source.(RowMutator); ok {
		return m
	}
	// A source that writes its own items (SliceSource with SetField) after
	// a host Mutator and the RowMutator check, so an explicit Mutator wins.
	if w, ok := tt.source.(interface{ rowWriter(tt *Tree) RowMutator }); ok {
		if m := w.rowWriter(tt); m != nil {
			return m
		}
	}
	return nil
}

// insertGate is the optional half of a mutator that knows some depths are
// read-only. The Tree hides its Add affordance when CanInsertChild is false
// for the row a draft would land under (nil = root), so a read-only level
// never shows a draft that cannot commit.
type insertGate interface {
	CanInsertChild(parent *TreeNode) bool
}

// canInsertHere reports whether a draft committed now could land: true
// unless the active mutator gates inserts and refuses the draft parent.
func (tt *Tree) canInsertHere() bool {
	if g, ok := tt.activeMutator().(insertGate); ok {
		return g.CanInsertChild(tt.draftParent())
	}
	return true
}

// staticMutator is the built-in RowMutator for a static (SetRoot) Tree. It
// preserves the behaviour grid editing had before the mutator indirection:
// append/edit/remove on root.Children, then Refresh + OnGridChanged.
type staticMutator struct{ tt *Tree }

func (m staticMutator) InsertRow(cells []string, done func(ok bool)) {
	m.InsertChildRow(nil, cells, done)
}

// InsertChildRow appends the committed row as the last child of parent
// (nil parent means the root) and expands the parent so the new row is
// visible instead of landing invisibly inside a collapsed subtree.
func (m staticMutator) InsertChildRow(parent *TreeNode, cells []string, done func(ok bool)) {
	tt := m.tt
	if tt.root == nil {
		if done != nil {
			done(false)
		}
		return
	}
	n := &TreeNode{}
	for col, text := range cells {
		writeCellText(n, col, text)
	}
	if parent == nil {
		parent = tt.root
	}
	parent.Children = append(parent.Children, n)
	parent.Expanded = true
	tt.Refresh()
	tt.announceRows(RowsInserted, "", tt.levelOf(n), n)
	if done != nil {
		done(true)
	}
}

func (m staticMutator) UpdateCell(node *TreeNode, col int, text string) {
	writeCellText(node, col, text)
	m.tt.publishCellEdited(node, col, text)
	m.tt.announceRows(RowsUpdated, "", m.tt.levelOf(node), node)
}

// UpdateField writes Record[field] when the row has a Record, and the
// positional slot of the column carrying field so Texts-based reads stay in
// step, then publishes the edit like UpdateCell.
func (m staticMutator) UpdateField(node *TreeNode, field string, text string) {
	tt := m.tt
	col := -1
	for i, c := range tt.columns {
		if c.Field == field {
			col = i
			break
		}
	}
	if node.Record != nil {
		node.Record[field] = text
	}
	if col >= 0 {
		writeCellText(node, col, text)
	}
	tt.publishCellEdited(node, col, text)
	tt.announceRows(RowsUpdated, "", tt.levelOf(node), node)
}

func (m staticMutator) DeleteRow(node *TreeNode) {
	tt := m.tt
	if tt.root == nil {
		return
	}
	level := tt.levelOf(node)
	found := false
	kept := tt.root.Children[:0]
	for _, c := range tt.root.Children {
		if c != node {
			kept = append(kept, c)
		} else {
			found = true
		}
	}
	tt.root.Children = kept
	tt.Refresh()
	if found {
		tt.announceRows(RowsDeleted, "", level, node)
	}
}
