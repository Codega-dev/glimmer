package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestTypographyOptionsMatchVariants pins that the typography picker offers
// exactly the theme's UI text variants, in the same order, each labeled with
// its display name: a role added to theme.UITextStyleVariants() without a
// typographyOptions entry — or the other way round — fails here, so later
// tasks that add roles to both lists need no edit to this test.
func TestTypographyOptionsMatchVariants(t *testing.T) {
	variants := theme.UITextStyleVariants()
	if len(typographyOptions) != len(variants) {
		t.Fatalf("typographyOptions has %d entries, want %d (one per UITextStyleVariants entry)",
			len(typographyOptions), len(variants))
	}
	for i, o := range variants {
		opt := typographyOptions[i]
		if opt.Value != o.Variant {
			t.Errorf("typographyOptions[%d].Value = %v, want the UITextStyleVariants() value %v (%s)",
				i, opt.Value, o.Variant, o.Name)
		}
		if opt.Label != o.Name {
			t.Errorf("typographyOptions[%d].Label = %q, want %q", i, opt.Label, o.Name)
		}
	}
}
