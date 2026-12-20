package theme_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestDisplayRolesAppended pins the two display roles' place in the persisted
// enum: Display Small, Headline and Strong keep the values glimmer files and
// saved themes already store, Display Large and Display Medium are appended
// after Strong, and the display order leads with them.
func TestDisplayRolesAppended(t *testing.T) {
	for _, tc := range []struct {
		name string
		got  theme.UITextStyleVariant
		want int
	}{
		{"UITextStyleDisplaySmall", theme.UITextStyleDisplaySmall, 9},
		{"UITextStyleHeadline", theme.UITextStyleHeadline, 10},
		{"UITextStyleStrong", theme.UITextStyleStrong, 11},
		{"UITextStyleDisplayLarge", theme.UITextStyleDisplayLarge, 12},
		{"UITextStyleDisplayMedium", theme.UITextStyleDisplayMedium, 13},
	} {
		if int(tc.got) != tc.want {
			t.Errorf("%s = %d, want %d (persisted values never change)", tc.name, int(tc.got), tc.want)
		}
	}

	wantOrder := []string{
		"Inherit",
		"Display Large",
		"Display Medium",
		"Display Small",
		"Headline",
		"Title",
		"Subtitle",
		"Body",
		"Strong",
		"Label",
		"Caption",
		"Button",
		"Overline",
		"Placeholder",
	}
	options := theme.UITextStyleVariants()
	if len(options) != len(wantOrder) {
		t.Fatalf("UITextStyleVariants() has %d entries, want %d", len(options), len(wantOrder))
	}
	for i, want := range wantOrder {
		if options[i].Name != want {
			t.Errorf("UITextStyleVariants()[%d].Name = %q, want %q", i, options[i].Name, want)
		}
	}
}

// TestDisplayRolesResolve pins the two display faces: Display Large is
// FontSize 72 at weight 300 and Display Medium FontSize 56 at weight 300,
// under both shipped themes.
func TestDisplayRolesResolve(t *testing.T) {
	for name, th := range map[string]*theme.Theme{"Light": themes.Light(), "Dark": themes.Dark()} {
		tok := th.Tokens
		large := tok.UITextStyles[theme.UITextStyleDisplayLarge]
		if large.FontSize != 72 {
			t.Errorf("%s: Display Large FontSize = %d, want 72", name, large.FontSize)
		}
		if int(large.Weight) != 300 {
			t.Errorf("%s: Display Large Weight = %d, want 300", name, large.Weight)
		}
		medium := tok.UITextStyles[theme.UITextStyleDisplayMedium]
		if medium.FontSize != 56 {
			t.Errorf("%s: Display Medium FontSize = %d, want 56", name, medium.FontSize)
		}
		if int(medium.Weight) != 300 {
			t.Errorf("%s: Display Medium Weight = %d, want 300", name, medium.Weight)
		}
	}
}

// TestSavedThemeWithoutDisplayLargeMediumGetsDefaults pins the append-only
// contract: a theme saved before the two display roles existed loads with
// those slots zero, and the builder fills both defaults (FontSize 72 and 56
// at weight 300).
func TestSavedThemeWithoutDisplayLargeMediumGetsDefaults(t *testing.T) {
	tk := themes.LightTokens()
	built := themes.Build(tk).Tokens
	if built.UITextStyles[theme.UITextStyleDisplayLarge].FontSize == 0 {
		t.Fatal("freshly built Light theme leaves Display Large unpopulated")
	}
	if built.UITextStyles[theme.UITextStyleDisplayMedium].FontSize == 0 {
		t.Fatal("freshly built Light theme leaves Display Medium unpopulated")
	}

	// Simulate a saved theme from before Display Large and Display Medium
	// existed: the missing trailing slots decode as zero.
	old := built
	old.UITextStyles[theme.UITextStyleDisplayLarge] = theme.TextStyle{}
	old.UITextStyles[theme.UITextStyleDisplayMedium] = theme.TextStyle{}
	rebuilt := themes.Build(old).Tokens

	large := rebuilt.UITextStyles[theme.UITextStyleDisplayLarge]
	if large.FontSize != 72 {
		t.Errorf("defaulted Display Large FontSize = %d, want 72", large.FontSize)
	}
	if int(large.Weight) != 300 {
		t.Errorf("defaulted Display Large Weight = %d, want 300", large.Weight)
	}
	medium := rebuilt.UITextStyles[theme.UITextStyleDisplayMedium]
	if medium.FontSize != 56 {
		t.Errorf("defaulted Display Medium FontSize = %d, want 56", medium.FontSize)
	}
	if int(medium.Weight) != 300 {
		t.Errorf("defaulted Display Medium Weight = %d, want 300", medium.Weight)
	}
}
