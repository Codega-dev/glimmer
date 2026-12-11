// Package emptystateshots provides EmptyState widget shot factories: the
// full block (icon, title, hint, action) and the bare one (icon and title).
// The Tree's empty-state slot is shot in treeshots (tree-empty-state).
//
// Every scene shares one canvas (TestCanvasUniformPerWidget holds a widget's
// scenes to the group's largest), the full block's 420x260.
package emptystateshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// canvasW / canvasH are the EmptyState scenes' shared canvas.
const canvasW, canvasH = 420, 260

// Shot describes one EmptyState scene.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// All returns every EmptyState shot in stable order.
func All() []Shot {
	return []Shot{
		shotStandard(),
		shotNoAction(),
	}
}

func shotStandard() Shot {
	return Shot{
		Name: "emptystate-standard", W: canvasW, H: canvasH,
		Desc:   "EmptyState with the default inbox icon, title \"No issues yet\", hint \"Issues you create will show up here\" and the action \"Create issue\" (start icon add). Geometry: 24dp pad on all four sides, 32dp icon, gaps 12dp icon→title, 4dp title→hint, 16dp hint→action.",
		Expect: "A centred column: a 32dp inbox glyph in OnSurfaceVariant; 12dp below it bold \"No issues yet\" in OnSurface; 4dp below that \"Issues you create will show up here\" in the muted OnSurfaceVariant tone; 16dp below a Filled (Primary) \"Create issue\" button with a leading plus. The space above the icon equals the space below the button.",
		Make: func() core.Widget {
			e := inputs.NewEmptyState("emptystate-standard")
			e.SetTitle("No issues yet")
			e.SetHint("Issues you create will show up here")
			e.SetAction("Create issue", theme.IconAdd)
			return e
		},
	}
}

func shotNoAction() Shot {
	return Shot{
		Name: "emptystate-no-action", W: canvasW, H: canvasH,
		Desc:   "EmptyState with the default inbox icon and the title \"No issues yet\", no hint and no action: the hint and the button are hidden and take no space and no gap.",
		Expect: "A small centred block: the 32dp inbox glyph and, 12dp below it, bold \"No issues yet\"; no supporting line and no button. The space above the icon equals the space below the title.",
		Make: func() core.Widget {
			e := inputs.NewEmptyState("emptystate-no-action")
			e.SetTitle("No issues yet")
			return e
		},
	}
}
