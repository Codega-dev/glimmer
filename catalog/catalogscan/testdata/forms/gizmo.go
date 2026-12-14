package forms

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// Gizmo is registered through helpers: a shared base literal, a name set
// afterwards, a list from a helper function and a constructor computed by
// the registering helper.
type Gizmo struct{ core.BaseWidget }

func (g *Gizmo) SetTone(string) {}

func init() {
	register(gizmoSpec())
}

func register(w catalog.Widget) {
	w.Constructor = "New" + w.Name
	catalog.Register(w)
}

func gizmoSpec() catalog.Widget {
	w := baseSpec()
	w.Name = "Gizmo"
	return w
}

func baseSpec() catalog.Widget {
	return catalog.Widget{Style: gizmoStyle()}
}

func gizmoStyle() []catalog.FieldSpec {
	return []catalog.FieldSpec{{
		Name: "Tone",
		Set:  func(w core.Widget, v any) { w.(*Gizmo).SetTone(v.(string)) },
	}}
}
