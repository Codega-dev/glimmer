package slides

import (
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// Build declares a row of the filmstrip: the slide's picture and, under it, its
// number and name. Neither answers the pointer itself: the row does.
func (filmRow *filmRow) Build() {
	picture := NewSlide(filmRow.ID()+"-slide", filmRow.strip.show)
	picture.SetIndex(filmRow.index)
	picture.Inert = true
	filmRow.AddChild(picture)
	name := inputs.NewLabel(filmRow.ID()+"-name", "")
	name.Inert = true
	name.Typography = theme.UITextStyleCaption
	filmRow.AddChild(name)
}
