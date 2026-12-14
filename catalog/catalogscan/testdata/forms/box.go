// Package forms is a catalogscan fixture: one widget whose FieldSpecs show
// every Set form the reader recognizes and every reason it refuses one.
package forms

import (
	cat "github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

type Box struct {
	core.BaseWidget
	Title string
	Width float64
}

func (b *Box) SetLabel(string)  {}
func (b *Box) SetSize(int)      {}
func (b *Box) SetFill(string)   {}
func (b *Box) setSecret(string) {}
func (b *Box) refresh()         {}
func (b *Box) SetPair(int, int) {}

func setter(name string) func(core.Widget, any) { return func(core.Widget, any) {} }

func boolSpec(name string) cat.FieldSpec { return cat.FieldSpec{Name: name, Type: cat.FieldBool} }

var flagName = "Computed"

func init() {
	cat.Register(cat.Widget{
		Name:        "Box",
		Constructor: "NewBox",
		Fields: []cat.FieldSpec{
			{
				Name: "Label", Label: "Caption", Type: cat.FieldString,
				Set: func(w core.Widget, v any) { w.(*Box).SetLabel(v.(string)) },
			},
			{
				Name: "Title",
				Set:  func(w core.Widget, v any) { w.(*Box).Title = v.(string) },
			},
			{
				Name: "Size", Type: cat.FieldInt,
				Set: func(w core.Widget, v any) {
					if n, ok := v.(int); ok {
						w.(*Box).SetSize(n)
					}
				},
			},
			{
				Name: "Width", Type: cat.FieldFloat,
				Set: func(w core.Widget, v any) {
					if f, ok := v.(float64); ok {
						w.(*Box).Width = f
					}
				},
			},
			{
				Name: "WidthRefresh", Type: cat.FieldFloat,
				Set: func(w core.Widget, v any) {
					if f, ok := v.(float64); ok {
						b := w.(*Box)
						b.Width = f
						b.refresh()
					}
				},
			},
		},
		Features: []cat.FieldSpec{
			{
				Name: "Secret",
				Set:  func(w core.Widget, v any) { w.(*Box).setSecret(v.(string)) },
			},
			{
				Name: "Converted", Type: cat.FieldFloat,
				Set: func(w core.Widget, v any) { w.(*Box).SetSize(int(v.(float64))) },
			},
			{
				Name: "Twice",
				Set: func(w core.Widget, v any) {
					w.(*Box).SetLabel(v.(string))
					w.(*Box).SetFill(v.(string))
				},
			},
			{
				Name: "Built",
				Set:  setter("Built"),
			},
			{
				Name: "Pair",
				Set:  func(w core.Widget, v any) { w.(*Box).SetPair(v.(int), 0) },
			},
		},
		Style: []cat.FieldSpec{
			boolSpec("Flag"),
			boolSpec(flagName),
		},
		ChildKinds: []cat.ChildKind{{
			Name: "Cell",
			Specs: []cat.FieldSpec{{
				Name: "Fill",
				Set:  func(w core.Widget, v any) { w.(*Box).SetFill(v.(string)) },
			}},
		}},
	})
}
