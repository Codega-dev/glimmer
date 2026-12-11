package comboboxshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/scenes"
)

// init registers every shot with the scenes registry, so a binary that links
// this package (the widget-shots main, the designer's bug review) gets its
// scenes without scenes importing anything under cmd/.
func init() {
	for _, s := range All() {
		s := s
		if s.Top {
			scenes.RegisterTop(s.Name, s.W, s.H, func() core.Widget { return s.Make() })
		} else {
			scenes.Register(s.Name, s.W, s.H, func() core.Widget { return s.Make() })
		}
	}
}
