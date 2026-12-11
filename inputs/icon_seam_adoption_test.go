package inputs

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestAuthorIconSitesDrawPlaceholder asserts every remaining author-supplied
// icon slot draws the missing-icon placeholder through the theme seam when
// the name is unknown: a Badge (Icon), a FAB (IconName), a DragHandle
// (IconName), a TextInput (LeadingIcon), a TabView tab icon and a ComboBox
// chip (ComboChip.IconName) each paint ink inside the icon's rect for
// "no_such_icon_xyz" where the same widget with an empty name paints none
// (modulo shared field chrome, where the assertion is a pixel difference
// inside the rect rather than absolute emptiness).
func TestAuthorIconSitesDrawPlaceholder(t *testing.T) {
	installSelectionTheme(t)
	const unknown = "no_such_icon_xyz"

	// diffInRect counts pixels where a and b differ inside r.
	diffInRect := func(a, b *image.RGBA, r render.Rect) int {
		n := 0
		for y := r.Y; y < r.Y+r.H; y++ {
			for x := r.X; x < r.X+r.W; x++ {
				if !(image.Point{X: x, Y: y}.In(a.Bounds()) && image.Point{X: x, Y: y}.In(b.Bounds())) {
					continue
				}
				if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
					n++
				}
			}
		}
		return n
	}
	// opaqueInRect counts opaque pixels of img inside r.
	opaqueInRect := func(img *image.RGBA, r render.Rect) int {
		n := 0
		for y := r.Y; y < r.Y+r.H; y++ {
			for x := r.X; x < r.X+r.W; x++ {
				if !(image.Point{X: x, Y: y}.In(img.Bounds())) {
					continue
				}
				if img.RGBAAt(x, y).A >= 0x80 {
					n++
				}
			}
		}
		return n
	}

	t.Run("badge", func(t *testing.T) {
		const w, h = 32, 32
		mk := func(icon string) (*Badge, *image.RGBA) {
			b := NewBadge("badge-" + icon)
			if icon == "" {
				// Empty icon + zero count draws nothing, so the slot is
				// provably ink-free; icon mode ignores Variant/Count.
				b.Variant = BadgeCount
				b.Count = 0
			} else {
				b.Icon = icon
			}
			b.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
			s := canvas.NewCPUSurface(w, h)
			b.Draw(s)
			return b, s.Image()
		}
		unknownBadge, unknownImg := mk(unknown)
		_, emptyImg := mk("")
		// Rect source: centered Badge.iconPx() square (matches Draw's
		// centering math).
		px := unknownBadge.iconPx()
		rect := render.Rect{X: (w - px) / 2, Y: (h - px) / 2, W: px, H: px}
		if got := opaqueInRect(emptyImg, rect); got != 0 {
			t.Fatalf("empty Badge icon slot has %d opaque pixels, want none", got)
		}
		if got := opaqueInRect(unknownImg, rect); got == 0 {
			t.Fatal("unknown Badge icon drew no ink in its slot, want the placeholder")
		}
		if got := diffInRect(unknownImg, emptyImg, rect); got == 0 {
			t.Fatal("unknown Badge icon slot identical to the empty slot, want the placeholder")
		}
	})

	t.Run("fab", func(t *testing.T) {
		const d = 56
		mk := func(icon string) (*FAB, *image.RGBA) {
			f := NewFAB("fab-"+icon, icon)
			f.Layout(render.Rect{X: 0, Y: 0, W: d, H: d})
			s := canvas.NewCPUSurface(d, d)
			f.Draw(s)
			return f, s.Image()
		}
		unknownFAB, unknownImg := mk(unknown)
		_, emptyImg := mk("")
		// Rect source: centered FAB.resolvedIconSize() square (matches
		// Draw's circular-icon centering).
		sz := unknownFAB.resolvedIconSize()
		rect := render.Rect{X: (d - sz) / 2, Y: (d - sz) / 2, W: sz, H: sz}
		if got := diffInRect(unknownImg, emptyImg, rect); got == 0 {
			t.Fatal("unknown FAB icon slot identical to the empty slot, want the placeholder")
		}
		// The placeholder must actually paint: the unknown surface has
		// opaque pixels where the empty one shows only chrome. Guard
		// against a vacuous diff by requiring opaque ink in the slot.
		if got := opaqueInRect(unknownImg, rect); got == 0 {
			t.Fatal("unknown FAB icon drew no ink in its slot, want the placeholder")
		}
	})

	t.Run("draghandle", func(t *testing.T) {
		mk := func(icon string) (*DragHandle, *image.RGBA) {
			h := NewDragHandle("dh-"+icon, 0, 40)
			h.IconName = icon
			sz := h.Measure(render.Constraints{})
			h.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
			s := canvas.NewCPUSurface(sz.W, sz.H)
			h.Draw(s)
			return h, s.Image()
		}
		unknownHandle, unknownImg := mk(unknown)
		_, emptyImg := mk("")
		// Rect source: centered DragHandle.IconSize square (matches Draw's
		// x/y centering math).
		sz := unknownHandle.IconSize
		b := unknownHandle.Bounds()
		rect := render.Rect{X: b.X + (b.W-sz)/2, Y: b.Y + (b.H-sz)/2, W: sz, H: sz}
		if got := opaqueInRect(emptyImg, rect); got != 0 {
			t.Fatalf("empty DragHandle icon slot has %d opaque pixels, want none", got)
		}
		if got := opaqueInRect(unknownImg, rect); got == 0 {
			t.Fatal("unknown DragHandle icon drew no ink in its slot, want the placeholder")
		}
	})

	t.Run("textinput", func(t *testing.T) {
		mk := func(icon string) (*TextInput, *image.RGBA) {
			ti := NewTextInput("ti-" + icon)
			if icon != "" {
				ti.SetLeadingIcon(icon)
			}
			sz := ti.Measure(render.Constraints{})
			if sz.W <= 0 || sz.H <= 0 {
				t.Fatalf("TextInput measured %v, want positive size", sz)
			}
			ti.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
			s := canvas.NewCPUSurface(sz.W, sz.H)
			ti.Draw(s)
			return ti, s.Image()
		}
		unknownTI, unknownImg := mk(unknown)
		emptyTI, emptyImg := mk("")
		// Rect source: the leading-icon Label's bounds (TextInput
		// StartAdornment bounds).
		adorn, ok := unknownTI.StartAdornment.(*Label)
		if !ok || adorn == nil {
			t.Fatal("unknown TextInput has no leading-icon Label adornment")
		}
		rect := adorn.Bounds()
		if rect.IsEmpty() {
			t.Fatal("unknown TextInput leading-icon Label bounds are empty")
		}
		if emptyTI.StartAdornment != nil {
			t.Fatal("empty TextInput should have no StartAdornment")
		}
		if got := diffInRect(unknownImg, emptyImg, rect); got == 0 {
			t.Fatal("unknown TextInput leading slot identical to the empty field, want the placeholder")
		}
	})

	t.Run("tabview", func(t *testing.T) {
		const w, h = 300, 200
		mk := func(icon string) (*TabView, *image.RGBA) {
			id := "tv-empty"
			if icon != "" {
				id = "tv-unknown"
			}
			tv := NewTabView(id)
			tv.AddTab("A", core.NewBaseWidget(id+"-c"))
			if icon != "" {
				tv.SetTabIcon(0, icon)
			}
			tv.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
			s := canvas.NewCPUSurface(w, h)
			tv.Draw(s)
			return tv, s.Image()
		}
		unknownTV, unknownImg := mk(unknown)
		_, emptyImg := mk("")
		// Rect source: the tab Button Label's IconRect (the tab's
		// leading-icon slot via Button's StartIcon path).
		btn := unknownTV.HeaderButton(0)
		if btn == nil || btn.Label == nil {
			t.Fatal("unknown TabView has no header button label")
		}
		rect := btn.Label.IconRect()
		if rect.IsEmpty() {
			t.Fatal("unknown TabView tab IconRect is empty, want the placeholder slot")
		}
		if got := diffInRect(unknownImg, emptyImg, rect); got == 0 {
			t.Fatal("unknown TabView tab slot identical to the icon-free tab, want the placeholder")
		}
	})

	t.Run("combobox", func(t *testing.T) {
		mk := func(icon string) (*ComboBox, *image.RGBA) {
			id := "cb-empty"
			if icon != "" {
				id = "cb-unknown"
			}
			cb := NewComboBox(id, []string{"a", "b"})
			if icon != "" {
				cb.Chips = []ComboChip{{IconName: icon}}
			}
			sz := cb.Measure(render.Constraints{})
			if sz.W <= 0 || sz.H <= 0 {
				t.Fatalf("ComboBox measured %v, want positive size", sz)
			}
			cb.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
			s := canvas.NewCPUSurface(sz.W, sz.H)
			cb.Draw(s)
			return cb, s.Image()
		}
		unknownCB, unknownImg := mk(unknown)
		_, emptyImg := mk("")
		// Rect source: the first chip's bounds in the ComboBox chip
		// adornment (comboChipAdornment first chip bounds).
		if unknownCB.chipAdorn == nil || len(unknownCB.chipAdorn.chips) == 0 {
			t.Fatal("unknown ComboBox chip adornment has no chips")
		}
		rect := unknownCB.chipAdorn.chips[0].Bounds()
		if rect.IsEmpty() {
			t.Fatal("unknown ComboBox first chip bounds are empty")
		}
		if got := diffInRect(unknownImg, emptyImg, rect); got == 0 {
			t.Fatal("unknown ComboBox chip slot identical to the chipless field, want the placeholder")
		}
	})
}
