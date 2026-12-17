package theme_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestStrongRoleAppended pins the Strong role's place in the persisted enum:
// Display Small and Headline keep the values glimmer files and saved themes
// already store, and Strong is the last variant, directly after Headline.
func TestStrongRoleAppended(t *testing.T) {
	if got, want := int(theme.UITextStyleDisplaySmall), 9; got != want {
		t.Errorf("UITextStyleDisplaySmall = %d, want %d (persisted values never change)", got, want)
	}
	if got, want := int(theme.UITextStyleHeadline), 10; got != want {
		t.Errorf("UITextStyleHeadline = %d, want %d (persisted values never change)", got, want)
	}
	if got, want := int(theme.UITextStyleStrong), 11; got != want {
		t.Errorf("UITextStyleStrong = %d, want %d (appended after Headline)", got, want)
	}

	listed := map[theme.UITextStyleVariant]string{}
	order := []theme.UITextStyleVariant{}
	for _, o := range theme.UITextStyleVariants() {
		listed[o.Variant] = o.Name
		order = append(order, o.Variant)
	}
	if listed[theme.UITextStyleStrong] != "Strong" {
		t.Errorf("UITextStyleVariants() lists Strong as %q, want \"Strong\"", listed[theme.UITextStyleStrong])
	}
	bodyAt, strongAt := -1, -1
	for i, v := range order {
		if v == theme.UITextStyleBody {
			bodyAt = i
		}
		if v == theme.UITextStyleStrong {
			strongAt = i
		}
	}
	if bodyAt < 0 || strongAt != bodyAt+1 {
		t.Errorf("Strong is at display index %d, want directly after Body at %d", strongAt, bodyAt)
	}
}

// TestStrongResolvesToBodySize pins the Strong face: Body's FontSize at
// weight 700, under both shipped themes.
func TestStrongResolvesToBodySize(t *testing.T) {
	for name, th := range map[string]*theme.Theme{"Light": themes.Light(), "Dark": themes.Dark()} {
		tok := th.Tokens
		body := tok.UITextStyles[theme.UITextStyleBody]
		strong := tok.UITextStyles[theme.UITextStyleStrong]
		if strong.FontSize != body.FontSize {
			t.Errorf("%s: Strong FontSize = %d, want Body's %d", name, strong.FontSize, body.FontSize)
		}
		if int(strong.Weight) != 700 {
			t.Errorf("%s: Strong Weight = %d, want 700", name, strong.Weight)
		}
		if body.FontSize != 16 {
			t.Errorf("%s: Body FontSize = %d, want 16", name, body.FontSize)
		}
	}
}

// TestSavedThemeWithoutStrongGetsDefault pins the append-only contract: a
// theme saved before Strong existed loads with that slot zero, and the
// builder fills the default (Body size, weight 700).
func TestSavedThemeWithoutStrongGetsDefault(t *testing.T) {
	tk := themes.LightTokens()
	built := themes.Build(tk).Tokens
	if built.UITextStyles[theme.UITextStyleStrong].FontSize == 0 {
		t.Fatal("freshly built Light theme leaves Strong unpopulated")
	}

	// Simulate a saved theme from before Strong existed: every populated
	// role decodes as saved, and the missing trailing slot decodes as zero.
	old := built
	old.UITextStyles[theme.UITextStyleStrong] = theme.TextStyle{}
	got := themes.Build(old).Tokens.UITextStyles[theme.UITextStyleStrong]
	body := built.UITextStyles[theme.UITextStyleBody]
	if got.FontSize != body.FontSize {
		t.Errorf("defaulted Strong FontSize = %d, want Body's %d", got.FontSize, body.FontSize)
	}
	if int(got.Weight) != 700 {
		t.Errorf("defaulted Strong Weight = %d, want 700", got.Weight)
	}
}
