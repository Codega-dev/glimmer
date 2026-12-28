package files

import (
	"path"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
)

// FSTreeSource adapts a files.FS to inputs.DataSource so a plain inputs.Tree
// (or Table/List) can browse it — letting a consumer compose its own file
// explorer (tree + a custom toolbar of buttons + an editor pane) instead of
// using the all-in-one FileExplorer. It supplies the three things a raw Tree
// needs from an FS: lazy folder expansion (Row.HasKids → Page(parent=folder)),
// async delivery (Poll forwards to the FS's data.Poller), and live refresh
// (the FS's Changes broadcast is translated into tree reloads).
//
// Bind it with tree.SetSource(files.NewFSTreeSource(fs)); the row Key is the
// entry's full FS path, so tree.RowKeyOf(node) round-trips to
// ReadFile/WriteFile/Remove. Call Close when discarding it to drop the FS
// Changes subscription.
//
// **invariant:** the top level uses the empty RowKey ""; every other Page
// parent and every Row.Key is a normalized FS path. "" maps to the FS root
// "/" on the way into ReadDir and back to "" on the way out, so the Tree's
// root key and the FS root stay consistent.
type FSTreeSource struct {
	fs      FS
	ref     Ref
	columns []inputs.TreeColumn
	filter  func(FileEntry) bool

	changes core.Publisher[inputs.Change]
	unsub   func()
}

// NewFSTreeSource binds fsys to a single-column tree source. Use SetFilter to
// hide entries (e.g. binary files) and SetRef to browse a versioned ref.
func NewFSTreeSource(fsys FS) *FSTreeSource {
	s := &FSTreeSource{
		fs:      fsys,
		columns: []inputs.TreeColumn{{Width: 0}},
	}
	// Translate FS mutations into coarse tree reloads of the affected folder.
	s.unsub = fsys.Changes().Subscribe(func(c FSChange) {
		switch c.Kind {
		case FSChangeReload:
			s.changes.Publish(inputs.Change{Kind: inputs.ChangeReload, Parent: treeParentKey(c.Path)})
		default: // Write / Remove: reload the directory the entry lives in.
			s.changes.Publish(inputs.Change{Kind: inputs.ChangeReload, Parent: treeParentKey(path.Dir(normPath(c.Path)))})
		}
	})
	return s
}

// SetFilter gates which files appear; an entry it returns false for is hidden.
// Directories are always shown so the tree stays navigable. nil shows all.
func (s *FSTreeSource) SetFilter(f func(FileEntry) bool) { s.filter = f }

// SetRef points the source at a ref (a git worktree / branch / version) on the
// FS and reloads the whole tree. "" is the default view; non-versioned FS
// backends ignore it.
func (s *FSTreeSource) SetRef(ref Ref) {
	if s.ref == ref {
		return
	}
	s.ref = ref
	s.changes.Publish(inputs.Change{Kind: inputs.ChangeReload, Parent: ""})
}

// Ref returns the source's current ref ("" for the default view).
func (s *FSTreeSource) Ref() Ref { return s.ref }

// Columns reports the single name column.
func (s *FSTreeSource) Columns() []inputs.TreeColumn { return s.columns }

// Changes is the tree's live-update channel; it mirrors the FS's Changes.
func (s *FSTreeSource) Changes() *core.Publisher[inputs.Change] { return &s.changes }

// Page lists the directory named by parent ("" = root). The FS has no native
// paging, so the full listing is fetched and the requested window returned.
func (s *FSTreeSource) Page(parent inputs.RowKey, offset, limit int, done func(inputs.Page, error)) {
	dir := string(parent)
	if dir == "" {
		dir = "/"
	}
	s.fs.ReadDir(dir, s.ref, func(entries []FileEntry, err error) {
		if err != nil {
			done(inputs.Page{}, err)
			return
		}
		rows := make([]inputs.Row, 0, len(entries))
		for _, e := range entries {
			if !e.IsDir && s.filter != nil && !s.filter(e) {
				continue
			}
			rows = append(rows, inputs.Row{
				Key:     inputs.RowKey(e.Path),
				Label:   e.displayName(),
				Dimmed:  e.Dimmed,
				HasKids: e.IsDir && !e.Empty,
			})
		}
		total := len(rows)
		lo := offset
		if lo > total {
			lo = total
		}
		hi := total
		if limit > 0 && lo+limit < hi {
			hi = lo + limit
		}
		done(inputs.Page{Items: rows[lo:hi], Total: total}, nil)
	})
}

// Poll forwards the per-frame drain to the FS when it delivers results from a
// background goroutine (the Tree calls this from Update on the UI goroutine).
func (s *FSTreeSource) Poll() {
	if p, ok := s.fs.(data.Poller); ok {
		p.Poll()
	}
}

// Close drops the FS Changes subscription. Idempotent.
func (s *FSTreeSource) Close() {
	if s.unsub != nil {
		s.unsub()
		s.unsub = nil
	}
}

// treeParentKey maps an FS directory path to the Tree parent key: the FS root
// ("/", or "" / "." which normalize to it) is the Tree's empty root key; any
// other directory is its normalized path.
func treeParentKey(p string) inputs.RowKey {
	if n := normPath(p); n != "/" {
		return inputs.RowKey(n)
	}
	return ""
}
