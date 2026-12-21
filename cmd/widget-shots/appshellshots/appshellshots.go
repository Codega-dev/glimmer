// Package appshellshots provides AppShell (application frame) shot factories
// shared by the widget-shots binary (which renders each Shot to a PNG) and by
// glimmer's AppShell tests (which build the same widget and inspect its
// observable state without rendering).
//
// One shot per Nav chrome, so the six placements are reviewed side by side:
// appshell-rail, appshell-top-tabs, appshell-drawer, appshell-sidebar,
// appshell-search-header and appshell-top-bar.
package appshellshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// canvasW, canvasH are the AppShell scenes' shared canvas: every variant uses
// the same size, because the registry holds one widget's scenes to one canvas.
const canvasW, canvasH = 760, 480

// Shot describes one AppShell chrome.
type Shot struct {
	Name   string
	W, H   int
	Make   func() *inputs.AppShell
	Desc   string
	Expect string
}

// MakeWidget adapts the factory to the core.Widget the render loop expects.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every AppShell shot in stable order: one per Nav value, in
// declaration order.
func All() []Shot {
	return []Shot{
		shotRail(),
		shotTopTabs(),
		shotDrawer(),
		shotSidebar(),
		shotSearchHeader(),
		shotTopBar(),
	}
}

// shellContent builds a page body: a padded panel with a heading and a line,
// so the active page is visible under every chrome.
func shellContent(id, text string) core.Widget {
	pad := theme.Active().Tokens.Space(theme.InsetUnitMd)
	c := inputs.NewContainer(id)
	c.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	c.SetStyle(&render.Style{Padding: render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad}})
	lbl := inputs.NewLabel(id+"-title", text)
	lbl.Typography = theme.UITextStyleTitle
	c.AddChild(lbl)
	c.AddChild(inputs.NewLabel(id+"-hint", "A page body the active destination shows."))
	return c
}

// appShellBase builds the three pages plus the three areas every shot shares,
// so the variants differ only in their chrome.
func appShellBase(id string, nav inputs.ShellNav) *inputs.AppShell {
	sh := inputs.NewAppShell(id)
	// The shot harness lays a scene out at its natural size, centred. A shell
	// is a frame, so it asks for the whole canvas (less the harness inset)
	// instead of hugging its content.
	sh.SetMinSize(canvasW-16, canvasH-16)
	sh.AddPage("Home", theme.IconHome, shellContent(id+"-home", "Home"))
	sh.AddPage("Inbox", "inbox", shellContent(id+"-inbox", "Inbox"))
	sh.AddPage("Settings", theme.IconSettings, shellContent(id+"-settings", "Settings"))
	sh.Brand().AddChild(inputs.NewLabel(id+"-brand-lbl", "glimmer"))
	if nav == inputs.ShellSearchHeader {
		search := inputs.NewTextInput(id + "-search")
		search.SetLabel("Search")
		search.SetLeadingIcon(theme.IconSearch)
		sh.Header().AddChild(search)
	} else {
		sh.Header().AddChild(inputs.NewLabel(id+"-header-lbl", "Workspace"))
	}
	act := inputs.NewButton(id+"-action", "")
	act.SetVariant(theme.ButtonIcon)
	act.SetStartIcon(theme.IconNotifications)
	sh.Actions().AddChild(act)
	sh.SetNav(nav)
	return sh
}

func shotRail() Shot {
	return Shot{
		Name: "appshell-rail", W: canvasW, H: canvasH,
		Desc:   "Nav=Rail (the default): a left rail with the brand at its top and the three destinations under it; a bar over the content carries the header and the actions.",
		Expect: "Brand 'glimmer' above the rail's destination cells; 'Workspace' and the bell in the bar across the top of the content; 'Home' page shown.",
		Make:   func() *inputs.AppShell { return appShellBase("appshell-rail", inputs.ShellRail) },
	}
}

func shotTopTabs() Shot {
	return Shot{
		Name: "appshell-top-tabs", W: canvasW, H: canvasH,
		Desc:   "Nav=Top Tabs: one bar holding the brand, header and actions, then the horizontal tab strip, then the page.",
		Expect: "'glimmer', 'Workspace' and the bell in the first bar; the Home / Inbox / Settings tab strip under it with Home active; the Home page under the strip.",
		Make: func() *inputs.AppShell {
			sh := appShellBase("appshell-top-tabs", inputs.ShellTopTabs)
			return sh
		},
	}
}

func shotDrawer() Shot {
	return Shot{
		Name: "appshell-drawer", W: canvasW, H: canvasH,
		Desc:   "Nav=Drawer: a top bar with a hamburger, the brand, header and actions; the destinations live in the drawer the hamburger toggles (shown open here).",
		Expect: "Hamburger at the bar's left, then 'glimmer', 'Workspace' and the bell; a drawer panel down the left with the Home / Inbox / Settings destinations.",
		Make: func() *inputs.AppShell {
			sh := appShellBase("appshell-drawer", inputs.ShellDrawer)
			sh.ToggleDrawer()
			return sh
		},
	}
}

func shotSidebar() Shot {
	return Shot{
		Name: "appshell-sidebar", W: canvasW, H: canvasH,
		Desc:   "Nav=Sidebar: a permanent labelled sidebar with the brand at its top and the destinations under it; the header and actions sit in a bar over the content.",
		Expect: "'glimmer' above the sidebar's labelled destination rows; 'Workspace' and the bell in the bar across the content; the Home page shown.",
		Make:   func() *inputs.AppShell { return appShellBase("appshell-sidebar", inputs.ShellSidebar) },
	}
}

func shotSearchHeader() Shot {
	return Shot{
		Name: "appshell-search-header", W: canvasW, H: canvasH,
		Desc:   "Nav=Search Header: the brand, header and actions form the search bar; the pages switch underneath it.",
		Expect: "A bar reading 'glimmer', 'Workspace' and the bell; the Home / Inbox / Settings switcher centred under it; the Home page below.",
		Make:   func() *inputs.AppShell { return appShellBase("appshell-search-header", inputs.ShellSearchHeader) },
	}
}

func shotTopBar() Shot {
	return Shot{
		Name: "appshell-top-bar", W: canvasW, H: canvasH,
		Desc:   "Nav=Top Bar: one bar of the brand, the inline page buttons, the header and the actions.",
		Expect: "'glimmer', the three page buttons, 'Workspace' and the bell all on one row; the Home page under the bar.",
		Make:   func() *inputs.AppShell { return appShellBase("appshell-top-bar", inputs.ShellTopBar) },
	}
}
