package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the board's fixed part: a vertical stack, Space(1) apart, of
// the band and the lanes row. It declares structure only — the lanes mirror
// the live columns and the tiles the live cards, so they are reconciled in Go
// (kanban_reconcile.go); wire() resolves the declared parts by id.
//
// The band (.band) is a Plain row with a leading slot (.band.lead, which takes
// the spare width) and a trailing slot (.band.trail), cross-aligned to the
// centre. The trailing slot starts with the settings Icon button
// (.band.settings), hidden until Board settings has something to edit
// (syncSettings). Each slot is hidden while it holds no visible child, and the band
// while neither slot shows (syncBand), so an empty band takes no space and no
// gap. The lanes row (.lanes) is a Plain row of lanes Space(GapMult) apart
// that scrolls sideways when the lanes at their minimum width do not fit
// (applyLayout re-establishes the gap). The board fills the space it is
// given, and never collapses below a lane header plus two tiles
// (kanbanMinHeightUnits).
func (kanban *Kanban) Build() {
	kanban.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	kanban.SetStretch(1, 1)
	kanban.SetMinSize(0, theme.Active().Tokens.Space(kanbanMinHeightUnits))
	_band := NewContainer(kanban.ID() + ".band")
	catalog.ApplyVariant(_band, "Container", "Plain")
	_band.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_band.SetLayoutCrossAlign(core.AlignCenter)
	_band.SetVisible(false)
	_band_lead := NewContainer(kanban.ID() + ".band.lead")
	catalog.ApplyVariant(_band_lead, "Container", "Plain")
	_band_lead.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_band_lead.SetVisible(false)
	_band_lead.SetStretch(1, 0)
	_band.AddChild(_band_lead)
	_band_trail := NewContainer(kanban.ID() + ".band.trail")
	catalog.ApplyVariant(_band_trail, "Container", "Plain")
	_band_trail.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_band_trail.SetVisible(false)
	_band_settings := NewButton(kanban.ID()+".band.settings", "")
	catalog.ApplyVariant(_band_settings, "Button", "Icon")
	_band_settings.SetVisible(false)
	_band_settings.SetSize(theme.ButtonSizeSmall)
	_band_trail.AddChild(_band_settings)
	_band.AddChild(_band_trail)
	kanban.AddChild(_band)
	_lanes := NewContainer(kanban.ID() + ".lanes")
	catalog.ApplyVariant(_lanes, "Container", "Plain")
	_lanes.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_lanes.OverflowX = OverflowAuto
	_lanes.SetStretch(1, 1)
	kanban.AddChild(_lanes)
}
