package inputs

import (
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// LayoutKind selects which layout engine a Container arranges its children
// with. It is the typed form of the layout-kind the host's property panel
// dropdown picks: LayoutNone leaves children stacked top-left (no engine),
// while the others install the matching engine from the layout package.
//
// The constant names, less their Layout prefix, are the on-disk vocabulary
// (node.Props["layout"] stores the bare name — "Vertical", "Grid", …), so a
// round-trip that persists the kind strips the prefix. Keep the suffixes in
// sync with that vocabulary.
type LayoutKind int

const (
	LayoutNone LayoutKind = iota
	LayoutVertical
	LayoutHorizontal
	LayoutGrid
	LayoutWrap
	LayoutStack
)

// autoGridMinColumnUnits is the minimum column width, in Space units (220dp),
// of the auto-fit grid SetLayoutKind(LayoutGrid) installs: the column count
// follows the width the container is given.
const autoGridMinColumnUnits = 55

// layoutKindSpacing is the inter-child gap SetLayoutKind seeds a freshly
// selected engine with (two grid units). In the host the authored spacing
// is re-applied by the layout-host round-trip; this default only matters for a
// direct programmatic SetLayoutKind call.
func layoutKindSpacing() int { return theme.Active().Tokens.Space(2) }

// LayoutKind reports the container's current layout engine as a LayoutKind,
// derived from the installed engine's concrete type. A container with no
// engine reports None. This is the FieldSpec's Get: it reads the live engine
// so a container built via SetLayout (e.g. from a .glimmer file) still shows
// the right kind in the property panel.
func (c *Container) LayoutKind() LayoutKind {
	switch c.LayoutEngine().(type) {
	case *layout.VerticalLayout:
		return LayoutVertical
	case *layout.HorizontalLayout:
		return LayoutHorizontal
	case *layout.GridLayout:
		return LayoutGrid
	case *layout.WrapLayout:
		return LayoutWrap
	case *layout.StackLayout:
		return LayoutStack
	default:
		return LayoutNone
	}
}

// SetLayoutKind installs the layout engine named by k, seeding it with the
// default spacing (see layoutKindSpacing). None clears the engine so children
// stack top-left. This is the FieldSpec's Set; the host's layout-host
// round-trip owns spacing/columns/cross-align, so those ride separate props.
func (c *Container) SetLayoutKind(k LayoutKind) {
	sp := layoutKindSpacing()
	switch k {
	case LayoutVertical:
		c.SetLayout(layout.NewVerticalLayout(sp))
	case LayoutHorizontal:
		c.SetLayout(layout.NewHorizontalLayout(sp))
	case LayoutGrid:
		tk := theme.Active().Tokens
		c.SetLayout(layout.NewAutoGridLayout(tk.Space(autoGridMinColumnUnits), tk.Space(4), tk.Space(4)))
	case LayoutWrap:
		c.SetLayout(layout.NewWrapLayout(sp, sp))
	case LayoutStack:
		c.SetLayout(layout.NewStackLayout())
	default:
		c.SetLayout(nil)
	}
}
