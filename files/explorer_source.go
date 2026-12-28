package files

import (
	"slices"
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// explorerSource is FileExplorer's data layer: a synchronous PagedSource
// over the explorer's ReadDir hook (os mode) or its dirCache (FS mode),
// keyed by entry path. It replaces the hand-maintained static node graph
// (Loader + pathToNode/entries maps + rebuildChildren) with paging +
// keyed reloads:
//
//   - Page(parent "") synthesizes one row per root; Page(dir) lists that
//     directory through listDir (ReadDir hook or FS cache) + Filter.
//   - Every row's Key is its path, so node pointers stay stable across
//     refetches (byKey reuse) and expansion/selection survive refresh.
//   - Refresh is a ChangeReload for the affected directory's key — no
//     recursive child rebuild, no expansion bookkeeping: unaffected nodes
//     are reused untouched.
//
// In FS mode a cold directory pages empty and triggers a fetch; the fetch
// completion publishes the reload that fills it in.
type explorerSource struct {
	fe      *FileExplorer
	changes core.Publisher[inputs.Change]
	// listed is the last published listing per parent key — the baseline
	// refreshDir diffs against. Page records full (pre-window) listings
	// here too, so a refresh before any explicit publish still diffs
	// against what the tree actually shows.
	listed map[inputs.RowKey][]FileEntry
}

// Columns reports the single name column, matching the explorer tree's
// own column layout.
func (s *explorerSource) Columns() []inputs.TreeColumn {
	return []inputs.TreeColumn{{Width: 0}}
}

// Changes is the live-update channel the tree subscribes to.
func (s *explorerSource) Changes() *core.Publisher[inputs.Change] {
	return &s.changes
}

// Page serves one window of rows under parent ("" = the roots). Synchronous:
// the os ReadDir hook and the FS dirCache both answer inline, so children
// materialise during the expand call itself.
func (s *explorerSource) Page(parent inputs.RowKey, offset, limit int, done func(inputs.Page, error)) {
	if done == nil {
		return
	}
	fe := s.fe
	var listed []FileEntry
	if parent == "" {
		for _, r := range fe.roots {
			listed = append(listed, FileEntry{Path: r.Path, Name: fe.rootLabel(r), IsDir: true})
		}
	} else {
		entries, err := fe.listDir(string(parent))
		if err != nil {
			done(inputs.Page{}, err)
			return
		}
		listed = entries
	}
	rows := make([]inputs.Row, 0, len(listed))
	for _, e := range listed {
		fe.entryCache[e.Path] = e
		rows = append(rows, s.rowFor(e))
	}
	s.listed[parent] = listed
	total := len(rows)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		offset = total
	}
	end := total
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(inputs.Page{Items: rows[offset:end], Total: total}, nil)
}

// reloadDir republishes one directory so the tree re-pages it in place.
// Node pointers for surviving keys are reused, so expansion and selection
// carry over untouched. A directory with nothing cached is a safe no-op.
func (s *explorerSource) reloadDir(dir string) {
	s.refreshDir(dir)
}

// reloadAll diff-refreshes every listed directory (whole-tree refresh).
// Identity-preserving like reloadDir; for a brand-new root set (where no
// state survives by definition) use resetAll instead.
func (s *explorerSource) reloadAll() {
	for parent := range s.listed {
		s.refreshDir(string(parent))
	}
}

// resetAll drops the whole tree and re-pages from the roots. Expansion and
// unretained selection do not survive — reserved for root-set/backend
// switches. Callers restore what must cross via expandedDirPaths +
// restoreExpanded.
func (s *explorerSource) resetAll() {
	s.listed = map[inputs.RowKey][]FileEntry{}
	s.changes.Publish(inputs.Change{Kind: inputs.ChangeReload, Parent: ""})
}

// refreshDir re-reads one directory and publishes the delta as
// Remove/Insert/Update changes — the surgical counterpart to a blunt
// whole-subtree reload. Unchanged rows keep their exact node pointers, so
// a background refresh between the two clicks of a double-click can't eat
// the open gesture, and selection of surviving rows never flickers.
// Vanished keys prune through ChangeRemove (which also drops them from
// the selection); kind flips go out as Remove+Insert so no stale subtree
// survives. In FS mode the fetch lands first and the diff publishes on
// completion.
func (s *explorerSource) refreshDir(dir string) {
	fe := s.fe
	if fe.fs != nil {
		fe.fetchDir(dir)
		return
	}
	s.publishDir(dir)
}

// publishDir diffs the live listing of dir against the last published one
// and emits the delta. Read errors keep the old listing (same as the old
// rebuild path, which returned silently).
func (s *explorerSource) publishDir(dir string) {
	fe := s.fe
	entries, err := fe.listDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		fe.entryCache[e.Path] = e
	}
	parent := inputs.RowKey(dir)
	if e := fe.entryCache[dir]; e.Empty && len(entries) > 0 {
		s.fill(e)
	}
	old := s.listed[parent]
	if fe.fs != nil && listingOrdered(fe.fs, dir) && reordered(old, entries) {
		s.listed[parent] = entries
		s.reorderDir(parent)
		return
	}
	oldByPath := make(map[string]FileEntry, len(old))
	for _, e := range old {
		oldByPath[e.Path] = e
	}
	newByPath := make(map[string]FileEntry, len(entries))
	for _, e := range entries {
		newByPath[e.Path] = e
	}
	for _, e := range old {
		if _, ok := newByPath[e.Path]; !ok {
			s.changes.Publish(inputs.Change{Kind: inputs.ChangeRemove, Key: inputs.RowKey(e.Path)})
		}
	}
	for i, e := range entries {
		prev, ok := oldByPath[e.Path]
		row := s.rowFor(e)
		switch {
		case !ok:
			r := row
			s.changes.Publish(inputs.Change{
				Kind: inputs.ChangeInsert, Parent: parent,
				Index: i, Key: inputs.RowKey(e.Path), Item: &r,
			})
		case prev.IsDir != e.IsDir:
			// Kind flip: drop the stale node and subtree, insert fresh.
			s.changes.Publish(inputs.Change{Kind: inputs.ChangeRemove, Key: inputs.RowKey(e.Path)})
			r := row
			s.changes.Publish(inputs.Change{
				Kind: inputs.ChangeInsert, Parent: parent,
				Index: i, Key: inputs.RowKey(e.Path), Item: &r,
			})
		case prev.Name != e.Name || prev.Label != e.Label || prev.Dimmed != e.Dimmed || prev.Empty != e.Empty:
			r := row
			s.changes.Publish(inputs.Change{
				Kind: inputs.ChangeUpdate, Key: inputs.RowKey(e.Path), Item: &r,
			})
		}
	}
	s.listed[parent] = entries
}

// fill gives the directory e, listed as empty, its caret: it got its first entry,
// and the listing that e is in may not be read again.
func (s *explorerSource) fill(e FileEntry) {
	e.Empty = false
	s.fe.entryCache[e.Path] = e
	above := inputs.RowKey(s.fe.dirOf(e.Path))
	if i := slices.IndexFunc(s.listed[above], func(o FileEntry) bool { return o.Path == e.Path }); i >= 0 {
		s.listed[above] = slices.Clone(s.listed[above])
		s.listed[above][i] = e
	}
	r := s.rowFor(e)
	s.changes.Publish(inputs.Change{Kind: inputs.ChangeUpdate, Key: inputs.RowKey(e.Path), Item: &r})
}

// reordered reports whether the paths present in both listings changed their
// relative order.
func reordered(old, next []FileEntry) bool {
	at := make(map[string]int, len(next))
	for i, e := range next {
		at[e.Path] = i
	}
	last := -1
	for _, e := range old {
		i, ok := at[e.Path]
		if !ok {
			continue
		}
		if i < last {
			return true
		}
		last = i
	}
	return false
}

// reorderDir re-pages one directory whose Ordered listing moved rows around,
// which the keyed insert and remove changes cannot express. Selected rows
// keep their nodes through a reload; open folders are reopened by path.
func (s *explorerSource) reorderDir(parent inputs.RowKey) {
	open := s.fe.expandedDirPaths()
	s.changes.Publish(inputs.Change{Kind: inputs.ChangeReload, Parent: parent})
	s.fe.restoreExpanded(open)
}

// rowFor builds the row payload for one entry.
func (s *explorerSource) rowFor(e FileEntry) inputs.Row {
	return inputs.Row{
		Key:     inputs.RowKey(e.Path),
		Label:   e.displayName(),
		Dimmed:  e.Dimmed,
		HasKids: e.IsDir && !e.Empty,
	}
}

// listDir returns the filtered listing for dir: live from the ReadDir hook
// in os mode, from the FS dirCache in FS mode (triggering a fetch on a
// cold directory — the fetch completion reloads it when it lands).
func (fe *FileExplorer) listDir(dir string) ([]FileEntry, error) {
	if fe.fs != nil {
		if entries, ok := fe.dirCache[dir]; ok {
			return fe.filterEntries(entries), nil
		}
		if err, failed := fe.dirFailed[dir]; failed {
			// The last fetch failed and was reported; wait for an explicit
			// refresh rather than retrying from every read.
			return nil, err
		}
		fe.fetchDir(dir)
		return nil, nil
	}
	entries, err := fe.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	return fe.filterEntries(entries), nil
}

// findNode returns the live node for path, or nil when that row isn't
// currently materialised (collapsed ancestor, filtered out, orPaged yet).
// Pointer lookups go through here — node identity churns across reloads,
// keys don't.
func (fe *FileExplorer) findNode(path string) *inputs.TreeNode {
	want := inputs.RowKey(path)
	for _, n := range fe.Tree.VisibleNodes() {
		if fe.Tree.RowKeyOf(n) == want {
			return n
		}
	}
	return nil
}

// expandedDirPaths collects the paths of every currently-expanded
// directory, shallowest first. Taken before a whole-tree reload and fed
// back through restoreExpanded after.
func (fe *FileExplorer) expandedDirPaths() []string {
	var out []string
	for _, n := range fe.Tree.VisibleNodes() {
		if !n.Expanded {
			continue
		}
		if e, ok := fe.entryFor(n); ok && e.IsDir {
			out = append(out, e.Path)
		}
	}
	sep := fe.sep()
	sort.SliceStable(out, func(i, j int) bool {
		return strings.Count(out[i], sep) < strings.Count(out[j], sep)
	})
	return out
}

// restoreExpanded re-expands paths shallow-first so each level pages
// synchronously before its children are sought. Unknown or vanished paths
// are skipped.
func (fe *FileExplorer) restoreExpanded(paths []string) {
	for _, p := range paths {
		if n := fe.findNode(p); n != nil && !n.Expanded {
			fe.Tree.ToggleExpand(n)
		}
	}
}
