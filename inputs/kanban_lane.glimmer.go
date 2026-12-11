package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out a lane's fixed part. The lane itself is a Filled surface (a
// new Container is Filled, so Build applies no variant) with the Soft shape,
// Space(2) of padding, a vertical layout Space(1) apart, a minimum width of
// Space(kanbanLaneMinWidthUnits), and stretch on both axes so lanes share the
// row's spare width.
//
// Its first child is the accent bar (<lane>.colaccent): a Container Space(1)
// high with the Pill shape that takes the lane's width; setHeader gives it the
// lane tone's solid colour. Then come the header row (<lane>.colhead: the
// subtitle title Label
// <lane>.coltitle, which takes the spare width, the caption Label
// <lane>.colage and the small count Chip <lane>.colcount, cross-aligned to
// the centre) and the body (<lane>.colbody),
// a Plain column of tiles Space(1) apart that scrolls vertically and takes the
// lane's spare height, so the header stays put while the tiles scroll. The
// lane's surface tone and the age caption's OnSurfaceVariant text colour are
// style fields the designer form does not carry, so wire() sets them. Tiles,
// the show-more button and the empty label come and go with the data, so they
// live in Go (kanban_lane.go, kanban_reconcile.go).
func (kanbanLane *kanbanLane) Build() {
	kanbanLane.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	kanbanLane.SetShape(render.Soft)
	kanbanLane.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	kanbanLane.SetStretch(1, 1)
	kanbanLane.SetMinSize(theme.Active().Tokens.Space(kanbanLaneMinWidthUnits), 0)
	_colaccent := NewContainer(kanbanLane.ID() + ".colaccent")
	_colaccent.SetShape(render.Pill)
	_colaccent.SetStretch(1, 0)
	_colaccent.SetMinSize(0, theme.Active().Tokens.Space(1))
	kanbanLane.AddChild(_colaccent)
	_colhead := NewContainer(kanbanLane.ID() + ".colhead")
	catalog.ApplyVariant(_colhead, "Container", "Plain")
	_colhead.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_colhead.SetLayoutCrossAlign(core.AlignCenter)
	_coltitle := NewLabel(kanbanLane.ID()+".coltitle", "")
	_coltitle.Typography = theme.UITextStyleSubtitle
	_coltitle.Truncate = TruncateEllipsis
	_coltitle.SetStretch(1, 0)
	_colhead.AddChild(_coltitle)
	_colage := NewLabel(kanbanLane.ID()+".colage", "")
	_colage.SetVisible(false)
	_colage.Typography = theme.UITextStyleCaption
	_colage.Truncate = TruncateEllipsis
	_colhead.AddChild(_colage)
	_colcount := NewChip(kanbanLane.ID()+".colcount", "0")
	_colcount.SetChipSize(ChipSizeSmall)
	_colhead.AddChild(_colcount)
	kanbanLane.AddChild(_colhead)
	_colbody := NewContainer(kanbanLane.ID() + ".colbody")
	catalog.ApplyVariant(_colbody, "Container", "Plain")
	_colbody.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_colbody.OverflowY = OverflowAuto
	_colbody.SetStretch(1, 1)
	kanbanLane.AddChild(_colbody)
}
