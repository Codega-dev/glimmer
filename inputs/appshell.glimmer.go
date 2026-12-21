package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build declares the shell's fixed parts: the three area containers, the page
// stack, the destination group, the drawer and the hamburger. It declares
// structure only — the areas are empty and arrange what a host adds
// horizontally. The parts' behaviour, the drawer's and the hamburger's
// settings and the subscriptions are attached in wire() (appshell.go), which
// resolves the parts by their fixed ids. The areas are re-placed per Nav in
// Layout and the destination group moves between the shell and the drawer.
func (appShell *AppShell) Build() {
	brand := NewContainer(appShell.ID() + "-brand")
	catalog.ApplyVariant(brand, "Container", "Plain")
	brand.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	appShell.AddChild(brand)
	header := NewContainer(appShell.ID() + "-header")
	catalog.ApplyVariant(header, "Container", "Plain")
	header.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	appShell.AddChild(header)
	actions := NewContainer(appShell.ID() + "-actions")
	catalog.ApplyVariant(actions, "Container", "Plain")
	actions.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	appShell.AddChild(actions)
	pages := NewStackedWidget(appShell.ID() + "-pages")
	appShell.AddChild(pages)
	nav := NewButtonGroup(appShell.ID()+"-nav", theme.ButtonNav)
	appShell.AddChild(nav)
	drawer := NewDrawer(appShell.ID() + "-drawer")
	appShell.AddChild(drawer)
	menu := NewButton(appShell.ID()+"-menu", "")
	appShell.AddChild(menu)
}
