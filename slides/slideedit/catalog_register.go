package slideedit

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// sampleDeck is what a new DeckEditor shows in a designer.
const sampleDeck = "---\ntitle: Harbour tour\n---\n\n---\ntitle: Welcome\nbackground: \"#e8f0f7\"\n---\n\n" +
	"# Harbour tour\n\nBetween the north pier and the old lighthouse\n\n:::node x=55% y=40% width=30%\n**Boats** leave every hour.\n:::\n\n" +
	"---\ntitle: Stops\n---\n\n## The stops\n\n|| Pier\n\nBring cash.\n\n|| Market\n\n- Fish\n- Bread\n"

func init() {
	catalog.Register(catalog.Widget{
		Name:        "DeckEditor",
		Summary:     "Edits a markdown slide deck (SlideScript) on its slides: filmstrip, stage with draggable callouts, crop tool and inspector.",
		Category:    "inputs",
		Constructor: "NewDeckEditor",
		Qualifier:   "slideedit",
		ImportPath:  "github.com/ricochet2200/glimmer/slides/slideedit",
		New:         func(id string) core.Widget { return NewDeckEditor(id) },
		Starter:     catalog.Starter{Fields: []catalog.FieldOverride{{Field: "Source", Value: sampleDeck}}},
		Inputs: []catalog.BindInput{{
			Field: "source", Type: "string", Setter: "SetSource", Property: "Source",
		}},
		Outputs: []catalog.BindOutput{{
			Field: "source", Type: "string",
			Accessor: "Source", Subscribe: "SubscribeEdited", EventArg: "Edited",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetSource", ParamTypes: []string{"string"}, Doc: "Shows another SlideScript text."},
		},
		Fields: []catalog.FieldSpec{{
			Name: "Source", Label: "Source", Type: catalog.FieldString, Default: "",
			Doc: "The deck's SlideScript text.",
			Get: func(w core.Widget) any { return w.(*DeckEditor).Source() },
			Set: func(w core.Widget, v any) { w.(*DeckEditor).SetSource(v.(string)) },
		}, {
			Name: "Editable", Label: "Editable", Type: catalog.FieldBool, Default: true,
			Doc: "Whether the deck may be changed.",
			Get: func(w core.Widget) any { return w.(*DeckEditor).Editable() },
			Set: func(w core.Widget, v any) { w.(*DeckEditor).SetEditable(v.(bool)) },
		}},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "DeckEditor",
		Name:            "Studio",
		Summary:         "Filmstrip, stage and inspector beside each other; under one another where it is narrow.",
		InspectorFields: []string{"Source", "Editable"},
	})
}
