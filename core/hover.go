package core

// HoverReporter, when non-nil, answers whether the last pointer used can
// hover. Only package dispatch installs it outside tests; tests may replace
// it and restore it.
var HoverReporter func() bool

// HoverAvailable reports whether the last pointer used can hover, the way
// CSS (hover: hover) answers it. Hover is unavailable from the frame a
// touch becomes the primary touch until the frame the mouse is reacquired;
// widgets read it to decide whether to reveal hover-only affordances.
// Headless — no reporter installed — hover is available.
func HoverAvailable() bool {
	if HoverReporter != nil {
		return HoverReporter()
	}
	return true
}
