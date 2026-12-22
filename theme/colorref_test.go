package theme

import (
	"image/color"
	"testing"
)

func TestColorRef_EncodeParseRoundTrip(t *testing.T) {
	ref := EncodeColorRef("Theme", "Primary Container")
	if !IsColorRef(ref) {
		t.Fatalf("EncodeColorRef produced a non-ref: %q", ref)
	}
	pal, name, ok := ParseColorRef(ref)
	if !ok || pal != "Theme" || name != "Primary Container" {
		t.Fatalf("ParseColorRef(%q) = %q,%q,%v; want Theme,Primary Container,true", ref, pal, name, ok)
	}
}

func TestColorRef_LiteralIsNotARef(t *testing.T) {
	if IsColorRef("#3b5bdb") {
		t.Fatal("a hex literal must not be treated as a color ref")
	}
	if _, _, ok := ParseColorRef("#3b5bdb"); ok {
		t.Fatal("ParseColorRef should reject a hex literal")
	}
}

func TestResolveColorRef_FollowsActiveTheme(t *testing.T) {
	prev := activeTheme
	t.Cleanup(func() { activeTheme = prev })

	want := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	SetTheme(&Theme{Tokens: Tokens{Primary: want}})

	got, ok := ResolveColorRef(EncodeColorRef(ThemePaletteName, "Primary"))
	if !ok {
		t.Fatal("ResolveColorRef could not resolve Theme/Primary")
	}
	if got != want {
		t.Fatalf("resolved %v, want %v", got, want)
	}

	// The ref tracks the token: swap the theme and re-resolve.
	want2 := color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}
	SetTheme(&Theme{Tokens: Tokens{Primary: want2}})
	got2, _ := ResolveColorRef(EncodeColorRef(ThemePaletteName, "Primary"))
	if got2 != want2 {
		t.Fatalf("after SetTheme resolved %v, want %v", got2, want2)
	}
}

func TestResolveColorRef_UnknownReturnsFalse(t *testing.T) {
	if _, ok := ResolveColorRef("token:Nope/Missing"); ok {
		t.Fatal("unknown palette should not resolve")
	}
	if _, ok := ResolveColorRef("token:Theme/NotASwatch"); ok {
		t.Fatal("unknown swatch should not resolve")
	}
}

func TestSubscribeThemeChange_Cancel(t *testing.T) {
	saved := append([]*themeChangeHook(nil), themeChangeHooks...)
	t.Cleanup(func() { themeChangeHooks = saved })

	calls := 0
	cancel := SubscribeThemeChange(func() { calls++ })
	SetTheme(&Theme{})
	if calls != 1 {
		t.Fatalf("hook fired %d times before cancel, want 1", calls)
	}
	cancel()
	SetTheme(&Theme{})
	if calls != 1 {
		t.Fatalf("hook fired %d times after cancel, want 1", calls)
	}
}
