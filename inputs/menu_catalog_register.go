package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Menu",
		Summary:     "Pop-up context / dropdown menu.",
		Category:    "inputs",
		Overlay:     true,
		Constructor: "NewMenu",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewMenu(id, nil) },
		Example: func(w core.Widget) {
			m := w.(*Menu)
			if len(m.Items) > 0 {
				return
			}
			m.Items = []menus.MenuItem{
				{Label: "New"},
				{Label: "Open"},
				{},
				{Label: "Save", IconName: theme.IconSave, Detail: "Ctrl+S"},
				{Label: "Recent", Disabled: true},
			}
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Size", Label: "Size", Type: catalog.FieldEnum,
				Default: MenuRegular,
				Options: []catalog.FieldOption{
					{Value: MenuRegular, Label: "Regular"},
					{Value: MenuDense, Label: "Dense"},
				},
				Get: func(w core.Widget) any { return w.(*Menu).effectiveSize() },
				Set: func(w core.Widget, v any) { w.(*Menu).SetSize(v.(MenuSize)) },
			},
			{
				Name: "Complete", Label: "Complete", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Menu).Complete },
				Set: func(w core.Widget, v any) { w.(*Menu).SetComplete(v.(bool)) },
			},
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "MenuBarTitle", Label: "Menu bar title", Type: catalog.FieldString, Default: "",
				Doc: "The title a MenuBar shows for this menu.",
				Get: func(w core.Widget) any { return w.(*Menu).MenuBarTitle },
				Set: func(w core.Widget, v any) { x := w.(*Menu); x.MenuBarTitle = v.(string); x.Repaint() },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Menu",
		Name:            "Standard",
		Summary:         "Regular 28px rows, the default popup menu; pins Size to Regular.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Size", Value: MenuRegular}},
		InspectorFields: []string{},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Menu",
		Name:            "Dense",
		Summary:         "Tighter 22px rows for long lists or toolbars; pins Size to Dense.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Size", Value: MenuDense}},
		InspectorFields: []string{"Size"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Menu",
		Name:            "Complete",
		Summary:         "Filter-as-you-type completion popup: the host feeds keystrokes to SetFilter, steps with MoveHighlight, and commits with PickHighlighted. Anchors above when there is no room below.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Complete", Value: true}},
		InspectorFields: []string{"Complete"},
	})

	catalog.Register(catalog.Widget{
		Name:        "MenuBar",
		Summary:     "Top-level horizontal menu bar.",
		Category:    "inputs",
		Overlay:     true,
		Constructor: "NewMenuBar",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewMenuBar(id) },
		Example: func(w core.Widget) {
			mb := w.(*MenuBar)
			if len(mb.Children()) > 0 {
				return
			}
			for _, title := range []string{"File", "Edit", "View"} {
				mb.Add(title, NewMenu(mb.ID()+"-"+title, []menus.MenuItem{
					{Label: "Open"},
					{Label: "Save"},
				}))
			}
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "MenuBar",
		Name:            "Default",
		Summary:         "Horizontal strip of top-level menu titles; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
