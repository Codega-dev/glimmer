package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "GradientEditor",
		Summary:     "Linear gradient editor: Start/End swatches + direction toggle + preview.",
		Category:    "inputs",
		Constructor: "NewGradientEditor",
		Qualifier:   "inputs",
		Signals:     []catalog.SignalEntry{{Name: "Changed", ParamType: "render.Gradient"}},
		New:         func(id string) core.Widget { return NewGradientEditor(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "Gradient", Label: "Gradient", Type: catalog.FieldString, Default: gradientEditorDefault(),
				Doc: "The edited two-stop linear gradient.",
				Get: func(w core.Widget) any { return w.(*GradientEditor).Gradient() },
				Set: func(w core.Widget, v any) { w.(*GradientEditor).SetGradient(v.(render.Gradient)) },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "GradientEditor",
		Name:            "Default",
		Summary:         "Start and end swatches with a direction toggle and preview; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}

// gradientEditorDefault is the gradient a fresh GradientEditor holds: the
// active theme's Primary to SurfaceHighest, top to bottom.
func gradientEditorDefault() render.Gradient {
	tok := theme.Active().Tokens
	return render.Gradient{Start: tok.Primary, End: tok.SurfaceHighest, Direction: "vertical"}
}
