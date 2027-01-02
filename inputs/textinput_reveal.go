package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// SetType sets the input type (Text, Password, Number, Email) and keeps the
// reveal adornment in step.
func (t *TextInput) SetType(ty theme.TextInputType) {
	if t.Type == ty {
		return
	}
	t.Type = ty
	t.syncRevealToggle()
	t.Repaint()
}

// SetRevealToggle turns the show/hide eye on a Password field on or off.
func (t *TextInput) SetRevealToggle(v bool) {
	t.RevealToggle = v
	t.syncRevealToggle()
	t.Repaint()
}

// Masked reports whether the field currently renders bullets instead of its
// text: Type is Password and the user has not revealed it. Hosts that keep an
// Up/Down recall history must not record a masked field's value.
func (t *TextInput) Masked() bool {
	return t.Type == theme.TextInputTypePassword && !t.revealed
}

const iconVisibilityOff = "visibility_off"

// syncRevealToggle installs or removes the eye Button (the Icon variant) so it exists exactly
// when RevealToggle is set, Type is Password and the field has text. It never
// replaces an end adornment it did not install (a caller's trailing icon wins).
func (t *TextInput) syncRevealToggle() {
	want := t.RevealToggle && t.Type == theme.TextInputTypePassword && t.text != ""
	if !want {
		t.revealed = false
		if t.revealBtn != nil && t.EndAdornment == core.Widget(t.revealBtn) {
			t.SetEndAdornment(nil)
		}
		t.revealBtn = nil
		return
	}
	if t.revealBtn != nil {
		if t.EndAdornment == core.Widget(t.revealBtn) {
			t.revealBtn.SetSize(t.revealButtonSize())
			return
		}
		t.revealBtn = nil
	}
	if t.EndAdornment != nil {
		return
	}
	b := NewButton(t.ID()+"_reveal", "")
	b.SetVariant(theme.ButtonIcon)
	b.SetSize(t.revealButtonSize())
	b.SetStartIcon(theme.IconVisibility)
	b.SubscribeClicked(func() { t.toggleReveal() })
	t.revealBtn = b
	t.SetEndAdornment(b)
}

// revealButtonSize is the eye button's density: a Small Icon Button (16px
// glyph, no padding: 16 square) in a Small field, the Medium Icon Button
// otherwise — a Large Icon Button is 48 and would cover the ring, and the
// Medium 36 square already floors a Medium/Large box harmlessly.
func (t *TextInput) revealButtonSize() theme.ButtonSize {
	if t.size == theme.TextInputSizeSmall {
		return theme.ButtonSizeSmall
	}
	return theme.ButtonSizeMedium
}
func (t *TextInput) toggleReveal() {
	t.revealed = !t.revealed
	if t.revealBtn != nil {
		name := theme.IconVisibility
		if t.revealed {
			name = iconVisibilityOff
		}
		t.revealBtn.SetStartIcon(name)
	}
	t.Repaint()
}
