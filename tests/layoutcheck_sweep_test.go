package tests

import (
	"testing"

	"github.com/ricochet2200/glimmer/layoutcheck"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
)

// knownMisaligned lists scenes with a row-alignment fault, each with the
// bug id that tracks it. The list is checked in BOTH directions: a scene
// listed here that no longer fails fails the test, as the other backlogs
// in this repository do.
var knownMisaligned = map[string]string{
	// Timeline rows are cross-aligned to the start: the 24px marker sits
	// beside the 16px first line of the body column, 4px off its centre.
	"timeline-compact":      "70a892fa-5486-40f6-bfd4-b303b4aad35e",
	"timeline-feed":         "70a892fa-5486-40f6-bfd4-b303b4aad35e",
	"timeline-icon-markers": "70a892fa-5486-40f6-bfd4-b303b4aad35e",
	// layout-breakpoint-xl: the "Required" chip pins Max.H to its own
	// height, so an AlignStretch row places it at the band top beside
	// taller siblings; fix in a Chip follow-up outside Epic 1302.
	"layout-breakpoint-xl": "chip pins Max.H, so an AlignStretch row places it at the band top beside a taller sibling; fix in a Chip follow-up outside Epic 1302",
}

// TestLayoutcheck_AllScenes runs layoutcheck.MisalignedRows over every
// registered scene, laid out at its own size, and requires no finding
// outside knownMisaligned.
func TestLayoutcheck_AllScenes(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range scenes.All() {
		s := s
		t.Run(s.Name, func(t *testing.T) {
			w := build(s)
			w.Layout(render.Rect{W: s.W, H: s.H})
			got := layoutcheck.MisalignedRows(w)
			if _, listed := knownMisaligned[s.Name]; listed {
				if len(got) == 0 {
					t.Errorf("%s no longer fails — delete it from knownMisaligned", s.Name)
				}
				for _, f := range got {
					t.Logf("known misaligned (%s): %s vs %s, boxes %+v / %+v, distance %d", knownMisaligned[s.Name], f.First.ID(), f.Second.ID(), f.FirstBox, f.SecondBox, f.Distance)
				}
				seen[s.Name] = true
				return
			}
			for _, f := range got {
				t.Errorf("%s: %s vs %s misaligned by %dpx: %+v vs %+v", s.Name, f.First.ID(), f.Second.ID(), f.Distance, f.FirstBox, f.SecondBox)
			}
		})
	}
	for name, id := range knownMisaligned {
		if !seen[name] {
			t.Errorf("knownMisaligned[%q] (%s) is not a registered scene", name, id)
		}
	}
}
