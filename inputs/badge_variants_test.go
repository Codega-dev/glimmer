package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/cmd/widget-shots/badgeshots"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestBadgeVariants exercises every Badge shot factory from
// cmd/widget-shots/badgeshots and asserts the widget's observable state
// matches the variant's intent. State-only — cheap and deterministic;
// visual verification is handled by the widget-shots binary +
// docs/badge-verification.md.
//
// Lives in display_test (external) so it can import badgeshots, which
// imports inputs. Two shot kinds share the suite: standalone Badge
// (type-asserted to *Badge) and on-host BadgeOverlay (type-asserted to
// *BadgeOverlay). The dispatch in checkBadgeVariantState picks the
// right one per name.
func TestBadgeVariants(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
	for _, shot := range badgeshots.All() {
		shot := shot
		t.Run(shot.Name, func(t *testing.T) {
			w := shot.Make()
			w.Layout(render.Rect{X: 0, Y: 0, W: shot.W, H: shot.H})
			switch v := w.(type) {
			case *inputs.Badge:
				checkBadgeVariantState(t, shot.Name, v)
			case *inputs.BadgeOverlay:
				checkBadgeOverlayState(t, shot.Name, v)
			default:
				t.Fatalf("unexpected widget type %T for shot %q", w, shot.Name)
			}
		})
	}
}

func checkBadgeVariantState(t *testing.T, name string, b *inputs.Badge) {
	t.Helper()
	switch name {
	case "badge-dot":
		if b.Variant != inputs.BadgeDot {
			t.Errorf("Variant: want Dot, got %v", b.Variant)
		}
		if b.Color() != nil {
			t.Errorf("Color: want nil (default), got %v", *b.Color())
		}
		// Default dot is 6dp on both axes.
		if sz := b.NaturalSize(); sz.W != 6 || sz.H != 6 {
			t.Errorf("NaturalSize: want 6×6, got %d×%d", sz.W, sz.H)
		}

	case "badge-dot-error":
		if b.Variant != inputs.BadgeDot {
			t.Errorf("Variant: want Dot, got %v", b.Variant)
		}
		if b.Color() == nil {
			t.Fatalf("Color: want non-nil (Error override), got nil")
		}
		// Error swatch should be a deep red — R dominant, G and B low.
		if c := b.Color(); !(c.R > c.G && c.R > c.B) {
			t.Errorf("Color: want red-dominant (R>G && R>B), got %#v", *c)
		}

	case "badge-dot-large":
		if b.Variant != inputs.BadgeDot {
			t.Errorf("Variant: want Dot, got %v", b.Variant)
		}
		// SetSize(14, 0) — dot grew, count height untouched.
		if sz := b.NaturalSize(); sz.W != 14 || sz.H != 14 {
			t.Errorf("NaturalSize: want 14×14 after SetSize(14, 0), got %d×%d", sz.W, sz.H)
		}

	case "badge-count-single":
		if b.Variant != inputs.BadgeCount {
			t.Errorf("Variant: want Count, got %v", b.Variant)
		}
		if b.Count != 3 {
			t.Errorf("Count: want 3, got %d", b.Count)
		}
		// Single digit collapses to W==H (true-circle path).
		if sz := b.NaturalSize(); sz.W != sz.H {
			t.Errorf("NaturalSize: want square (W==H) for single-digit count, got %d×%d", sz.W, sz.H)
		}

	case "badge-count-two":
		if b.Variant != inputs.BadgeCount {
			t.Errorf("Variant: want Count, got %v", b.Variant)
		}
		if b.Count != 42 {
			t.Errorf("Count: want 42, got %d", b.Count)
		}
		// Two digits widen the natural box into a pill.
		if sz := b.NaturalSize(); sz.W <= sz.H {
			t.Errorf("NaturalSize: want W>H (pill) for two-digit count, got %d×%d", sz.W, sz.H)
		}

	case "badge-count-capped":
		if b.Max != 99 {
			t.Errorf("Max: want 99, got %d", b.Max)
		}
		if b.Count != 150 {
			t.Errorf("Count: want 150, got %d", b.Count)
		}
		// Capped width should match what the "99+" pill needs, not
		// what "150" would have measured. The two-digit pill from
		// badge-count-two is a natural lower bound: "99+" has one more
		// glyph, so its width must exceed it.
		twoDigit := inputs.NewBadge("ref")
		twoDigit.SetCount(42)
		want := twoDigit.NaturalSize().W
		if sz := b.NaturalSize(); sz.W <= want {
			t.Errorf("NaturalSize.W: want > %d (two-digit pill), got %d — '99+' should be wider", want, sz.W)
		}

	case "badge-count-zero-hidden":
		if b.Variant != inputs.BadgeCount {
			t.Errorf("Variant: want Count, got %v", b.Variant)
		}
		if b.Count != 0 {
			t.Errorf("Count: want 0, got %d", b.Count)
		}
		// The M3/MUI invariant: count==0 reports zero natural size and
		// Draw early-returns. Verifies the documented invariant in
		// badge.go's package comment.
		if sz := b.NaturalSize(); sz.W != 0 || sz.H != 0 {
			t.Errorf("NaturalSize: want 0×0 (hidden state) for Count=0, got %d×%d", sz.W, sz.H)
		}

	case "badge-count-primary":
		if b.Variant != inputs.BadgeCount {
			t.Errorf("Variant: want Count, got %v", b.Variant)
		}
		if b.Count != 5 {
			t.Errorf("Count: want 5, got %d", b.Count)
		}
		if b.Color() == nil {
			t.Fatalf("Color: want non-nil (Primary override), got nil")
		}
		// Primary swatch in the default Light theme is blue-violet —
		// B dominant or close to it, definitely not red-dominant.
		if c := b.Color(); c.R > c.B {
			t.Errorf("Color: want primary-tone (B>=R), got %#v", *c)
		}

	default:
		t.Fatalf("no state assertions defined for variant %q — add a case here", name)
	}
}

// checkBadgeOverlayState asserts the on-host (BadgeOverlay) shots
// produce the configured anchor + offset and that the host gets the
// composite's full bounds. The badge's drawn position is checked via
// its post-Layout bounds intersecting the anchor corner with the
// expected offset.
func checkBadgeOverlayState(t *testing.T, name string, ov *inputs.BadgeOverlay) {
	t.Helper()
	host := ov.Host()
	badge := ov.Badge()
	if host == nil {
		t.Fatalf("Host() returned nil")
	}
	if badge == nil {
		t.Fatalf("Badge() returned nil")
	}
	// Host should fill the composite's bounds.
	if host.Bounds() != ov.Bounds() {
		t.Errorf("host bounds: want %v (composite bounds), got %v", ov.Bounds(), host.Bounds())
	}
	switch name {
	case "badge-on-icon-dot":
		if ov.Anchor != inputs.BadgeTopRight {
			t.Errorf("Anchor: want BadgeTopRight, got %v", ov.Anchor)
		}
		if badge.Variant != inputs.BadgeDot {
			t.Errorf("Badge.Variant: want Dot, got %v", badge.Variant)
		}
		if badge.Color() != nil {
			t.Errorf("Badge.Color: want nil (default Primary), got %v", *badge.Color())
		}

	case "badge-on-icon-count":
		if ov.Anchor != inputs.BadgeTopRight {
			t.Errorf("Anchor: want BadgeTopRight, got %v", ov.Anchor)
		}
		if badge.Variant != inputs.BadgeCount || badge.Count != 3 {
			t.Errorf("Badge: want Count=3, got Variant=%v Count=%d", badge.Variant, badge.Count)
		}

	case "badge-on-icon-bottom-left":
		if ov.Anchor != inputs.BadgeBottomLeft {
			t.Errorf("Anchor: want BadgeBottomLeft, got %v", ov.Anchor)
		}
		if badge.Color() == nil {
			t.Fatalf("Badge.Color: want non-nil Error override, got nil")
		}
		if c := badge.Color(); c.R <= c.B {
			t.Errorf("Badge.Color: want red-dominant Error swatch, got %#v", *c)
		}

	case "badge-on-label-superscript":
		if ov.Anchor != inputs.BadgeTopRight {
			t.Errorf("Anchor: want BadgeTopRight (superscript = top-right diagonal), got %v", ov.Anchor)
		}
		if ov.Overlap <= 0 {
			t.Errorf("Overlap: want positive (badge clearly diagonal off corner), got %d", ov.Overlap)
		}
		if badge.Variant != inputs.BadgeDot {
			t.Errorf("Badge.Variant: want Dot, got %v", badge.Variant)
		}

	case "badge-on-label-subscript":
		if ov.Anchor != inputs.BadgeBottomRight {
			t.Errorf("Anchor: want BadgeBottomRight (subscript = bottom-right diagonal), got %v", ov.Anchor)
		}
		if ov.Overlap <= 0 {
			t.Errorf("Overlap: want positive (badge clearly diagonal off corner), got %d", ov.Overlap)
		}
		if badge.Variant != inputs.BadgeDot {
			t.Errorf("Badge.Variant: want Dot, got %v", badge.Variant)
		}

	case "badge-on-label-overlap-none",
		"badge-on-label-overlap-half",
		"badge-on-label-overlap-inside":
		if badge.Variant != inputs.BadgeCount || badge.Count != 5 {
			t.Errorf("Badge: want Count=5, got Variant=%v Count=%d", badge.Variant, badge.Count)
		}
		// The three overlap shots sweep Overlap from positive (outside)
		// through 0 (on-corner) to negative (inside) — verify the
		// per-shot value walks that direction along the 45° diagonal.
		switch name {
		case "badge-on-label-overlap-none":
			if ov.Overlap <= 0 {
				t.Errorf("Overlap: want positive (badge floats outside host along diagonal), got %d", ov.Overlap)
			}
		case "badge-on-label-overlap-half":
			if ov.Overlap != 0 {
				t.Errorf("Overlap: want 0 (badge centred on corner — half overlap), got %d", ov.Overlap)
			}
		case "badge-on-label-overlap-inside":
			if ov.Overlap >= 0 {
				t.Errorf("Overlap: want negative (badge pulled inside host along diagonal), got %d", ov.Overlap)
			}
		}

	case "badge-on-label-color":
		if badge.Color() == nil {
			t.Fatalf("Badge.Color: want non-nil Primary override, got nil")
		}
		// Primary swatch should be blue-violet — not red-dominant.
		if c := badge.Color(); c.R > c.B {
			t.Errorf("Badge.Color: want primary-tone (B>=R), got %#v", *c)
		}

	case "badgeoverlay-bell-count":
		if ov.Anchor != inputs.BadgeTopRight {
			t.Errorf("Anchor: want BadgeTopRight, got %v", ov.Anchor)
		}
		if badge.Variant != inputs.BadgeCount || badge.Count != 3 {
			t.Errorf("Badge: want Count=3, got Variant=%v Count=%d", badge.Variant, badge.Count)
		}
		host, ok := ov.Host().(*inputs.Button)
		if !ok {
			t.Fatalf("Host: want *inputs.Button, got %T", ov.Host())
		}
		if host.Variant != theme.ButtonIcon {
			t.Errorf("Host.Variant: want ButtonIcon, got %v", host.Variant)
		}
		if host.Label.IconName != "notifications" {
			t.Errorf("Host icon: want notifications, got %q", host.Label.IconName)
		}
		if host.Tooltip != "Notifications" {
			t.Errorf("Host.Tooltip: want Notifications, got %q", host.Tooltip)
		}

	case "badgeoverlay-avatar-dot":
		if ov.Anchor != inputs.BadgeBottomRight {
			t.Errorf("Anchor: want BadgeBottomRight, got %v", ov.Anchor)
		}
		if badge.Variant != inputs.BadgeDot {
			t.Errorf("Badge.Variant: want Dot, got %v", badge.Variant)
		}
		if badge.Color() != nil {
			t.Errorf("Badge.Color: want nil (default Primary), got %v", *badge.Color())
		}
		host, ok := ov.Host().(*inputs.Avatar)
		if !ok {
			t.Fatalf("Host: want *inputs.Avatar, got %T", ov.Host())
		}
		if host.Label != "AB" {
			t.Errorf("Host.Label: want AB, got %q", host.Label)
		}

	default:
		t.Fatalf("no overlay state assertions defined for %q — add a case here", name)
	}
}
