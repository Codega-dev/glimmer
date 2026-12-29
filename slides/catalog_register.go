package slides

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// sampleDeck is what a new Deck shows in a designer.
const sampleDeck = "---\ntitle: Harbour tour\n---\n\n---\ntitle: Welcome\nvalign: middle\nbackground: \"#e8f0f7\"\n---\n\n" +
	"# Harbour tour\n\nBetween the north pier and the old lighthouse\n\n---\ntitle: Stops\n---\n\n## The stops\n\n" +
	"|| Pier\n\nBoats leave **every hour**.\n\n|| Market\n\n- Fish\n- Bread\n"

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Deck",
		Summary:     "Slide deck written in markdown (SlideScript), shown as a page of slides and presented full screen.",
		Category:    "display",
		Constructor: "NewDeck",
		Qualifier:   "slides",
		ImportPath:  "github.com/ricochet2200/glimmer/slides",
		New:         func(id string) core.Widget { return NewDeck(id) },
		Starter:     catalog.Starter{Fields: []catalog.FieldOverride{{Field: "Source", Value: sampleDeck}}},
		Inputs: []catalog.BindInput{{
			Field: "source", Type: "string", Setter: "SetSource", Property: "Source",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetSource", ParamTypes: []string{"string"}, Doc: "Shows another SlideScript text."},
		},
		Fields: []catalog.FieldSpec{{
			Name: "Source", Label: "Source", Type: catalog.FieldString, Default: "",
			Doc: "The deck's SlideScript text.",
			Get: func(w core.Widget) any { return w.(*Deck).Source() },
			Set: func(w core.Widget, v any) { w.(*Deck).SetSource(v.(string)) },
		}},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Deck",
		Name:            "Page",
		Summary:         "The deck's slides one under the other, as wide as the page.",
		InspectorFields: []string{"Source"},
	})
}
