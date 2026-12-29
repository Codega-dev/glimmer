// Package slides draws SlideScript decks (package slidescript): one slide, a
// deck as a page of slides, a filmstrip, and a deck presented full screen.
//
// Every surface shows the same slide: it is laid out once on a canvas of
// 1280 × 720 units, whatever the UI scale, and drawn zoomed to the room there is.
// The text is markdown drawn by the editors package (editors.Drawing), so what
// a page can hold a slide can too. A slide with more text than fits is set
// smaller, down to half size; past that the rest is cut off and
// Drawn.Clipped says so.
//
// The look comes from the active theme: its accent, faces and icons, and the type
// scale and space in theme.SlideStyles, whose defaults are those of the slide format
// that slidescript follows, so that a deck written for it breaks its lines where it
// did. Slides are dark ink on white in a dark window too, unless Show.SetGround says
// otherwise; GroundPaper says why.
//
// Slides hold no network or file access: pictures and backgrounds come from the
// OnLoadImage of the flavor the caller gives.
//
// **invariant:** where something is on a slide depends only on the deck, the
// pictures and the look, never on the size it is shown at.
package slides
