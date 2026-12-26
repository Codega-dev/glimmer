package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/theme"
)

// menuSubmenuGapUnits is the label → chevron gap in Space multiples: the M3
// trailing-element gap (12dp), matching the leading icon → label rhythm of
// the rows around it.
const menuSubmenuGapUnits = 3

// newMenuSubmenuCell is the Menu row for an item carrying Items: the label
// (with the item's IconName as leading icon at the size every menu icon
// uses, or the reserved iconSlot when the menu aligns leading icons) and a
// trailing chevron Label (IconName theme.IconChevronRight at the same icon
// size, tinted OnSurfaceVariant). The cell is a horizontal row whose
// cross-axis is centred, so the chevron sits vertically centred; because
// the chevron is the cell's last child and the Tree insets every cell by
// the same cell padding, its right edge lands at exactly the end padding
// other rows' text respects. The chevron is no taller than the leading
// icon, so the cell never changes the row height, and naturalWidth
// includes the chevron and gap so the paper grows wide enough.
func newMenuSubmenuCell(id string, it menus.MenuItem, alignSlot bool) core.Widget {
	tk := theme.Active().Tokens
	cell := &menuTwoLineCell{BaseWidget: core.NewBaseWidget(id)}
	hl := layout.NewHorizontalLayout(tk.Space(menuSubmenuGapUnits))
	hl.SetCrossAlign(core.AlignCenter)
	cell.SetLayout(hl)

	text := core.NewBaseWidget(id + "-text")
	text.SetStretch(1, 0)
	text.SetLayout(layout.NewVerticalLayout(tk.Space(0.5)))
	head := NewLabel(id+"-head", it.Label)
	head.Truncate = TruncateEllipsis
	if it.IconName != "" {
		head.IconName = it.IconName
		head.IconTint = true
		head.IconSize = tk.Space(theme.IconUnitSm)
	} else if alignSlot {
		head.iconSlot = tk.Space(theme.IconUnitSm)
	}
	text.AddChild(head)
	if it.Detail != "" {
		cell.twoLine = true
		sub := NewLabel(id+"-detail", it.Detail)
		sub.Typography = theme.UITextStyleCaption
		sub.SetTextColor(tk.OnSurfaceVariant)
		sub.Truncate = TruncateEllipsis
		text.AddChild(sub)
	}
	cell.AddChild(text)

	chev := NewLabel(id+"-chev", "")
	chev.IconName = theme.IconChevronRight
	chev.IconSize = tk.Space(theme.IconUnitSm)
	chev.SetTextColor(tk.OnSurfaceVariant)
	cell.AddChild(chev)
	return cell
}
