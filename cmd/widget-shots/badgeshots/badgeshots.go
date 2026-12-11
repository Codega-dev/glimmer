// Package badgeshots provides Badge (MUI Badge) widget shot factories
// shared by the widget-shots binary and the glimmer/display state-
// assertion tests. Standalone in this suite — anchored / host-context
// rendering lives in the host widget's suite (TabView's with-badges
// shot exercises the M3/MUI corner-indicator placement).
package badgeshots

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// paddedWrap is a minimal local widget that surrounds its child with
// uniform padding on all four sides. Used by the overlap-inside shot
// so the host has visible vertical room for a diagonally inset badge —
// on a bare text Label the badge fills the label height and the
// diagonal inset is invisible. Local to this file; not a candidate for
// the framework (we already have themed Container; this avoids pulling
// theme into a one-off shot helper).
type paddedWrap struct {
	*core.BaseWidget
	child core.Widget
	pad   int
}

func paddedHost(child core.Widget, pad int) core.Widget {
	p := &paddedWrap{
		BaseWidget: core.NewBaseWidget("padded-host"),
		child:      child,
		pad:        pad,
	}
	child.SetParent(p)
	return p
}

func (p *paddedWrap) Children() []core.Widget { return []core.Widget{p.child} }

func (p *paddedWrap) Measure(c render.Constraints) render.Size {
	ic := render.Constraints{MaxW: c.MaxW - 2*p.pad, MaxH: c.MaxH - 2*p.pad}
	sz := p.child.Measure(ic)
	return render.Size{W: sz.W + 2*p.pad, H: sz.H + 2*p.pad}
}

func (p *paddedWrap) Layout(r render.Rect) {
	p.SetBounds(r)
	// Floored: a host smaller than its own padding otherwise hands the child a
	// negative size, which reads downstream as a widget that simply is not
	// there.
	p.child.Layout(render.Rect{
		X: r.X + p.pad,
		Y: r.Y + p.pad,
		W: max(0, r.W-2*p.pad),
		H: max(0, r.H-2*p.pad),
	})
}

func (p *paddedWrap) Draw(s canvas.Surface) { p.child.Draw(s) }

// Shot describes one Badge variant — either a standalone Badge or a
// BadgeOverlay (badge composed onto a host widget). Make returns the
// rendered widget as a core.Widget so both kinds share one slice; state
// tests type-assert back to *Badge or *BadgeOverlay as needed.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget is kept for parity with the other shot suites; it's the
// same call as Make for this suite since Shot.Make already returns the
// generic widget type.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every Badge shot in stable order. Standalone shots first,
// then on-host (BadgeOverlay) shots — those exercise anchor / overlap /
// color in the typical MUI Badge use case of riding an icon or label.
func All() []Shot {
	return []Shot{
		// Standalone Badge — small primitives.
		shotDot(),
		shotDotError(),
		shotDotLarge(),
		shotCountSingle(),
		shotCountTwo(),
		shotCountCapped(),
		shotCountZeroHidden(),
		shotCountPrimary(),

		// BadgeOverlay — Badge anchored to a host widget. Mirrors the
		// MUI <Badge><Icon /></Badge> composition pattern.
		shotOnIconDot(),
		shotOnIconCount(),
		shotOnIconBottomLeft(),
		shotBadgeOverlayBellCount(),
		shotBadgeOverlayAvatarDot(),
		shotOnLabelSuperscript(),
		shotOnLabelSubscript(),
		shotOnLabelOverlapNone(),
		shotOnLabelOverlapHalf(),
		shotOnLabelOverlapInside(),
		shotOnLabelColor(),
	}
}

// errorColor resolves the Error tone from the active theme at factory-call
// time so the dot renders the theme's Error in both light and dark renders.
func errorColor() *color.RGBA {
	c := theme.Active().Tokens.Error
	return &c
}

// primaryColor resolves the Primary tone from the active theme at
// factory-call time so the dot tracks the theme instead of a fixed swatch.
func primaryColor() *color.RGBA {
	c := theme.Active().Tokens.Primary
	return &c
}

// ── shot factories ───────────────────────────────────────────────────────

func shotDot() Shot {
	return Shot{
		Name: "badge-dot", W: 160, H: 80,
		Desc:   "Default Badge: BadgeDot variant with no explicit color, so it resolves to Tokens.Primary. 6dp diameter — small enough to read as an unobtrusive 'something is here' marker yet big enough that DrawFilledCircle's centre-distance + AA-rim renders a clean round shape.",
		Expect: "A tiny round Primary-toned dot centred in the canvas. Hard edge anti-aliased so the silhouette reads as a circle and not a square.",
		Make: func() core.Widget {
			return inputs.NewBadge("dot")
		},
	}
}

func shotDotError() Shot {
	return Shot{
		Name: "badge-dot-error", W: 160, H: 80,
		Desc:   "BadgeDot with the Color override set to the Error swatch — the typical M3 'unsaved changes' / dirty-file mark, where the same dot widget but with semantic Error tone signals an alert rather than the default Primary 'attention' tone.",
		Expect: "A tiny round dot in Error red (deep red, not the Primary purple). Same shape and size as badge-dot — only the colour differs.",
		Make: func() core.Widget {
			b := inputs.NewBadge("dot-error")
			b.SetColor(*errorColor())
			return b
		},
	}
}

func shotDotLarge() Shot {
	return Shot{
		Name: "badge-dot-large", W: 160, H: 80,
		Desc:   "BadgeDot at a custom size via SetSize(14, 0). Verifies the dot stays round at larger diameters — DrawFilledCircle's distance-based rasterizer doesn't degrade as the radius grows, unlike the rounded-rect path that collapses to a blobby square at small radii.",
		Expect: "A larger round Primary dot — noticeably bigger than badge-dot but still a clean circle, not a square or rounded rectangle.",
		Make: func() core.Widget {
			b := inputs.NewBadge("dot-large")
			b.SetSize(14, 0)
			return b
		},
	}
}

func shotCountSingle() Shot {
	return Shot{
		Name: "badge-count-single", W: 160, H: 80,
		Desc:   "BadgeCount with Count=3 — a single digit. Natural size is W==H (16×16), so Draw routes through DrawFilledCircle (true circle) instead of DrawRoundedFilled (pill). The digit uses UIFaceSmall (one point smaller than the default UI face) and is centered via BoundString ink bounds.",
		Expect: "A small Error-tone circle with a centered white '3'. The digit sits at the optical centre of the circle in the smaller UI font, with no visible jagged edges on the circle rim.",
		Make: func() core.Widget {
			b := inputs.NewBadge("count-single")
			b.SetCount(3)
			return b
		},
	}
}

func shotCountTwo() Shot {
	return Shot{
		Name: "badge-count-two", W: 160, H: 80,
		Desc:   "BadgeCount with Count=42 — two digits. Natural width grows past the height, so Draw routes through DrawRoundedFilled (rounded pill with AA corners) instead of the circle path. Still uses UIFaceSmall and ink-bound centering.",
		Expect: "A small Error-tone rounded pill (clearly wider than it is tall) with a centered white '42'. Pill corners are smoothly anti-aliased, no stair-stepping.",
		Make: func() core.Widget {
			b := inputs.NewBadge("count-two")
			b.SetCount(42)
			return b
		},
	}
}

func shotCountCapped() Shot {
	return Shot{
		Name: "badge-count-capped", W: 160, H: 80,
		Desc:   "BadgeCount with Max=99 and Count=150. countText() formats this as '99+' so the badge never grows past the cap's natural width — the MUI Badge max behaviour. Pill shape, since '99+' is wider than the height.",
		Expect: "A small Error-tone rounded pill with a centered white '99+'. Wider than badge-count-two (three glyphs) but the same rounded-pill silhouette.",
		Make: func() core.Widget {
			b := inputs.NewBadge("count-capped")
			b.Max = 99
			b.SetCount(150)
			return b
		},
	}
}

func shotCountZeroHidden() Shot {
	return Shot{
		Name: "badge-count-zero-hidden", W: 160, H: 80,
		Desc:   "BadgeCount with Count=0 — the M3/MUI invariant says the badge renders nothing when count is zero. naturalSize() returns {} and Draw early-returns. This shot proves the invariant by rendering an empty canvas.",
		Expect: "An empty Surface canvas — no badge visible anywhere. The shot demonstrates that Count==0 + BadgeCount is the hidden state (no pill, no dot).",
		Make: func() core.Widget {
			b := inputs.NewBadge("count-zero")
			b.SetCount(0)
			return b
		},
	}
}

func shotCountPrimary() Shot {
	return Shot{
		Name: "badge-count-primary", W: 160, H: 80,
		Desc:   "BadgeCount with Count=5 and Color override to a Primary-tone swatch. Inverts the default semantic (Error for counts) to a Primary alert — useful when the count represents 'attention' rather than 'errors' (e.g. unread messages in a Primary-themed inbox).",
		Expect: "A small Primary-tone (purple) circle with a centered white '5'. Same shape as badge-count-single but Primary tinted instead of Error red.",
		Make: func() core.Widget {
			b := inputs.NewBadge("count-primary")
			b.SetColor(*primaryColor())
			b.SetCount(5)
			return b
		},
	}
}

// iconLabel builds a Label that renders just a Material Symbols icon
// (empty text + IconName) at the default Label icon size — used as the
// host for the on-icon BadgeOverlay shots.
func iconLabel(id, iconName string) core.Widget {
	l := inputs.NewLabel(id, "")
	l.IconName = iconName
	l.IconTint = true
	return l
}

func shotOnIconDot() Shot {
	return Shot{
		Name: "badge-on-icon-dot", W: 160, H: 80,
		Desc:   "BadgeOverlay anchoring a default (Primary) Dot badge to the top-right corner of a Material Symbols 'home' icon. OffsetX/OffsetY left at 0 — the badge's centre sits exactly on the host's corner (MUI 'rectangular' half-overlap default), so the dot reads as floating off the icon's upper-right edge.",
		Expect: "A 24dp home icon centred in the canvas with a tiny Primary-purple dot floating at its top-right corner — half overlapping the icon edge (badge centre coincides with icon corner).",
		Make: func() core.Widget {
			icon := iconLabel("home", "home")
			badge := inputs.NewBadge("dot")
			return inputs.NewBadgeOverlay("on-icon-dot", icon, badge)
		},
	}
}

func shotOnIconCount() Shot {
	return Shot{
		Name: "badge-on-icon-count", W: 160, H: 80,
		Desc:   "BadgeOverlay anchoring a Count='3' badge to the top-right of a 'notifications' icon. Same half-overlap anchor as the dot shot, but the count circle is larger, so more of it spills outside the icon bounds — typical for the MUI 'notifications + unread count' composition.",
		Expect: "A 24dp notifications icon centred in the canvas with an Error-red circle reading '3' anchored at its top-right corner. About half of the count circle overlaps the icon, half spills above-right.",
		Make: func() core.Widget {
			icon := iconLabel("notif", "notifications")
			badge := inputs.NewBadge("c3")
			badge.SetCount(3)
			return inputs.NewBadgeOverlay("on-icon-count", icon, badge)
		},
	}
}

func shotOnIconBottomLeft() Shot {
	return Shot{
		Name: "badge-on-icon-bottom-left", W: 160, H: 80,
		Desc:   "Same composition as badge-on-icon-dot but with Anchor=BadgeBottomLeft — proves the BadgeAnchor enum reaches all four corners. Color overridden to an Error swatch so the corner choice is unambiguous (no confusion with the top-right Primary dot).",
		Expect: "A 24dp bookmark icon with a small Error-red dot half-overlapping its bottom-left corner. The dot sits opposite the badge-on-icon-dot placement.",
		Make: func() core.Widget {
			icon := iconLabel("bookmark", "bookmark")
			badge := inputs.NewBadge("dot-bl")
			badge.SetColor(*errorColor())
			ov := inputs.NewBadgeOverlay("on-icon-bl", icon, badge)
			ov.Anchor = inputs.BadgeBottomLeft
			return ov
		},
	}
}

// labelOverlay builds an "Inbox"-style label hosting a badge and
// returns the overlay, the host label's bounds, and a function that
// callers use to set per-shot Anchor / Offset on the overlay before
// it's returned. Centralises the label setup so every label shot
// uses the same text + size, varying only the badge placement.
func labelOverlay(id, word string, badge *Badge) *inputs.BadgeOverlay {
	l := inputs.NewLabel(id+"-host", word)
	return inputs.NewBadgeOverlay(id, l, badge)
}

// Local alias so labelOverlay's signature can name *Badge without
// re-importing display in the helper. Keeps the file's call sites tidy.
type Badge = inputs.Badge

func shotOnLabelSuperscript() Shot {
	return Shot{
		Name: "badge-on-label-superscript", W: 160, H: 80,
		Desc:   "Dot anchored at the host's top-right corner with Overlap=5 — positive overlap walks the dot up-and-right along the 45° diagonal so it floats CLEARLY above-and-right of the corner instead of half-overlapping it. Reads as a superscript indicator.",
		Expect: "The word 'Notice' with a small Primary dot floating clearly UP-AND-RIGHT of the last letter's top-right area at a visible 45° angle. The dot does not overlap the glyph — it hovers diagonally off the corner.",
		Make: func() core.Widget {
			b := inputs.NewBadge("dot-sup")
			ov := labelOverlay("on-label-sup", "Notice", b)
			ov.Anchor = inputs.BadgeTopRight
			ov.Overlap = 5
			return ov
		},
	}
}

func shotOnLabelSubscript() Shot {
	return Shot{
		Name: "badge-on-label-subscript", W: 160, H: 80,
		Desc:   "Same dot and Overlap as the superscript shot — Anchor flipped to BadgeBottomRight so the diagonal points DOWN-AND-RIGHT instead. Reads as a subscript indicator; direct mirror of badge-on-label-superscript across the baseline.",
		Expect: "The word 'Notice' with a small Primary dot floating clearly DOWN-AND-RIGHT of the baseline corner at a visible 45° angle. No overlap with the glyphs.",
		Make: func() core.Widget {
			b := inputs.NewBadge("dot-sub")
			ov := labelOverlay("on-label-sub", "Notice", b)
			ov.Anchor = inputs.BadgeBottomRight
			ov.Overlap = 5
			return ov
		},
	}
}

// labelInSurface wraps a Label in a padded host so a corner-anchored
// badge has visible vertical room to sit diagonally off the corner —
// on a bare text label the badge fills the height and the diagonal
// collapses to "centred on the last letter". 10px of padding is enough
// for the 13×13 count badge to read as a corner indicator at every
// overlap value across the sweep.
func labelInSurface(text string) core.Widget {
	return paddedHost(inputs.NewLabel(text+"-host", text), 10)
}

func shotOnLabelOverlapNone() Shot {
	return Shot{
		Name: "badge-on-label-overlap-none", W: 160, H: 80,
		Desc:   "Count '5' anchored at the top-right corner of a padded 'Messages' surface with Overlap=6 — walks the badge OUTWARD along the 45° diagonal. First of three Overlap shots; the trio sweeps from outside → on-corner → inside. All three share the padded host so the diagonal stays visible across the sweep.",
		Expect: "The word 'Messages' inside a small padded surface, with an Error-red '5' circle floating UP-AND-RIGHT of the surface's top-right corner along the 45° diagonal — clearly outside the surface bounds with a small diagonal gap. The badge does not overlap the host.",
		Make: func() core.Widget {
			b := inputs.NewBadge("c5-none")
			b.SetCount(5)
			ov := inputs.NewBadgeOverlay("on-label-overlap-none", labelInSurface("Messages"), b)
			ov.Anchor = inputs.BadgeTopRight
			ov.Overlap = 6
			return ov
		},
	}
}

func shotOnLabelOverlapHalf() Shot {
	return Shot{
		Name: "badge-on-label-overlap-half", W: 160, H: 80,
		Desc:   "Same '5' badge, same padded 'Messages' host — Overlap=0 so the badge centre sits exactly on the surface's top-right corner. Half the badge spills outside, half overlaps the surface interior. Matches the MUI 'rectangular' overlap default.",
		Expect: "The word 'Messages' inside the padded surface with an Error-red '5' circle centred ON the surface's top-right corner — about half of the badge sits inside the surface (in the top-right region), the other half floats outside along the 45° diagonal.",
		Make: func() core.Widget {
			b := inputs.NewBadge("c5-half")
			b.SetCount(5)
			ov := inputs.NewBadgeOverlay("on-label-overlap-half", labelInSurface("Messages"), b)
			ov.Anchor = inputs.BadgeTopRight
			ov.Overlap = 0
			return ov
		},
	}
}

func shotOnLabelOverlapInside() Shot {
	return Shot{
		Name: "badge-on-label-overlap-inside", W: 160, H: 80,
		Desc:   "Same '5' badge and padded 'Messages' host as the other overlap shots — Overlap=-6 pulls the badge centre DOWN-AND-LEFT along the diagonal into the surface. The badge sits fully inside the surface in the top-right region, clear of the text glyphs.",
		Expect: "The word 'Messages' inside the padded surface with an Error-red '5' circle nested in the top-right interior of the surface, clearly inset from the corner along the 45° diagonal. No part of the badge crosses the surface bounds; no overlap with the text glyphs.",
		Make: func() core.Widget {
			b := inputs.NewBadge("c5-in")
			b.SetCount(5)
			ov := inputs.NewBadgeOverlay("on-label-overlap-inside", labelInSurface("Messages"), b)
			ov.Anchor = inputs.BadgeTopRight
			ov.Overlap = -6
			return ov
		},
	}
}

func shotOnLabelColor() Shot {
	return Shot{
		Name: "badge-on-label-color", W: 160, H: 80,
		Desc:   "BadgeOverlay on a text label with the Badge's Color field overridden to a Primary-tone swatch. Same Overlap=0 geometry as badge-on-label-overlap-half — only the tint differs. Confirms per-instance Color flows through the overlay composition.",
		Expect: "The word 'Updates' with a Primary-purple circle '2' half-overlapping its top-right corner along the 45° diagonal — same geometry as badge-on-label-overlap-half but purple instead of red.",
		Make: func() core.Widget {
			b := inputs.NewBadge("c2-pri")
			b.SetColor(*primaryColor())
			b.SetCount(2)
			ov := labelOverlay("on-label-color", "Updates", b)
			ov.Anchor = inputs.BadgeTopRight
			ov.Overlap = 0
			return ov
		},
	}
}

// shotBadgeOverlayBellCount is the palette-drop composition: an icon
// Button ("notifications", with its tooltip) hosting a Count=3 badge at
// the top-right corner — the MUI bell-with-unread-count, built from the
// same host the BadgeOverlay catalog entry installs.
func shotBadgeOverlayBellCount() Shot {
	return Shot{
		Name: "badgeoverlay-bell-count", W: 120, H: 80,
		Desc:   "BadgeOverlay on an icon Button with the notifications glyph and Count=3 at the top-right corner — the catalog entry's own palette-drop composition. Badge centre sits exactly on the host corner (Overlap 0), half-overlapping on both axes.",
		Expect: "An icon button with the notifications bell centred in the canvas and an Error-red circle reading '3' anchored at its top-right corner — about half of the count circle overlaps the button, half spills above-right.",
		Make: func() core.Widget {
			host := inputs.NewButton("bell-host", "")
			host.SetVariant(theme.ButtonIcon)
			host.SetStartIcon(theme.IconNotifications)
			host.SetTooltip("Notifications")
			badge := inputs.NewBadge("bell-count")
			badge.SetCount(3)
			ov := inputs.NewBadgeOverlay("badgeoverlay-bell-count", host, badge)
			ov.Anchor = inputs.BadgeTopRight
			return ov
		},
	}
}

// shotBadgeOverlayAvatarDot is the avatar composition: an "AB" Avatar
// hosting a default (Primary) Dot badge at the bottom-right corner —
// the presence-dot-over-avatar pairing, mirroring the bell-count shot
// at the opposite corner with the other badge form.
func shotBadgeOverlayAvatarDot() Shot {
	return Shot{
		Name: "badgeoverlay-avatar-dot", W: 120, H: 80,
		Desc:   "BadgeOverlay on an 'AB' Avatar with a default (Primary) Dot badge at the bottom-right corner — the presence-dot pairing, mirroring the bell-count shot at the opposite corner with the other badge form. Overlap 0, so the dot centre sits exactly on the host corner.",
		Expect: "A circular 'AB' avatar centred in the canvas with a tiny Primary-purple dot floating at its bottom-right corner — half overlapping the avatar edge, half spilling below-right.",
		Make: func() core.Widget {
			host := inputs.NewAvatar("avatar-host", "AB")
			badge := inputs.NewBadge("avatar-dot")
			ov := inputs.NewBadgeOverlay("badgeoverlay-avatar-dot", host, badge)
			ov.Anchor = inputs.BadgeBottomRight
			return ov
		},
	}
}
