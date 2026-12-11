package inputs

import (
	"bytes"
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func staleTestStepper(id string) *Stepper {
	s := NewStepper(id)
	for i := 0; i < 3; i++ {
		s.AddStep("Step "+strconv.Itoa(i), nil)
	}
	return s
}

func TestStepper_ThemeChangeDefersRefresh(t *testing.T) {
	light, dark := staleTestThemes()
	useStaleTestTheme(t, light)
	s := staleTestStepper("defer")
	if s.statesStale {
		t.Fatal("fresh stepper is stale")
	}
	theme.SetTheme(dark)
	if !s.statesStale {
		t.Fatal("theme change did not mark the stepper stale")
	}
	theme.SetTheme(light)
	if !s.statesStale {
		t.Fatal("a second theme change must keep the stepper stale")
	}
}

func TestStepper_StaleStatesFlushOnUse(t *testing.T) {
	light, dark := staleTestThemes()
	const w, h = 400, 80
	uses := map[string]func(s *Stepper){
		"Measure": func(s *Stepper) { s.Measure(render.Constraints{MaxW: w, MaxH: h}) },
		"Layout":  func(s *Stepper) { s.Layout(render.Rect{W: w, H: h}) },
		"Draw":    func(s *Stepper) { s.Draw(canvas.NewCPUSurface(w, h)) },
	}
	paint := func(s *Stepper) []byte {
		s.Measure(render.Constraints{MaxW: w, MaxH: h})
		s.Layout(render.Rect{W: w, H: h})
		surf := canvas.NewCPUSurface(w, h)
		s.Draw(surf)
		return surf.Image().Pix
	}
	for use, call := range uses {
		t.Run(use, func(t *testing.T) {
			useStaleTestTheme(t, light)
			s := staleTestStepper("stale")
			theme.SetTheme(dark)
			if !s.statesStale {
				t.Fatal("stepper not stale after theme change")
			}
			call(s)
			if s.statesStale {
				t.Fatalf("%s did not flush the stale states", use)
			}
			if !bytes.Equal(paint(s), paint(staleTestStepper("stale"))) {
				t.Error("stepper painted after the switch differs from one built under the new theme")
			}
		})
	}
}
