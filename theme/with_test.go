package theme

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestWithPutsEverythingBack(t *testing.T) {
	was, scale := Active(), render.UIScale()
	defer func() { render.SetUIScale(scale); SetTheme(was) }()
	window, slide := &Theme{}, &Theme{}
	window.Tokens.UITextStyles[UITextStyleBody].FontSize = 16
	slide.Tokens.UITextStyles[UITextStyleBody].FontSize = 40
	SetTheme(window)
	em, height := render.UIEm(), render.UITextHeight
	hooks := 0
	defer SubscribeThemeChange(func() { hooks++ })()

	With(slide, 2, func() {
		if Active() != slide || render.UIScale() != 2 || render.UIEm() <= 4*em {
			t.Errorf("inside: theme %p, scale %v, em %v", Active(), render.UIScale(), render.UIEm())
		}
	})
	func() {
		defer func() { _ = recover() }()
		With(slide, 3, func() { panic("a drawing that fails") })
	}()
	if Active() != window || render.UIScale() != scale || render.UIEm() != em || render.UITextHeight != height {
		t.Errorf("after: scale %v, em %v, height %v", render.UIScale(), render.UIEm(), render.UITextHeight)
	}
	if hooks != 0 {
		t.Errorf("%d theme hooks ran", hooks)
	}
}
