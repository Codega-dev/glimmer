package theme_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestDisplayAndHeadlineAppended pins the two display-size roles (owner
// decision 2026-11-25): they are appended after Placeholder so every value
// glimmer files and saved themes already store keeps its meaning, they
// materialize to FontSize 36 / weight 500 (Display) and 27 / weight 600
// (Headline) at base 18 and track BaseFontSize, and the role list offers both.
func TestDisplayAndHeadlineAppended(t *testing.T) {
	if theme.UITextStyleDisplay <= theme.UITextStylePlaceholder {
		t.Errorf("Display = %d, want > Placeholder (%d)", theme.UITextStyleDisplay, theme.UITextStylePlaceholder)
	}
	if theme.UITextStyleHeadline <= theme.UITextStylePlaceholder {
		t.Errorf("Headline = %d, want > Placeholder (%d)", theme.UITextStyleHeadline, theme.UITextStylePlaceholder)
	}
	if theme.UITextStyleDisplay >= theme.UITextStyleHeadline {
		t.Errorf("Display = %d, Headline = %d; want Display < Headline", theme.UITextStyleDisplay, theme.UITextStyleHeadline)
	}
	older := []struct {
		name string
		got  theme.UITextStyleVariant
		want int
	}{
		{"Inherit", theme.UITextStyleInherit, 0},
		{"Title", theme.UITextStyleTitle, 1},
		{"Subtitle", theme.UITextStyleSubtitle, 2},
		{"Body", theme.UITextStyleBody, 3},
		{"Label", theme.UITextStyleLabel, 4},
		{"Caption", theme.UITextStyleCaption, 5},
		{"Button", theme.UITextStyleButton, 6},
		{"Overline", theme.UITextStyleOverline, 7},
		{"Placeholder", theme.UITextStylePlaceholder, 8},
	}
	for _, o := range older {
		if int(o.got) != o.want {
			t.Errorf("UITextStyle%s = %d, want %d (persisted values never change)", o.name, o.got, o.want)
		}
	}

	check := func(tok theme.Tokens, v theme.UITextStyleVariant, name string, fs, weight int) {
		t.Helper()
		ts := tok.UITextStyles[v]
		if ts.FontSize != fs {
			t.Errorf("base %d: %s FontSize = %d, want %d", tok.BaseFontSize, name, ts.FontSize, fs)
		}
		if int(ts.Weight) != weight {
			t.Errorf("base %d: %s Weight = %d, want %d", tok.BaseFontSize, name, ts.Weight, weight)
		}
	}
	light := themes.Light().Tokens
	if light.BaseFontSize != 18 {
		t.Fatalf("Light BaseFontSize = %d, want 18", light.BaseFontSize)
	}
	check(light, theme.UITextStyleDisplay, "Display", 36, 500)
	check(light, theme.UITextStyleHeadline, "Headline", 27, 600)

	tk := themes.LightTokens()
	tk.BaseFontSize = 22
	big := themes.Build(tk).Tokens
	check(big, theme.UITextStyleDisplay, "Display", 44, 500)
	check(big, theme.UITextStyleHeadline, "Headline", 33, 600)

	listed := map[theme.UITextStyleVariant]string{}
	for _, o := range theme.UITextStyleVariants() {
		listed[o.Variant] = o.Name
	}
	if listed[theme.UITextStyleDisplay] != "Display" {
		t.Errorf("UITextStyleVariants() lists Display as %q, want \"Display\"", listed[theme.UITextStyleDisplay])
	}
	if listed[theme.UITextStyleHeadline] != "Headline" {
		t.Errorf("UITextStyleVariants() lists Headline as %q, want \"Headline\"", listed[theme.UITextStyleHeadline])
	}
}
