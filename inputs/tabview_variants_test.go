package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/tabviewshots"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// TestTabViewVariants exercises every TabView shot factory from
// cmd/widget-shots/tabviewshots and asserts the widget's observable state
// matches the variant's intent. Mirrors the layered approach used for
// Autocomplete / ComboBox / Tree: cheap state assertions in the fast loop,
// visual verification via the widget-shots binary + the
// docs/tabview-verification.md reviewer doc.
//
// Lives in containers_test (external) so it can import tabviewshots,
// which in turn imports containers — staying in-package would close a
// cycle. As a consequence, only the exported TabView surface is
// inspected here; the in-package tabview_layout_test.go covers the
// unexported field bookkeeping.
func TestTabViewVariants(t *testing.T) {
	for _, shot := range tabviewshots.All() {
		shot := shot
		t.Run(shot.Name, func(t *testing.T) {
			tv := shot.Make()
			r := render.Rect{X: 0, Y: 0, W: shot.W, H: shot.H}
			if shot.Name == "tabview-scrollable" {
				// The factory wheels at a 320px strip; a canvas-wide
				// layout would fit the tabs and clamp the scroll the
				// shot exists to show, so Make-time geometry wins.
				if b := tv.Bounds(); !b.IsEmpty() {
					r = b
				}
			}
			tv.Layout(r)
			checkTabViewVariantState(t, shot.Name, tv, r.W)
		})
	}
}

func checkTabViewVariantState(t *testing.T, name string, tv *inputs.TabView, layoutW int) {
	t.Helper()
	switch name {
	case "tabview-standard":
		if tv.Variant() != inputs.TabVariantStandard {
			t.Errorf("Variant: want Standard, got %v", tv.Variant())
		}
		if tv.Vertical {
			t.Errorf("Vertical: want false")
		}
		if tv.Stack().Count() != 3 {
			t.Errorf("Stack().Count: want 3, got %d", tv.Stack().Count())
		}
		if tv.Active() != 0 {
			t.Errorf("Active: want 0, got %d", tv.Active())
		}

	case "tabview-standard-active-mid":
		if tv.Variant() != inputs.TabVariantStandard {
			t.Errorf("Variant: want Standard, got %v", tv.Variant())
		}
		if tv.Active() != 1 {
			t.Errorf("Active: want 1 (middle), got %d", tv.Active())
		}
		if tv.Stack().Active != 1 {
			t.Errorf("Stack().Active: want 1, got %d", tv.Stack().Active)
		}

	case "tabview-fullwidth":
		if tv.Variant() != inputs.TabVariantFullWidth {
			t.Errorf("Variant: want FullWidth, got %v", tv.Variant())
		}
		if tv.Stack().Count() != 3 {
			t.Errorf("Stack().Count: want 3, got %d", tv.Stack().Count())
		}
		// Each tab should claim an equal third of the strip width.
		w0 := tv.HeaderButton(0).Bounds().W
		w1 := tv.HeaderButton(1).Bounds().W
		if w0 == 0 || w1 == 0 || w0 != w1 {
			t.Errorf("full-width tab widths: want equal non-zero, got w0=%d w1=%d", w0, w1)
		}

	case "tabview-scrollable":
		if !tv.StripOverflows() {
			t.Errorf("StripOverflows: want true (eight long tabs in a narrow strip)")
		}
		if tv.Stack().Count() != 8 {
			t.Errorf("Stack().Count: want 8, got %d", tv.Stack().Count())
		}
		// scrollX is unexported, but the first tab being shifted left of
		// the TabView's left edge is the observable signal that a wheel
		// gesture moved the strip.
		if first := tv.HeaderButton(0); first != nil && first.Bounds().X >= 0 {
			t.Errorf("HeaderButton(0).X: want < 0 (scrolled past left edge), got %d", first.Bounds().X)
		}

	case "tabview-centered":
		if tv.Variant() != inputs.TabVariantStandard {
			t.Errorf("Variant: want Standard, got %v", tv.Variant())
		}
		if !tv.Centered {
			t.Errorf("Centered: want true")
		}
		// First tab should not start at X=0 — it should be centered.
		if first := tv.HeaderButton(0); first != nil && first.Bounds().X == 0 {
			t.Errorf("HeaderButton(0).X: want > 0 (centered), got 0")
		}

	case "tabview-single-tab":
		if tv.Stack().Count() != 1 {
			t.Errorf("Stack().Count: want 1, got %d", tv.Stack().Count())
		}
		if tv.Active() != 0 {
			t.Errorf("Active: want 0 (only tab), got %d", tv.Active())
		}

	case "tabview-many-tabs-no-scroll":
		if tv.Variant() != inputs.TabVariantStandard {
			t.Errorf("Variant: want Standard, got %v", tv.Variant())
		}
		if tv.Stack().Count() != 5 {
			t.Errorf("Stack().Count: want 5, got %d", tv.Stack().Count())
		}
		// Strip-natural-width fits the strip — first tab should be at X=0.
		if first := tv.HeaderButton(0); first != nil && first.Bounds().X != 0 {
			t.Errorf("HeaderButton(0).X: want 0 (no scroll, no center), got %d", first.Bounds().X)
		}

	case "tabview-with-icons":
		if tv.Stack().Count() != 3 {
			t.Errorf("Stack().Count: want 3, got %d", tv.Stack().Count())
		}
		wantIcons := []string{"home", "search", "settings"}
		for i, want := range wantIcons {
			if got := tv.HeaderButton(i).Label.IconName; got != want {
				t.Errorf("HeaderButton(%d).Label.IconName: want %q, got %q", i, want, got)
			}
		}

	case "tabview-with-badges":
		if tv.TabBadge(0) != nil {
			t.Errorf("TabBadge(0): want nil")
		}
		b1 := tv.TabBadge(1)
		if b1 == nil {
			t.Fatalf("TabBadge(1): want non-nil dot badge")
		}
		if b1.Variant != inputs.BadgeDot {
			t.Errorf("TabBadge(1).Variant: want Dot, got %v", b1.Variant)
		}
		b2 := tv.TabBadge(2)
		if b2 == nil {
			t.Fatalf("TabBadge(2): want non-nil dot badge")
		}
		if b2.Variant != inputs.BadgeDot {
			t.Errorf("TabBadge(2).Variant: want Dot, got %v", b2.Variant)
		}
		b3 := tv.TabBadge(3)
		if b3 == nil {
			t.Fatalf("TabBadge(3): want non-nil count badge")
		}
		if b3.Variant != inputs.BadgeCount {
			t.Errorf("TabBadge(3).Variant: want Count, got %v", b3.Variant)
		}
		if b3.Count != 5 {
			t.Errorf("TabBadge(3).Count: want 5, got %d", b3.Count)
		}
		b4 := tv.TabBadge(4)
		if b4 == nil {
			t.Fatalf("TabBadge(4): want non-nil count badge")
		}
		if b4.Variant != inputs.BadgeCount {
			t.Errorf("TabBadge(4).Variant: want Count, got %v", b4.Variant)
		}
		if b4.Count != 42 {
			t.Errorf("TabBadge(4).Count: want 42, got %d", b4.Count)
		}
		// Multi-digit count widens beyond the single-digit circle, so
		// its natural width should exceed the height (pill shape) where
		// the single-digit case stays square (true circle).
		if sz3 := b3.NaturalSize(); sz3.W != sz3.H {
			t.Errorf("TabBadge(3) single-digit natural size: want square, got W=%d H=%d", sz3.W, sz3.H)
		}
		if sz4 := b4.NaturalSize(); sz4.W <= sz4.H {
			t.Errorf("TabBadge(4) two-digit natural size: want W>H, got W=%d H=%d", sz4.W, sz4.H)
		}
		// The two dot tabs have different label widths — the dot's X
		// should track each label's right edge, so the two dots end up
		// at different X positions.
		bx1 := tv.HeaderButton(1).Bounds()
		bx2 := tv.HeaderButton(2).Bounds()
		if bx1.W == bx2.W {
			t.Errorf("HeaderButton widths for tabs with differently-sized labels should differ; got %d vs %d", bx1.W, bx2.W)
		}

	case "tabview-count-badges":
		if tv.Stack().Count() != 3 {
			t.Errorf("Stack().Count: want 3, got %d", tv.Stack().Count())
		}
		if tv.Active() != 0 {
			t.Errorf("Active: want 0 (Inbox), got %d", tv.Active())
		}
		if got := tv.TabBadgeCount(0); got != 12 {
			t.Errorf("TabBadgeCount(0): want 12, got %d", got)
		}
		if got := tv.TabBadgeCount(1); got != 3 {
			t.Errorf("TabBadgeCount(1): want 3, got %d", got)
		}
		if got := tv.TabBadgeCount(2); got != 0 {
			t.Errorf("TabBadgeCount(2): want 0 (Sent has no badge), got %d", got)
		}
		if b := tv.TabBadge(2); b != nil {
			t.Errorf("TabBadge(2): want nil (Sent shows no badge), got %+v", b)
		}
		b0 := tv.TabBadge(0)
		if b0 == nil {
			t.Fatalf("TabBadge(0): want non-nil count badge")
		}
		if b0.Variant != inputs.BadgeCount {
			t.Errorf("TabBadge(0).Variant: want Count, got %v", b0.Variant)
		}
		if b0.Count != 12 {
			t.Errorf("TabBadge(0).Count: want 12, got %d", b0.Count)
		}
		b1 := tv.TabBadge(1)
		if b1 == nil {
			t.Fatalf("TabBadge(1): want non-nil count badge")
		}
		if b1.Variant != inputs.BadgeCount {
			t.Errorf("TabBadge(1).Variant: want Count, got %v", b1.Variant)
		}
		if b1.Count != 3 {
			t.Errorf("TabBadge(1).Count: want 3, got %d", b1.Count)
		}

	case "tabview-tab-with-tooltip":
		if got := tv.TabTooltip(1); got == "" {
			t.Errorf("TabTooltip(1): want non-empty, got empty")
		}
		// Other tabs should not have leaked the tooltip text.
		if got := tv.TabTooltip(0); got != "" {
			t.Errorf("TabTooltip(0): want empty, got %q", got)
		}

	case "tabview-vertical":
		if !tv.Vertical {
			t.Errorf("Vertical: want true")
		}
		if tv.Stack().Count() != 4 {
			t.Errorf("Stack().Count: want 4, got %d", tv.Stack().Count())
		}
		if tv.RailWidth != 160 {
			t.Errorf("RailWidth: want default 160, got %d", tv.RailWidth)
		}
		// Vertical mode uppercases the label on the rendered button text.
		if got := tv.HeaderButton(0).Text; got != "HOME" {
			t.Errorf("HeaderButton(0).Text: want uppercase 'HOME', got %q", got)
		}

	case "tabview-vertical-icon-only":
		if !tv.Vertical {
			t.Errorf("Vertical: want true")
		}
		if !tv.IconOnly {
			t.Errorf("IconOnly: want true")
		}
		// IconOnly + vertical + icon present → button Text is cleared so
		// the glyph stands alone; the original label re-surfaces as the
		// hover tooltip via the dormant ToolTip.
		if got := tv.HeaderButton(0).Text; got != "" {
			t.Errorf("HeaderButton(0).Text: want empty (IconOnly), got %q", got)
		}
		if got := tv.HeaderButton(0).Label.IconName; got != "home" {
			t.Errorf("HeaderButton(0).Label.IconName: want %q, got %q", "home", got)
		}
		// The label surfaces as tooltip text for each tab — the visible label
		// is suppressed in icon-only mode so it has to appear somewhere.
		for i, want := range []string{"Home", "Search", "Settings"} {
			btn := tv.HeaderButton(i)
			if btn == nil {
				t.Fatalf("HeaderButton(%d): nil", i)
			}
			var tt *inputs.ToolTip
			for _, child := range btn.Children() {
				if typed, ok := child.(*inputs.ToolTip); ok {
					tt = typed
					break
				}
			}
			if tt == nil {
				t.Errorf("HeaderButton(%d): no ToolTip child", i)
				continue
			}
			if tt.Text != want {
				t.Errorf("HeaderButton(%d) tooltip: want %q, got %q", i, want, tt.Text)
			}
		}

	case "tabview-vertical-narrow-rail":
		if !tv.Vertical {
			t.Errorf("Vertical: want true")
		}
		if tv.RailWidth != 80 {
			t.Errorf("RailWidth: want 80, got %d", tv.RailWidth)
		}

	case "tabview-closable":
		if !tv.Closable {
			t.Errorf("Closable: want true")
		}
		if tv.Stack().Count() != 3 {
			t.Errorf("Stack().Count: want 3, got %d", tv.Stack().Count())
		}
		// In closable mode the label button width is squeezed to leave
		// room for the 24px close button — the label slot per tab is
		// strictly narrower than the layoutW divided by tab count.
		if first := tv.HeaderButton(0); first != nil && first.Bounds().W >= layoutW {
			t.Errorf("HeaderButton(0).W: want < layoutW (close button reserved), got %d (layoutW=%d)", first.Bounds().W, layoutW)
		}

	case "tabview-closable-hovered":
		if !tv.Closable {
			t.Errorf("Closable: want true")
		}
		if tv.Stack().Count() != 3 {
			t.Errorf("Stack().Count: want 3, got %d", tv.Stack().Count())
		}
		if btn := tv.HeaderButton(1); btn == nil || !btn.IsHovered() {
			t.Errorf("HeaderButton(1).IsHovered: want true (shot drives the hover state)")
		}

	case "tabview-closable-one-tab":
		if !tv.Closable {
			t.Errorf("Closable: want true")
		}
		if tv.Stack().Count() != 1 {
			t.Errorf("Stack().Count: want 1, got %d", tv.Stack().Count())
		}

	case "tabview-many-tabs-scrollable-editor":
		if !tv.StripOverflows() {
			t.Errorf("StripOverflows: want true (eight long tabs overflow)")
		}
		if !tv.Closable {
			t.Errorf("Closable: want true")
		}
		if tv.Stack().Count() != 8 {
			t.Errorf("Stack().Count: want 8, got %d", tv.Stack().Count())
		}

	case "tabview-closable-dirty-dot":
		if !tv.Closable {
			t.Errorf("Closable: want true")
		}
		if tv.Stack().Count() != 3 {
			t.Errorf("Stack().Count: want 3, got %d", tv.Stack().Count())
		}
		if tv.TabBadge(1) == nil {
			t.Errorf("TabBadge(1): want dirty-dot badge, got nil")
		}
		// Not hovered — the dot should occupy the corner, not the × button.
		if btn := tv.HeaderButton(1); btn != nil && btn.IsHovered() {
			t.Errorf("HeaderButton(1).IsHovered: want false (no hover for dirty-dot shot)")
		}

	case "tabview-closable-dirty-hovered":
		if !tv.Closable {
			t.Errorf("Closable: want true")
		}
		if tv.Stack().Count() != 3 {
			t.Errorf("Stack().Count: want 3, got %d", tv.Stack().Count())
		}
		if tv.TabBadge(1) == nil {
			t.Errorf("TabBadge(1): want dirty-dot badge, got nil")
		}
		// The dirty tab must be hovered so the × swaps in over the dot.
		if btn := tv.HeaderButton(1); btn == nil || !btn.IsHovered() {
			t.Errorf("HeaderButton(1).IsHovered: want true (dirty-tab hover swap shot)")
		}

	case "tabview-with-add-button":
		if !tv.HasDesignerAdd() {
			t.Errorf("HasDesignerAdd: want true (the shot subscribes the + entry point)")
		}
		if !tv.ShowAddButton {
			t.Errorf("ShowAddButton: want true (the shot opts into the + button)")
		}

	case "tabview-scrollable-with-add-button":
		if !tv.ShowAddButton {
			t.Errorf("ShowAddButton: want true")
		}
		if !tv.HasDesignerAdd() {
			t.Errorf("HasDesignerAdd: want true (the shot subscribes the + entry point)")
		}
		if tv.Stack().Count() != 8 {
			t.Errorf("Stack().Count: want 8, got %d", tv.Stack().Count())
		}

	case "tabview-custom-strip-height":
		if tv.StripHeight != 48 {
			t.Errorf("StripHeight: want 48, got %d", tv.StripHeight)
		}
		// The first tab's button should match the configured StripHeight.
		if first := tv.HeaderButton(0); first != nil && first.Bounds().H != 48 {
			t.Errorf("HeaderButton(0).H: want 48 (matches StripHeight), got %d", first.Bounds().H)
		}

	case "tabview-vertical-spacer":
		// Rail composition: [tab, tab, spacer, tab]. The Stack only holds
		// the three destinations; the spacer must not consume a page.
		if !tv.Vertical {
			t.Errorf("Vertical: want true")
		}
		if tv.RailLen() != 4 {
			t.Errorf("RailLen: want 4, got %d", tv.RailLen())
		}
		if tv.Stack().Count() != 3 {
			t.Errorf("Stack().Count: want 3 (destinations only), got %d", tv.Stack().Count())
		}
		if !tv.IsSpacer(2) {
			t.Errorf("IsSpacer(2): want true (spacer between groups)")
		}
		// The trailing destination should be pushed toward the bottom of
		// the rail, well below the rail's mid-line.
		last := tv.HeaderButton(3)
		if last == nil {
			t.Fatalf("HeaderButton(3): nil; spacer dropped the trailing tab")
		}
		if last.Bounds().Y < tv.Bounds().Y+tv.Bounds().H/2 {
			t.Errorf("trailing tab should sit below rail mid-line; Y=%d (mid=%d)",
				last.Bounds().Y, tv.Bounds().Y+tv.Bounds().H/2)
		}

	case "tabview-horizontal-spacer":
		if tv.Vertical {
			t.Errorf("Vertical: want false")
		}
		if tv.RailLen() != 4 {
			t.Errorf("RailLen: want 4, got %d", tv.RailLen())
		}
		if tv.Stack().Count() != 3 {
			t.Errorf("Stack().Count: want 3, got %d", tv.Stack().Count())
		}
		if !tv.IsSpacer(2) {
			t.Errorf("IsSpacer(2): want true")
		}
		// The trailing tab should be pushed toward the right edge of the
		// strip — its X must be past the strip mid-line.
		trailing := tv.HeaderButton(3)
		if trailing == nil {
			t.Fatalf("HeaderButton(3): nil")
		}
		if trailing.Bounds().X < tv.Bounds().X+tv.Bounds().W/2 {
			t.Errorf("trailing tab should sit right of strip mid-line; X=%d (mid=%d)",
				trailing.Bounds().X, tv.Bounds().X+tv.Bounds().W/2)
		}

	case "tabview-vertical-action-trailing":
		if !tv.Vertical {
			t.Errorf("Vertical: want true")
		}
		if tv.RailLen() != 3 {
			t.Errorf("RailLen: want 3, got %d", tv.RailLen())
		}
		if tv.Stack().Count() != 2 {
			t.Errorf("Stack().Count: want 2 (action has no page), got %d", tv.Stack().Count())
		}
		if !tv.IsAction(2) {
			t.Errorf("IsAction(2): want true (trailing entry is the menu action)")
		}
		// The action button must not be the active destination.
		if tv.Active() == 2 {
			t.Errorf("Active should not be the action entry; got %d", tv.Active())
		}

	case "tabview-vertical-spacer-and-action":
		if !tv.Vertical {
			t.Errorf("Vertical: want true")
		}
		if tv.RailLen() != 4 {
			t.Errorf("RailLen: want 4, got %d", tv.RailLen())
		}
		if tv.Stack().Count() != 2 {
			t.Errorf("Stack().Count: want 2 (two destinations only), got %d", tv.Stack().Count())
		}
		if !tv.IsSpacer(2) {
			t.Errorf("IsSpacer(2): want true (separator before the action)")
		}
		if !tv.IsAction(3) {
			t.Errorf("IsAction(3): want true (trailing Settings action)")
		}
		// Trailing action sits near the bottom — spacer claimed the
		// leftover space between the destinations and the action.
		settings := tv.HeaderButton(3)
		if settings == nil {
			t.Fatalf("HeaderButton(3): nil")
		}
		if settings.Bounds().Y < tv.Bounds().Y+tv.Bounds().H/2 {
			t.Errorf("trailing action should sit below rail mid-line; Y=%d (mid=%d)",
				settings.Bounds().Y, tv.Bounds().Y+tv.Bounds().H/2)
		}

	case "tabview-primary-emphasis":
		if tv.Emphasis != inputs.TabPrimary {
			t.Errorf("Emphasis: want TabPrimary, got %v", tv.Emphasis)
		}
		if tv.Variant() != inputs.TabVariantFullWidth {
			t.Errorf("Variant: want FullWidth, got %v", tv.Variant())
		}
		if tv.Active() != 0 {
			t.Errorf("Active: want 0, got %d", tv.Active())
		}

	default:
		t.Fatalf("no state check defined for shot %q — add one when introducing a new variant", name)
	}
}

// TestTabViewVariantInspectorFields pins the per-variant allow-lists: every
// TabView variant surfaces the strip's content fields, the opted-in style
// slots, and the add-button toggle — and only Standard keeps Centered,
// which the other branches ignore.
func TestTabViewVariantInspectorFields(t *testing.T) {
	contents := []string{
		"Vertical", "IconOnly", "NavRail", "RailWidth",
		"StripHeight", "Emphasis", "Closable", "ShowAddButton",
	}
	styles := []string{"StripColor", "Fill", "BorderColor", "BorderWidth"}
	for _, name := range []string{"Standard", "FullWidth"} {
		fields, ok := catalog.InspectorFields("TabView", name)
		if !ok {
			t.Fatalf("InspectorFields(TabView, %q): not registered", name)
		}
		have := map[string]bool{}
		for _, f := range fields {
			have[f] = true
		}
		for _, want := range append(append([]string{}, contents...), styles...) {
			if !have[want] {
				t.Errorf("InspectorFields(TabView, %q) missing %q (got %v)", name, want, fields)
			}
		}
		if name == "Standard" {
			if !have["Centered"] {
				t.Errorf("InspectorFields(TabView, Standard) missing Centered (got %v)", fields)
			}
			continue
		}
		if have["Centered"] {
			t.Errorf("InspectorFields(TabView, %q) must not list Centered — ignored outside standard", name)
		}
	}
}
