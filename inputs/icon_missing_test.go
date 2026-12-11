package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// missingIconTheme installs the light look tokens with the material icon
// set. This file must stay in package inputs (it reaches textLayout,
// IconRect and cellFor internals), so it cannot import the themes package
// — themes blank-imports inputs for catalog registration, which would
// close an import cycle. lookLightTokens carries the same recipe.
func missingIconTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: lookLightTokens(), Icons: material.Set})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// rectDarkInk counts opaque pixels inside r whose channels are all dark —
// glyphs tinted to a dark text colour on a light surface.
func rectDarkInk(s *canvas.CPUSurface, r render.Rect) int {
	n := 0
	img := s.Image()
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			c := img.RGBAAt(x, y)
			if c.A > 0x80 && c.R < 0x80 && c.G < 0x80 && c.B < 0x80 {
				n++
			}
		}
	}
	return n
}

// rectLightInk counts opaque pixels inside r whose channels are all bright
// — glyphs tinted to a light text colour on a dark fill.
func rectLightInk(s *canvas.CPUSurface, r render.Rect) int {
	n := 0
	img := s.Image()
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			c := img.RGBAAt(x, y)
			if c.A > 0x80 && c.R > 0x80 && c.G > 0x80 && c.B > 0x80 {
				n++
			}
		}
	}
	return n
}

// TestLabelUnknownIconKeepsSlot pins the seam for Label: an unknown name
// measures like a known icon and lays the text out at the same x, and the
// IconRect paints the missing-icon glyph.
func TestLabelUnknownIconKeepsSlot(t *testing.T) {
	missingIconTheme(t)
	mk := func(icon string) *Label {
		l := NewLabel("l", "Inbox")
		l.IconName = icon
		l.SetTextColor(color.RGBA{A: 0xff})
		return l
	}
	known, unknown := mk("mail"), mk("no_such_icon_xyz")
	cs := render.Constraints{}
	ksz, usz := known.Measure(cs), unknown.Measure(cs)
	if ksz != usz {
		t.Errorf("unknown-icon Measure = %v, want %v (same as the known icon)", usz, ksz)
	}
	known.Layout(render.Rect{X: 0, Y: 0, W: ksz.W, H: ksz.H})
	unknown.Layout(render.Rect{X: 0, Y: 0, W: ksz.W, H: ksz.H})
	_, kx := known.textLayout()
	_, ux := unknown.textLayout()
	if kx != ux {
		t.Errorf("unknown-icon text x = %d, want %d (same as the known icon)", ux, kx)
	}
	s := canvas.NewCPUSurface(ksz.W, ksz.H)
	unknown.Draw(s)
	r := unknown.IconRect()
	if r.IsEmpty() {
		t.Fatal("unknown-icon IconRect is empty, want the reserved slot")
	}
	if n := rectDarkInk(s, r); n == 0 {
		t.Error("unknown-icon IconRect paints no ink, want the missing-icon glyph")
	}
}

// TestButtonUnknownStartIconKeepsSlot pins the seam for a Filled button's
// start icon: same Measure as the known icon, ink in the IconRect.
func TestButtonUnknownStartIconKeepsSlot(t *testing.T) {
	missingIconTheme(t)
	mk := func(icon string) *Button {
		b := NewButton("b", "Inbox")
		b.SetVariant(theme.ButtonFilled)
		b.SetStartIcon(icon)
		return b
	}
	known, unknown := mk("mail"), mk("no_such_icon_xyz")
	ksz, usz := known.Measure(render.Constraints{}), unknown.Measure(render.Constraints{})
	if ksz != usz {
		t.Errorf("unknown-icon Measure = %v, want %v (same as the known icon)", usz, ksz)
	}
	unknown.Layout(render.Rect{X: 0, Y: 0, W: ksz.W, H: ksz.H})
	s := canvas.NewCPUSurface(ksz.W, ksz.H)
	unknown.Draw(s)
	r := unknown.Label.IconRect()
	if r.IsEmpty() {
		t.Fatal("unknown-icon IconRect is empty, want the reserved slot")
	}
	if n := rectLightInk(s, r); n == 0 {
		t.Error("unknown-icon IconRect paints no ink, want the missing-icon glyph")
	}
}

// TestIconButtonUnknownDrawsPlaceholder pins the Icon variant: an unknown
// name draws the placeholder centred in its square — pixel-identical to a
// button set to indeterminate_question_box — with ink at the centre.
func TestIconButtonUnknownDrawsPlaceholder(t *testing.T) {
	missingIconTheme(t)
	mk := func(icon string) *Button {
		b := NewButton("b", "")
		b.SetVariant(theme.ButtonIcon)
		b.SetIconName(icon)
		return b
	}
	unknown, ref := mk("no_such_icon_xyz"), mk(theme.IconMissing)
	sz := unknown.Measure(render.Constraints{})
	paint := func(b *Button) *image.RGBA {
		b.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
		s := canvas.NewCPUSurface(sz.W, sz.H)
		b.Draw(s)
		return s.Image()
	}
	ui, ri := paint(unknown), paint(ref)
	if !imagesEqual(ui, ri) {
		t.Error("unknown-icon Icon button differs from the indeterminate_question_box button, want identical pixels")
	}
	cx, cy := sz.W/2, sz.H/2
	ink := false
	for y := cy - 2; y <= cy+2 && !ink; y++ {
		for x := cx - 2; x <= cx+2; x++ {
			if ui.RGBAAt(x, y).A > 0x80 {
				ink = true
				break
			}
		}
	}
	if !ink {
		t.Error("unknown-icon Icon button paints no ink at its centre, want the placeholder glyph")
	}
}

// TestChipUnknownIconKeepsSlot pins the seam for Chip: an unknown Icon
// measures like a known one and paints the glyph in the left slot.
func TestChipUnknownIconKeepsSlot(t *testing.T) {
	missingIconTheme(t)
	mk := func(icon string) *Chip {
		c := NewChip("c", "Inbox")
		c.Icon = icon
		return c
	}
	known, unknown := mk("mail"), mk("no_such_icon_xyz")
	ksz, usz := known.Measure(render.Constraints{}), unknown.Measure(render.Constraints{})
	if ksz != usz {
		t.Errorf("unknown-icon Measure = %v, want %v (same as the known icon)", usz, ksz)
	}
	unknown.Layout(render.Rect{X: 0, Y: 0, W: ksz.W, H: ksz.H})
	s := canvas.NewCPUSurface(ksz.W, ksz.H)
	unknown.Draw(s)
	r := unknown.Button.Label.IconRect()
	if r.IsEmpty() {
		t.Fatal("unknown-icon IconRect is empty, want the reserved slot")
	}
	if n := rectDarkInk(s, r); n == 0 {
		t.Error("unknown-icon IconRect paints no ink, want the missing-icon glyph")
	}
}

// TestTreeRowUnknownIconKeepsSlot pins the seam for a Tree row's Icon: the
// unknown name keeps the column-0 slot, so both rows' texts start at the
// same x.
func TestTreeRowUnknownIconKeepsSlot(t *testing.T) {
	missingIconTheme(t)
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		{Label: "Doc", Icon: "no_such_icon_xyz"},
		{Label: "Doc", Icon: "mail"},
	}})
	nodes := tt.VisibleNodes()
	if len(nodes) != 3 {
		t.Fatalf("visible nodes = %d, want root plus 2 rows", len(nodes))
	}
	cell := func(n *TreeNode) *Label {
		t.Helper()
		w := tt.cellFor(n, 0)
		lbl, ok := w.(*Label)
		if !ok {
			t.Fatalf("cell = %T, want *Label", w)
		}
		return lbl
	}
	a, b := cell(nodes[1]), cell(nodes[2])
	if a.IconName != "no_such_icon_xyz" {
		t.Fatalf("row IconName = %q, want the unknown name", a.IconName)
	}
	box := render.Rect{X: 0, Y: 0, W: 200, H: 24}
	a.Layout(box)
	b.Layout(box)
	_, ax := a.textLayout()
	_, bx := b.textLayout()
	if ax != bx {
		t.Errorf("unknown-icon text x = %d, want %d (same as the known icon)", ax, bx)
	}
	if aw, bw := a.IconRect().W, b.IconRect().W; aw == 0 || aw != bw {
		t.Errorf("unknown-icon slot width = %d, want %d (same as the known icon)", aw, bw)
	}
}

// TestAvatarUnknownIconKeepsInitials pins the Avatar fallback order: an
// unknown Icon yields to the Label (pixel-identical to the initials-only
// avatar); with no Label it draws the placeholder; a known Icon still wins
// over the Label.
func TestAvatarUnknownIconKeepsInitials(t *testing.T) {
	missingIconTheme(t)
	paint := func(a *Avatar) *image.RGBA {
		a.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})
		s := canvas.NewCPUSurface(40, 40)
		a.Draw(s)
		return s.Image()
	}
	initials := paint(NewAvatar("a", "AB"))
	withUnknown := NewAvatar("b", "AB")
	withUnknown.Icon = "no_such_icon_xyz"
	if !imagesEqual(initials, paint(withUnknown)) {
		t.Error("unknown Icon with a Label must paint exactly the initials")
	}
	bare := paint(NewAvatar("c", ""))
	placeholder := NewAvatar("d", "")
	placeholder.Icon = "no_such_icon_xyz"
	if imagesEqual(bare, paint(placeholder)) {
		t.Error("unknown Icon without a Label must draw the missing-icon glyph, want pixels beyond the empty disc")
	}
	withMail := NewAvatar("e", "AB")
	withMail.Icon = "mail"
	if imagesEqual(initials, paint(withMail)) {
		t.Error("a known Icon must win over the Label, want the icon not the initials")
	}
}
