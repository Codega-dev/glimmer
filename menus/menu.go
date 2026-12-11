package menus

// MenuItem is one row in a Menu. An empty Label renders as a separator; a
// non-empty IconName draws a leading icon before the label; Disabled greys the
// row out and skips OnClick on selection. A non-empty Items list makes the
// row a submenu row: picking it opens a second menu beside the parent, so
// its OnClick and ActionID are ignored; a Disabled submenu row never opens.
// Children resolve recursively from the same start widget as their parent —
// a submenu row whose children all resolve away is dropped from the open
// menu, exactly like an unresolvable action row.
//
// The Menu and MenuBar widgets themselves live in inputs (Popover +
// List based, on the hit-tested popup layer). This package remains the shared
// home for the item type that widgets across glimmer populate — Button.Menu,
// Tree column menus, the FileExplorer context menu, the editor / toolbar
// overflow menus, and the host's canvas context menus.
type MenuItem struct {
	Label    string
	OnClick  func()
	Disabled bool   // greyed out and skips OnClick on selection
	IconName string // optional Material Symbols icon rendered before the label
	Detail   string // optional quiet second line beneath the label
	Initials string // optional leading Avatar initials; empty = no avatar, IconName takes precedence
	// ActionID names an action in an action.Registry the owning menu was
	// given via SetActions. When set, the row is resolved at open time
	// from the menu's anchor widget: it shows the action's Label and Icon
	// (an explicit Label, IconName or Detail above wins), shows the bound
	// chord's text in the detail position, and runs the action through the
	// registry when picked. An item whose action does not resolve — or
	// whose action needs a required parameter — is omitted from the open
	// menu. Empty means a plain literal row as before.
	ActionID string
	// Items holds the submenu rows: a non-empty list makes this row open
	// a submenu beside the parent menu instead of running an action.
	// OnClick and ActionID on a submenu row are ignored, and a Disabled
	// submenu row never opens.
	Items []MenuItem
}
