package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The picker is reached and used without a mouse: arrows pick along a row and
// between rows, and the swatch the keys act on is ringed.
func TestSwatchPickerKeys(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4, Primary: color.RGBA{B: 255, A: 255}}})
	t.Cleanup(func() { theme.SetTheme(prev) })
	pal := theme.Palette{Name: "p"}
	for _, n := range []string{"a", "b", "c", "d", "e"} {
		pal.Swatches = append(pal.Swatches, theme.Swatch{Name: n, Color: color.RGBA{R: 255, A: 255}})
	}
	s := NewSwatchPicker("s")
	s.SetPalettes([]theme.Palette{pal})
	// Wide enough for three: a b c over d e.
	s.Layout(render.Rect{W: 2*swatchPad() + 3*swatchSize() + 2*swatchGap(), H: 200})
	if !s.Focusable {
		t.Fatal("the picker is no tab stop")
	}
	var got string
	s.SubscribeRefChanged(func(ref string) { got = ref })
	for _, step := range []struct {
		key  core.Key
		want string
	}{
		{core.KeyEnter, "a"}, {core.KeyArrowRight, "b"}, {core.KeyArrowRight, "c"}, {core.KeyArrowDown, "e"},
		{core.KeyArrowDown, "e"}, {core.KeyArrowUp, "b"}, {core.KeyArrowUp, "b"}, {core.KeyArrowLeft, "a"},
		{core.KeyArrowLeft, "a"}, {core.KeyEnd, "e"}, {core.KeyHome, "a"},
	} {
		s.OnKeyDown(&core.KeyEvent{Key: step.key})
		if want := theme.EncodeColorRef("p", step.want); got != want || s.SelectedRef() != want {
			t.Fatalf("key %v picked %q (selected %q), want %q", step.key, got, s.SelectedRef(), want)
		}
	}
	enter := &core.KeyEvent{Key: core.KeyEnter}
	if s.OnKeyDown(enter); enter.Handled {
		t.Error("Enter on the picked swatch was swallowed, and never reaches the dialog's own button")
	}

	paint := func() []uint8 {
		surf := canvas.NewCPUSurface(120, 80)
		s.Draw(surf)
		return append([]uint8(nil), surf.Image().Pix...)
	}
	plain := paint()
	s.OnFocus(&core.FocusEvent{Gained: true})
	if ringed := paint(); string(ringed) == string(plain) {
		t.Error("nothing shows that the picker has the focus")
	}
}
