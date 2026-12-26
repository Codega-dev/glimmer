package inputs

import "github.com/ricochet2200/glimmer/core"

// menuTwoLineCell is a menu row cell that stacks two lines (a name over a
// detail). It marks the row two-line for Tree row sizing: rowBoxH pads
// around both lines exactly as a one-line row pads around its single
// line, so consecutive two-line rows keep the same top and bottom
// distance as one-line rows of the same Size.
type menuTwoLineCell struct {
	*core.BaseWidget
	// twoLine is set when the cell stacks a second line (a Detail).
	twoLine bool
}
