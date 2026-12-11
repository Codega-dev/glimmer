package catalog

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// varFake is a minimal registry-editable widget with two data fields and
// one feature.
type varFake struct {
	*core.BaseWidget
	text    string
	count   int
	enabled bool
}

func newFakeWidget(id string) core.Widget {
	return &varFake{BaseWidget: core.NewBaseWidget(id)}
}

// registerButtonBase registers a "Button" base widget with Text + Count
// data fields and an Enabled feature.
func registerButtonBase(t *testing.T) {
	t.Helper()
	reset()
	resetVariants()
	Register(Widget{
		Name:     "Button",
		Category: "inputs",
		New:      newFakeWidget,
		Fields: []FieldSpec{
			{
				Name: "Text", Type: FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*varFake).text },
				Set: func(w core.Widget, v any) { w.(*varFake).text = v.(string) },
			},
			{
				Name: "Count", Type: FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*varFake).count },
				Set: func(w core.Widget, v any) { w.(*varFake).count = v.(int) },
			},
		},
		Features: []FieldSpec{
			{
				Name: "Enabled", Type: FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*varFake).enabled },
				Set: func(w core.Widget, v any) { w.(*varFake).enabled = v.(bool) },
			},
		},
	})
	t.Cleanup(resetVariants)
}

// An owned variant records its file owner, resolves alongside unowned ones,
// and is removed by UnregisterOwner without touching other owners' sets.
func TestOwnedVariantLifecycle(t *testing.T) {
	registerButtonBase(t)
	RegisterVariant(Variant{
		Base:           "Button",
		Name:           "Legacy",
		FieldOverrides: []FieldOverride{{Field: "Enabled", Value: false}},
	})
	RegisterOwnedVariant("mci", Variant{
		Base:           "Button",
		Name:           "Plugin",
		FieldOverrides: []FieldOverride{{Field: "Enabled", Value: false}},
	})

	v, ok := LookupVariant("Button", "Plugin")
	if !ok || v.Owner != "mci" {
		t.Fatalf("LookupVariant Plugin: ok=%v owner=%q, want mci", ok, v.Owner)
	}
	infos := VariantsInfo("Button")
	found := false
	for _, vi := range infos {
		if vi.Name == "Plugin" {
			found = true
			if vi.Owner != "mci" {
				t.Fatalf("VariantInfo Plugin owner = %q, want mci", vi.Owner)
			}
		}
	}
	if !found {
		t.Fatalf("VariantsInfo missing Plugin: %+v", infos)
	}
	if got := OwnerVariants("mci"); len(got) != 1 || got[0].Name != "Plugin" {
		t.Fatalf("OwnerVariants(mci) = %+v, want [Plugin]", got)
	}

	UnregisterOwner("mci")
	if _, ok := LookupVariant("Button", "Plugin"); ok {
		t.Fatalf("Plugin survived UnregisterOwner(mci)")
	}
	if _, ok := LookupVariant("Button", "Legacy"); !ok {
		t.Fatalf("Legacy removed by UnregisterOwner(mci)")
	}
}

// A variant applies its FieldOverrides through the base's FieldSpec.Set, and its
// structural + inspector halves are stored in the catalog registry. Style is just
// field overrides now — there is no separate style half.
func TestRegisterAndApplyVariant(t *testing.T) {
	registerButtonBase(t)
	RegisterVariant(Variant{
		Base:            "Button",
		Name:            "Danger",
		FieldOverrides:  []FieldOverride{{Field: "Enabled", Value: false}},
		InspectorFields: []string{"Text"},
	})

	v, ok := LookupVariant("Button", "Danger")
	if !ok {
		t.Fatal("LookupVariant returned ok=false")
	}
	if len(v.FieldOverrides) != 1 {
		t.Fatalf("field overrides not stored: %+v", v.FieldOverrides)
	}
	if got := Variants("Button"); len(got) != 1 || got[0] != "Danger" {
		t.Fatalf("Variants: got %v, want [Danger]", got)
	}
	if fields, ok := InspectorFields("Button", "Danger"); !ok || len(fields) != 1 || fields[0] != "Text" {
		t.Fatalf("InspectorFields: got %v ok=%v", fields, ok)
	}
	// Registering a variant does not add a Widget entry.
	if len(All()) != 1 {
		t.Fatalf("All() = %d entries, want 1 (variants must not enter the widget registry)", len(All()))
	}

	w := newFakeWidget("b1")
	if err := ApplyVariant(w, "Button", "Danger"); err != nil {
		t.Fatalf("ApplyVariant: %v", err)
	}
	f := w.(*varFake)
	if f.enabled != false {
		t.Errorf("field override: enabled=%v, want false", f.enabled)
	}
	if f.text != "" || f.count != 0 {
		t.Errorf("variant must not touch data: text=%q count=%d", f.text, f.count)
	}
}

// registerDescBases registers a parent + child pair for descendant-style
// tests: DescChild carries one styleable "Tone" feature.
func registerDescBases(t *testing.T) {
	t.Helper()
	reset()
	resetVariants()
	Register(Widget{Name: "DescParent", Category: "inputs", New: newFakeWidget})
	Register(Widget{
		Name: "DescChild", Category: "inputs", New: newFakeWidget,
		Features: []FieldSpec{
			{
				Name: "Tone", Type: FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*varFake).text },
				Set: func(w core.Widget, v any) { w.(*varFake).text = v.(string) },
			},
		},
	})
	t.Cleanup(resetVariants)
}

// descTree builds root with two role-tagged children and one untagged.
func descTree() (core.Widget, *varFake, *varFake) {
	root := newFakeWidget("root")
	a := newFakeWidget("a").(*varFake)
	a.StyleRole = "hero"
	b := newFakeWidget("b").(*varFake)
	b.StyleRole = "hero"
	c := newFakeWidget("c").(*varFake)
	root.AddChild(a)
	root.AddChild(b)
	root.AddChild(c)
	return root, a, b
}

// A descendant rule with an empty Role is refused at registration.
func TestRegisterDescendantEmptyRolePanics(t *testing.T) {
	registerDescBases(t)
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on descendant rule with empty Role")
		}
	}()
	RegisterVariant(Variant{
		Base: "DescParent", Name: "Bad",
		Descendants: []DescendantRule{{Base: "DescChild", Overrides: []FieldOverride{{Field: "Tone", Value: "x"}}}},
	})
}

// A descendant rule naming an unregistered child base is refused —
// cross-package init order cannot guarantee resolvability, so this
// stays a shape check; full resolution runs in CI over the settled
// registry (ResolveDescendantRule).
func TestRegisterDescendantEmptyBasePanics(t *testing.T) {
	registerDescBases(t)
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on descendant rule with empty Base")
		}
	}()
	RegisterVariant(Variant{
		Base: "DescParent", Name: "Bad",
		Descendants: []DescendantRule{{Role: "hero", Overrides: []FieldOverride{{Field: "Tone", Value: "x"}}}},
	})
}

// TestApplyDescendantStyles pins the walk: matching roles wear the
// overrides through the child base's FieldSpecs, unmatched roles skip
// silently, later rules win, and the root itself is never styled.
func TestApplyDescendantStyles(t *testing.T) {
	registerDescBases(t)
	root, a, b := descTree()
	rules := []DescendantRule{
		{Role: "hero", Base: "DescChild", Overrides: []FieldOverride{{Field: "Tone", Value: "first"}}},
		{Role: "hero", Base: "DescChild", Overrides: []FieldOverride{{Field: "Tone", Value: "second"}}},
		{Role: "nobody", Base: "DescChild", Overrides: []FieldOverride{{Field: "Tone", Value: "x"}}},
	}
	// The root wears the role too: descendants-only means it keeps out.
	root.(*varFake).StyleRole = "hero"
	if err := ApplyDescendantStyles(root, rules); err != nil {
		t.Fatalf("ApplyDescendantStyles: %v", err)
	}
	if a.text != "second" || b.text != "second" {
		t.Errorf("children tone = %q/%q, want second/second (later wins)", a.text, b.text)
	}
	if root.(*varFake).text != "" {
		t.Errorf("root tone = %q, want untouched (descendants only)", root.(*varFake).text)
	}
}

// A hand-built rule naming a field the child base lacks degrades to a
// collected error, not a panic — registered variants cannot reach here
// (CI resolution), but ApplyDescendantStyles also serves hand-built lists.
func TestApplyDescendantStylesUnknownFieldErrors(t *testing.T) {
	registerDescBases(t)
	root, a, _ := descTree()
	err := ApplyDescendantStyles(root, []DescendantRule{
		{Role: "hero", Base: "DescChild", Overrides: []FieldOverride{{Field: "Nope", Value: "x"}}},
	})
	if err == nil {
		t.Fatal("expected an error for an unknown child field")
	}
	if a.text != "" {
		t.Errorf("failed rule still wrote tone = %q", a.text)
	}
}

// descHookFake is a DescParent that retains descendant rules.
type descHookFake struct {
	*varFake
	kept []DescendantRule
}

func (f *descHookFake) SetDescendantRules(r []DescendantRule) { f.kept = r }

// TestSplitChildField pins namespaced descendant addresses: a dot-prefix
// naming a virtual kind splits, anything else stays a plain field.
func TestSplitChildField(t *testing.T) {
	// Register a parent carrying a virtual kind (Register validates the
	// kind declaration itself).
	reset()
	resetVariants()
	Register(Widget{Name: "Grid", Category: "inputs",
		New:      newFakeWidget,
		Features: []FieldSpec{{Name: "Gap", Type: FieldInt, Default: 0, Get: func(w core.Widget) any { return 0 }, Set: func(w core.Widget, v any) {}}},
		ChildKinds: []ChildKind{{Name: "GridCell", Specs: []FieldSpec{
			{Name: "Border", Type: FieldInt, Default: 0, Get: func(w core.Widget) any { return 0 }, Set: func(w core.Widget, v any) {}},
		}}},
	})
	t.Cleanup(resetVariants)
	if base, field, ok := SplitChildField("GridCell.Border"); !ok || base != "GridCell" || field != "Border" {
		t.Errorf("SplitChildField(GridCell.Border) = %q/%q/%v, want GridCell/Border/true", base, field, ok)
	}
	for _, plain := range []string{"Border", "GridCell", "", "Unknown.X"} {
		if _, _, ok := SplitChildField(plain); ok {
			t.Errorf("SplitChildField(%q) split, want plain", plain)
		}
	}
	// FieldSpecFor resolves kind fields through the fallback.
	if _, ok := FieldSpecFor("GridCell", "Border"); !ok {
		t.Error("FieldSpecFor(GridCell, Border) failed through the kind fallback")
	}
	// A parent base resolves its kinds' fields by plain name: the
	// inspector, conditions.Bind, and IsPerRowField all address kind
	// slots through the parent, with no special cases.
	if _, ok := FieldSpecFor("Grid", "Border"); !ok {
		t.Error("FieldSpecFor(Grid, Border) failed: parent bases must see their kinds' fields")
	}
}

// TestApplyVariantDeliversDescendants pins the hook path: ApplyVariant
// styles current children through the walk AND hands the rules to a
// DescendantStyler consumer for rebuilds.
func TestApplyVariantDeliversDescendants(t *testing.T) {
	reset()
	resetVariants()
	Register(Widget{Name: "DescParent", Category: "inputs", New: newFakeWidget})
	Register(Widget{
		Name: "DescChild", Category: "inputs", New: newFakeWidget,
		Features: []FieldSpec{
			{
				Name: "Tone", Type: FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*varFake).text },
				Set: func(w core.Widget, v any) { w.(*varFake).text = v.(string) },
			},
		},
	})
	t.Cleanup(resetVariants)
	RegisterVariant(Variant{
		Base: "DescParent", Name: "V",
		Descendants: []DescendantRule{
			{Role: "hero", Base: "DescChild", Overrides: []FieldOverride{{Field: "Tone", Value: "v"}}},
		},
	})
	root := &descHookFake{varFake: newFakeWidget("root").(*varFake)}
	kid := newFakeWidget("kid").(*varFake)
	kid.StyleRole = "hero"
	root.AddChild(kid)
	if err := ApplyVariant(root, "DescParent", "V"); err != nil {
		t.Fatalf("ApplyVariant: %v", err)
	}
	if kid.text != "v" {
		t.Errorf("walk did not style current child: tone = %q", kid.text)
	}
	if len(root.kept) != 1 || root.kept[0].Role != "hero" {
		t.Errorf("hook kept %+v, want the variant's rules", root.kept)
	}
}

// A variant pinning a data field is refused: per-row content is owned by
// bindings, never by a look.
func TestRegisterVariantDataFieldPanics(t *testing.T) {
	registerButtonBase(t)
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on override of a data (Fields) field")
		}
	}()
	RegisterVariant(Variant{
		Base:           "Button",
		Name:           "Bad",
		FieldOverrides: []FieldOverride{{Field: "Text", Value: "hi"}},
	})
}

func TestRegisterVariantUnknownFieldPanics(t *testing.T) {
	registerButtonBase(t)
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on override of a field the base lacks")
		}
	}()
	RegisterVariant(Variant{
		Base:           "Button",
		Name:           "Bad",
		FieldOverrides: []FieldOverride{{Field: "Nope", Value: 1}},
	})
}

func TestRegisterVariantUnknownInspectorFieldPanics(t *testing.T) {
	registerButtonBase(t)
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on inspector field the base lacks")
		}
	}()
	RegisterVariant(Variant{Base: "Button", Name: "Bad", InspectorFields: []string{"Nope"}})
}

func TestRegisterVariantUnknownBasePanics(t *testing.T) {
	reset()
	resetVariants()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on unknown base")
		}
	}()
	RegisterVariant(Variant{Base: "Ghost", Name: "X"})
}

func TestApplyVariantUnknownReturnsError(t *testing.T) {
	registerButtonBase(t)
	w := newFakeWidget("b1")
	if err := ApplyVariant(w, "Button", "Nope"); err == nil {
		t.Fatal("expected error applying an unknown variant")
	}
	if err := ApplyVariant(w, "Ghost", "Nope"); err == nil {
		t.Fatal("expected error applying against an unknown base")
	}
}

func TestVariantsForAndAllVariantsHandOutCopies(t *testing.T) {
	registerButtonBase(t)
	RegisterVariant(Variant{Base: "Button", Name: "Tonal", InspectorFields: []string{"Text"}})
	got := VariantsFor("Button")
	if len(got) != 1 || got[0].Name != "Tonal" {
		t.Fatalf("VariantsFor = %+v, want the one registered variant", got)
	}
	got[0].InspectorFields[0] = "Mutated"
	if again, _ := LookupVariant("Button", "Tonal"); again.InspectorFields[0] != "Text" {
		t.Fatalf("editing the returned value reached the registry: %v", again.InspectorFields)
	}
	if all := AllVariants(); len(all) != 1 || all[0].Base != "Button" {
		t.Errorf("AllVariants = %+v", all)
	}
	if VariantsFor("Ghost") != nil {
		t.Error("VariantsFor(unknown base) must be nil")
	}
}

// A plain alias resolves to a copy of its target's definition under the new
// name, and a patched alias layers its own overrides on top — the "alias
// with overrides" case — without touching the target's own stored Variant.
func TestRegisterVariantAlias(t *testing.T) {
	registerButtonBase(t)
	RegisterBuiltinVariant(Variant{
		Base:            "Button",
		Name:            "Primary",
		Summary:         "The primary recipe.",
		FieldOverrides:  []FieldOverride{{Field: "Enabled", Value: true}},
		InspectorFields: []string{"Text"},
	})

	RegisterVariantAlias("Button", "Highlighted", "Primary")
	alias, ok := LookupVariant("Button", "Highlighted")
	if !ok {
		t.Fatal("LookupVariant(Highlighted) returned ok=false")
	}
	if !alias.BuiltIn {
		t.Error("plain alias should carry BuiltIn like its target")
	}
	if len(alias.FieldOverrides) != 1 || alias.FieldOverrides[0] != (FieldOverride{Field: "Enabled", Value: true}) {
		t.Fatalf("plain alias FieldOverrides = %+v, want the target's own", alias.FieldOverrides)
	}

	RegisterVariantAlias("Button", "Dimmed", "Primary", func(v *Variant) {
		v.Summary = "Alias of Primary with Enabled pinned off."
		v.FieldOverrides = append(v.FieldOverrides, FieldOverride{Field: "Enabled", Value: false})
	})
	patched, ok := LookupVariant("Button", "Dimmed")
	if !ok {
		t.Fatal("LookupVariant(Dimmed) returned ok=false")
	}
	if patched.Summary != "Alias of Primary with Enabled pinned off." {
		t.Errorf("patched alias Summary = %q", patched.Summary)
	}
	if len(patched.FieldOverrides) != 2 {
		t.Fatalf("patched alias FieldOverrides = %+v, want 2 (Count inherited, Enabled added)", patched.FieldOverrides)
	}

	// The target's own stored Variant must be untouched by either alias.
	target, _ := LookupVariant("Button", "Primary")
	if len(target.FieldOverrides) != 1 {
		t.Fatalf("Primary.FieldOverrides mutated by aliasing: %+v", target.FieldOverrides)
	}
}

// RegisterVariantAlias panics when the target is not registered yet — the
// author must register the real recipe before its aliases, typically
// earlier in the same init.
func TestRegisterVariantAliasPanicsOnUnknownTarget(t *testing.T) {
	registerButtonBase(t)
	defer func() {
		if recover() == nil {
			t.Fatal("RegisterVariantAlias with an unregistered target should panic")
		}
	}()
	RegisterVariantAlias("Button", "Alias", "NoSuchTarget")
}

// TestVirtualChildSpecsUsesKindIndex pins the Register-time kind index:
// lookups resolve, unknown kinds miss, and reset drops the index.
func TestVirtualChildSpecsUsesKindIndex(t *testing.T) {
	reset()
	resetVariants()
	t.Cleanup(resetVariants)
	Register(Widget{Name: "Grid2", Category: "inputs", New: newFakeWidget,
		ChildKinds: []ChildKind{{Name: "Grid2Cell", Specs: []FieldSpec{
			{Name: "Border", Type: FieldInt, Default: 0, Get: func(w core.Widget) any { return 0 }, Set: func(w core.Widget, v any) {}},
		}}},
	})
	parent, specs, ok := VirtualChildSpecs("Grid2Cell")
	if !ok || parent != "Grid2" || len(specs) != 1 {
		t.Fatalf("VirtualChildSpecs = %q/%d/%v", parent, len(specs), ok)
	}
	if _, _, ok := VirtualChildSpecs("Nope"); ok {
		t.Error("unknown kind resolved")
	}
	reset()
	if _, _, ok := VirtualChildSpecs("Grid2Cell"); ok {
		t.Error("kind survived reset")
	}
}
