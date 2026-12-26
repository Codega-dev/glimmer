package inputs_test

// Tests for BadgeOverlay, the catalog-facing bell-with-count composition:
// one host plus a count or dot badge on its corner. Runs under
// themes.Light() and themes.Dark() where pixels are asserted.

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func setOverlayTestTheme(t *testing.T, th *theme.Theme) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestBadgeOverlayNilConstructor pins the designer-friendly empty build:
// nil host and nil badge never dereference — the overlay measures zero,
// draws nothing, and carries a Count badge waiting for SetCount.
func TestBadgeOverlayNilConstructor(t *testing.T) {
	setOverlayTestTheme(t, themes.Light())
	ov := inputs.NewBadgeOverlay("b", nil, nil)
	if ov.Host() != nil {
		t.Fatalf("Host() = %v, want nil (empty overlay)", ov.Host())
	}
	if ov.Badge() == nil {
		t.Fatal("Badge() is nil, want the fallback Count badge")
	}
	if got := ov.Badge().Variant; got != inputs.BadgeCount {
		t.Errorf("Badge().Variant = %v, want BadgeCount", got)
	}
	if got := ov.Measure(render.Constraints{}); got != (render.Size{}) {
		t.Errorf("empty overlay Measure = %+v, want zero", got)
	}
	// Must not panic: no host, so nothing draws.
	ov.Draw(canvas.NewCPUSurface(64, 64))

	// AddChild installs the host and the overlay measures as it.
	btn := inputs.NewButton("btn", "Hi")
	ov.AddChild(btn)
	if ov.Host() != btn {
		t.Fatalf("Host() is not the added button")
	}
	c := render.Constraints{MaxW: 200, MaxH: 100}
	if got, want := ov.Measure(c), btn.Measure(c); got != want {
		t.Errorf("overlay Measure = %+v, want the button's %+v", got, want)
	}
}

// TestBadgeOverlayChildHostContract pins the host-stack child contract:
// a second AddChild covers the first (which stays parented and reachable
// from AllChildren), RemoveChild of the shown host uncovers the one below
// (so add-then-remove is an identity — an aborted designer drag leaves
// the overlay as it was), InsertChild lands on top whatever the index,
// and removing a stranger is a no-op.
func TestBadgeOverlayChildHostContract(t *testing.T) {
	setOverlayTestTheme(t, themes.Light())
	ov := inputs.NewBadgeOverlay("b", nil, nil)
	first := inputs.NewLabel("first", "one")
	second := inputs.NewLabel("second", "two")
	stranger := inputs.NewLabel("stranger", "x")

	ov.AddChild(first)
	if ov.Host() != first {
		t.Fatalf("Host() is not the first child")
	}
	ov.AddChild(second)
	if ov.Host() != second {
		t.Fatalf("second AddChild did not cover the host")
	}
	if p := first.Base().Parent(); p != ov {
		t.Errorf("covered host parented to %v, want the overlay", p)
	}
	for _, k := range ov.Children() {
		if k == first {
			t.Error("covered host is reachable from Children(); only the shown host is")
		}
	}
	all := ov.AllChildren()
	if len(all) != 3 || all[0] != first || all[1] != second {
		t.Errorf("AllChildren() = %v, want [first second badge]", all)
	}
	ov.RemoveChild(second)
	if ov.Host() != first {
		t.Fatalf("RemoveChild(shown host) left Host() = %v, want the covered first", ov.Host())
	}
	if p := second.Base().Parent(); p != nil {
		t.Errorf("removed host still parented to %v, want unparented", p)
	}
	ov.InsertChild(second, 0)
	if ov.Host() != second {
		t.Fatalf("InsertChild(w, 0) did not land on top")
	}
	if ov.HonorsChildIndex() {
		t.Error("HonorsChildIndex() = true, want false (every host lands on top)")
	}
	// Removing a widget that is not a host is a no-op.
	ov.RemoveChild(stranger)
	if ov.Host() != second {
		t.Errorf("RemoveChild(stranger) disturbed the host")
	}
	ov.RemoveChild(second)
	ov.RemoveChild(first)
	if ov.Host() != nil {
		t.Errorf("removing every host left Host() = %v, want empty", ov.Host())
	}
}

// TestBadgeOverlayMeasureFloorsAtHost pins the overlay's size hint: under
// tight constraints it never measures below its host's natural size, so a
// shrinking parent cannot crush an icon host under its badge.
func TestBadgeOverlayMeasureFloorsAtHost(t *testing.T) {
	setOverlayTestTheme(t, themes.Light())
	w, ok := catalog.Get("BadgeOverlay")
	if !ok {
		t.Fatal("BadgeOverlay not registered")
	}
	ov := w.New("ov").(*inputs.BadgeOverlay)
	if err := catalog.ApplyStarter(ov, "BadgeOverlay"); err != nil {
		t.Fatal(err)
	}
	natural := ov.Host().Measure(render.Constraints{})
	got := ov.Measure(render.Constraints{MaxW: 1, MaxH: 1})
	if got != natural {
		t.Errorf("tight Measure = %+v, want the host's natural %+v", got, natural)
	}
}

// TestBadgeOverlayCatalogEntry pins the designer face: the registry
// entry, the bell palette-drop host, the forwarded Count field, and the
// two builtins pinning their variant with registered specs only.
func TestBadgeOverlayCatalogEntry(t *testing.T) {
	setOverlayTestTheme(t, themes.Light())
	w, ok := catalog.Get("BadgeOverlay")
	if !ok {
		t.Fatal("catalog has no BadgeOverlay entry")
	}
	if !w.AcceptsChildren {
		t.Error("BadgeOverlay AcceptsChildren = false, want true (the host is a declared child)")
	}
	got := w.New("x")
	if err := catalog.ApplyStarter(got, "BadgeOverlay"); err != nil {
		t.Fatal(err)
	}
	ov, ok := got.(*inputs.BadgeOverlay)
	if !ok {
		t.Fatalf("New(\"x\") returned %T, want *inputs.BadgeOverlay", got)
	}
	host, ok := ov.Host().(*inputs.Button)
	if !ok {
		t.Fatalf("palette host is %T, want *inputs.Button", ov.Host())
	}
	if host.Variant != theme.ButtonIcon {
		t.Errorf("host Variant = %v, want ButtonIcon", host.Variant)
	}
	if host.Label.IconName != theme.IconNotifications {
		t.Errorf("host icon = %q, want %q", host.Label.IconName, theme.IconNotifications)
	}
	if host.Tooltip != "Notifications" {
		t.Errorf("host Tooltip = %q, want %q", host.Tooltip, "Notifications")
	}

	// Count is forwarded to the badge and bindable.
	var countSpec *catalog.FieldSpec
	for i := range w.Fields {
		if w.Fields[i].Name == "Count" {
			countSpec = &w.Fields[i]
		}
	}
	if countSpec == nil {
		t.Fatal("BadgeOverlay entry has no Count field")
	}
	countSpec.Set(ov, 3)
	if ov.Badge().Count != 3 {
		t.Errorf("Count field Set(3) shows %d on the badge, want 3", ov.Badge().Count)
	}
	bindable := false
	for _, in := range w.Inputs {
		if in.Field == "count" && in.Type == "int" && in.Setter == "SetCount" {
			bindable = true
		}
	}
	if !bindable {
		t.Error("no BindInput{count, int, SetCount}: Count is not bindable")
	}

	// Both builtins pin their variant and name registered specs only.
	specs := map[string]bool{}
	for _, f := range w.Fields {
		specs[f.Name] = true
	}
	for _, f := range w.Features {
		specs[f.Name] = true
	}
	for _, f := range w.Style {
		specs[f.Name] = true
	}
	for _, tc := range []struct {
		name    string
		variant inputs.BadgeVariant
	}{
		{"Count", inputs.BadgeCount},
		{"Dot", inputs.BadgeDot},
	} {
		v, ok := catalog.LookupVariant("BadgeOverlay", tc.name)
		if !ok {
			t.Fatalf("builtin variant %q is not registered", tc.name)
			continue
		}
		pinned := false
		for _, o := range v.FieldOverrides {
			if o.Field == "BadgeVariant" {
				if o.Value != tc.variant {
					t.Errorf("variant %q pins BadgeVariant to %v, want %v", tc.name, o.Value, tc.variant)
				}
				pinned = true
			}
		}
		if !pinned {
			t.Errorf("variant %q does not pin BadgeVariant", tc.name)
		}
		for _, f := range v.InspectorFields {
			if !specs[f] {
				t.Errorf("variant %q lists inspector field %q, which no BadgeOverlay spec registers", tc.name, f)
			}
		}
	}
}

// TestBadgeOverlayCornerRender pins the 45° corner geometry in pixels:
// a Count 3 overlay on a 40px host paints badge-fill pixels at the
// host's top-right corner and none at the other three corners, in both
// themes.
func TestBadgeOverlayCornerRender(t *testing.T) {
	for _, tc := range []struct {
		name string
		th   *theme.Theme
	}{
		{"light", themes.Light()},
		{"dark", themes.Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setOverlayTestTheme(t, tc.th)
			host := inputs.NewLabel("host", "")
			badge := inputs.NewBadge("b")
			badge.SetCount(3)
			ov := inputs.NewBadgeOverlay("ov", host, badge)
			ov.Anchor = inputs.BadgeTopRight
			// Host rect leaves the badge room to bleed past the
			// top-right corner inside the surface.
			const hx, hy, hw, hh = 8, 16, 40, 40
			ov.Layout(render.Rect{X: hx, Y: hy, W: hw, H: hh})
			s := canvas.NewCPUSurface(64, 64)
			ov.Draw(s)

			bb := badge.Bounds()
			cx, cy := bb.X+bb.W/2, bb.Y+bb.H/2
			if cx != hx+hw || cy != hy {
				t.Fatalf("badge centre = (%d,%d), want the host's top-right corner (%d,%d)", cx, cy, hx+hw, hy)
			}
			img := s.Image()
			fill := tc.th.Tokens.Error
			countFill := func(x0, y0, x1, y1 int) int {
				n := 0
				for y := y0; y <= y1; y++ {
					for x := x0; x <= x1; x++ {
						if img.RGBAAt(x, y) == fill {
							n++
						}
					}
				}
				return n
			}
			hw2, hh2 := bb.W/2+2, bb.H/2+2
			if got := countFill(cx-hw2, cy-hh2, cx+hw2, cy+hh2); got == 0 {
				t.Errorf("no badge-fill pixels around the top-right corner (%d,%d)", cx, cy)
			}
			for _, corner := range []struct {
				name string
				x, y int
			}{
				{"top-left", hx, hy},
				{"bottom-right", hx + hw, hy + hh},
				{"bottom-left", hx, hy + hh},
			} {
				if got := countFill(corner.x-hw2, corner.y-hh2, corner.x+hw2, corner.y+hh2); got != 0 {
					t.Errorf("%s corner: %d badge-fill pixels, want none", corner.name, got)
				}
			}
		})
	}
}
