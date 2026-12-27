package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "AppShell",
		Summary:         "Application frame: navigation chrome around a set of pages, one shown (Rail / Top Tabs / Drawer / Sidebar / Search Header / Top Bar).",
		Category:        "containers",
		Constructor:     "NewAppShell",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		Signals:         []catalog.SignalEntry{{Name: "PageChanged", ParamType: "int"}},
		Methods: []catalog.MethodEntry{
			{Name: "AddPage", ParamTypes: []string{"string", "string", "core.Widget"}, Doc: "Appends a page and returns its index."},
			{Name: "Select", ParamTypes: []string{"int"}, Doc: "Shows the page at the given index."},
			{Name: "SetPageTitle", ParamTypes: []string{"int", "string"}, Doc: "Renames a page's destination."},
			{Name: "SetPageIcon", ParamTypes: []string{"int", "string"}, Doc: "Sets a page's destination icon."},
			{Name: "SetPageBadgeCount", ParamTypes: []string{"int", "int"}, Doc: "Shows (n > 0) or clears a page's count badge."},
		},
		Outputs: []catalog.BindOutput{{
			Field: "activePage", Type: "int",
			Accessor: "Active", Subscribe: "SubscribePageChanged", EventArg: "int",
		}},
		Inputs: []catalog.BindInput{{
			Field: "pageBadgeCount", Type: "int", Setter: "SetPageBadgeCountField", Property: "PageBadgeCount",
		}},
		New: func(id string) core.Widget { return NewAppShell(id) },
		Example: func(w core.Widget) {
			s := w.(*AppShell)
			if s.PageCount() > 0 {
				return
			}
			s.AddPage("Home", theme.IconHome, NewLabel(s.ID()+"-home", "Home"))
			s.AddPage("Settings", theme.IconSettings, NewLabel(s.ID()+"-settings", "Settings"))
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Nav", Label: "Navigation", Type: catalog.FieldEnum,
				Default: ShellRail,
				Options: shellNavOptions,
				Doc:     "Which chrome places the brand, header and actions.",
				Get:     func(w core.Widget) any { return w.(*AppShell).Nav },
				Set:     func(w core.Widget, v any) { w.(*AppShell).SetNav(v.(ShellNav)) },
			},
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "PageBadgeCount", Label: "Page badge count", Type: catalog.FieldInt, Default: 0,
				Doc: "The active page's count badge (0 = none).",
				Get: func(w core.Widget) any { return w.(*AppShell).PageBadgeCount },
				Set: func(w core.Widget, v any) { w.(*AppShell).SetPageBadgeCountField(v.(int)) },
			},
		},
	})

	// The six chrome shapes are the enum pairs: one named variant per ShellNav
	// value, so the property panel picker and the shots sweep see each face.
	catalog.RegisterEnumVariants("AppShell", "Nav", []catalog.EnumVariant{
		{Name: "Rail", Value: ShellRail, Summary: "Left navigation rail: brand on top, destinations under it, header and actions in a bar over the content."},
		{Name: "Top Tabs", Value: ShellTopTabs, Summary: "One bar of brand, header and actions above a horizontal tab strip."},
		{Name: "Drawer", Value: ShellDrawer, Summary: "Top bar of a hamburger, brand, header and actions; the destinations live in a temporary drawer."},
		{Name: "Sidebar", Value: ShellSidebar, Summary: "Permanent labelled sidebar: brand on top, destinations under it, header and actions over the content."},
		{Name: "Search Header", Value: ShellSearchHeader, Summary: "Brand, header and actions in a search bar; the pages switch underneath."},
		{Name: "Top Bar", Value: ShellTopBar, Summary: "Brand, inline page buttons, header and actions in one bar."},
	})
}
