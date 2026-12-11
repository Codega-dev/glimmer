package catalog

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

type fakeWidget struct{ *core.BaseWidget }

func newFake(id string) core.Widget { return &fakeWidget{BaseWidget: core.NewBaseWidget(id)} }

func TestRegistryRoundTrip(t *testing.T) {
	reset()
	Register(Widget{
		Name:     "RoundTrip",
		Summary:  "rt",
		Category: "test",
		New:      newFake,
	})

	got, ok := Get("RoundTrip")
	if !ok {
		t.Fatal("Get returned ok=false for registered widget")
	}
	if got.Name != "RoundTrip" || got.Summary != "rt" || got.Category != "test" {
		t.Fatalf("entry fields not preserved: %+v", got)
	}

	w := got.New("instance").(*fakeWidget)
	if w.ID() != "instance" {
		t.Fatalf("New did not receive id: got %q", w.ID())
	}
}

func TestNameUniqueness(t *testing.T) {
	reset()
	Register(Widget{Name: "First", New: newFake})

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on duplicate Name")
		}
	}()
	Register(Widget{Name: "First", New: newFake})
}

func TestByCategory(t *testing.T) {
	reset()
	Register(Widget{Name: "A", Category: "x", New: newFake})
	Register(Widget{Name: "B", Category: "y", New: newFake})
	Register(Widget{Name: "C", Category: "x", New: newFake})

	got := ByCategory("x")
	if len(got) != 2 {
		t.Fatalf("ByCategory(x): got %d entries, want 2", len(got))
	}
	if got[0].Name != "A" || got[1].Name != "C" {
		t.Fatalf("ByCategory(x): not sorted, got %v", []string{got[0].Name, got[1].Name})
	}
}

func TestCategories(t *testing.T) {
	reset()
	Register(Widget{Name: "A", Category: "y", New: newFake})
	Register(Widget{Name: "B", Category: "x", New: newFake})
	Register(Widget{Name: "C", Category: "x", New: newFake})
	Register(Widget{Name: "D", New: newFake}) // empty category — skipped

	got := Categories()
	want := []string{"x", "y"}
	if len(got) != len(want) {
		t.Fatalf("Categories(): got %v, want %v", got, want)
	}
	for i, c := range want {
		if got[i] != c {
			t.Fatalf("Categories()[%d]: got %q, want %q", i, got[i], c)
		}
	}
}

// TestLateRegistration simulates the garnish flow: a consumer registers
// widgets after All() / Get() have already been called (e.g. main() invokes
// themes.Build before consumer init runs in another package). The catalog
// must accept the late entry and surface it via subsequent lookups.
func TestLateRegistration(t *testing.T) {
	reset()
	Register(Widget{Name: "Early", Category: "inputs", New: newFake})

	_ = All() // consumer reads before late registration

	Register(Widget{Name: "Late", Category: CategoryCustom, New: newFake})

	w, ok := Get("Late")
	if !ok {
		t.Fatal("Get(Late) after late Register: ok=false")
	}
	if w.Category != CategoryCustom {
		t.Errorf("Late.Category: got %q, want %q", w.Category, CategoryCustom)
	}

	cats := Categories()
	found := false
	for _, c := range cats {
		if c == CategoryCustom {
			found = true
		}
	}
	if !found {
		t.Errorf("Categories() does not contain %q after late registration: %v", CategoryCustom, cats)
	}
}

// TestInputPropertyMappingsResolve pins the primary-input → property map:
// every declared Property must name an existing Fields member, so seeders
// and legacy display never resolve into the void.
func TestInputPropertyMappingsResolve(t *testing.T) {
	for _, w := range All() {
		for _, in := range w.Inputs {
			if in.Property == "" {
				continue
			}
			if _, ok := w.LookupField(in.Property); !ok || w.Group(in.Property) != "Fields" {
				t.Errorf("%s input %q maps to %q, which is not a Fields property", w.Name, in.Field, in.Property)
			}
		}
	}
}
