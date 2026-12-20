package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// One canvas size for every diagram scene: the registry wants one size per
// widget group.
const canvasW, canvasH = 820, 360

// init registers each specimen sheet as the scene diagram-<name>.
func init() {
	for _, name := range view.Specimens() {
		name := name
		scenes.Register("diagram-"+name, canvasW, canvasH, func() core.Widget {
			w, _ := view.Specimen(name)
			return w
		})
	}
}
