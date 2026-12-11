package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out Board settings' fixed part. Board settings is a Filled
// surface (a new Container is Filled, so Build applies no variant), the
// Surface tone the Lanes tab's SurfaceHigh columns read against: a vertical
// stack, Space(2) apart inside Space(2) of padding on every side, of the head
// (<settings>.head), the tabs (<settings>.tabs), the single-tab slot
// (<settings>.single) and the footer (<settings>.foot).
//
// The head is a Plain column holding the title (<settings>.title, "Board
// settings"), with Space(1) of left padding so it lands on the same x as the
// Lanes tab's help line and the Cards tab's group captions.
//
// The tabs are a TabView and the single slot a Plain column, both hidden
// until sync shows one: the tabs while both the Lanes and the Cards tab have
// something to edit, the slot holding the one tab's content while only one
// has. Both take the spare height. Which tabs show comes and goes with the
// board's vocabularies, so the tab contents are built in Go
// (kanban_settings.go). The footer is a Plain row whose spacer
// (<settings>.foot.fill) takes the spare width, then the Filled button Done
// (<settings>.done) alone at the trailing edge.
func (kanbanSettings *kanbanSettings) Build() {
	kanbanSettings.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	kanbanSettings.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	_head := NewContainer(kanbanSettings.ID() + ".head")
	catalog.ApplyVariant(_head, "Container", "Plain")
	_head.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_head.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(1)}})
	_title := NewLabel(kanbanSettings.ID()+".title", "Board settings")
	_title.Typography = theme.UITextStyleTitle
	_head.AddChild(_title)
	kanbanSettings.AddChild(_head)
	_tabs := NewTabView(kanbanSettings.ID() + ".tabs")
	_tabs.SetVisible(false)
	_tabs.SetStretch(1, 1)
	kanbanSettings.AddChild(_tabs)
	_single := NewContainer(kanbanSettings.ID() + ".single")
	catalog.ApplyVariant(_single, "Container", "Plain")
	_single.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_single.SetVisible(false)
	_single.SetStretch(1, 1)
	kanbanSettings.AddChild(_single)
	_foot := NewContainer(kanbanSettings.ID() + ".foot")
	catalog.ApplyVariant(_foot, "Container", "Plain")
	_foot.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_foot.SetLayoutCrossAlign(core.AlignCenter)
	_foot_fill := NewContainer(kanbanSettings.ID() + ".foot.fill")
	catalog.ApplyVariant(_foot_fill, "Container", "Plain")
	_foot_fill.SetStretch(1, 0)
	_foot.AddChild(_foot_fill)
	_done := NewButton(kanbanSettings.ID()+".done", "Done")
	catalog.ApplyVariant(_done, "Button", "Filled")
	_foot.AddChild(_done)
	kanbanSettings.AddChild(_foot)
}
