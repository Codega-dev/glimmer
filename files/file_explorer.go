package files

import (
	"image"
	"sync"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// toolbarH is the height of the FileExplorer icon-button toolbar
// strip. The strip is only reserved when a creation handler is wired (see
// toolbarHeight); otherwise the rows start at the frame top.
func toolbarH() int { return theme.Active().Tokens.Space(7) }

// toolbarBtnSize is the laid-out square size of a FileExplorer toolbar button.
func toolbarBtnSize() int { return theme.Active().Tokens.Space(6) }

// toolbarHeight reports the strip height reserved above the rows: toolbarH
// when a creation handler is wired (so the add-file / add-folder buttons have
// somewhere to sit) and HideToolbar is off, else 0. Handlers are wired after construction (by SetFS
// or by the host), so callers must read this after Layout, not cache it from
// NewFileExplorer.
func (fe *FileExplorer) toolbarHeight() int {
	if fe.showsNewFile() || fe.showsNewFolder() {
		return toolbarH()
	}
	return 0
}

// showsNewFile and showsNewFolder report whether the strip has the button.
func (fe *FileExplorer) showsNewFile() bool   { return fe.OnNewFile != nil && !fe.HideToolbar }
func (fe *FileExplorer) showsNewFolder() bool { return fe.OnNewFolder != nil && !fe.HideToolbar }

// newToolbarButton builds a dense icon button for the FileExplorer toolbar: an
// icon resolved from the active theme at the small (16dp) icon size, with the
// hover text as the button's Tooltip (hover text and accessible name) set via
// SetTooltip. Composing inputs.Button gives the Material 3 state-layer, focus
// ring, and theme reactivity for free.
func newToolbarButton(id, tooltip, iconName string) *inputs.Button {
	b := inputs.NewButton(id, "")
	b.SetVariant(theme.ButtonIcon)
	styleToolbarButton(b, tooltip, iconName)
	return b
}

// styleToolbarButton applies the dense toolbar dressing — start icon,
// 16dp glyph, flat tint, hover text as the button's Tooltip (hover text and
// accessible name) set via SetTooltip — to a button Build() declared.
// OpenFileDialog's toolbar shares it: its buttons are declared in
// open_file_dialog.glimmer.go (which can't call the unexported constructor)
// and dressed here in wire().
func styleToolbarButton(b *inputs.Button, tooltip, iconName string) {
	b.SetStartIcon(iconName)
	size := theme.Active().Tokens.Space(theme.IconUnitSm)
	b.SetIconSize(size)
	// Flat tint so the toolbar icons render as OnSurfaceVariant at rest
	// (the Material 3 standard for icon buttons sitting on a chrome strip) rather
	// than the Primary tint that the default ButtonText variant applies.
	// Keeps the FileExplorer toolbar consistent with the editor toolbar's
	// dense icon row — both read as monochrome glyphs against the surface,
	// not as a row of brand-coloured affordances.
	b.SetFlat(true)
	b.SetTooltip(tooltip)
}

// fileExplorerRow is the per-row cell widget: an optional 16x16 icon
// (resolved through FileExplorer.IconFor) followed by the label. Lives
// here rather than as a generic glimmer widget because the icon-vs-no-
// icon resolution is FileExplorer-specific.
type fileExplorerRow struct {
	*core.BaseWidget
	fe   *FileExplorer
	node *inputs.TreeNode
}

func newFileExplorerRow(fe *FileExplorer, node *inputs.TreeNode) *fileExplorerRow {
	r := &fileExplorerRow{
		BaseWidget: core.NewBaseWidget(fe.ID() + ".row." + node.Label),
		fe:         fe,
		node:       node,
	}
	r.SetStretch(1, 0)
	return r
}

func (r *fileExplorerRow) Measure(c render.Constraints) render.Size {
	return r.ClampToHints(render.Size{W: 100, H: r.fe.RowHeightPx()}, c)
}

func (r *fileExplorerRow) Layout(rect render.Rect) {
	r.SetBounds(rect)
}

func (r *fileExplorerRow) Draw(s canvas.Surface) {
	b := r.Bounds()
	if b.W == 0 || b.H == 0 {
		return
	}
	tk := theme.Active().Tokens
	x := b.X
	iconSize := tk.Space(theme.IconUnitSm)
	iconGap := tk.Space(1)
	if iconGap == 0 {
		iconGap = 4 // conformance:ignore custom-spacing -- fixed 4px fallback keeps the icon gap when the theme grid is zero
	}
	// Resolve the row's leading icon: a custom IconFor wins; otherwise the
	// built-in default by kind (folder / folder_open / document). The slot is
	// reserved whenever an icon source applies so labels stay aligned.
	entry, haveEntry := r.fe.entryFor(r.node)
	var icon image.Image
	if r.fe.HideIcons {
		// No icon, and no slot below.
	} else if r.fe.IconFor != nil {
		icon = r.fe.IconFor(entry, r.node.Expanded)
	} else if haveEntry {
		icon = theme.Active().ResolveIcon(defaultFileIconName(entry, r.node.Expanded), iconSize)
	}
	if icon != nil {
		bw, bh := icon.Bounds().Dx(), icon.Bounds().Dy()
		scale := float64(iconSize) / float64(max(bw, bh))
		dstX := x
		dstY := b.Y + (b.H-iconSize)/2
		dst := image.Rect(dstX, dstY, dstX+int(float64(bw)*scale), dstY+int(float64(bh)*scale))
		// Tint the (alpha-mask) glyph to a muted content tone — without
		// this the raw white icon shows through.
		s.DrawImageRectTinted(icon, dst, tk.OnSurfaceVariant)
	}
	if icon != nil || r.fe.IconFor != nil && !r.fe.HideIcons {
		x += iconSize + iconGap
	}
	// Row labels use the proportional UI face (Roboto-equivalent) so they
	// read as MUI / Material 3 list items — DrawBasicText pulls from MainFace
	// (mono) which is reserved for the code editor and looks dated in a
	// file tree.
	textY := b.Y + (b.H-render.UITextHeight)/2 + render.UITextBaseline
	ink := tk.OnSurface
	if entry.Dimmed {
		ink = tk.OnSurfaceVariant
	}
	render.DrawUIText(s, r.node.Label, x, textY, ink)
}

// defaultFileIconName is the built-in row icon used when no IconFor is set: an
// open or closed folder for directories, a generic document for files.
// Consumers wanting extension-specific icons (or none) supply
// FileExplorer.IconFor.
func defaultFileIconName(e FileEntry, expanded bool) string {
	if e.IsDir {
		if expanded {
			return theme.IconFolderOpen
		}
		return theme.IconFolder
	}
	return theme.IconFile
}

// FileEntry describes one filesystem item surfaced in a FileExplorer row.
// FileExplorer never reads filesystem state itself — entries come from the
// caller-supplied ReadDir hook (DefaultReadDir wraps os.ReadDir for the
// common case).
//
// Name is the entry's identity beside Path: rename starts from it, and file
// patterns, extensions and every callback read Name and Path. What a person
// reads (explorer and FSTreeSource rows, the OpenFileDialog list and its
// search box and name sort, the delete confirmation) is Label, or Name when
// Label is empty.
type FileEntry struct {
	Path     string // absolute or relative path the host process can use
	Name     string // basename
	IsDir    bool
	Size     int64
	Modified time.Time
	Label    string // display text; empty means Name
	Dimmed   bool   // draw the row in the theme's muted text colour
	Empty    bool   // a directory known to list nothing: its row has no caret
}

// displayName is the text shown for e.
func (e FileEntry) displayName() string {
	if e.Label != "" {
		return e.Label
	}
	return e.Name
}

// FileRenamedEvent is published after a rename commit succeeds: OldPath is
// the entry's path before the rename, NewPath after. When IsDir is true the
// rename moved a whole subtree, so every path under OldPath now lives under
// NewPath. Hosts holding per-path state (open editor tabs, dirty maps) sync
// off this instead of polling the tree.
type FileRenamedEvent struct {
	OldPath string
	NewPath string
	IsDir   bool
}

// FileExplorer is a VS Code-style file/folder tree. It builds on
// Tree (single column, hierarchy enabled) for flatten + selection
// + keyboard nav and adds: per-row icons, a sticky toolbar with
// add-file/add-folder buttons, inline rename, multi-select, a
// List-based right-click context menu, drag-and-drop file moving
// (gated by the DragToMove toggle), and live refresh via fsnotify.
//
// FileExplorer uses Tree's RowOffset (sticky toolbar strip) and the Tree's
// own scrolling (OverflowY Auto) so the toolbar stays fixed regardless of
// content height. Wrap in a plain container (not a ScrollArea) to
// avoid double-scrolling.
//
// Mutation is delegated to caller-supplied hooks; DefaultReadDir is
// the one helper that talks to the filesystem directly and is opt-in.
//
// Lifetime: callers must invoke Close() when removing a FileExplorer
// that has called SetRoot, to stop the fsnotify goroutine.
//
// **invariant:** the tree is always source-bound (see explorerSource):
// rows are keyed by entry path, so node pointers stay stable across
// refetches and expansion/selection survive refresh untouched.
// entryCache holds the FileEntry behind every materialised row, filled by
// Page as listings arrive; entryFor misses (unknown path, skeleton row)
// resolve to "not owned" rather than a stale entry.
type FileExplorer struct {
	*inputs.Tree

	RootPath string

	// Fill overlays the derived list/toolbar surface; zero follows the theme.
	Fill theme.ColorValue

	// Pluggable. Defaults are wired in NewFileExplorer.
	ReadDir func(path string) ([]FileEntry, error)
	// IconFor overrides the per-row leading icon. When nil, FileExplorer shows
	// a built-in default by kind — folder / folder_open for directories, a
	// generic document for files. Set this for extension-specific icons (or
	// return nil from it to suppress the icon on a given row).
	IconFor func(e FileEntry, expanded bool) image.Image

	// HideIcons draws the rows without a leading icon and without its slot, so
	// the names start at the carets. For a tree whose entries are all of one
	// kind, such as the pages of a manual, where an icon says nothing. IconFor
	// does not count then.
	HideIcons bool

	// HideToolbar leaves out the strip above the rows that has New File and New
	// Folder, for a host that has these buttons in a header of its own and calls
	// PromptNewFile and PromptNewFolder from there. The context menu keeps them.
	HideToolbar bool

	// Filter, when non-nil, gates which files appear in the tree: an entry
	// it returns false for is hidden. Directories are always shown (so the
	// tree stays navigable) — Filter only decides files. Hosts use it to
	// hide non-editable / binary files; the policy (which extensions count
	// as binary) lives in the consumer, not here. nil shows everything.
	Filter func(e FileEntry) bool

	// NewFileBase is the base name suggested in the "new file" dialog.
	// Defaults to "untitled". Consumers that want a specific extension
	// (e.g. "untitled.glimmer.go") set this before wiring OnNewFile.
	NewFileBase string

	// DragToMove gates drag-and-drop file moving: when true (the default),
	// dragging a selection onto a directory row relocates it there via OnMove.
	// Set false for a read-only / move-averse browser — dragging then starts
	// nothing and no drop is accepted. Registered as a host-toggleable
	// field so it can be flipped per-instance. A move still requires OnMove to
	// be wired (SetFS wires it): with OnMove nil the drag is suppressed
	// regardless, so the explorer never offers a drag that can't drop.
	DragToMove bool

	// CaretFolds gives a folder's name and its caret a job each: a click on the
	// name selects the folder and opens it, and never folds it; the caret folds
	// and unfolds it, and selects nothing. For a tree whose folders are something
	// to open themselves, such as chapters with a page of their own, where the
	// click that shows the page must not hide what is under it. Off, a click
	// anywhere on the row does both. The keyboard is the same either way.
	CaretFolds bool

	// SpringOpenDelay is how many frames a drag must dwell over a collapsed
	// folder before it auto-expands ("spring-loaded folders"), so the user can
	// drop into a nested location without releasing the drag. Counted in frames
	// (≈60/s) to match the tooltip hover convention; defaults to 30 (~0.5s). 0
	// disables the behavior.
	SpringOpenDelay int

	// Caller-supplied mutation hooks. A nil hook hides the corresponding UI
	// action (toolbar button hidden, context-menu item absent).
	openFile core.Publisher[FileEntry]
	// renamed broadcasts a successful rename commit (see FileRenamedEvent).
	// Hosts holding per-path state subscribe via SubscribeFileRenamed.
	renamed core.Publisher[FileRenamedEvent]
	// opErr broadcasts the failure of an async FS operation (new / rename /
	// delete / move / directory fetch). The hooks below run the op fire-and-
	// forget, so a failure has no synchronous return path to the caller —
	// SubscribeError is how a host surfaces "the create didn't work, here's
	// why" instead of the op vanishing silently.
	opErr core.Publisher[error]

	// OnNewFileRequested, when set, intercepts the new-file affordance before
	// the name prompt appears, so a host can offer a richer flow — a template
	// picker, a wizard — in place of "type a name". Return true to say the
	// request was handled and suppress the prompt; false falls through to the
	// built-in one. The host owns creating the file and refreshing the tree.
	// New folders are unaffected.
	OnNewFileRequested func(parentDir string) bool

	OnNewFile   func(parentDir string, name string) error
	OnNewFolder func(parentDir string, name string) error
	OnRename    func(e FileEntry, newName string) error
	OnDelete    func(es []FileEntry) error
	OnMove      func(srcs []FileEntry, destDir string) error

	// DeleteQuestion, when set, returns the line the delete confirmation asks
	// with, above the names of sel — e.g. for a store with a trash or a
	// history, where a delete can be taken back. nil, or an empty answer, asks
	// "Delete 2 items? This cannot be undone.", which is true of a disk.
	DeleteQuestion func(sel []FileEntry) string

	// DeleteExtras, when set, returns additional file paths that deleting sel
	// will also remove beyond the selection itself (e.g. a generated companion
	// sibling). They are listed in the delete-confirmation dialog so the user
	// sees the full blast radius. The strings are opaque to the explorer; the
	// host's OnDelete is still responsible for actually removing them.
	DeleteExtras func(sel []FileEntry) []string

	// DeleteWarnings, when set, returns cautionary lines shown in the delete
	// confirmation beneath the affected-files list — e.g. a host can report
	// that the selection is still referenced elsewhere, so deleting it will
	// break the project. Opaque to the explorer and purely informational: the
	// delete still proceeds when the user confirms.
	DeleteWarnings func(sel []FileEntry) []string

	contextMenu *inputs.Menu

	// Toolbar icon buttons — composed inputs.Button, icons resolved
	// from the active theme.
	addFileBtn   *inputs.Button
	addFolderBtn *inputs.Button

	// Rename / new-item dialog state.
	renameDialog     *dialogs.Dialog
	renameInput      *inputs.TextInput
	renameTarget     FileEntry
	newItemParentDir string // non-empty = dialog is in "create new item" mode
	newItemIsDir     bool

	// Delete-confirmation dialog state. pendingDelete holds the selection
	// captured when the dialog opened, so commitDelete removes exactly what
	// the user saw listed (selection can't change while the modal is up).
	deleteDialog  *dialogs.Dialog
	pendingDelete []FileEntry

	anchorRow     int
	dropTargetRow int
	dropTargetDir string

	// Spring-loaded folder state: springNode is the collapsed folder a drag is
	// currently dwelling over (nil when none), and springFrames counts the
	// consecutive frames it has dwelt there. Armed in OnDragOver, advanced in
	// Update, cleared on leave / drop / after firing.
	springNode   *inputs.TreeNode
	springFrames int

	// roots is the top-level directory set the source pages at parent "".
	roots []Root
	// entryCache holds the FileEntry behind every materialised row, keyed
	// by entry path and filled by Page as listings arrive. It replaces the
	// old node-keyed entries/pathToNode maps: keys survive reloads, node
	// pointers don't.
	entryCache map[string]FileEntry
	// src is the explorer's data layer (see explorerSource), bound once at
	// construction. Refresh is a keyed reload through it, never a node
	// rebuild.
	src *explorerSource

	dw          DirWatcher
	pendingMu   sync.Mutex
	pendingDirs map[string]bool

	// FS-backed mode (SetFS). When fs is non-nil the explorer loads
	// directories asynchronously through it instead of the synchronous
	// ReadDir hook + fsnotify: dirCache buffers the latest listing per path
	// (the synchronous ReadDir shim reads it), dirLoading gates in-flight
	// fetches, dirFailed remembers listings whose last fetch failed (so a
	// cold-directory read doesn't retry them every frame; an explicit
	// refresh, expand or ref switch retries), and unsubFSChanges drops the
	// Changes subscription on Close.
	fs             FS
	ref            Ref
	dirCache       map[string][]FileEntry
	dirLoading     map[string]bool
	dirFailed      map[string]error
	unsubFSChanges func()
}

// NewFileExplorer constructs a FileExplorer with sensible defaults.
func NewFileExplorer(id string) *FileExplorer {
	fe := &FileExplorer{
		Tree:            inputs.NewTree(id),
		ReadDir:         DefaultReadDir,
		NewFileBase:     "untitled",
		DragToMove:      true,
		SpringOpenDelay: 30,
		anchorRow:       -1,
		dropTargetRow:   -1,
		entryCache:      map[string]FileEntry{},
		pendingDirs:     map[string]bool{},
	}
	fe.dw = newDirWatcher(func(dir string) {
		fe.pendingMu.Lock()
		fe.pendingDirs[dir] = true
		fe.pendingMu.Unlock()
	})
	// Unmounting is terminal, so it closes the explorer: the directory
	// watcher's goroutine and the FS subscription both hold fe, and left
	// running they keep a removed explorer (and the tree it was in) alive.
	// Registered as an unmount cancel rather than OnUnmount so a consumer
	// assigning OnUnmount cannot drop it.
	fe.AddUnmountCancel(fe.Close)
	// Configure as a single-column hierarchical list with a sticky
	// toolbar strip on top. MinimalChrome drops the zebra-stripe row fill
	// and dividers so the tree reads as a flat VS Code-style file list,
	// not a striped data table.
	fe.SetColumns([]inputs.TreeColumn{{Width: 0}})
	fe.SuppressHeader = true
	fe.MinimalChrome = true
	// File names are single-line (ellipsis on overflow, never wrap); compact rows.
	fe.CellTruncate = inputs.TruncateEllipsis
	fe.RowPadV = 1
	// No strip until a creation handler is wired (see toolbarHeight); Layout
	// re-derives this every pass since handlers arrive after construction.
	fe.RowOffset = fe.toolbarHeight()
	// The explorer scrolls through the Tree's own scrollbars (OverflowAuto):
	// the body viewport already starts below RowOffset, so the toolbar strip
	// stays pinned while the rows scroll beneath it.
	fe.OverflowY = inputs.OverflowAuto
	fe.Selection = inputs.SelectionMulti
	fe.Resizable = true
	// Per-depth indent uses the tree indent step — the same step the Tree
	// advances column-0 content by per depth — so nesting steps match
	// the content rhythm (16dp).
	fe.Indent = theme.IndentUnitDefault
	// A real tree view benefits from indent guides so deep nesting stays
	// scannable; data tables leave this off (guide-free).
	fe.IndentGuides = true

	// With CaretFolds the presses of a double click have done all that is to do
	// with a folder; the Tree would fold it.
	double := fe.OnDoubleClick
	fe.OnDoubleClick = func(ev *core.MouseEvent) {
		if row := fe.RowAt(ev.Pos); fe.CaretFolds && row >= 0 && row < len(fe.VisibleNodes()) {
			if e, ok := fe.entryFor(fe.VisibleNodes()[row]); ok && e.IsDir {
				return
			}
		}
		double(ev)
	}

	// Render each row as an icon + label cell. The icon resolves from
	// fe.IconFor when set, otherwise the built-in default by kind (folder /
	// folder_open / document) — so a default explorer shows file/folder icons
	// with no wiring.
	fe.CellFor = func(node *inputs.TreeNode, _ int) core.Widget {
		return newFileExplorerRow(fe, node)
	}

	// Toolbar buttons. OnClick is wired to promptNew which guards the nil check.
	// The buttons are only drawn when their corresponding handler is set,
	// satisfying the "no dead controls" rule.
	fe.addFileBtn = newToolbarButton(id+".addFile", "New File", theme.IconAdd)
	fe.addFileBtn.SubscribeClicked(fe.PromptNewFile)
	fe.addFolderBtn = newToolbarButton(id+".addFolder", "New Folder", theme.IconCreateNewFolder)
	fe.addFolderBtn.SubscribeClicked(fe.PromptNewFolder)
	fe.AddChild(fe.addFileBtn)
	fe.AddChild(fe.addFolderBtn)

	// Rename dialog: a label + TextInput + Cancel/Rename row, shown modally.
	fe.renameInput = inputs.NewTextInput(id + ".renameInput")
	fe.renameInput.SubscribeSubmitted(fe.commitRename)
	fe.renameDialog = buildRenameDialog(id, fe.renameInput, fe.commitRename, fe.cancelRename)
	fe.AddChild(fe.renameDialog)

	// Delete-confirmation dialog: content (the affected-files summary) is
	// rebuilt on each open since it depends on the live selection.
	fe.deleteDialog = dialogs.NewDialog(id + ".deleteDlg")
	fe.deleteDialog.Title = "Delete"
	deleteCancel := inputs.NewButton(id+".deleteCancel", "Cancel")
	deleteCancel.SetVariant(theme.ButtonText)
	deleteCancel.SubscribeClicked(func() { fe.cancelDelete() })
	deleteOK := inputs.NewButton(id+".deleteOK", "Delete")
	deleteOK.SetVariant(theme.ButtonFilled)
	deleteOK.SubscribeClicked(func() { fe.commitDelete() })
	fe.deleteDialog.AddAction(deleteCancel)
	fe.deleteDialog.AddAction(deleteOK)
	fe.deleteDialog.SubscribeDismissed(fe.cancelDelete)
	fe.AddChild(fe.deleteDialog)

	// ListView-based context menu.
	fe.contextMenu = inputs.NewMenu(id+".ctx", nil)

	// The tree is source-bound from birth: rows page through explorerSource
	// keyed by entry path (see explorer_source.go). There is no static
	// node graph to load.
	fe.src = &explorerSource{fe: fe, listed: map[inputs.RowKey][]FileEntry{}}
	fe.Tree.HideRoot = true
	fe.Tree.SetSource(fe.src)
	fe.Tree.SubscribeExpand(fe.handleExpand)
	fe.Tree.SubscribeCollapse(fe.handleCollapse)
	fe.Tree.SubscribeActivated(func(ev inputs.RowActivated) { fe.handleActivate(ev.Node) })

	fe.OnMouseDown = fe.handleMouseDown
	fe.OnContextMenu = fe.handleContextMenu

	tvKey := fe.Tree.OnKeyDown
	fe.OnKeyDown = func(ev *core.KeyEvent) {
		if fe.handleExplorerKey(ev) {
			return
		}
		if tvKey != nil {
			tvKey(ev)
		}
	}

	// FileExplorer embeds *Tree and shares its BaseWidget, and every row cell's
	// parent is that embedded Tree — so the dnd layer, which resolves drag
	// sources / drop targets by walking parent pointers, always finds the Tree,
	// never this FileExplorer. Registering ourselves as the Tree's DnD delegate
	// routes StartDrag / OnDrop back into the file-move logic below (which the
	// dispatcher would otherwise never reach).
	fe.SetDnDDelegate(fe)
	return fe
}

// Measure reports a sidebar footprint: a natural single-column width and a
// natural height of naturalHeight (a file tree is a tall, scrollable list). It
// deliberately does NOT claim the full available width — so a bare drop on a
// free canvas is a 240-wide sidebar rather than a full-canvas sheet. It still
// fills a sizing slot: a Splitter pane forces the child rect in Layout
// (independent of Measure), and a Stretch weight makes the parent layout grow
// it. Sizing the embedded Tree to its content instead would collapse the panel
// to its widest row, which is why a fixed natural width is used.
func (fe *FileExplorer) Measure(c render.Constraints) render.Size {
	const naturalWidth, naturalHeight = 240, 320
	w := naturalWidth
	if c.MaxW > 0 && c.MaxW < w {
		w = c.MaxW
	}
	h := naturalHeight
	if c.MaxH > 0 && c.MaxH < h {
		h = c.MaxH
	}
	return fe.ClampToHints(render.Size{W: w, H: h}, c)
}

// Layout positions the toolbar buttons and sets the bounds. The tree rows start
// below the toolbar (via RowOffset) when a creation handler is wired, else at
// the frame top.
func (fe *FileExplorer) Layout(r render.Rect) {
	// Handlers arrive after construction (SetFS or host wiring), so re-derive
	// the strip every pass before the Tree lays out against it.
	fe.RowOffset = fe.toolbarHeight()
	fe.syncFillToTree()
	// Delegate to Tree so visible cells (the row widgets that draw
	// the file names) get bounds. Without this, fileExplorerRow.Draw bails
	// at the b.W == 0 guard and rows render empty.
	fe.Tree.Layout(r)

	// Lay out only the toolbar buttons whose handler is wired — a button with
	// no handler is hidden entirely (not just undrawn) so it isn't a
	// hit-testable dead control. A zero rect leaves the icon button unbounded.
	stripH := fe.toolbarHeight()
	btn, gap := toolbarBtnSize(), theme.Active().Tokens.Space(1)
	btnY := r.Y + (stripH-btn)/2
	x := r.X + gap
	if fe.showsNewFile() {
		fe.addFileBtn.Layout(render.Rect{X: x, Y: btnY, W: btn, H: btn})
		x += btn + gap
	} else {
		fe.addFileBtn.Layout(render.Rect{})
	}
	if fe.showsNewFolder() {
		fe.addFolderBtn.Layout(render.Rect{X: x, Y: btnY, W: btn, H: btn})
	} else {
		fe.addFolderBtn.Layout(render.Rect{})
	}
}

// Children augments the embedded Tree's cell list with FileExplorer's own
// toolbar buttons so they're hit-tested (and therefore clickable). Tree.Children
// returns only the tree's internal cells, so the add-file / add-folder buttons —
// added via AddChild and painted by FileExplorer.Draw — would otherwise be drawn
// but dead. Draw is already overridden, so this Children override is its required
// counterpart (the rename dialog and context menu route through the overlay
// stack, not Children, so they're not listed here).
func (fe *FileExplorer) Children() []core.Widget {
	out := fe.Tree.Children()
	if fe.addFileBtn != nil {
		out = append(out, fe.addFileBtn)
	}
	if fe.addFolderBtn != nil {
		out = append(out, fe.addFolderBtn)
	}
	return out
}

// SubscribeOpenFile registers fn to be called when a file row is activated
// (double-click or Enter).
func (fe *FileExplorer) SubscribeOpenFile(fn func(FileEntry)) func() {
	return fe.openFile.Subscribe(fn)
}

// SubscribeFileRenamed registers fn to be called after a rename commit
// succeeds (see FileRenamedEvent). Returns an unsubscribe func.
func (fe *FileExplorer) SubscribeFileRenamed(fn func(FileRenamedEvent)) func() {
	return fe.renamed.Subscribe(fn)
}

// effFill reports the surface colour the property panel should show: the override
// when set, else the Tree paper default recovered to its theme token.
func (fe *FileExplorer) effFill() theme.ColorValue {
	if !fe.Fill.IsZero() {
		return fe.Fill
	}
	return theme.ColorValueForColor(theme.Active().Tokens.Surface)
}

// syncFillToTree makes Fill the Tree's paper: the Tree paints its frame fill
// from the shared style override (see inputs.Tree themedStyle), so a set Fill
// is pushed there, preserving any other host-set style fields. A zero Fill
// leaves the style alone and the Tree keeps its theme default.
func (fe *FileExplorer) syncFillToTree() {
	if fe.Fill.IsZero() {
		return
	}
	fill := fe.Fill.Resolve(theme.Active().Tokens)
	if cur := fe.Style(); cur != nil && cur.BackgroundColor != nil && *cur.BackgroundColor == fill {
		return
	}
	next := &render.Style{}
	if cur := fe.Style(); cur != nil {
		*next = *cur
	}
	next.BackgroundColor = &fill
	fe.SetStyle(next)
}

func (fe *FileExplorer) Draw(s canvas.Surface) {
	b := fe.Bounds()

	// The whole frame — rounded corners, outline, paper — comes from the
	// Tree, painted on the full surface (no toolbar sub-surface clip that
	// would cut the top corners off). The Tree's rows already start below
	// RowOffset and clip to the body viewport, so nothing paints into the
	// strip; the toolbar buttons below sit inside the frame on top of it.
	fe.Tree.Draw(s)

	// Toolbar buttons — drawn only when handlers are set (per the "no dead
	// controls" rule). Buttons are always laid out so they're hit-testable.
	if fe.showsNewFile() {
		fe.addFileBtn.Draw(s)
	}
	if fe.showsNewFolder() {
		fe.addFolderBtn.Draw(s)
	}

	// Drop-target indicator (horizontal line at the bottom of the target row).
	if fe.dropTargetRow >= 0 && fe.dropTargetRow < len(fe.VisibleNodes()) {
		rowPx := fe.RowHeightPx()
		rowY := b.Y + fe.RowOffset - fe.ScrollY + fe.dropTargetRow*rowPx
		indicator := theme.Active().Tokens.Success
		line := render.Rect{X: b.X, Y: rowY + rowPx - 2, W: b.W, H: 2}
		render.DrawBackgroundBorder(s, &render.Style{BackgroundColor: &indicator}, line)
	}

	// SE-corner resize handle.
	if fe.Resizable {
		render.DrawRuntimeResizeHandle(s, b, theme.Active().Tokens.Primary)
	}
}

// DrawOverlay paints whichever of FileExplorer's transient overlays is open —
// the right-click context menu or the rename / new-item dialog. It implements
// overlay.Overlay so a host without the full dispatcher (notably the
// widget-shots harness) can still capture open-overlay states; in a live app
// the Menu and Dialog register themselves on the dispatcher's overlay stack
// when shown, so this method is not the live draw path and never double-paints.
func (fe *FileExplorer) DrawOverlay(s canvas.Surface) {
	if fe.contextMenu != nil && fe.contextMenu.IsOpen() {
		fe.contextMenu.DrawOverlay(s)
	}
	if fe.renameDialog != nil && fe.renameDialog.IsOpen() {
		fe.renameDialog.DrawOverlay(s)
	}
}

// Compile-time proofs that FileExplorer keeps the dnd contract it implements.
var _ dnd.DragSource = (*FileExplorer)(nil)

var _ dnd.DropTarget = (*FileExplorer)(nil)
