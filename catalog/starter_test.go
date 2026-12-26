package catalog

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

type starterHolder struct {
	*core.BaseWidget
	value string
}

func (h *starterHolder) Value() string { return h.value }

func newStarterHolder(id string) core.Widget {
	return &starterHolder{BaseWidget: core.NewBaseWidget(id)}
}

func starterValueSpec() FieldSpec {
	return FieldSpec{
		Name:    "Value",
		Type:    FieldString,
		Default: "",
		Get:     func(w core.Widget) any { return w.(*starterHolder).Value() },
		Set:     func(w core.Widget, v any) { w.(*starterHolder).value = v.(string) },
	}
}

func TestApplyStarterSetsFieldsAndAddsChildren(t *testing.T) {
	reset()
	Register(Widget{
		Name:     "Child",
		New:      newStarterHolder,
		Features: []FieldSpec{starterValueSpec()},
		Starter: Starter{
			Fields: []FieldOverride{{Field: "Value", Value: "child-starter"}},
		},
	})
	Register(Widget{
		Name:     "Parent",
		New:      newStarterHolder,
		Features: []FieldSpec{starterValueSpec()},
		Starter: Starter{
			Fields: []FieldOverride{{Field: "Value", Value: "parent"}},
			Children: []StarterChild{
				{Widget: "Child", Fields: []FieldOverride{{Field: "Value", Value: "child-field"}}},
			},
		},
	})
	RegisterVariant(Variant{Base: "Child", Name: "Fancy", FieldOverrides: []FieldOverride{{Field: "Value", Value: "variant"}}})

	w := newStarterHolder("root")
	if err := ApplyStarter(w, "Parent"); err != nil {
		t.Fatalf("ApplyStarter: %v", err)
	}
	if got := w.(*starterHolder).Value(); got != "parent" {
		t.Fatalf("parent value = %q, want %q", got, "parent")
	}
	children := w.Children()
	if len(children) != 1 {
		t.Fatalf("children = %d, want 1", len(children))
	}
	if children[0].ID() != "root-starter-0" {
		t.Fatalf("child id = %q, want %q", children[0].ID(), "root-starter-0")
	}
	if got := children[0].(*starterHolder).Value(); got != "child-field" {
		t.Fatalf("child value = %q, want %q (own Starter then child Fields)", got, "child-field")
	}

	// Child variant applies after the child's Starter.
	Register(Widget{
		Name:     "Parent2",
		New:      newStarterHolder,
		Features: []FieldSpec{starterValueSpec()},
		Starter: Starter{Children: []StarterChild{
			{Widget: "Child", Variant: "Fancy", Fields: []FieldOverride{{Field: "Value", Value: "after-variant"}}},
		}},
	})
	w2 := newStarterHolder("root2")
	if err := ApplyStarter(w2, "Parent2"); err != nil {
		t.Fatalf("ApplyStarter with variant child: %v", err)
	}
	if got := w2.Children()[0].(*starterHolder).Value(); got != "after-variant" {
		t.Fatalf("variant child value = %q, want %q", got, "after-variant")
	}

	// Empty Starter leaves the widget unchanged.
	Register(Widget{Name: "Bare", New: newStarterHolder, Features: []FieldSpec{starterValueSpec()}})
	w3 := newStarterHolder("root3")
	if err := ApplyStarter(w3, "Bare"); err != nil {
		t.Fatalf("ApplyStarter empty: %v", err)
	}
	if len(w3.Children()) != 0 || w3.(*starterHolder).Value() != "" {
		t.Fatalf("empty Starter changed the widget")
	}
}

func TestApplyStarterReportsUnknownFieldAndChild(t *testing.T) {
	reset()
	Register(Widget{
		Name:     "BadField",
		New:      newStarterHolder,
		Features: []FieldSpec{starterValueSpec()},
		Starter: Starter{
			Fields: []FieldOverride{{Field: "Nope", Value: "x"}},
		},
	})
	if err := ApplyStarter(newStarterHolder("r"), "BadField"); err == nil || !strings.Contains(err.Error(), "Nope") {
		t.Fatalf("unknown field error = %v, want it naming Nope", err)
	}
	Register(Widget{
		Name:     "BadChild",
		New:      newStarterHolder,
		Features: []FieldSpec{starterValueSpec()},
		Starter: Starter{
			Children: []StarterChild{{Widget: "Missing"}},
		},
	})
	if err := ApplyStarter(newStarterHolder("r"), "BadChild"); err == nil || !strings.Contains(err.Error(), "Missing") {
		t.Fatalf("unknown child error = %v, want it naming Missing", err)
	}
	if err := ApplyStarter(newStarterHolder("r"), "Missing"); err == nil || !strings.Contains(err.Error(), "Missing") {
		t.Fatalf("unknown widget error = %v, want it naming Missing", err)
	}
}

func TestGetReturnsACopyOfStarter(t *testing.T) {
	reset()
	Register(Widget{
		Name:     "Copy",
		New:      newStarterHolder,
		Features: []FieldSpec{starterValueSpec()},
		Starter: Starter{
			Fields: []FieldOverride{{Field: "Value", Value: "orig"}},
			Children: []StarterChild{{
				Widget: "Copy",
				Fields: []FieldOverride{{Field: "Value", Value: "kid"}},
			}},
		},
	})
	got, ok := Get("Copy")
	if !ok {
		t.Fatal("Get Copy")
	}
	got.Starter.Fields[0].Value = "mutated"
	got.Starter.Children[0].Fields[0].Value = "mutated"
	got.Starter.Children[0].Widget = "mutated"
	again, _ := Get("Copy")
	if again.Starter.Fields[0].Value != "orig" {
		t.Fatalf("Starter.Fields mutated through Get: %v", again.Starter.Fields[0].Value)
	}
	if again.Starter.Children[0].Fields[0].Value != "kid" {
		t.Fatalf("child Fields mutated through Get: %v", again.Starter.Children[0].Fields[0].Value)
	}
	if again.Starter.Children[0].Widget != "Copy" {
		t.Fatalf("child Widget mutated through Get: %v", again.Starter.Children[0].Widget)
	}
}
