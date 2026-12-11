package inputs

import (
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. It declares structure
// only — rows mirror the live events list (SetEvents/AppendEvent/SetSource
// rebuild with one row Container per event), so membership stays
// data-driven in Go (rebuild in timeline.go). Build establishes the
// vertical shell; density changes re-establish it through applyLayout. The
// feed starts empty by design.
func (timeline *Timeline) Build() {
	timeline.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
}
