package dock

import (
	"image"

	"github.com/ricochet2200/glimmer/core"
)

// DockPanelMime is the drag-payload MIME for tab dragging within a
// DockArea. The payload value is the panel's ID; receivers look the
// panel up via DockArea.findPanel.
const DockPanelMime = "application/x-glimmer-dock-panel"

// DockPanel wraps a single content widget shown as a tab inside a
// DockGroup. Panels are owned by their hosting group; moving a panel to
// a different group rewrites that ownership in DockArea.Move.
//
// DockPanel itself isn't a Widget — the Content is. The panel struct is
// metadata + identity that the dock tree shuffles around. Keeping it
// non-Widget avoids confusion about "what's the panel's parent" (it
// would be both the group's stack and the dock tree, which Widget's
// single-parent contract doesn't model).
//
// **invariant:** host is the DockGroup currently displaying this panel,
// or nil when the panel is unattached; ID is stable for the panel's
// lifetime and is unique within its owning DockArea.
type DockPanel struct {
	ID       string
	Title    string
	Icon     image.Image // explicit icon; resolved from IconName via theme at render time if nil
	IconName string      // semantic name (e.g. theme.IconSettings); resolved when rendered
	Content  core.Widget
	// Closable controls whether the tab shows an "x" close button.
	// Defaults to true on the helper constructor; set false for panels
	// that should always exist (e.g., a fixed "Output" panel).
	Closable bool

	// host is the DockGroup currently displaying this panel. Updated
	// by DockArea when the panel moves between groups. nil while the
	// panel is unattached.
	host *DockGroup
}

// NewDockPanel builds a DockPanel from a content widget. The panel's
// ID is what DragSource ships in the payload; it must be unique within
// a DockArea so Move can find the panel by id.
func NewDockPanel(id, title string, content core.Widget) *DockPanel {
	return &DockPanel{
		ID:       id,
		Title:    title,
		Content:  content,
		Closable: true,
	}
}

// Host returns the DockGroup currently hosting the panel, or nil if
// the panel is detached.
func (p *DockPanel) Host() *DockGroup { return p.host }
