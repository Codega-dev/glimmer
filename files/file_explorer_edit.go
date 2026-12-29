package files

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/theme"
)

func (fe *FileExplorer) handleMouseDown(ev *core.MouseEvent) {
	if ev.Button != core.MouseButtonLeft {
		return
	}
	idx := fe.RowAt(ev.Pos)
	visible := fe.VisibleNodes()
	if idx < 0 || idx >= len(visible) {
		return
	}
	node := visible[idx]
	if fe.CaretFolds && fe.CaretAt(ev.Pos) == node {
		fe.ToggleExpand(node)
		fe.Repaint()
		return
	}

	switch {
	case ev.Modifiers.Has(core.ModShift) && fe.anchorRow >= 0:
		fe.selectRange(fe.anchorRow, idx)
	case ev.Modifiers.Primary():
		// Primary+click (Cmd+click on macOS, Ctrl+click elsewhere) toggles a
		// single row in / out of the selection. Plain Ctrl on macOS is left
		// alone so it keeps the macOS text-editing keys.
		fe.ToggleSelection(node)
		fe.anchorRow = idx
	default:
		// Plain click selects the row; a multi-selection is preserved when
		// the click lands on an already-selected row so a drag can carry
		// all of them. A plain click on a folder also toggles its expansion
		// — a single click expands / collapses, with no separate caret
		// hit-test (VS Code behaviour). With CaretFolds it only expands.
		if !(fe.IsSelected(node) && fe.SelectionCount() > 1) {
			fe.ClearSelection()
			fe.Select(node)
		}
		fe.anchorRow = idx
		if e, ok := fe.entryFor(node); ok && e.IsDir && !(fe.CaretFolds && node.Expanded) {
			fe.ToggleExpand(node)
		}
	}
	fe.Repaint()
}

func (fe *FileExplorer) selectRange(a, b int) {
	if a > b {
		a, b = b, a
	}
	visible := fe.VisibleNodes()
	fe.ClearSelection()
	for i := a; i <= b && i < len(visible); i++ {
		fe.Select(visible[i])
	}
}

func (fe *FileExplorer) handleContextMenu(ev *core.MouseEvent) {
	idx := fe.RowAt(ev.Pos)
	visible := fe.VisibleNodes()
	if idx >= 0 && idx < len(visible) {
		node := visible[idx]
		if !fe.IsSelected(node) {
			fe.ClearSelection()
			fe.Select(node)
			fe.anchorRow = idx
			fe.Repaint()
		}
	}
	fe.contextMenu.Items = fe.buildContextItems(idx)
	fe.contextMenu.Show(ev.Pos)
}

// buildContextItems composes the right-click menu items, omitting entries whose
// handler is nil or that would no-op for the current selection.
func (fe *FileExplorer) buildContextItems(idx int) []menus.MenuItem {
	sel := fe.SelectedEntries()
	parentDir := fe.contextParentDir(sel, idx)
	items := []menus.MenuItem{}
	if fe.OnNewFile != nil && parentDir != "" {
		items = append(items, menus.MenuItem{Label: "New File", OnClick: func() {
			fe.promptNew(parentDir, false)
		}})
	}
	if fe.OnNewFolder != nil && parentDir != "" {
		items = append(items, menus.MenuItem{Label: "New Folder", OnClick: func() {
			fe.promptNew(parentDir, true)
		}})
	}
	if fe.OnRename != nil && len(sel) == 1 {
		items = append(items, menus.MenuItem{Label: "Rename", OnClick: fe.beginRename})
	}
	if fe.OnDelete != nil && len(sel) >= 1 {
		// A separator (an empty-label item, collapsed by menus.MenuItem when
		// doubled or at an edge) sets the destructive action apart from the
		// creation/rename items above it — but only when something precedes
		// it, so a Delete-first menu doesn't open with a dangling rule.
		if len(items) > 0 {
			items = append(items, menus.MenuItem{})
		}
		items = append(items, menus.MenuItem{Label: "Delete", OnClick: fe.deleteSelection})
	}
	items = append(items, menus.MenuItem{Label: "Refresh", OnClick: func() {
		fe.refreshContext(sel, idx)
	}})
	return items
}

func (fe *FileExplorer) contextParentDir(sel []FileEntry, idx int) string {
	if len(sel) == 1 {
		if sel[0].IsDir {
			return sel[0].Path
		}
		return fe.dirOf(sel[0].Path)
	}
	return fe.RootPath
}

func (fe *FileExplorer) refreshContext(sel []FileEntry, idx int) {
	if len(sel) == 1 && sel[0].IsDir {
		fe.reloadDir(sel[0].Path)
		return
	}
	if len(sel) == 1 {
		fe.reloadDir(fe.dirOf(sel[0].Path))
		return
	}
	fe.reloadAll()
}

func (fe *FileExplorer) handleExplorerKey(ev *core.KeyEvent) bool {
	switch {
	case ev.Key == core.KeyF2:
		if fe.OnRename != nil && fe.SelectionCount() == 1 {
			fe.beginRename()
		}
		ev.Handled = true
		return true
	case ev.Key == core.KeyDelete:
		if fe.OnDelete != nil && fe.SelectionCount() >= 1 {
			fe.deleteSelection()
		}
		ev.Handled = true
		return true
	case ev.Key == core.KeyA && ev.Modifiers.Primary():
		fe.ClearSelection()
		for _, n := range fe.VisibleNodes() {
			fe.Select(n)
		}
		fe.Repaint()
		ev.Handled = true
		return true
	}
	return false
}

// PromptNewFile does what the strip's New File button does: ask for the name
// of a new entry beside or below the selected one, or hand over to
// OnNewFileRequested. For a host that has such a button in a place of its own; see
// HideToolbar.
func (fe *FileExplorer) PromptNewFile() { fe.promptNew(fe.selectedDir(), false) }

// PromptNewFolder is PromptNewFile for a folder.
func (fe *FileExplorer) PromptNewFolder() { fe.promptNew(fe.selectedDir(), true) }

func (fe *FileExplorer) selectedDir() string {
	return fe.contextParentDir(fe.SelectedEntries(), fe.firstSelectedIdx())
}

// promptNew opens the rename dialog pre-populated with a conflict-free
// default name so the user can confirm or edit before the item is created.
func (fe *FileExplorer) promptNew(parentDir string, isDir bool) {
	if parentDir == "" {
		return
	}
	// A host with a richer creation flow than a name prompt — a template
	// picker, say — takes over here, for every entry point at once: the
	// toolbar button and the context menu both funnel through this call.
	// Files only: a new folder has nothing richer to ask about.
	if !isDir && fe.OnNewFileRequested != nil && fe.OnNewFileRequested(parentDir) {
		return
	}
	base := "new folder"
	if !isDir {
		base = fe.NewFileBase
		if base == "" {
			base = "untitled"
		}
	}
	defaultName := fe.suggestNewName(parentDir, base)
	fe.newItemParentDir = parentDir
	fe.newItemIsDir = isDir
	fe.renameInput.SetText(defaultName)

	// Select text up to the first "." so typing replaces just the stem.
	end := len([]rune(defaultName))
	if !isDir {
		if dot := strings.Index(defaultName, "."); dot >= 0 {
			end = dot
		}
	}
	fe.renameInput.SetSelection(0, end)

	rootW, rootH := fe.rootSize()
	fe.renameDialog.Show(rootW, rootH)
	dispatch.SetFocus(fe.renameInput)
}

// suggestNewName returns a conflict-free name under parentDir. It prefers
// base; if taken, appends -1, -2, … before the first "." (so that
// "untitled.glimmer.go" → "untitled-1.glimmer.go", not "untitled.glimmer-1.go").
func (fe *FileExplorer) suggestNewName(parentDir, base string) string {
	entries, err := fe.ReadDir(parentDir)
	if err != nil {
		return base
	}
	existing := make(map[string]bool, len(entries))
	for _, e := range entries {
		existing[strings.ToLower(e.Name)] = true
	}
	if !existing[strings.ToLower(base)] {
		return base
	}
	firstDot := strings.Index(base, ".")
	var stem, ext string
	if firstDot >= 0 {
		stem = base[:firstDot]
		ext = base[firstDot:]
	} else {
		stem = base
	}
	for i := 1; i < 200; i++ {
		candidate := fmt.Sprintf("%s-%d%s", stem, i, ext)
		if !existing[strings.ToLower(candidate)] {
			return candidate
		}
	}
	return base
}

// deleteSelection opens the modal delete-confirmation dialog; the actual
// removal happens in commitDelete once the user confirms. Deleting files is
// destructive and unrecoverable from the explorer, so it always confirms.
func (fe *FileExplorer) deleteSelection() {
	sel := fe.SelectedEntries()
	if len(sel) == 0 || fe.OnDelete == nil {
		return
	}
	fe.pendingDelete = sel
	fe.deleteDialog.SetContent(fe.buildDeleteBody(sel))
	rootW, rootH := fe.rootSize()
	fe.deleteDialog.Show(rootW, rootH)
}

// buildDeleteBody renders the confirmation summary: a headline, the names
// being deleted, and any extra files DeleteExtras reports (e.g. a generated
// companion) so the user sees everything the delete touches.
func (fe *FileExplorer) buildDeleteBody(sel []FileEntry) core.Widget {
	body := core.NewBaseWidget(fe.ID() + ".deleteForm")
	body.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(1)))

	noun := "item"
	if len(sel) != 1 {
		noun = "items"
	}
	add := func(suffix, text string) {
		body.AddChild(inputs.NewLabel(fe.ID()+".delete"+suffix, text))
	}
	add("Head", fmt.Sprintf("Delete %d %s? This cannot be undone.", len(sel), noun))
	for i, e := range sel {
		add(fmt.Sprintf("Sel%d", i), "• "+e.displayName())
	}
	if fe.DeleteExtras != nil {
		for i, p := range fe.DeleteExtras(sel) {
			add(fmt.Sprintf("Extra%d", i), "Also deletes "+fe.baseOf(p))
		}
	}
	if fe.DeleteWarnings != nil {
		for i, w := range fe.DeleteWarnings(sel) {
			add(fmt.Sprintf("Warn%d", i), w)
		}
	}
	return body
}

// commitDelete performs the removal the dialog confirmed, against the
// selection captured when it opened (pendingDelete).
func (fe *FileExplorer) commitDelete() {
	sel := fe.pendingDelete
	fe.pendingDelete = nil
	if fe.deleteDialog.IsOpen() {
		fe.deleteDialog.Close()
	}
	if len(sel) == 0 || fe.OnDelete == nil {
		return
	}
	if err := fe.OnDelete(sel); err != nil {
		return
	}
	parents := map[string]bool{}
	for _, e := range sel {
		parents[fe.dirOf(e.Path)] = true
	}
	fe.ClearSelection()
	for p := range parents {
		fe.reloadDir(p)
	}
}

func (fe *FileExplorer) cancelDelete() {
	fe.pendingDelete = nil
	if fe.deleteDialog != nil && fe.deleteDialog.IsOpen() {
		fe.deleteDialog.Close()
	}
}

// buildRenameDialog wraps input in a Material 3 dialog with a "Rename"
// title and Cancel / Rename action buttons. The dialog's Title and
// Actions paths drive Material 3 text style and footer spacing — building those
// pieces manually inside SetContent skips that styling and bypasses the
// dialog's event routing for the action row.
func buildRenameDialog(id string, input *inputs.TextInput, onCommit, onCancel func()) *dialogs.Dialog {
	input.SetMinSize(280, 0)

	body := core.NewBaseWidget(id + ".renameForm")
	body.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(2)))
	body.AddChild(input)

	dlg := dialogs.NewDialog(id + ".renameDlg")
	dlg.Title = "Rename"
	dlg.SetContent(body)

	cancelBtn := inputs.NewButton(id+".renameCancel", "Cancel")
	cancelBtn.SetVariant(theme.ButtonText)
	cancelBtn.SubscribeClicked(func() { onCancel() })

	okBtn := inputs.NewButton(id+".renameOK", "Rename")
	okBtn.SetVariant(theme.ButtonFilled)
	okBtn.SubscribeClicked(func() { onCommit() })

	dlg.AddAction(cancelBtn)
	dlg.AddAction(okBtn)

	dlg.SubscribeDismissed(onCancel)
	return dlg
}

func (fe *FileExplorer) beginRename() {
	if fe.OnRename == nil {
		return
	}
	sel := fe.SelectedEntries()
	if len(sel) != 1 {
		return
	}
	entry := sel[0]
	fe.renameTarget = entry
	fe.renameInput.SetText(entry.Name)

	end := len([]rune(entry.Name))
	if !entry.IsDir {
		if dot := strings.Index(entry.Name, "."); dot >= 0 {
			end = dot
		}
	}
	fe.renameInput.SetSelection(0, end)

	rootW, rootH := fe.rootSize()
	fe.renameDialog.Show(rootW, rootH)
	dispatch.SetFocus(fe.renameInput)
}

func (fe *FileExplorer) commitRename() {
	if fe.newItemParentDir != "" {
		fe.commitNew()
		return
	}
	target := fe.renameTarget
	fe.renameTarget = FileEntry{}
	if fe.renameDialog.IsOpen() {
		fe.renameDialog.Close()
	}
	if target.Path == "" {
		return
	}
	newName := strings.TrimSpace(fe.renameInput.Text())
	if newName == "" || newName == target.Name {
		return
	}
	if err := fe.OnRename(target, newName); err != nil {
		return
	}
	// Synchronous backends (os.ReadDir path) applied the rename before
	// returning, so publish here. FS-backed explorers publish from the
	// Rename completion callback instead — publishing here would fire
	// before the move lands (and then twice).
	if fe.fs == nil {
		fe.renamed.Publish(FileRenamedEvent{
			OldPath: target.Path,
			NewPath: fe.joinPath(fe.dirOf(target.Path), newName),
			IsDir:   target.IsDir,
		})
	}
	fe.reloadDir(fe.dirOf(target.Path))
}

// RefreshDir re-reads dir and rebuilds the tree beneath it. Unknown or
// never-loaded directories are a safe no-op.
//
// It is the companion to OnNewFileRequested: a host that intercepts the
// new-file affordance creates the file on its own schedule — behind a modal,
// perhaps — and the explorer has no way to know when that finished, so the
// host says so by calling this.
func (fe *FileExplorer) RefreshDir(dir string) {
	if dir == "" {
		return
	}
	fe.reloadDir(dir)
}

func (fe *FileExplorer) commitNew() {
	parentDir := fe.newItemParentDir
	isDir := fe.newItemIsDir
	fe.newItemParentDir = ""
	fe.newItemIsDir = false
	if fe.renameDialog.IsOpen() {
		fe.renameDialog.Close()
	}
	name := strings.TrimSpace(fe.renameInput.Text())
	if name == "" {
		return
	}
	var err error
	if isDir {
		if fe.OnNewFolder == nil {
			return
		}
		err = fe.OnNewFolder(parentDir, name)
	} else {
		if fe.OnNewFile == nil {
			return
		}
		err = fe.OnNewFile(parentDir, name)
	}
	if err != nil {
		return
	}
	fe.reloadDir(parentDir)
}

func (fe *FileExplorer) cancelRename() {
	fe.renameTarget = FileEntry{}
	fe.newItemParentDir = ""
	fe.newItemIsDir = false
	if fe.renameDialog != nil && fe.renameDialog.IsOpen() {
		fe.renameDialog.Close()
	}
}

func (fe *FileExplorer) rootSize() (int, int) {
	b := core.RootOf(fe).Bounds()
	if b.W == 0 || b.H == 0 {
		b = fe.Bounds()
	}
	return b.W, b.H
}
