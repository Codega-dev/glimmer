package editors

import (
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// discussionBody renders an inputs.Discussion comment body: GLFM,
// read-only, mentions as chips, tight padding (the row owns the framing).
func init() {
	inputs.RegisterDiscussionBodyView(func(id, glfm string) inputs.DiscussionBodyView {
		e := NewEditorFromSource(id, glfm, NewGlimmerDocFlavor())
		e.SetEditable(false)
		e.SetVariant(theme.EditorPage)
		tk := theme.Active().Tokens
		e.SetStyle(&render.Style{Padding: render.Box{Left: 0, Top: tk.Space(1), Right: 0, Bottom: tk.Space(1)}})
		return e
	})
}
