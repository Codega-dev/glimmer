package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestNewFolderButtonsShowCreateNewFolder verifies the New Folder toolbar
// buttons show the create_new_folder glyph, while New File keeps the plus.
func TestNewFolderButtonsShowCreateNewFolder(t *testing.T) {
	fe := NewFileExplorer("fe")
	if got := fe.addFolderBtn.Label.IconName; got != theme.IconCreateNewFolder {
		t.Errorf("addFolderBtn icon = %q, want %q", got, theme.IconCreateNewFolder)
	}
	if got := fe.addFileBtn.Label.IconName; got != theme.IconAdd {
		t.Errorf("addFileBtn icon = %q, want %q", got, theme.IconAdd)
	}
	d := NewOpenFileDialog("d")
	if got := d.newFolderBtn.Label.IconName; got != theme.IconCreateNewFolder {
		t.Errorf("newFolderBtn icon = %q, want %q", got, theme.IconCreateNewFolder)
	}
}

// TestToolbarButtonsCarryTooltip pins that the FileExplorer toolbar buttons
// carry their hover text on the button's own Tooltip.
func TestToolbarButtonsCarryTooltip(t *testing.T) {
	fe := NewFileExplorer("fe")
	if fe.addFileBtn.Tooltip != "New File" {
		t.Errorf("addFileBtn Tooltip = %q, want %q", fe.addFileBtn.Tooltip, "New File")
	}
	if fe.addFolderBtn.Tooltip != "New Folder" {
		t.Errorf("addFolderBtn Tooltip = %q, want %q", fe.addFolderBtn.Tooltip, "New Folder")
	}
}
