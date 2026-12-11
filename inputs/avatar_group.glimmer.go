package inputs

import (
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the group's static child tree: the "+K" overflow avatar
// only, declared hidden and in its neutral tone (SurfaceHigh with
// OnSurfaceVariant initials). It declares structure only — the tooltip
// listing the hidden names attaches in wire() (avatar_group.go), which
// resolves the avatar by its fixed id.
//
// The per-name avatars are data, not structure: SetNames builds one per
// shown name in front of this one, so the overflow circle stays last and
// paints on top. It is shown, and its "+K" label written, only while names
// are hidden.
func (avatarGroup *AvatarGroup) Build() {
	more := NewAvatar(avatarGroup.ID()+"-more", "")
	more.SetVisible(false)
	more.Fill = theme.ColorValue{Token: "SurfaceHigh"}
	more.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	avatarGroup.AddChild(more)
}
