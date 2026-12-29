package slides

import (
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// Build declares the line that stands in for the slides while there are none.
// wire() in deck.go takes it. The slides themselves come and go with the text: see sync in deck.go.
func (deck *Deck) Build() {
	_empty := inputs.NewLabel(deck.ID()+".empty", "")
	_empty.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	_empty.Wrap = true
	deck.AddChild(_empty)
}
