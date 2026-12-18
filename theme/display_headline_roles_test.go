package theme_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestDisplayAndHeadlineAppended pins the two display-size roles (owner
// decision 2026-11-25): they are appended after Placeholder so every value
// glimmer files and saved themes already store keeps its meaning, they
// materialize to FontSize 36 / weight 500 (Display Small) and 27 / weight 600
// (Headline) at base 18 and track BaseFontSize, and the role list offers both.
func TestDisplayAndHeadlineAppended(t *testing.T) {
	if theme.UITextStyleDisplaySmall <= theme.UITextStylePlaceholder {
		t.Errorf("Display Small = %d, want > Placeholder (%d)", theme.UITextStyleDisplaySmall, theme.UITextStylePlaceholder)
	}
	if theme.UITextStyleHeadline <= theme.UITextStylePlaceholder {
		t.Errorf("Headline = %d, want > Placeholder (%d)", theme.UITextStyleHeadline, theme.UITextStylePlaceholder)
	}
	if theme.UITextStyleDisplaySmall >= theme.UITextStyleHeadline {
		t.Errorf("Display Small = %d, Headline = %d; want Display Small < Headline", theme.UITextStyleDisplaySmall, theme.UITextStyleHeadline)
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
	check(light, theme.UITextStyleDisplaySmall, "Display Small", 36, 500)
	check(light, theme.UITextStyleHeadline, "Headline", 27, 600)

	tk := themes.LightTokens()
	tk.BaseFontSize = 22
	big := themes.Build(tk).Tokens
	check(big, theme.UITextStyleDisplaySmall, "Display Small", 44, 500)
	check(big, theme.UITextStyleHeadline, "Headline", 33, 600)

	listed := map[theme.UITextStyleVariant]string{}
	for _, o := range theme.UITextStyleVariants() {
		listed[o.Variant] = o.Name
	}
	if listed[theme.UITextStyleDisplaySmall] != "Display Small" {
		t.Errorf("UITextStyleVariants() lists Display Small as %q, want \"Display Small\"", listed[theme.UITextStyleDisplaySmall])
	}
	if listed[theme.UITextStyleHeadline] != "Headline" {
		t.Errorf("UITextStyleVariants() lists Headline as %q, want \"Headline\"", listed[theme.UITextStyleHeadline])
	}
}

// TestDisplaySmallRename pins the 2026-12-17 owner rename of the Display
// role: Display Small keeps persisted value 9, the old identifier stays as a
// deprecated alias of the same value, and the role list names it "Display
// Small" ahead of Headline. It does not pin Display Small's exact list
// index: display-large-medium later lists Display Large and Display Medium
// between Inherit and Display Small.
func TestDisplaySmallRename(t *testing.T) {
	if got, want := int(theme.UITextStyleDisplaySmall), 9; got != want {
		t.Errorf("UITextStyleDisplaySmall = %d, want %d (persisted values never change)", got, want)
	}
	if theme.UITextStyleDisplay != theme.UITextStyleDisplaySmall {
		t.Errorf("UITextStyleDisplay = %d, want the UITextStyleDisplaySmall value %d",
			int(theme.UITextStyleDisplay), int(theme.UITextStyleDisplaySmall))
	}
	variants := theme.UITextStyleVariants()
	smallAt, headlineAt := -1, -1
	for i, o := range variants {
		switch o.Variant {
		case theme.UITextStyleDisplaySmall:
			smallAt = i
			if o.Name != "Display Small" {
				t.Errorf("UITextStyleVariants() names Display Small %q, want \"Display Small\"", o.Name)
			}
		case theme.UITextStyleHeadline:
			headlineAt = i
		}
	}
	if smallAt < 0 {
		t.Fatal("UITextStyleVariants() does not list Display Small")
	}
	if headlineAt < 0 || smallAt > headlineAt {
		t.Errorf("Display Small is at list index %d, Headline at %d; want Display Small listed before Headline", smallAt, headlineAt)
	}
}
