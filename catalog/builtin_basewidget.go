package catalog

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// BaseWidget is registered here (in the catalog package itself) rather than
// in core because core's package can't form a closure typed
// func(id string) core.Widget without redeclaring its own interface. The
// entry is registered with an empty Category so host palettes skip it;
// it exists so codegen and round-trip tooling can address core.BaseWidget
// as a parent type for document roots.
//
// The entry's fields are the base properties every widget saves: each Get
// and Set goes through w.Base(), so it works on any widget, not only on a
// bare BaseWidget. A host reads these lists as the base properties of
// every widget. catalog.CommonFields() stays the short list every widget's
// own property list shows.
//
// BaseWidget.Hints (core.SizeHints) is deliberately not listed: hosts edit
// and save size hints through their layout controls, not as one property.

func init() {
	Register(Widget{
		Name:            "BaseWidget",
		Summary:         "Generic structural slot with optional layout. Used as a parent type for document roots; not a designer-addressable widget.",
		Category:        "",
		Constructor:     "NewBaseWidget",
		Qualifier:       "core",
		AcceptsChildren: true,
		Features: []FieldSpec{
			{
				Name: "Focusable", Label: "Focusable",
				Type: FieldBool, Default: false,
				Doc: "Takes keyboard focus on click and receives key events.",
				Get: func(w core.Widget) any { return w.Base().Focusable },
				Set: func(w core.Widget, v any) { w.Base().Focusable = v.(bool) },
			},
			{
				Name: "Inert", Label: "Inert",
				Type: FieldBool, Default: false,
				Doc: "Hit-transparent: pointer events fall through to ancestors.",
				Get: func(w core.Widget) any { return w.Base().Inert },
				Set: func(w core.Widget, v any) { w.Base().Inert = v.(bool) },
			},
			{
				Name: "Resizable", Label: "Resizable",
				Type: FieldBool, Default: false,
				Doc: "Paints a corner handle and accepts a drag that resizes.",
				Get: func(w core.Widget) any { return w.Base().Resizable },
				Set: func(w core.Widget, v any) { w.Base().Resizable = v.(bool) },
			},
			{
				Name: "SkipTabStop", Label: "Skip tab stop",
				Type: FieldBool, Default: false,
				Doc: "Keeps click-to-focus but leaves the Tab order.",
				Get: func(w core.Widget) any { return w.Base().SkipTabStop },
				Set: func(w core.Widget, v any) { w.Base().SkipTabStop = v.(bool) },
			},
		},
		Style: []FieldSpec{
			{
				Name: "PrintBreakAfter", Label: "Print break after",
				Type: FieldBool, Default: false,
				Doc: "Starts a fresh printed sheet after this widget.",
				Get: func(w core.Widget) any { return w.Base().PrintBreakAfter },
				Set: func(w core.Widget, v any) { w.Base().PrintBreakAfter = v.(bool) },
			},
			{
				Name: "PrintBreakBefore", Label: "Print break before",
				Type: FieldBool, Default: false,
				Doc: "Starts a fresh printed sheet before this widget.",
				Get: func(w core.Widget) any { return w.Base().PrintBreakBefore },
				Set: func(w core.Widget, v any) { w.Base().PrintBreakBefore = v.(bool) },
			},
			{
				Name: "Shape", Label: "Shape",
				Type: FieldEnum, Default: render.ShapeInherit,
				Options: []FieldOption{
					{Value: render.ShapeInherit, Label: "Inherit"},
					{Value: render.Sharp, Label: "Sharp"},
					{Value: render.Soft, Label: "Soft"},
					{Value: render.Pill, Label: "Pill"},
				},
				Doc: "Corner-shape family; Inherit follows the theme token.",
				Get: func(w core.Widget) any { return w.Base().Shape() },
				Set: func(w core.Widget, v any) { w.Base().SetShape(v.(render.ShapeRole)) },
			},
			{
				Name: "StyleRole", Label: "Style role",
				Type: FieldString, Default: "",
				Doc: "Tags the widget for variant descendant styling.",
				Get: func(w core.Widget) any { return w.Base().StyleRole },
				Set: func(w core.Widget, v any) { w.Base().StyleRole = v.(string) },
			},
		},
		New: func(id string) core.Widget { return core.NewBaseWidget(id) },
	})
}
