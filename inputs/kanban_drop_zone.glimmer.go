package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out one drop target row: a Plain container with the Soft shape,
// Space(2) of padding and a vertical layout, holding one caption Label
// (<row>.label) with the target's text. Its minimum height is one tile's
// headline and supporting lines plus the padding, so a row reads as the
// slot one card would take. The row has no fill of its own and no wash:
// while a card drag is active it draws the shared drop ring through
// dnd.DrawDropRing (kanban_drop_zone.go) and nothing otherwise, the way
// the lane editor's columns do. Its tone is a style field, so wire sets it.
func (kanbanDropZone *kanbanDropZone) Build() {
	catalog.ApplyVariant(kanbanDropZone, "Container", "Plain")
	kanbanDropZone.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	kanbanDropZone.SetShape(render.Soft)
	kanbanDropZone.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	kanbanDropZone.SetStretch(1, 0)
	kanbanDropZone.SetMinSize(0, dropZoneMinHeight())
	_label := NewLabel(kanbanDropZone.ID()+".label", "")
	_label.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	_label.Typography = theme.UITextStyleCaption
	_label.Truncate = TruncateEllipsis
	kanbanDropZone.AddChild(_label)
}
