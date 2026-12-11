package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// menuErrorLine is the Menu's error supporting line: an error icon beside a
// wrapping caption, both in the error role colour. It is composed from two
// Labels because a wrapping Label cannot carry its own icon.
//
// **invariant:** the line is painted inside the paper, beneath the List, and is
// never a List row: it takes no hover wash, no disabled dimming, no activation
// and no keyboard highlight.
type menuErrorLine struct {
	*core.BaseWidget
	icon *Label
	msg  *Label
}

// newMenuErrorLine builds the line for text. cellPad is the List's horizontal
// cell inset, so the line's edges align with the rows' content at either density.
func newMenuErrorLine(id, text string, cellPad int) *menuErrorLine {
	tok := theme.Active().Tokens
	e := &menuErrorLine{BaseWidget: core.NewBaseWidget(id)}
	e.SetSelf(e)
	e.icon = NewLabel(id+"_icon", "")
	e.icon.IconName = theme.IconError
	e.icon.SetTextColor(tok.Error)
	// Pinned at its natural width: a long message overflows the row before it
	// wraps, and only the text may give up that space.
	e.icon.SetMinSize(e.icon.Measure(render.Constraints{}).W, 0)
	e.msg = NewLabel(id+"_text", text)
	e.msg.Wrap = true
	e.msg.Typography = theme.UITextStyleCaption
	e.msg.SetTextColor(tok.Error)
	e.msg.SetStretch(1, 0)
	e.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitTight)))
	e.SetStyle(&render.Style{Padding: render.Box{
		Left: cellPad, Right: cellPad, Top: tok.Space(theme.InsetUnitSm),
	}})
	e.AddChild(e.icon)
	e.AddChild(e.msg)
	return e
}

// text is the error message the line shows.
func (e *menuErrorLine) text() string { return e.msg.Text }
