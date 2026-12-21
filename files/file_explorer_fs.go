package files

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
)

// entryFor returns the FileEntry behind n, or the zero FileEntry and false
// when n isn't a materialised explorer row (skeleton placeholder, stale
// pointer, foreign node).
func (fe *FileExplorer) entryFor(n *inputs.TreeNode) (FileEntry, bool) {
	if n == nil {
		return FileEntry{}, false
	}
	e, ok := fe.entryCache[string(fe.Tree.RowKeyOf(n))]
	return e, ok
}

// EntryForNode returns the FileEntry FileExplorer attached to a tree node
// (e.g. one from VisibleNodes or the Selected set), or the zero FileEntry
// and false when the node is not owned by this explorer.
func (fe *FileExplorer) EntryForNode(n *inputs.TreeNode) (FileEntry, bool) {
	return fe.entryFor(n)
}

// SetFS binds the explorer to an async FS, replacing the synchronous ReadDir
// hook + fsnotify with FS-driven loading: directories load through fs.ReadDir
// on expand, the toolbar / context-menu / drag-and-drop mutations route to
// fs.WriteFile/Mkdir/Remove/Rename, and fs.Changes() drives live refresh.
// Call SetFS before SetRoot. Pass nil to return to the os.ReadDir path.
//
// Wiring the mutation hooks here makes the corresponding controls appear (per
// the "no dead controls" rule): an FS is assumed writable. A consumer that
// wants a read-only browser clears the hooks after SetFS.
func (fe *FileExplorer) SetFS(fsys FS) {
	if fe.unsubFSChanges != nil {
		fe.unsubFSChanges()
		fe.unsubFSChanges = nil
	}
	fe.fs = fsys
	if fsys == nil {
		fe.ReadDir = DefaultReadDir
		return
	}
	fe.dirCache = map[string][]FileEntry{}
	fe.dirLoading = map[string]bool{}
	fe.dirFailed = map[string]error{}
	// The Tree's lazy Loader and refreshNode both pull through fe.ReadDir
	// synchronously; in FS mode that returns the buffered listing (empty
	// until the async fetch fills it, which then triggers a refresh).
	fe.ReadDir = func(p string) ([]FileEntry, error) { return fe.dirCache[p], nil }

	fe.OnNewFile = func(parentDir, name string) error {
		fe.fs.WriteFile(fe.joinPath(parentDir, name), nil, func(err error) {
			fe.afterOp(err, parentDir)
		})
		return nil
	}
	fe.OnNewFolder = func(parentDir, name string) error {
		fe.fs.Mkdir(fe.joinPath(parentDir, name), func(err error) {
			fe.afterOp(err, parentDir)
		})
		return nil
	}
	fe.OnRename = func(e FileEntry, newName string) error {
		parent := fe.dirOf(e.Path)
		newPath := fe.joinPath(parent, newName)
		isDir := e.IsDir
		oldPath := e.Path
		fe.fs.Rename(e.Path, newPath, func(err error) {
			if err == nil {
				fe.renamed.Publish(FileRenamedEvent{OldPath: oldPath, NewPath: newPath, IsDir: isDir})
			}
			fe.afterOp(err, parent)
		})
		return nil
	}
	fe.OnDelete = func(es []FileEntry) error {
		for _, e := range es {
			parent := fe.dirOf(e.Path)
			fe.fs.Remove(e.Path, func(err error) {
				fe.afterOp(err, parent)
			})
		}
		return nil
	}
	fe.OnMove = func(srcs []FileEntry, destDir string) error {
		for _, s := range srcs {
			src := s
			fe.fs.Rename(src.Path, fe.joinPath(destDir, fe.baseOf(src.Path)), func(err error) {
				fe.afterOp(err, destDir, fe.dirOf(src.Path))
			})
		}
		return nil
	}

	fe.unsubFSChanges = fsys.Changes().Subscribe(fe.onFSChange)
}

// afterOp handles the completion of an async FS mutation: on failure it
// publishes the error so the host can surface it (the dialog already closed,
// so there's no synchronous return path); on success it re-fetches each
// affected directory so the new/renamed/moved entry appears. Mutation hooks
// must route through here rather than dropping the error — a create that
// fails silently looks to the user like the button did nothing.
func (fe *FileExplorer) afterOp(err error, refreshDirs ...string) {
	if err != nil {
		fe.opErr.Publish(err)
		return
	}
	for _, d := range refreshDirs {
		fe.fetchDir(d)
	}
}

// SubscribeError registers fn to be called when an async FS operation fails
// (new / rename / delete / move, or a directory fetch). Returns an unsubscribe
// func. A host typically wires this to an inline alert.
func (fe *FileExplorer) SubscribeError(fn func(error)) func() {
	return fe.opErr.Subscribe(fn)
}

// fetchDir requests the latest listing of p from the FS, buffers it in
// dirCache, then rebuilds the matching tree node's children. No-op when a
// fetch for p is already in flight.
func (fe *FileExplorer) fetchDir(p string) {
	if fe.fs == nil || fe.dirLoading[p] {
		return
	}
	fe.dirLoading[p] = true
	delete(fe.dirFailed, p)
	fe.fs.ReadDir(p, fe.ref, func(entries []FileEntry, err error) {
		delete(fe.dirLoading, p)
		if err != nil {
			// A listing failure (connection refused, auth, etc.) would
			// otherwise leave the directory silently empty; surface it.
			// Remember it too: publishDir below re-reads the directory,
			// and a cold read of a directory with no listing fetches it
			// again — a failing backend was retried on every frame, each
			// retry re-posting the error banner.
			if fe.dirFailed == nil {
				fe.dirFailed = map[string]error{}
			}
			fe.dirFailed[p] = err
			fe.opErr.Publish(err)
		} else {
			fe.dirCache[p] = entries
		}
		fe.src.publishDir(p)
		fe.Repaint()
	})
}

// onFSChange refreshes the subtree affected by an FS change. A coarse
// FSChangeReload with an empty path re-fetches every directory currently
// loaded (used after cross-directory moves).
func (fe *FileExplorer) onFSChange(c FSChange) {
	if c.Kind == FSChangeReload && c.Path == "" {
		paths := make([]string, 0, len(fe.dirCache))
		for p := range fe.dirCache {
			paths = append(paths, p)
		}
		for _, p := range paths {
			fe.fetchDir(p)
		}
		return
	}
	if c.Kind == FSChangeReload {
		fe.fetchDir(c.Path)
		return
	}
	fe.fetchDir(fe.dirOf(c.Path))
}

// SetRef points the explorer at a ref (a git worktree / branch / content
// version) on the bound FS; subsequent directory loads read that ref. "" is the
// default view. Backends that aren't versioned ignore the ref. Changing it
// drops the cached listings and re-fetches the directories that were loaded, so
// the new ref's contents replace the old in place.
func (fe *FileExplorer) SetRef(ref Ref) {
	if fe.ref == ref {
		return
	}
	fe.ref = ref
	if fe.fs == nil {
		return
	}
	// A new ref is new contents: drop the cached listings and diff-refresh
	// every listed directory. Nodes reuse by key, so the open subtree and
	// selection carry straight across the ref switch.
	fe.dirCache = map[string][]FileEntry{}
	fe.dirLoading = map[string]bool{}
	fe.dirFailed = map[string]error{}
	fe.src.reloadAll()
	loaded := make([]string, 0, len(fe.roots))
	if len(fe.roots) == 0 {
		loaded = []string{fe.RootPath}
	} else {
		for _, r := range fe.roots {
			loaded = append(loaded, r.Path)
		}
	}
	for _, p := range loaded {
		fe.fetchDir(p)
	}
}

// Ref returns the explorer's current ref ("" for the default view).
func (fe *FileExplorer) Ref() Ref { return fe.ref }

// dirOf / baseOf / joinPath / cleanPath / sep resolve path arithmetic against
// the active backend's separator model: slash-rooted (io/fs / object-store
// convention) in FS mode, host-native filepath in the os.ReadDir path.
func (fe *FileExplorer) dirOf(p string) string {
	if fe.fs != nil {
		return path.Dir(p)
	}
	return filepath.Dir(p)
}

func (fe *FileExplorer) baseOf(p string) string {
	if fe.fs != nil {
		return path.Base(p)
	}
	return filepath.Base(p)
}

func (fe *FileExplorer) joinPath(dir, name string) string {
	if fe.fs != nil {
		return path.Join(dir, name)
	}
	return filepath.Join(dir, name)
}

func (fe *FileExplorer) cleanPath(p string) string {
	if fe.fs != nil {
		return path.Clean(p)
	}
	return filepath.Clean(p)
}

func (fe *FileExplorer) sep() string {
	if fe.fs != nil {
		return "/"
	}
	return string(filepath.Separator)
}

// Root is one top-level folder in a multi-root explorer: a directory Path and
// the Label shown for it. An empty Label falls back to the path's basename.
// Path is backend-appropriate — slash-rooted in FS mode, host-native in the
// os.ReadDir path — the same form SetRoot accepts.
type Root struct {
	Path  string
	Label string
}

// SetRoot points the explorer at a single directory, builds its children, and
// (in the os.ReadDir path) starts the fsnotify watcher. In FS mode the first
// listing loads asynchronously via fetchDir from the expand handler.
func (fe *FileExplorer) SetRoot(p string) { fe.setSingleRoot(p, fe.baseOf(p)) }

// SetRoots points the explorer at one or more top-level folders, each rendered
// as a sibling root (VS Code-style workspace roots). One root behaves exactly
// like SetRoot with a chosen label; several are collected under a hidden
// super-root (Tree.HideRoot) so they show as siblings. It is backend-agnostic —
// every root loads through the same ReadDir/FS machinery, so os-disk and FS
// modes both support multiple roots — and is the reusable way to show, say, a
// project and the local glimmer checkout together, with no per-explorer overlay.
// Empty input is a no-op.
func (fe *FileExplorer) SetRoots(roots []Root) {
	switch len(roots) {
	case 0:
		return
	case 1:
		fe.setSingleRoot(roots[0].Path, fe.rootLabel(roots[0]))
		return
	}
	fe.RootPath = roots[0].Path // the primary root (contextParentDir fallback)
	fe.roots = roots
	fe.entryCache = map[string]FileEntry{}
	// Roots are rows, not a node graph: HideRoot flows them into the
	// visible list, so each root shows as a top-level folder — one root or
	// many, same shape.
	fe.Tree.HideRoot = true
	fe.Tree.ClearSelection()
	fe.src.resetAll()
	if fe.fs == nil {
		for _, r := range roots {
			fe.dw.Start(r.Path)
		}
	}
	for _, r := range roots {
		if n := fe.findNode(r.Path); n != nil && !n.Expanded {
			fe.Tree.ToggleExpand(n)
		}
	}
	fe.Repaint()
}

// setSingleRoot is the shared single-root path for SetRoot/SetRoots(1):
// one visible root row labelled `label`, watcher armed in os mode, first
// level expanded. A single root is just a one-element root set — the
// visible shape (root row + descendants) matches the old rooted tree.
func (fe *FileExplorer) setSingleRoot(p, label string) {
	fe.RootPath = p
	fe.roots = []Root{{Path: p, Label: label}}
	fe.entryCache = map[string]FileEntry{}
	fe.Tree.HideRoot = true
	fe.Tree.ClearSelection()
	fe.src.resetAll()

	if fe.fs == nil {
		fe.dw.Start(p)
	}
	if n := fe.findNode(p); n != nil && !n.Expanded {
		fe.Tree.ToggleExpand(n)
	}
	fe.Repaint()
}

// rootLabel returns r.Label, or the path basename when the label is empty.
func (fe *FileExplorer) rootLabel(r Root) string {
	if r.Label != "" {
		return r.Label
	}
	return fe.baseOf(r.Path)
}

// Close stops the fsnotify goroutine and drops the FS Changes subscription.
// Idempotent. Unmounting the explorer (or any ancestor) calls it, so a host
// only calls Close itself to release the explorer before it leaves the tree.
func (fe *FileExplorer) Close() {
	fe.dw.Stop()
	if fe.unsubFSChanges != nil {
		fe.unsubFSChanges()
		fe.unsubFSChanges = nil
	}
}

// SelectedEntries returns the FileEntry payloads of every selected row, in
// visible-row order.
func (fe *FileExplorer) SelectedEntries() []FileEntry {
	if fe.SelectionCount() == 0 {
		return nil
	}
	out := make([]FileEntry, 0, fe.SelectionCount())
	// Iterate visible nodes in row order so the result is stable.
	for _, n := range fe.VisibleNodes() {
		if !fe.IsSelected(n) {
			continue
		}
		if e, ok := fe.entryFor(n); ok {
			out = append(out, e)
		}
	}
	return out
}

// firstSelectedIdx returns the row index (in visible order) of the
// lowest-indexed selected node, or -1 when nothing is selected.
func (fe *FileExplorer) firstSelectedIdx() int {
	for i, n := range fe.VisibleNodes() {
		if fe.IsSelected(n) {
			return i
		}
	}
	return -1
}

// DefaultReadDir is the os.ReadDir-backed loader: directories first, then
// files, alphabetical within each group.
func DefaultReadDir(path string) ([]FileEntry, error) {
	dirs, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]FileEntry, 0, len(dirs))
	for _, d := range dirs {
		info, err := d.Info()
		if err != nil {
			continue
		}
		out = append(out, FileEntry{
			Path:     filepath.Join(path, d.Name()),
			Name:     d.Name(),
			IsDir:    d.IsDir(),
			Size:     info.Size(),
			Modified: info.ModTime(),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

// DefaultReadFile reads a file the open-file dialog picked from disk. Kept
// beside DefaultReadDir so filesystem access stays in the files package.
func DefaultReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// filterEntries drops files the Filter hook rejects, always keeping
// directories so the tree stays navigable. Returns entries unchanged when
// no Filter is set.
func (fe *FileExplorer) filterEntries(entries []FileEntry) []FileEntry {
	if fe.Filter == nil {
		return entries
	}
	out := make([]FileEntry, 0, len(entries))
	for _, e := range entries {
		if e.IsDir || fe.Filter(e) {
			out = append(out, e)
		}
	}
	return out
}

func (fe *FileExplorer) handleExpand(node *inputs.TreeNode) {
	if e, ok := fe.entryFor(node); ok && e.IsDir {
		if fe.fs != nil {
			fe.fetchDir(e.Path)
			return
		}
		fe.dw.Start(e.Path)
	}
}

func (fe *FileExplorer) handleCollapse(node *inputs.TreeNode) {
	if e, ok := fe.entryFor(node); ok && e.IsDir {
		fe.dw.RemoveSubtree(e.Path)
	}
}

func (fe *FileExplorer) handleActivate(node *inputs.TreeNode) {
	if e, ok := fe.entryFor(node); ok && !e.IsDir {
		fe.openFile.Publish(e)
	}
}

// reloadDir re-reads dir and rebuilds the tree beneath it. Surviving node
// pointers are reused by key, so expansion, selection, and the cell cache
// carry over untouched — refresh never collapses folders the user opened,
// at any depth. A folder that was itself moved (its path changed) is the
// one exception and reappears collapsed at its new location. Unknown or
// never-loaded directories are a safe no-op.
func (fe *FileExplorer) reloadDir(dir string) {
	fe.src.reloadDir(dir)
	fe.Repaint()
}

// reloadAll re-reads every loaded directory (whole-tree reload). Node
// identity is preserved by key as with reloadDir; callers that replace the
// root set or backend combine this with expandedDirPaths/restoreExpanded
// when open state must cross the reload.
func (fe *FileExplorer) reloadAll() {
	fe.src.reloadAll()
	fe.Repaint()
}

// Update drains fsnotify events on the UI thread, and in FS mode drives the
// FS's per-frame Poll (when it implements data.Poller) so async results
// marshal onto the UI goroutine. Called once per frame by the main-loop tree
// walker.
func (fe *FileExplorer) Update() {
	fe.tickSpring()
	if fe.fs != nil {
		if p, ok := fe.fs.(data.Poller); ok {
			p.Poll()
		}
	}
	fe.pendingMu.Lock()
	if len(fe.pendingDirs) == 0 {
		fe.pendingMu.Unlock()
		return
	}
	dirs := make([]string, 0, len(fe.pendingDirs))
	for d := range fe.pendingDirs {
		dirs = append(dirs, d)
	}
	fe.pendingDirs = map[string]bool{}
	fe.pendingMu.Unlock()
	for _, d := range dirs {
		fe.reloadDir(d)
	}
}
