package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/theme"
)

// menuAvatarSpace is the leading Avatar's diameter in Space multiples — sized
// to the two-line text stack beside it. A one-line row keeps the same
// diameter, with its label centred on the Avatar's vertical centre.
const menuAvatarSpace = 7

// newMenuAvatarCell is the Menu row for an item carrying Initials: a leading
// Avatar beside the label, with the item's Detail (when set) as a quiet second
// line. Composed from Avatar and Labels so it inherits their typography and
// theming; the Tree sizes the row from this cell. With no Detail the cell's
// cross axis is centred, so the single label sits at the Avatar's vertical
// centre; with a Detail the two-line stack keeps the top-aligned layout that
// sizes the row from both lines.
func newMenuAvatarCell(id string, it menus.MenuItem) core.Widget {
	tk := theme.Active().Tokens
	cell := &menuTwoLineCell{BaseWidget: core.NewBaseWidget(id)}
	hl := layout.NewHorizontalLayout(tk.Space(2))
	if it.Detail == "" {
		hl.SetCrossAlign(core.AlignCenter)
	}
	cell.SetLayout(hl)

	av := NewAvatar(id+"-avatar", it.Initials)
	av.Size = tk.Space(menuAvatarSpace)
	av.SetMinSize(av.Size, av.Size)
	cell.AddChild(av)

	text := core.NewBaseWidget(id + "-text")
	text.SetStretch(1, 0)
	text.SetLayout(layout.NewVerticalLayout(tk.Space(0.5)))
	head := NewLabel(id+"-head", it.Label)
	head.Truncate = TruncateEllipsis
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
	return cell
}
