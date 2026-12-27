package files

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// FileDialogMode controls what selections OpenFileDialog will accept.
type FileDialogMode int

const (
	DialogFilesOnly FileDialogMode = iota
	DialogDirsOnly
	DialogFilesOrDirs
)

// FileFilter is one entry in the filter dropdown. Patterns use filepath.Match
// syntax and ignore case ("*.jpg" takes "PHOTO.JPG"); an empty Patterns slice
// means "match all".
type FileFilter struct {
	Label    string
	Patterns []string
}

// Place is a left-sidebar shortcut (Home, Documents, …) wired to a path.
type Place struct {
	Label string
	Path  string
}

type fileSortKey int

const (
	sortByName fileSortKey = iota
	sortBySize
	sortByModified
)

// OpenFileDialog is a modal "Open File…" picker built on top of Dialog. The
// embedded *Dialog provides modal behavior (ESC, backdrop click, mouse
// capture, overlay drawing); this widget composes the chrome (toolbar,
// sidebar, file list, filename + filter rows, action buttons) and owns the
// fsnotify watcher that keeps the right pane live.
//
// Lifetime: callers must invoke Dispose() when removing the dialog so the
// fsnotify goroutine and the embedded FileExplorer's watcher are released.
// The showcase wires this via OnDismiss.
//
// **invariant:** allEntries is always the raw directory read of currentDir
// (before filtering); fileEntries is the post-hidden, post-filter,
// post-search, post-sort view of allEntries; fileIndex maps every
// fileEntries path to its position; historyIdx is a valid index into
// history, or -1 when history is empty.
// **invariant:** both tables are source-bound exactly once, in bindData via
// PlacesSource/FilesSource; Navigate and Populate only republish rows
// through those sources, never replace them.
type OpenFileDialog struct {
	*dialogs.Dialog

	// Configuration. Set before Show.
	Title       string
	Mode        FileDialogMode
	Selection   inputs.SelectionMode
	InitialDir  string
	DefaultName string
	Places      []Place
	Filters     []FileFilter
	ShowHidden  bool

	// ReadDir is the directory loader for both panes — the dialog's data
	// function. The left tree shows its directories only; the right pane
	// shows everything, then applies hidden, type-filter, search, and sort
	// in that order. Defaults to DefaultReadDir. Swapping it
	// post-construction takes effect on the next load; a read error
	// surfaces as an empty pane (only path submit reports errors).
	ReadDir func(path string) ([]FileEntry, error)

	// Hooks.
	OnAccept    func([]FileEntry)
	OnCancel    func()
	OnCreateDir func(parent, name string) error // nil hides New Folder button

	currentDir  string
	history     []string
	historyIdx  int
	allEntries  []FileEntry // raw read of currentDir (no filter, no hidden filter)
	fileEntries []FileEntry // post-hidden, post-filter, post-sort
	sortKey     fileSortKey
	sortAsc     bool
	filterIdx   int
	// userSorted is set once a column sort is picked; until then an Ordered
	// FS's listing is shown as served.
	userSorted bool

	// Widgets. Some are removed/re-added by refreshChrome to enforce
	// "no dead controls" — they exist for the lifetime of the dialog
	// even when not currently parented.
	titleLabel   *inputs.Label
	pathInput    *inputs.TextInput
	searchInput  *inputs.TextInput
	searchQuery  string
	backBtn      *inputs.Button
	fwdBtn       *inputs.Button
	upBtn        *inputs.Button
	newFolderBtn *inputs.Button
	placesList   *inputs.Tree
	placesSrc    *inputs.SliceSource[Place]
	dirTree      *FileExplorer
	fileList     *inputs.Tree
	fileSrc      *inputs.SliceSource[FileEntry]
	fileIndex    map[inputs.RowKey]int // path key → fileEntries index
	hiddenChk    *inputs.Checkbox
	filterCombo  *inputs.ComboBox
	nameInput    *inputs.TextInput
	cancelBtn    *inputs.Button
	openBtn      *inputs.Button

	toolRow   *core.BaseWidget
	leftPane  *inputs.Container
	filterRow *core.BaseWidget

	fs           FS // non-nil: browsing an FS, no disk watcher
	dw           DirWatcher
	pendingMu    sync.Mutex
	pendingDirty bool

	accepted    bool // true: Hide came via accept(); suppress OnCancel
	initialized bool
	treeRoot    string // directory dirTree was last rooted at; Show re-roots on change
}

// NewOpenFileDialog builds the widget tree from Build() (the
// open_file_dialog.glimmer.go declaration) and wires its behaviour. Configure
// exported fields, then call Show(screenW, screenH).
//
// No-dead-controls rule lives here: refreshChrome removes inapplicable
// controls from the tree instead of disabling them; the Open button is
// the persistent commit affordance and enables via canAccept.
func NewOpenFileDialog(id string) *OpenFileDialog {
	d := &OpenFileDialog{
		Dialog:     dialogs.NewDialog(id),
		Title:      "Open",
		Mode:       DialogFilesOnly,
		Selection:  inputs.SelectionSingle,
		ReadDir:    DefaultReadDir,
		sortKey:    sortByName,
		sortAsc:    true,
		filterIdx:  -1,
		historyIdx: -1,
	}
	d.Dialog.SubscribeDismissed(d.handleDismiss)
	d.makeSources()
	d.Build()
	d.bindData()
	d.wire()
	// Populate the static chrome now so a constructed-but-never-shown dialog
	// (host document view, canvas preview) renders its full structure —
	// toolbar, panes, filter row — instead of bare headers. This single
	// function call seeds BOTH tables (places via rebuildPlaces, files via
	// applyFilterAndHidden over the current — still empty — entries). The
	// first Navigate reprunes everything per live state; entries still
	// require a Navigate or Show.
	d.Populate()
	return d
}

// wire resolves the widgets Build() declared — by their fixed ids — into
// the struct's fields and attaches the behaviour whose targets exist at
// construction time. It mirrors ColorPickerDialog.wire: structure is
// declarative, behaviour stays in Go because every handler closes over the
// dialog.
// makeSources creates the dialog's two in-memory row sources before Build
// so Build's // Data section can bind the tables to them through
// PlacesSource and FilesSource. Content still arrives later via Navigate
// and Populate, which republish rows through these same objects.
func (d *OpenFileDialog) makeSources() {
	d.placesSrc = &inputs.SliceSource[Place]{
		Key: func(p Place) inputs.RowKey { return placeKey(p) },
		Row: func(p Place) inputs.Row {
			return inputs.Row{Key: placeKey(p), Label: p.Label}
		},
	}
	d.fileSrc = &inputs.SliceSource[FileEntry]{
		Cols: []inputs.TreeColumn{
			{Title: "Name", Sortable: true, Resizable: true},
			{Title: "Size", Sortable: true, Resizable: true},
			{Title: "Modified", Sortable: true, Resizable: true},
		},
		Key: func(e FileEntry) inputs.RowKey { return inputs.RowKey(e.Path) },
		Row: func(e FileEntry) inputs.Row {
			// Column 0 carries the icon + name through the Tree's default
			// label cell (Label reads node.Label, the leading glyph reads
			// node.Icon); columns 1+ read the positional Texts slots. Keep
			// the trailing slash on directories so they still scan as
			// folders in the flat name column.
			name := e.displayName()
			if e.IsDir {
				name += "/"
			}
			size := ""
			if !e.IsDir {
				size = formatSize(e.Size)
			}
			return inputs.Row{
				Key:   inputs.RowKey(e.Path),
				Label: name,
				Icon:  defaultFileIconName(e, false),
				Texts: []string{"", size, e.Modified.Format("2006-01-02 15:04")},

				Dimmed: e.Dimmed,
			}
		},
	}
}

// bindData attaches the dialog's two tables to their row sources — the
// same functions the configure-data dialog offers as Function Call
// sources. Called once from Build; it is the single place these tables
// receive a source. Navigate and Populate only republish rows through the
// sources, they never replace them, so binding the same function in the
// wizard resolves to the identical source rather than an override.
func (d *OpenFileDialog) bindData() {
	id := d.ID()
	d.placesList = core.FindByID(d, id+".places").(*inputs.Tree)
	d.placesList.SetSource(d.PlacesSource())
	d.fileList = core.FindByID(d, id+".files").(*inputs.Tree)
	d.fileList.SetSource(d.FilesSource())
}

func (d *OpenFileDialog) wire() {
	id := d.ID()
	d.titleLabel = core.FindByID(d, id+".title").(*inputs.Label)

	d.pathInput = core.FindByID(d, id+".path").(*inputs.TextInput)
	d.pathInput.SubscribeSubmitted(d.handlePathSubmit)

	d.backBtn = core.FindByID(d, id+".back").(*inputs.Button)
	styleToolbarButton(d.backBtn, "Back", theme.IconArrowBack)
	d.backBtn.SubscribeClicked(func() { d.goBack() })

	d.fwdBtn = core.FindByID(d, id+".fwd").(*inputs.Button)
	styleToolbarButton(d.fwdBtn, "Forward", theme.IconArrowForward)
	d.fwdBtn.SubscribeClicked(func() { d.goForward() })

	d.upBtn = core.FindByID(d, id+".up").(*inputs.Button)
	styleToolbarButton(d.upBtn, "Up one level", theme.IconArrowUp)
	d.upBtn.SubscribeClicked(func() { d.goUp() })

	d.newFolderBtn = core.FindByID(d, id+".newdir").(*inputs.Button)
	styleToolbarButton(d.newFolderBtn, "New Folder", theme.IconCreateNewFolder)
	d.newFolderBtn.SubscribeClicked(func() { d.handleNewFolder() })

	d.searchInput = core.FindByID(d, id+".search").(*inputs.TextInput)
	d.searchInput.SubscribeChanged(func(text string) {
		d.searchQuery = strings.ToLower(strings.TrimSpace(text))
		d.applyFilterAndHidden()
		d.recomputeAcceptable()
		d.fileList.Repaint()
	})

	d.toolRow = core.FindByID(d, id+".toolRow").(*core.BaseWidget)

	d.placesList.SetCellFor(func(n *inputs.TreeNode) core.Widget {
		return inputs.NewLabel(id+".places.row."+n.Label, n.Label)
	})
	d.placesList.SubscribeSelectionChanged(func(n *inputs.TreeNode) {
		d.handlePlaceSelect(d.indexOfPlace(n))
	})

	d.dirTree = core.FindByID(d, id+".dirs").(*FileExplorer)
	// Show only directories on the left. Wraps the user-supplied ReadDir
	// each call so swapping d.ReadDir post-construction takes effect.
	d.dirTree.ReadDir = func(p string) ([]FileEntry, error) {
		entries, err := d.ReadDir(p)
		if err != nil {
			return nil, err
		}
		out := make([]FileEntry, 0, len(entries))
		for _, e := range entries {
			if e.IsDir {
				out = append(out, e)
			}
		}
		return out, nil
	}
	d.dirTree.OnContextMenu = nil // tree is passive nav, no right-click menu
	d.dirTree.SubscribeSelectionChanged(d.handleDirTreeSelect)

	d.leftPane = core.FindByID(d, id+".leftPane").(*inputs.Container)

	d.fileList.Selection = d.Selection
	// The file table keeps its granted height and scrolls internally
	// (OverflowAuto): without this it reports its full content height and
	// the pane clips the excess with no scrollbar. Stretch lets it take
	// the pane's remaining vertical space. Enforced here as well as in
	// Build so dialogs materialized before this default still scroll.
	d.fileList.OverflowY = inputs.OverflowAuto
	d.fileList.SetStretch(1, 1)
	// The file table's Name / Size / Modified headers are the Tree's own
	// column headers (sortable, with the sort caret the Tree paints on the
	// active column) — not a separate button strip above the table. A
	// header click cycles the column asc → desc and reports here; the
	// handler applies that order to fileEntries and republishes.
	d.fileList.SubscribeSortChanged(func(ev inputs.SortChangedEvent) {
		col, dir := ev.Column, ev.Dir
		d.sortAsc = dir != inputs.SortDesc
		d.userSorted = true
		switch col {
		case 1:
			d.sortKey = sortBySize
		case 2:
			d.sortKey = sortByModified
		default:
			d.sortKey = sortByName
		}
		d.sortEntries()
		d.rebindFileSource()
		d.fileList.Repaint()
	})
	d.fileList.SubscribeSelectionChanged(func(n *inputs.TreeNode) {
		d.handleFileSelect(d.indexOfFile(n))
	})
	d.fileList.SubscribeActivated(func(ev inputs.RowActivated) {
		d.activateFile(d.indexOfFile(ev.Node))
	})
	prevKey := d.fileList.OnKeyDown
	d.fileList.OnKeyDown = func(ev *core.KeyEvent) {
		switch ev.Key {
		case core.KeyBackspace:
			d.goUp()
			ev.Handled = true
			return
		case core.KeyEnter:
			d.accept()
			ev.Handled = true
			return
		}
		if prevKey != nil {
			prevKey(ev)
		}
	}

	body := core.FindByID(d, id+".body").(*inputs.Splitter)

	d.hiddenChk = core.FindByID(d, id+".hidden").(*inputs.Checkbox)
	d.hiddenChk.SubscribeChanged(func(_ []int) {
		d.ShowHidden = d.hiddenChk.Selected[0]
		d.applyFilterAndHidden()
		d.recomputeAcceptable()
		d.fileList.Repaint()
	})

	d.filterCombo = core.FindByID(d, id+".filter").(*inputs.ComboBox)
	d.filterCombo.SubscribeChanged(func(ev inputs.ComboChangeEvent) {
		d.filterIdx = ev.Index
		d.applyFilterAndHidden()
		d.recomputeAcceptable()
		d.fileList.Repaint()
	})

	d.filterRow = core.FindByID(d, id+".filterRow").(*core.BaseWidget)

	d.nameInput = core.FindByID(d, id+".name").(*inputs.TextInput)
	d.nameInput.SubscribeChanged(func(_ string) { d.recomputeAcceptable() })
	d.nameInput.SubscribeSubmitted(func() { d.accept() })

	d.cancelBtn = core.FindByID(d, id+".cancel").(*inputs.Button)
	d.cancelBtn.SubscribeClicked(func() { d.Dialog.Close() })

	d.openBtn = core.FindByID(d, id+".open").(*inputs.Button)
	d.openBtn.SubscribeClicked(func() { d.accept() })

	rootContainer := core.FindByID(d, id+".root").(*inputs.Container)

	// Chrome sizing and the search adornment live here, not in Build, by
	// design: the host has no per-instance min/preferred overrides
	// (sizing is Fixed or Stretch; intrinsics belong to the widget), so
	// these runtime-owned values stay in Go where a host save cannot
	// silently fork them.
	d.searchInput.SetLeadingIcon(theme.IconSearch)
	d.searchInput.SetMinSize(180, 0)
	body.SetMinSize(480, 280)
	rootContainer.SetPreferredSize(720, 500)
	rootContainer.SetMinSize(560, 400)
	// The embedded Dialog reserves no bottom margin for a content-owned
	// action row (its footer band only exists for Dialog Actions): without
	// this the Cancel / Open row sits flush against the dialog's bottom
	// edge while the other three sides keep the dialog Padding. A
	// bottom-only style padding on the content root insets the row by
	// exactly the side margin. The merge keeps the other three sides at
	// the Plain variant's zero (a Box merges wholesale, and the fallback
	// here is all-zero, so only Bottom lands).
	rootContainer.SetStyle(&render.Style{Padding: render.Box{Bottom: d.Padding}})
}

// Show prepares the dialog state and reveals it. Calls Dialog.Show under the
// hood; safe to invoke repeatedly (re-uses the existing widget tree and
// reseeds state from the configuration fields).
// OpenForShot opens the dialog for a picture tool at the resting open
// frame. It delegates to Show, the same call live code uses.
func (d *OpenFileDialog) OpenForShot(screenW, screenH int) {
	d.Show(screenW, screenH)
}

var _ catalog.ShotOpener = (*OpenFileDialog)(nil)

func (d *OpenFileDialog) Show(screenW, screenH int) {
	if d.ReadDir == nil {
		d.ReadDir = DefaultReadDir
	}
	d.titleLabel.Text = d.Title
	d.fileList.Selection = d.Selection
	d.accepted = false
	d.searchQuery = ""
	if d.searchInput != nil {
		d.searchInput.SetText("")
	}

	d.Populate()

	start := d.InitialDir
	if start == "" {
		switch home, err := os.UserHomeDir(); {
		case d.fs != nil:
			start = "/" // the FS's root; the host's home is not in its namespace
		case err == nil:
			start = home
		default:
			start = "."
		}
	}
	// One spelling for the tree root and the history alike: slash-clean for
	// an FS, host-clean on disk.
	start = d.cleanPath(start)
	d.history = nil
	d.historyIdx = -1

	// Re-root the left tree when the seed directory changed between Shows;
	// otherwise a reused dialog keeps navigating a stale tree.
	if !d.initialized || d.treeRoot != start {
		d.dirTree.SetRoot(start)
		d.treeRoot = start
		d.initialized = true
	}

	d.Navigate(start)

	if d.DefaultName != "" {
		d.nameInput.SetText(d.DefaultName)
	}
	d.recomputeAcceptable()

	d.Dialog.Show(screenW, screenH)
	dispatch.SetFocus(d.nameInput)
}

// Populate reseeds the picker's listed chrome — places rows, filter options,
// hidden checkbox — from its configuration fields, and repopulates BOTH
// tables: the places list from Places and the files list from the current
// entries through the active hidden/filter/search/sort pipeline. Show calls
// this as part of opening; call it directly to fill a picker that renders
// without opening (a host preview through DesignMode). It touches no
// history, tree root, or overlay state.
func (d *OpenFileDialog) Populate() {
	d.rebuildPlaces()
	d.rebuildFilters()
	d.rebuildHiddenCheckbox()
	d.applyFilterAndHidden()
	d.refreshChrome()
	d.recomputeAcceptable()
	d.fileList.Repaint()
}

// PlacesSource is the row source for the places table: one row per Place
// shortcut. It returns inputs.DataSource so the configure-data dialog
// discovers it by the func() inputs.DataSource signature and can bind a
// Tree to it.
func (d *OpenFileDialog) PlacesSource() inputs.DataSource {
	if d.placesSrc == nil {
		return nil
	}
	return d.placesSrc
}

// FilesSource is the row source for the files table: the post-hidden,
// post-filter, post-sort view of the current directory. Same discovery
// contract as PlacesSource.
func (d *OpenFileDialog) FilesSource() inputs.DataSource {
	if d.fileSrc == nil {
		return nil
	}
	return d.fileSrc
}

// PlacesSourceColumns is the column layout the places source advertises
// and, by naming convention, the *design-time* schema the binding wizard
// reads for its Columns step. Keep the body a plain
// `return []inputs.TreeColumn{ … }` literal so the AST scan
// (projectmethods.ScanRowSourceColumns) can extract Title without running
// the code. The table renders as a single-column List, so it declares one
// positional column.
func (d *OpenFileDialog) PlacesSourceColumns() []inputs.TreeColumn {
	return []inputs.TreeColumn{
		{Title: "Place"},
	}
}

// FilesSourceColumns mirrors PlacesSourceColumns for the files table: one
// positional column per table column (Name, Size, Modified), same
// literal-body convention for the AST scan. Keep this in step with the
// Cols makeSources advertises — SetSource adopts those at bind time, and
// the wizard reads these.
func (d *OpenFileDialog) FilesSourceColumns() []inputs.TreeColumn {
	return []inputs.TreeColumn{
		{Title: "Name"},
		{Title: "Size"},
		{Title: "Modified"},
	}
}

// errAsyncFS reports an FS whose ReadDir did not complete synchronously.
var errAsyncFS = errors.New("files: OpenFileDialog needs a synchronous FS")

// SetFS makes the dialog browse fsys instead of the host disk. DefaultReadDir
// stays the default loader (disk lives in the host, not here); SetFS is the
// seam for any other backend. ReadDir is replaced by a synchronous adapter, so
// fsys must complete ReadDir before returning (MemFS does); a backend whose
// done fires later is reported as a read error rather than blocking the UI
// goroutine. Passing nil restores DefaultReadDir and the disk watcher. Call
// before Show; paths are the FS's slash-separated absolute paths.
func (d *OpenFileDialog) SetFS(fsys FS) {
	d.fs = fsys
	d.userSorted = false
	if d.dw != nil {
		d.dw.Stop()
		d.dw = nil
	}
	if fsys == nil {
		d.ReadDir = DefaultReadDir
		return
	}
	d.ReadDir = func(path string) ([]FileEntry, error) {
		var (
			entries []FileEntry
			rerr    error
			fired   bool
		)
		fsys.ReadDir(path, "", func(e []FileEntry, err error) {
			entries, rerr, fired = e, err, true
		})
		if !fired {
			return nil, errAsyncFS
		}
		return entries, rerr
	}
}

// The dialog's path arithmetic follows the active backend, as FileExplorer's
// does: an FS given to SetFS speaks slash-separated paths whatever the host
// OS (so the path package), the disk-backed dialog speaks host paths (so
// filepath, \ on Windows). Every clean, join, split and absolute test on a
// directory path goes through these.

func (d *OpenFileDialog) cleanPath(p string) string {
	if d.fs != nil {
		return path.Clean(p)
	}
	return filepath.Clean(p)
}

func (d *OpenFileDialog) dirOf(p string) string {
	if d.fs != nil {
		return path.Dir(p)
	}
	return filepath.Dir(p)
}

func (d *OpenFileDialog) joinPath(dir, name string) string {
	if d.fs != nil {
		return path.Join(dir, name)
	}
	return filepath.Join(dir, name)
}

func (d *OpenFileDialog) isAbs(p string) bool {
	if d.fs != nil {
		return strings.HasPrefix(p, "/")
	}
	return filepath.IsAbs(p)
}

// statPath reports the entry at p: os.Stat on disk, and for an FS the
// listing of p's parent (FS has no Stat), with the root directory itself
// always present. The entry's Path is p.
func (d *OpenFileDialog) statPath(p string) (FileEntry, bool) {
	if d.fs == nil {
		info, err := os.Stat(p)
		if err != nil {
			return FileEntry{}, false
		}
		return FileEntry{
			Path:     p,
			Name:     filepath.Base(p),
			IsDir:    info.IsDir(),
			Size:     info.Size(),
			Modified: info.ModTime(),
		}, true
	}
	p = path.Clean(p)
	if p == "/" {
		return FileEntry{Path: p, Name: "/", IsDir: true}, true
	}
	entries, err := d.ReadDir(path.Dir(p))
	if err != nil {
		return FileEntry{}, false
	}
	for _, e := range entries {
		if e.Name == path.Base(p) {
			e.Path = p
			return e, true
		}
	}
	return FileEntry{}, false
}

// Dispose stops the fsnotify goroutine and releases the embedded FileExplorer
// watcher. Idempotent. Callers must invoke this when removing the dialog; it
// does not hide it — Close (promoted from Dialog) is the hide.
func (d *OpenFileDialog) Dispose() {
	if d.dw != nil {
		d.dw.Stop()
	}
	if d.dirTree != nil {
		d.dirTree.Close()
	}
}

// CurrentDir returns the directory whose contents are shown in the right pane.
func (d *OpenFileDialog) CurrentDir() string { return d.currentDir }

// Navigate switches the right pane to path and pushes onto the back/forward
// history. Does not update the left tree's root.
func (d *OpenFileDialog) Navigate(p string) {
	clean := d.cleanPath(p)
	if d.historyIdx >= 0 && d.historyIdx < len(d.history)-1 {
		d.history = d.history[:d.historyIdx+1]
	}
	if d.historyIdx < 0 || d.history[d.historyIdx] != clean {
		d.history = append(d.history, clean)
		d.historyIdx = len(d.history) - 1
	}
	d.loadDir(clean)
	d.refreshChrome()
}

func (d *OpenFileDialog) loadDir(dir string) {
	d.currentDir = dir
	d.pathInput.SetText(dir)
	d.pathInput.SetError(false)

	entries, err := d.ReadDir(dir)
	if err != nil {
		// A failed read used to surface as a bare empty pane under a
		// healthy-looking path — indistinguishable from an empty folder.
		// Flag the path field so the failure reads as a failure.
		d.allEntries = nil
		d.pathInput.SetError(true)
		d.pathInput.SetErrorText("Cannot read directory")
	} else {
		d.allEntries = entries
	}
	d.applyFilterAndHidden()
	d.fileList.ClearSelection()
	d.nameInput.SetText("")
	d.nameInput.SetError(false)

	d.switchWatcher(dir)
	d.recomputeAcceptable()
	d.fileList.Repaint()
}

// applyFilterAndHidden recomputes fileEntries from allEntries and
// republishes them through the file list's source.
func (d *OpenFileDialog) applyFilterAndHidden() {
	// Full slice expression: appending reallocates instead of clobbering
	// allEntries' backing array, which out would otherwise alias.
	out := d.allEntries[:0:0]
	for _, e := range d.allEntries {
		if !d.ShowHidden && strings.HasPrefix(e.Name, ".") {
			continue
		}
		if !d.matchesFilter(e) {
			continue
		}
		out = append(out, e)
	}
	d.fileEntries = out
	d.sortEntries()
	d.rebindFileSource()
}

// rebindFileSource publishes the rebuilt fileEntries through the file
// list's source: same order, keyed by path. A Reload preserves the
// selection of rows whose keys survived (rename-proof cheaply: same path
// still selected), so navigate / filter / sort / fsnotify refresh all
// share this one call instead of rebuilding TreeNode rows by hand.
//
// A Reload also mints fresh nodes and drops the cell cache, so the new
// cells have no bounds until something lays the tree out again — and
// between frames nothing does when the content height is unchanged (the
// dialog only re-lays-out on a height change). Without the in-place layout
// below, every background refresh on a busy folder leaves headers and
// selection washes painting (they need no cells) while all rows go blank.
// Laying the table out in its current bounds keeps every republish
// paintable; skipped before the first layout (zero bounds) where there is
// nothing to preserve yet.
func (d *OpenFileDialog) rebindFileSource() {
	// Before the reload: the Tree sorts by its header state as it pages.
	d.syncSortIndicator()
	d.fileSrc.Items = d.fileEntries
	d.fileIndex = make(map[inputs.RowKey]int, len(d.fileEntries))
	for i, e := range d.fileEntries {
		d.fileIndex[inputs.RowKey(e.Path)] = i
	}
	d.fileSrc.Reload()
	if b := d.fileList.Bounds(); b.W > 0 && b.H > 0 {
		d.fileList.Layout(b)
	}
}

func (d *OpenFileDialog) matchesFilter(e FileEntry) bool {
	// The search box matches what is shown; type patterns match the Name.
	if d.searchQuery != "" && !strings.Contains(strings.ToLower(e.displayName()), d.searchQuery) {
		return false
	}
	// Directories always match — users need to descend regardless of filter.
	if e.IsDir {
		return true
	}
	if d.filterIdx < 0 || d.filterIdx >= len(d.Filters) {
		return true
	}
	patterns := d.Filters[d.filterIdx].Patterns
	if len(patterns) == 0 {
		return true
	}
	for _, p := range patterns {
		if ok, err := filepath.Match(strings.ToLower(p), strings.ToLower(e.Name)); err == nil && ok {
			return true
		}
	}
	return false
}

// keepsListingOrder reports whether the list shows the current directory as
// the FS served it: the FS is Ordered there and no column sort was picked.
func (d *OpenFileDialog) keepsListingOrder() bool {
	return !d.userSorted && d.fs != nil && listingOrdered(d.fs, d.currentDir)
}

func (d *OpenFileDialog) sortEntries() {
	if d.keepsListingOrder() {
		return
	}
	sort.SliceStable(d.fileEntries, func(i, j int) bool {
		a, b := d.fileEntries[i], d.fileEntries[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		var less bool
		switch d.sortKey {
		case sortBySize:
			less = a.Size < b.Size
		case sortByModified:
			less = a.Modified.Before(b.Modified)
		default:
			less = strings.ToLower(a.displayName()) < strings.ToLower(b.displayName())
		}
		if !d.sortAsc {
			less = !less
		}
		return less
	})
}

func (d *OpenFileDialog) toggleSort(key fileSortKey) {
	unsorted := d.keepsListingOrder()
	d.userSorted = true
	if d.sortKey == key && !unsorted {
		d.sortAsc = !d.sortAsc
	} else {
		d.sortKey = key
		d.sortAsc = true
	}
	d.sortEntries()
	// The sort reorders fileEntries in place, so rebuild the path-to-index
	// map and republish: without this, clicks after a header sort resolve
	// through the pre-sort index and hit the wrong file. Reload preserves
	// the selection of surviving rows by key.
	d.rebindFileSource()
	d.syncSortIndicator()
	d.fileList.Repaint()
}

// syncSortIndicator mirrors the dialog sort state onto the file table's
// header: the Tree paints its own sort caret on the active sortable column,
// so this only sets which column and direction are active. Header clicks
// arrive through OnSortChanged (which sets the same state from the Tree
// side); programmatic sorts (toggleSort) land here.
func (d *OpenFileDialog) syncSortIndicator() {
	col := 0
	switch d.sortKey {
	case sortBySize:
		col = 1
	case sortByModified:
		col = 2
	}
	dir := inputs.SortAsc
	if !d.sortAsc {
		dir = inputs.SortDesc
	}
	if d.keepsListingOrder() {
		col, dir = -1, inputs.SortNone
	}
	if d.fileList != nil {
		d.fileList.SortColumn, d.fileList.SortDir = col, dir
	}
}

func formatSize(n int64) string {
	const k = 1024
	switch {
	case n < k:
		return fmt.Sprintf("%d B", n)
	case n < k*k:
		return fmt.Sprintf("%.1f KB", float64(n)/k)
	case n < k*k*k:
		return fmt.Sprintf("%.1f MB", float64(n)/(k*k))
	default:
		return fmt.Sprintf("%.1f GB", float64(n)/(k*k*k))
	}
}

func (d *OpenFileDialog) handleFileSelect(idx int) {
	if idx < 0 || idx >= len(d.fileEntries) {
		return
	}
	e := d.fileEntries[idx]
	d.nameInput.SetText(e.Name)
	d.nameInput.SetError(false)
	d.recomputeAcceptable()
}

// activateFile is the Enter / double-click handler: descend on a directory,
// accept on a file.
func (d *OpenFileDialog) activateFile(idx int) {
	if idx < 0 || idx >= len(d.fileEntries) {
		return
	}
	e := d.fileEntries[idx]
	if e.IsDir {
		d.Navigate(e.Path)
		return
	}
	d.accept()
}

// indexOfFile maps a fileList node back to its fileEntries index via the
// row's path key, or -1 when n isn't a live file row. Used by every
// callback that receives a *TreeNode and needs the underlying FileEntry.
func (d *OpenFileDialog) indexOfFile(n *inputs.TreeNode) int {
	if d.fileIndex == nil {
		return -1
	}
	if i, ok := d.fileIndex[d.fileList.RowKeyOf(n)]; ok {
		return i
	}
	return -1
}

// placeKey is the places source's row identity: label plus path. Paths
// alone don't identify a row — two shortcuts may point at the same
// directory under different names, and keying by path collapsed them into
// one row that also misrouted clicks to the first match.
func placeKey(p Place) inputs.RowKey {
	return inputs.RowKey(p.Label + "\x00" + p.Path)
}

// indexOfPlace mirrors indexOfFile for the places list.
func (d *OpenFileDialog) indexOfPlace(n *inputs.TreeNode) int {
	key := d.placesList.RowKeyOf(n)
	for i, p := range d.Places {
		if placeKey(p) == key {
			return i
		}
	}
	return -1
}

// FileNodeAt returns the live fileList node for fileEntries[idx], or nil
// when that row hasn't paged in. Tests and hosts use this instead of
// holding node pointers across rebuilds — pointers churn, keys don't.
func (d *OpenFileDialog) FileNodeAt(idx int) *inputs.TreeNode {
	if idx < 0 || idx >= len(d.fileEntries) {
		return nil
	}
	key := inputs.RowKey(d.fileEntries[idx].Path)
	for _, n := range d.fileList.VisibleNodes() {
		if d.fileList.RowKeyOf(n) == key {
			return n
		}
	}
	return nil
}

func (d *OpenFileDialog) handleDirTreeSelect(n *inputs.TreeNode) {
	if n == nil {
		return
	}
	if e, ok := d.dirTree.entryFor(n); ok && e.IsDir {
		if e.Path != d.currentDir {
			d.Navigate(e.Path)
		}
	}
}

func (d *OpenFileDialog) handlePlaceSelect(idx int) {
	if idx < 0 || idx >= len(d.Places) {
		return
	}
	d.Navigate(d.Places[idx].Path)
}

func (d *OpenFileDialog) handlePathSubmit() {
	target := strings.TrimSpace(d.pathInput.Text())
	if target == "" {
		return
	}
	if !d.isAbs(target) && d.fs != nil {
		target = d.joinPath(d.currentDir, target)
	}
	if e, ok := d.statPath(target); !ok || !e.IsDir {
		d.pathInput.SetError(true)
		d.pathInput.SetErrorText("No such directory")
		d.pathInput.Repaint()
		return
	}
	d.Navigate(target)
}

func (d *OpenFileDialog) goBack() {
	if d.historyIdx <= 0 {
		return
	}
	d.historyIdx--
	d.loadDir(d.history[d.historyIdx])
	d.refreshChrome()
}

func (d *OpenFileDialog) goForward() {
	if d.historyIdx >= len(d.history)-1 {
		return
	}
	d.historyIdx++
	d.loadDir(d.history[d.historyIdx])
	d.refreshChrome()
}

func (d *OpenFileDialog) goUp() {
	parent := d.dirOf(d.currentDir)
	if parent == d.currentDir {
		return
	}
	d.Navigate(parent)
}

func (d *OpenFileDialog) handleNewFolder() {
	if d.OnCreateDir == nil {
		return
	}
	name := strings.TrimSpace(d.nameInput.Text())
	if name == "" {
		name = "new folder"
	}
	// Best-effort create: when the name is taken the folder already
	// exists, and selecting it below is still the right outcome (the
	// previous early-return left the user staring at an unchanged list).
	_ = d.OnCreateDir(d.currentDir, name)
	d.loadDir(d.currentDir)
	d.selectFileByName(name)
}

// selectFileByName selects the row with the given basename, scrolls it
// into view, and puts its name in the filename field with the text
// selected — so a just-created folder is visible and its name is one
// keystroke away from being replaced. No-op when no row matches (a name
// with separators, or a create that truly failed).
func (d *OpenFileDialog) selectFileByName(name string) {
	idx := -1
	for i, e := range d.fileEntries {
		if e.Name == name {
			idx = i
			break
		}
	}
	if idx < 0 {
		for i, e := range d.fileEntries {
			if strings.EqualFold(e.Name, name) {
				idx = i
				break
			}
		}
	}
	if idx < 0 {
		return
	}
	n := d.FileNodeAt(idx)
	if n == nil {
		return
	}
	d.fileList.ClearSelection()
	d.fileList.Select(n)
	d.handleFileSelect(idx)
	d.nameInput.SelectAll()
	dispatch.SetFocus(d.nameInput)
	d.scrollFileIntoView(idx)
	d.fileList.Repaint()
}

// scrollFileIntoView centers fileEntries[idx]'s row in the file table's
// viewport, clamped to the scroll range. No-op when the row is already
// fully visible or the table has no viewport yet.
func (d *OpenFileDialog) scrollFileIntoView(idx int) {
	if idx < 0 || idx >= len(d.fileEntries) {
		return
	}
	n := d.FileNodeAt(idx)
	if n == nil {
		return
	}
	row := -1
	for i, v := range d.fileList.VisibleNodes() {
		if v == n {
			row = i
			break
		}
	}
	if row < 0 {
		return
	}
	cy, ok := d.fileList.RowCenterY(row)
	if !ok {
		return
	}
	fl := d.fileList
	top := fl.HeaderTop()
	vh := fl.Bounds().H - (top - fl.Bounds().Y) - fl.HeaderHeightPx() - fl.RowOffset
	if vh <= 0 {
		return
	}
	// RowCenterY is absolute (it already bakes in Bounds().Y and the
	// current ScrollY); strip those back out for the content offset.
	content := cy - top - fl.HeaderHeightPx() - fl.RowOffset + fl.ScrollY
	half := fl.RowHeightPx() / 2
	if rowTop, rowBot := content-half, content+half; rowTop >= fl.ScrollY && rowBot <= fl.ScrollY+vh {
		return
	}
	target := content - vh/2
	if max := fl.TotalRowsHeight() - vh; max > 0 {
		if target < 0 {
			target = 0
		}
		if target > max {
			target = max
		}
	} else {
		target = 0
	}
	fl.SetScrollOffset(fl.ScrollX, target)
}

func (d *OpenFileDialog) recomputeAcceptable() {
	d.openBtn.SetEnabled(d.canAccept())
}

func (d *OpenFileDialog) canAccept() bool {
	sel := d.selectedEntries()
	if d.Selection == inputs.SelectionSingle && len(sel) > 1 {
		return false
	}
	if len(sel) > 0 {
		for _, e := range sel {
			if !d.modePermits(e) {
				return false
			}
		}
		return true
	}
	if name := strings.TrimSpace(d.nameInput.Text()); name != "" {
		if e, ok := d.resolveTypedName(name); ok && d.modePermits(e) {
			return true
		}
	}
	// DirsOnly with no selection and no typed name accepts the current
	// directory itself: the dialog opens rooted at InitialDir with
	// nothing selected, and that directory is a valid choice.
	if d.Mode == DialogDirsOnly {
		if e, ok := d.currentDirEntry(); ok && d.modePermits(e) {
			return true
		}
	}
	return false
}

func (d *OpenFileDialog) modePermits(e FileEntry) bool {
	switch d.Mode {
	case DialogDirsOnly:
		return e.IsDir
	case DialogFilesOnly:
		return !e.IsDir
	default:
		return true
	}
}

// currentDirEntry stats the dialog's current directory for the
// no-selection DirsOnly accept path. False when it is unset or gone.
func (d *OpenFileDialog) currentDirEntry() (FileEntry, bool) {
	if d.currentDir == "" {
		return FileEntry{}, false
	}
	e, ok := d.statPath(d.currentDir)
	if !ok || !e.IsDir {
		return FileEntry{}, false
	}
	e.Size = 0
	return e, true
}

func (d *OpenFileDialog) resolveTypedName(name string) (FileEntry, bool) {
	full := name
	if !d.isAbs(full) {
		full = d.joinPath(d.currentDir, full)
	}
	return d.statPath(full)
}

func (d *OpenFileDialog) selectedEntries() []FileEntry {
	if d.fileList.SelectionCount() == 0 {
		return nil
	}
	idxs := make([]int, 0, d.fileList.SelectionCount())
	for _, n := range d.fileList.SelectedNodes() {
		if i := d.indexOfFile(n); i >= 0 {
			idxs = append(idxs, i)
		}
	}
	sort.Ints(idxs)
	out := make([]FileEntry, 0, len(idxs))
	for _, i := range idxs {
		out = append(out, d.fileEntries[i])
	}
	return out
}

func (d *OpenFileDialog) accept() {
	sel := d.selectedEntries()
	if len(sel) == 0 {
		if name := strings.TrimSpace(d.nameInput.Text()); name != "" {
			if e, ok := d.resolveTypedName(name); ok {
				sel = []FileEntry{e}
			} else {
				d.nameInput.SetError(true)
				d.nameInput.SetErrorText("No such file")
				d.nameInput.Repaint()
				return
			}
		}
	}
	if len(sel) == 0 && d.Mode == DialogDirsOnly {
		// No selection and no typed name: accept the current directory,
		// mirroring canAccept so the enabled button always fires.
		if e, ok := d.currentDirEntry(); ok {
			sel = []FileEntry{e}
		}
	}
	if len(sel) == 0 {
		return
	}
	for _, e := range sel {
		if !d.modePermits(e) {
			return
		}
	}
	if d.Selection == inputs.SelectionSingle && len(sel) > 1 {
		return
	}
	d.accepted = true
	if d.OnAccept != nil {
		d.OnAccept(sel)
	}
	d.Dialog.Close()
}

// handleDismiss runs on every Hide. We tee Cancel/ESC paths to OnCancel
// and accepted paths to nothing extra (OnAccept already fired in accept()).
func (d *OpenFileDialog) handleDismiss() {
	if d.accepted {
		d.accepted = false
		return
	}
	if d.OnCancel != nil {
		d.OnCancel()
	}
}

func (d *OpenFileDialog) rebuildPlaces() {
	d.placesSrc.Items = d.Places
	d.placesSrc.Reload()
	d.placesList.ClearSelection()
}

func (d *OpenFileDialog) rebuildFilters() {
	opts := make([]string, len(d.Filters))
	for i, f := range d.Filters {
		opts[i] = f.Label
	}
	d.filterCombo.SetOptions(opts)
	if len(opts) == 0 {
		d.filterIdx = -1
	} else if d.filterIdx < 0 || d.filterIdx >= len(opts) {
		d.filterIdx = 0
		d.filterCombo.Selected = 0
	}
}

func (d *OpenFileDialog) rebuildHiddenCheckbox() {
	if d.ShowHidden {
		d.hiddenChk.Selected = map[int]bool{0: true}
	} else {
		d.hiddenChk.Selected = map[int]bool{}
	}
}

// resetRow empties row: a kept widget is detached so it can be re-attached
// (it lives for the dialog's lifetime), while any transient child (a spacer)
// is removed terminally.
func resetRow(row interface {
	Children() []core.Widget
	DetachChild(core.Widget)
	RemoveChild(core.Widget)
}, keep ...core.Widget) {
	for _, ch := range append([]core.Widget(nil), row.Children()...) {
		kept := false
		for _, k := range keep {
			if k != nil && ch == k {
				kept = true
				break
			}
		}
		if kept {
			row.DetachChild(ch)
		} else {
			row.RemoveChild(ch)
		}
	}
}

// refreshChrome rebuilds toolRow / leftPane / filterRow children to enforce
// the "no dead controls" rule: we hide (remove from tree) any control whose
// precondition isn't met for the current state.
func (d *OpenFileDialog) refreshChrome() {
	// Toolbar.
	resetRow(d.toolRow, d.backBtn, d.fwdBtn, d.upBtn, d.searchInput, d.newFolderBtn)
	if d.historyIdx > 0 {
		d.toolRow.AddChild(d.backBtn)
	}
	if d.historyIdx >= 0 && d.historyIdx < len(d.history)-1 {
		d.toolRow.AddChild(d.fwdBtn)
	}
	// currentDir == "" means never navigated (bare construction): no Up —
	// its parent would resolve to "." and offer a dead control.
	if d.currentDir != "" {
		if parent := d.dirOf(d.currentDir); parent != d.currentDir {
			d.toolRow.AddChild(d.upBtn)
		}
	}
	d.toolRow.AddChild(inputs.NewSpacer(d.ID() + ".toolSpacer"))
	d.toolRow.AddChild(d.searchInput)
	if d.OnCreateDir != nil {
		d.toolRow.AddChild(d.newFolderBtn)
	}

	// Left pane: Places (if any) above the dirTree.
	resetRow(d.leftPane, d.placesList, d.dirTree)
	if len(d.Places) > 0 {
		d.placesList.SetMinSize(0, len(d.Places)*d.placesList.RowHeightPx())
		d.leftPane.AddChild(d.placesList)
	}
	d.leftPane.AddChild(d.dirTree)

	// Filter row.
	resetRow(d.filterRow, d.hiddenChk, d.filterCombo)
	d.filterRow.AddChild(d.hiddenChk)
	d.filterRow.AddChild(inputs.NewSpacer(d.ID() + ".filterSpacer"))
	if len(d.Filters) > 0 {
		d.filterRow.AddChild(d.filterCombo)
	}

	d.syncSortIndicator()
	d.toolRow.Repaint()
	d.leftPane.Repaint()
	d.filterRow.Repaint()
	d.fileList.Repaint()
}

// switchWatcher moves the fsnotify watch from the old currentDir to path so
// the right pane refreshes when files change under it. Best-effort: on
// fsnotify init failure the dialog still works without live refresh.
func (d *OpenFileDialog) switchWatcher(path string) {
	if d.fs != nil {
		return // FS paths are not disk paths; nothing to fsnotify
	}
	if d.dw == nil {
		d.dw = newDirWatcher(func(string) {
			d.pendingMu.Lock()
			d.pendingDirty = true
			d.pendingMu.Unlock()
		})
	}
	d.dw.SwitchTo(path)
}

// Update is called per frame by MainWindow's update loop. Drains the
// fsnotify dirty flag staged by the dirWatcher goroutine and re-reads
// currentDir on the UI thread.
func (d *OpenFileDialog) Update() {
	d.pendingMu.Lock()
	dirty := d.pendingDirty
	d.pendingDirty = false
	d.pendingMu.Unlock()
	if !dirty {
		return
	}
	d.refreshCurrentDir()
}

// refreshCurrentDir re-reads the current directory while preserving the
// user's typed filename. Selection of surviving rows is preserved by the
// source Reload (keyed by path), so no manual name bookkeeping.
func (d *OpenFileDialog) refreshCurrentDir() {
	entries, err := d.ReadDir(d.currentDir)
	if err != nil {
		return
	}
	d.allEntries = entries
	d.applyFilterAndHidden()
	d.recomputeAcceptable()
	d.fileList.Repaint()
}
