package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// The theme built-in variants must be registered as catalog data so both the
// inspector and the Variants tab enumerate them.
func TestBuiltinVariantsAreCatalogData(t *testing.T) {
	got := map[string]bool{}
	for _, n := range catalog.Variants("Button") {
		got[n] = true
	}
	for _, want := range []string{"Filled", "Outlined", "Elevated", "Text", "Tab", "Icon", "Nav", "Close"} {
		if !got[want] {
			t.Errorf("built-in Button variant %q not registered as catalog data", want)
		}
	}
	// They must be flagged BuiltIn.
	for _, vi := range catalog.VariantsInfo("Button") {
		if !vi.BuiltIn {
			t.Errorf("Button variant %q should be BuiltIn", vi.Name)
		}
	}
}

// Applying the Nav built-in must select the ButtonNav variant and, through
// SetVariant, apply the icon-above nav-rail layout — on a real Button. (Button
// migrated to enum variants: the built-in sets the Variant FieldSpec, not a
// theme-style VariantName.)
func TestApplyBuiltinNavSetsIconAbove(t *testing.T) {
	b := NewButton("b1", "Home")
	if err := catalog.ApplyVariant(b, "Button", "Nav"); err != nil {
		t.Fatalf("ApplyVariant Nav: %v", err)
	}
	if b.Variant != theme.ButtonNav {
		t.Errorf("Variant = %v, want ButtonNav", b.Variant)
	}
	if !b.Label.IconAbove {
		t.Error("Nav built-in did not apply the icon-above layout via SetVariant")
	}
}

// Applying the Icon built-in must select ButtonIcon and yield the icon-button
// sizing via isIconVariant (which falls through to the Variant enum).
func TestApplyBuiltinIconSizes(t *testing.T) {
	b := NewButton("b1", "")
	if err := catalog.ApplyVariant(b, "Button", "Icon"); err != nil {
		t.Fatalf("ApplyVariant Icon: %v", err)
	}
	if b.Variant != theme.ButtonIcon {
		t.Errorf("Variant = %v, want ButtonIcon", b.Variant)
	}
	if !b.isIconVariant() {
		t.Error("Icon built-in did not register as an icon variant")
	}
}

// Applying the Close built-in must select ButtonClose and join the icon-button
// family with the dense tab-close geometry — on a real Button.
func TestApplyBuiltinCloseSelectsDenseDismiss(t *testing.T) {
	b := NewButton("b1", "")
	if err := catalog.ApplyVariant(b, "Button", "Close"); err != nil {
		t.Fatalf("ApplyVariant Close: %v", err)
	}
	if b.Variant != theme.ButtonClose {
		t.Errorf("Variant = %v, want ButtonClose", b.Variant)
	}
	if !b.isIconVariant() || !b.isCloseVariant() {
		t.Error("Close built-in did not register as the close variant")
	}
	if glyph, pad := b.iconVariantMetrics(); glyph+2*pad != closeButtonSize() {
		t.Errorf("Close target = %d, want tab-close %d", glyph+2*pad, closeButtonSize())
	}
}
