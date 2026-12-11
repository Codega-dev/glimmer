package themes

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Every scrollbar reads one answer: a clear track and a Primary thumb that
// strengthens while hovered or dragged, in both built-in themes.
func TestScrollbarColors_PrimaryThumbClearTrack(t *testing.T) {
	for name, th := range map[string]*theme.Theme{"light": Light(), "dark": Dark()} {
		track, thumb, hot := th.ScrollbarColors()
		if track.A != 0 {
			t.Errorf("%s: track = %v, want transparent", name, track)
		}
		want := render.WithOpacity(th.Tokens.Primary, render.ScrollbarThumbRestOpacity)
		if thumb != want {
			t.Errorf("%s: thumb = %v, want Primary at rest opacity %v", name, thumb, want)
		}
		if hot.A <= thumb.A || hot.R != thumb.R || hot.G != thumb.G || hot.B != thumb.B {
			t.Errorf("%s: hot thumb = %v, want the thumb's colour, stronger than %v", name, hot, thumb)
		}
	}
}

// A hand-built theme that leaves ScrollArea unset still gets the defaults,
// and a theme's own thumb wins.
func TestScrollbarColors_UnsetAndOverridden(t *testing.T) {
	th := &theme.Theme{Tokens: Light().Tokens}
	track, thumb, _ := th.ScrollbarColors()
	if track.A != 0 || thumb != render.WithOpacity(th.Tokens.Primary, render.ScrollbarThumbRestOpacity) {
		t.Errorf("unset theme: track %v thumb %v, want clear track and the Primary thumb", track, thumb)
	}
	solid := color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}
	th.ScrollArea.Thumb = &render.Style{BackgroundColor: &solid}
	_, thumb, hot := th.ScrollbarColors()
	if thumb != solid {
		t.Errorf("override thumb = %v, want %v", thumb, solid)
	}
	if hot == solid {
		t.Error("an opaque thumb's hot colour should still shift on hover")
	}
}
