package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// countTips returns the number of *inputs.ToolTip children hosted beneath b.
func countTips(b *inputs.Button) int {
	n := 0
	for _, c := range b.Children() {
		if _, ok := c.(*inputs.ToolTip); ok {
			n++
		}
	}
	return n
}

// TestFileExplorerToolbarButtons_DeclareTooltip pins that the explorer's
// toolbar buttons declare their hover text as the button's own Tooltip (hover
// text and accessible name), with exactly one hosted ToolTip each — no
// free-standing AttachToolTip child alongside it.
func TestFileExplorerToolbarButtons_DeclareTooltip(t *testing.T) {
	fe := NewFileExplorer("fe")
	t.Cleanup(fe.Close)
	if fe.addFileBtn.Tooltip != "New File" {
		t.Errorf("addFileBtn.Tooltip = %q, want %q", fe.addFileBtn.Tooltip, "New File")
	}
	if fe.addFolderBtn.Tooltip != "New Folder" {
		t.Errorf("addFolderBtn.Tooltip = %q, want %q", fe.addFolderBtn.Tooltip, "New Folder")
	}
	if got := countTips(fe.addFileBtn); got != 1 {
		t.Errorf("addFileBtn hosts %d ToolTip children, want exactly one", got)
	}
	if got := countTips(fe.addFolderBtn); got != 1 {
		t.Errorf("addFolderBtn hosts %d ToolTip children, want exactly one", got)
	}
}

// TestStyleToolbarButton_SetsTooltip covers the OpenFileDialog path: buttons
// Build() declares and wire() dresses with styleToolbarButton carry the passed
// text as their own Tooltip, stay icon-only, and host exactly one ToolTip.
func TestStyleToolbarButton_SetsTooltip(t *testing.T) {
	b := inputs.NewButton("b", "")
	b.SetVariant(theme.ButtonIcon)
	styleToolbarButton(b, "Back", theme.IconArrowBack)
	if b.Tooltip != "Back" {
		t.Errorf("Tooltip = %q, want %q", b.Tooltip, "Back")
	}
	if !b.IsIconOnly() {
		t.Error("IsIconOnly = false, want true after styleToolbarButton with ButtonIcon")
	}
	if got := countTips(b); got != 1 {
		t.Errorf("hosts %d ToolTip children, want exactly one", got)
	}
}
