package diagramshots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
)

// embedScene wraps an Editor so the shot harness, which has no dispatcher,
// still draws the diagram widgets a document embeds: Editor.Draw paints the
// text and records where each embed sits, and the dispatcher of a live app
// then draws Editor.Children, which is repeated here.
type embedScene struct{ *editors.Editor }

func (s *embedScene) Draw(screen canvas.Surface) {
	s.Editor.Draw(screen)
	for _, c := range s.Editor.Children() {
		c.Draw(screen)
	}
}

// embedDoc is a page with a drawn diagram and, under it, one of a kind the view
// cannot draw yet, to show both beside the prose around them.
func embedDoc() string {
	return "A fence with the info string `mermaid` draws the diagram, fitted to the page.\n\n" +
		"```mermaid\nflowchart LR\n    draft[Draft] --> review{Review}\n    review -->|approved| publish([Publish])\n    review -->|changes| draft\n```\n\n" +
		"A kind that is not drawn yet shows its source, with a note:\n\n" +
		"```mermaid\n" + srcState + "\n```\n"
}

func init() {
	scenes.Register("flowchart-embed", 760, 880, func() core.Widget {
		e := editors.NewEditorFromSource("flowchart-embed", embedDoc(), editors.MarkdownFlavor{})
		e.SetEditable(false)
		e.MaxRows = 60 // the page shows whole, not scrolled inside its box
		e.Layout(render.Rect{X: 0, Y: 0, W: 700, H: 860})
		return &embedScene{Editor: e}
	})
}
