package slideedit

import (
	"math"
	"strconv"

	"github.com/ricochet2200/glimmer/slidescript"
)

// SelectionKind says what sort of thing is selected.
type SelectionKind int

// The kinds of selection.
const (
	SelectSlide   SelectionKind = iota // the slide as a whole
	SelectDeck                         // the deck's own settings
	SelectText                         // the lead or a column
	SelectPicture                      // a picture in the text
	SelectOverlay                      // a callout, region or spotlight
)

// Selection is what the inspector shows and the stage marks, on the slide shown.
type Selection struct {
	Kind    SelectionKind
	Text    slidescript.TextRegion // of SelectText
	Overlay slidescript.Kind       // of SelectOverlay
	Index   int                    // the column, picture or overlay
}

func (s Selection) callout() bool {
	return s.Kind == SelectOverlay && s.Overlay == slidescript.KindNode
}

// in reports whether the slide has what is selected.
func (s Selection) in(l *slidescript.SlideLayout) bool {
	switch s.Kind {
	case SelectText:
		if s.Text == slidescript.LeadText {
			_, ok := l.Text(s.Text, 0)
			return ok
		}
		return l != nil && s.Index < len(l.Columns)
	case SelectPicture:
		return l.Image(s.Index) != nil
	case SelectOverlay:
		return l.Element(s.Overlay, s.Index) != nil
	}
	return true
}

var overlayNames = map[slidescript.Kind]string{
	slidescript.KindNode:      "Callout",
	slidescript.KindRegion:    "Zoom region",
	slidescript.KindSpotlight: "Spotlight",
}

// percent writes a fraction as a percentage with one decimal at most.
func percent(v float64) string {
	return strconv.FormatFloat(math.Round(v*1000)/10+0, 'f', -1, 64) + "%"
}
