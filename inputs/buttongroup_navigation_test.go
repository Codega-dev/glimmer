package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// The navigation-list tests below render headless on a CPU surface the size
// of the laid-out bounds, pre-filled with the Surface token, under both the
// Light and Dark themes. Package inputs_test (not inputs): themes imports
// inputs for catalog registration, so an internal test cannot import themes.

func withNavThemes(t *testing.T, fn func(t *testing.T, tk theme.Tokens)) {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	for _, th := range []struct {
		name string
		set  func()
	}{
		{"light", func() { theme.SetTheme(themes.Light()) }},
		{"dark", func() { theme.SetTheme(themes.Dark()) }},
	} {
		th.set()
		t.Run(th.name, func(t *testing.T) { fn(t, theme.Active().Tokens) })
	}
}

func paintNav(bg *inputs.ButtonGroup, tk theme.Tokens, r render.Rect) *image.RGBA {
	bg.Layout(r)
	surf := canvas.NewCPUSurface(r.W, r.H)
	surf.FillRect(image.Rect(0, 0, r.W, r.H), tk.Surface)
	bg.Draw(surf)
	return surf.Image()
}

func navPxNear(a, b color.RGBA, tol int) bool {
	dr := int(a.R) - int(b.R)
	dg := int(a.G) - int(b.G)
	db := int(a.B) - int(b.B)
	if dr < 0 {
		dr = -dr
	}
	if dg < 0 {
		dg = -dg
	}
	if db < 0 {
		db = -db
	}
	return dr <= tol && dg <= tol && db <= tol
}

func navOver(src, dst color.RGBA) color.RGBA {
	blend := func(s, d uint8) uint8 {
		a := float64(src.A) / 255
		return uint8(float64(s)*a + float64(d)*(1-a) + 0.5)
	}
	return color.RGBA{R: blend(src.R, dst.R), G: blend(src.G, dst.G), B: blend(src.B, dst.B), A: 255}
}

func newNavGroup(id string) *inputs.ButtonGroup {
	bg := inputs.NewButtonGroup(id, theme.ButtonText)
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "Navigation"); err != nil {
		panic(err)
	}
	bg.Vertical = true
	a := bg.AddButton(id+"-home", "Home")
	a.SetStartIcon(theme.IconHome)
	b := bg.AddButton(id+"-people", "People")
	b.SetStartIcon(theme.IconPerson)
	c := bg.AddButton(id+"-data", "Data")
	c.SetStartIcon(theme.IconTable)
	return bg
}

func navLayout224(bg *inputs.ButtonGroup) render.Rect {
	m := bg.Measure(render.Constraints{MaxW: 224})
	r := render.Rect{X: 0, Y: 0, W: 224, H: m.H}
	bg.Layout(r)
	return r
}

func navHasInk(img *image.RGBA, b render.Rect, col color.RGBA, tol int) bool {
	for y := b.Y + 1; y < b.Y+b.H-1; y++ {
		for x := b.X + 1; x < b.X+b.W-1; x++ {
			if navPxNear(img.RGBAAt(x, y), col, tol) {
				return true
			}
		}
	}
	return false
}

// TestNavigationSelectedPill pins the selected contract: the current page
// sits under a soft Primary pill (Primary at SoftContainerOpacity over
// Surface), its label ink holds Primary and no OnSurface, and the pill's
// top-left corner rounds away (ShapeRadius(Pill, w, h) = h/2).
func TestNavigationSelectedPill(t *testing.T) {
	withNavThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := newNavGroup("nav")
		bg.Select(1)
		r := navLayout224(bg)
		img := paintNav(bg, tk, r)
		b1 := bg.EntryBounds(1)
		probe := img.RGBAAt(b1.X+b1.W/2, b1.Y+2)
		want := navOver(render.WithOpacity(tk.Primary, render.SoftContainerOpacity), tk.Surface)
		if !navPxNear(probe, want, 2) {
			t.Fatalf("selected pill probe=%v, want Primary at SoftContainerOpacity over Surface %v", probe, want)
		}
		if !navHasInk(img, b1, tk.Primary, 8) {
			t.Fatal("selected item has no Primary label ink")
		}
		if navHasInk(img, b1, tk.OnSurface, 8) {
			t.Fatal("selected item has OnSurface pixels, want Primary ink only")
		}
		if got := img.RGBAAt(b1.X, b1.Y); !navPxNear(got, tk.Surface, 2) {
			t.Fatalf("selected corner=%v, want Surface %v (pill rounds away)", got, tk.Surface)
		}
		if got, wantR := theme.ShapeRadius(render.Pill, b1.W, b1.H), b1.H/2; got != wantR {
			t.Fatalf("Pill radius=%d, want h/2=%d", got, wantR)
		}
	})
}

// TestNavigationRestIsTransparent pins the rest contract: unselected items
// are transparent (Surface at the interior probe) with OnSurfaceVariant ink,
// and no Outline-coloured pixel appears anywhere in the group's bounds (no
// outline, no dividers).
func TestNavigationRestIsTransparent(t *testing.T) {
	withNavThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := newNavGroup("nav")
		bg.Select(1)
		r := navLayout224(bg)
		img := paintNav(bg, tk, r)
		for _, seg := range []int{0, 2} {
			b := bg.EntryBounds(seg)
			if got := img.RGBAAt(b.X+b.W/2, b.Y+2); !navPxNear(got, tk.Surface, 2) {
				t.Fatalf("rest item %d interior=%v, want Surface %v", seg, got, tk.Surface)
			}
			if !navHasInk(img, b, tk.OnSurfaceVariant, 8) {
				t.Fatalf("rest item %d has no OnSurfaceVariant label ink", seg)
			}
		}
		// Label glyph AA edges ramp through tones that can mimic Outline,
		// so the chrome scan masks the label columns (plus a 2px halo), as
		// the segmented strip does: what remains is the group's own chrome.
		mask := make([]bool, r.W)
		for i := 0; i < bg.Len(); i++ {
			btn := bg.Button(i)
			if btn == nil {
				continue
			}
			b := bg.EntryBounds(i)
			tw := render.MeasureUITextWidth(btn.Text)
			iconW := 0
			if btn.Label.IconName != "" || btn.Label.Icon != nil {
				iconW = tk.Space(4.5)
			}
			gap := btn.Label.IconGap
			if gap <= 0 {
				gap = tk.Space(2)
			}
			for x := b.X + tk.Space(4) - 2; x <= b.X+tk.Space(4)+iconW+gap+tw+2; x++ {
				if x >= 0 && x < r.W {
					mask[x] = true
				}
			}
		}
		for y := 0; y < r.H; y++ {
			for x := 0; x < r.W; x++ {
				if mask[x] {
					continue
				}
				if navPxNear(img.RGBAAt(x, y), tk.Outline, 2) {
					t.Fatalf("Outline pixel at (%d,%d): no outline or dividers in Navigation", x, y)
				}
			}
		}
	})
}

// TestNavigationStateLayers pins the interaction contract: hovering a rest
// item washes OnSurface at StateHoverOpacity over Surface; hovering the
// selected item adds the state opacity on top of the soft pill. The styles
// derive those fills from the render constants (no literal opacities).
func TestNavigationStateLayers(t *testing.T) {
	withNavThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := newNavGroup("nav")
		rest := bg.Button(2)
		if got := rest.HoverStyle.BackgroundColor; got == nil || *got != render.WithOpacity(tk.OnSurface, render.StateHoverOpacity) {
			t.Fatalf("hover fill=%v, want WithOpacity(OnSurface, StateHoverOpacity)=%v", got, render.WithOpacity(tk.OnSurface, render.StateHoverOpacity))
		}
		if got := rest.PressStyle.BackgroundColor; got == nil || *got != render.WithOpacity(tk.OnSurface, render.StatePressedOpacity) {
			t.Fatalf("press fill=%v, want WithOpacity(OnSurface, StatePressedOpacity)=%v", got, render.WithOpacity(tk.OnSurface, render.StatePressedOpacity))
		}
		if got := rest.CheckedStyle.BackgroundColor; got == nil || *got != render.WithOpacity(tk.Primary, render.SoftContainerOpacity) {
			t.Fatalf("checked fill=%v, want WithOpacity(Primary, SoftContainerOpacity)=%v", got, render.WithOpacity(tk.Primary, render.SoftContainerOpacity))
		}
		if got := rest.CheckedHoverStyle.BackgroundColor; got == nil || *got != render.WithOpacity(tk.Primary, render.SoftContainerOpacity+render.StateHoverOpacity) {
			t.Fatalf("checked-hover fill=%v, want SoftContainerOpacity+StateHoverOpacity %v", got, render.WithOpacity(tk.Primary, render.SoftContainerOpacity+render.StateHoverOpacity))
		}
		if got := rest.CheckedPressStyle.BackgroundColor; got == nil || *got != render.WithOpacity(tk.Primary, render.SoftContainerOpacity+render.StatePressedOpacity) {
			t.Fatalf("checked-press fill=%v, want SoftContainerOpacity+StatePressedOpacity %v", got, render.WithOpacity(tk.Primary, render.SoftContainerOpacity+render.StatePressedOpacity))
		}
		rest.SetHovered(true)
		r := navLayout224(bg)
		img := paintNav(bg, tk, r)
		b := bg.EntryBounds(2)
		want := navOver(render.WithOpacity(tk.OnSurface, render.StateHoverOpacity), tk.Surface)
		if got := img.RGBAAt(b.X+b.W/2, b.Y+2); !navPxNear(got, want, 2) {
			t.Fatalf("hovered rest interior=%v, want hover wash %v", got, want)
		}
		rest.SetHovered(false)

		bg.Select(1)
		sel := bg.Button(1)
		sel.SetHovered(true)
		img = paintNav(bg, tk, r)
		sb := bg.EntryBounds(1)
		wantSel := navOver(render.WithOpacity(tk.Primary, render.SoftContainerOpacity+render.StateHoverOpacity), tk.Surface)
		if got := img.RGBAAt(sb.X+sb.W/2, sb.Y+2); !navPxNear(got, wantSel, 2) {
			t.Fatalf("hovered selected interior=%v, want soft+hover %v", got, wantSel)
		}
		sel.SetHovered(false)
	})
}

// TestNavigationItemLayout pins the item geometry: every member is as wide
// as the group (224), the icon sits beside the label (never IconAbove),
// left-aligned with the icon starting Space(4) from the member's left edge,
// Space(6) on the end, and heights equal a Medium Button's.
func TestNavigationItemLayout(t *testing.T) {
	withNavThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := newNavGroup("nav")
		r := navLayout224(bg)
		_ = paintNav(bg, tk, r)
		lone := inputs.NewButton("lone", "Home")
		lone.SetStartIcon(theme.IconHome)
		wantH := lone.Measure(render.Constraints{}).H
		for i := 0; i < 3; i++ {
			b := bg.EntryBounds(i)
			if b.W != 224 {
				t.Fatalf("member %d W=%d, want 224 (granted width)", i, b.W)
			}
			btn := bg.Button(i)
			if btn.Label.IconAbove {
				t.Fatalf("member %d IconAbove=true, want icon beside the label", i)
			}
			if btn.Label.Align != inputs.TextAlignLeft {
				t.Fatalf("member %d Align=%v, want TextAlignLeft", i, btn.Label.Align)
			}
			st := btn.EffectiveStyle()
			if st == nil {
				t.Fatalf("member %d EffectiveStyle is nil", i)
			}
			if st.Padding.Left != tk.Space(4) {
				t.Fatalf("member %d left pad=%d, want Space(4)=%d", i, st.Padding.Left, tk.Space(4))
			}
			if st.Padding.Right != tk.Space(6) {
				t.Fatalf("member %d right pad=%d, want Space(6)=%d", i, st.Padding.Right, tk.Space(6))
			}
			if b.H != wantH {
				t.Fatalf("member %d H=%d, want Medium Button H=%d", i, b.H, wantH)
			}
		}
		// Icon inset: every member's icon box starts Space(4) from its
		// left edge (±1). The box, not the first ink pixel, is what the
		// inset places: Material glyphs carry their own side bearing
		// inside the box (2px at this size), so ink starts a little later.
		for i := 0; i < 3; i++ {
			b := bg.EntryBounds(i)
			ic := bg.Button(i).Label.IconRect()
			if ic.IsEmpty() {
				t.Fatalf("member %d has no icon box", i)
			}
			if d := ic.X - b.X - tk.Space(4); d < -1 || d > 1 {
				t.Fatalf("member %d icon box starts %dpx from left edge, want Space(4)=%d (±1)", i, ic.X-b.X, tk.Space(4))
			}
		}
		// And the first ink from the left on member 0's middle row is the
		// icon's: it lies inside the icon box, nothing is drawn before it.
		img := paintNav(bg, tk, r)
		b0 := bg.EntryBounds(0)
		ic0 := bg.Button(0).Label.IconRect()
		midY := b0.Y + b0.H/2
		firstX := -1
		for x := b0.X; x < b0.X+b0.W; x++ {
			if !navPxNear(img.RGBAAt(x, midY), tk.Surface, 2) {
				firstX = x
				break
			}
		}
		if firstX < 0 {
			t.Fatal("no icon ink found on member 0 middle row")
		}
		if firstX < ic0.X || firstX >= ic0.X+ic0.W {
			t.Fatalf("first ink at x=%d, want inside the icon box [%d,%d)", firstX, ic0.X, ic0.X+ic0.W)
		}
	})
}

// TestNavigationVariantPinsLook pins the variant wiring: Navigation pins
// Look Navigation with AllowNone false; re-clicking the current item keeps
// it; Select publishes, SetActive does not.
func TestNavigationVariantPinsLook(t *testing.T) {
	bg := inputs.NewButtonGroup("v", theme.ButtonFilled)
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "Navigation"); err != nil {
		t.Fatalf("ApplyVariant Navigation: %v", err)
	}
	if bg.Look != inputs.ButtonGroupNavigation {
		t.Fatalf("Look=%v, want Navigation", bg.Look)
	}
	if bg.AllowNone {
		t.Fatal("AllowNone=true, want false")
	}
	if bg.MultiToggle {
		t.Fatal("MultiToggle=true, want false")
	}
	if bg.Gap != 0 {
		t.Fatalf("Gap=%d, want 0", bg.Gap)
	}
	bg.AddButton("a", "A")
	bg.AddButton("b", "B")
	bg.AddButton("c", "C")
	var published []int
	bg.SubscribeChanged(func(idx int) { published = append(published, idx) })
	bg.Button(0).TriggerClick()
	if bg.Active() != 0 {
		t.Fatalf("Active=%d, want 0", bg.Active())
	}
	published = nil
	bg.Button(0).TriggerClick()
	if bg.Active() != 0 {
		t.Fatalf("after re-click Active=%d, want 0 (stays pressed)", bg.Active())
	}
	if len(published) != 0 {
		t.Fatalf("re-click published %v, want nothing", published)
	}
	bg.Select(2)
	if bg.Active() != 2 {
		t.Fatalf("after Select(2) Active=%d, want 2", bg.Active())
	}
	if len(published) != 1 || published[0] != 2 {
		t.Fatalf("published=%v, want [2]", published)
	}
	published = nil
	bg.SetActive(1)
	if bg.Active() != 1 {
		t.Fatalf("after SetActive(1) Active=%d, want 1", bg.Active())
	}
	if len(published) != 0 {
		t.Fatalf("SetActive published %v, want nothing", published)
	}
}

// TestButtonNavUnchanged pins that the ButtonNav Button variant and TabView's
// NavRail are unchanged: a NavRail TabView still gives its tabs ButtonNav
// (icon above, neutral selected pill).
func TestButtonNavUnchanged(t *testing.T) {
	withNavThemes(t, func(t *testing.T, tk theme.Tokens) {
		tv := inputs.NewTabView("rail")
		tv.Vertical = true
		tv.NavRail = true
		tv.AddTab("Home", testutil.NewFakeLeaf("p0", 10, 10))
		tv.AddTab("Search", testutil.NewFakeLeaf("p1", 10, 10))
		tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
		for i := 0; i < 2; i++ {
			btn := tv.HeaderButton(i)
			if btn.Variant != theme.ButtonNav {
				t.Fatalf("tab %d variant=%v, want ButtonNav", i, btn.Variant)
			}
			if !btn.Label.IconAbove {
				t.Fatalf("tab %d IconAbove=false, want icon-above (nav-rail cell)", i)
			}
		}
		wantPill := render.ApplyStateLayer(tk.Surface, tk.OnSurface, render.StateSelectedOpacity)
		// The pill comes from the ButtonNav variant's Checked style, which
		// resolves into the selected tab's effective style (CheckedStyle is
		// the per-instance override and stays nil for a plain variant).
		sel := tv.HeaderButton(0)
		if !sel.Checked() {
			t.Fatal("tab 0 is not checked, want the active tab checked")
		}
		st := sel.EffectiveStyle()
		if st == nil || st.BackgroundColor == nil || *st.BackgroundColor != wantPill {
			var got any
			if st != nil {
				got = st.BackgroundColor
			}
			t.Fatalf("ButtonNav selected pill=%v, want neutral selected surface %v", got, wantPill)
		}
	})
}
