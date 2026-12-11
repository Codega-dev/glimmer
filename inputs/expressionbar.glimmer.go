package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. It declares structure
// only — every closure and subscription lives in wire() (expressionbar.go),
// which resolves these widgets by their fixed ids right after Build in
// NewExpressionBar.
//
// Two rows stack vertically. The input row (typed text + chips toggle) is
// the resting structure. The error row (caption + did-you-mean fix) is
// declared too but hidden: a hidden child takes no space, so the resting
// footprint stays one row, and the first error shows the row instead of
// mounting it (see refreshError). Ids are prefixed with the bar's own id so
// multiple bars coexist.
func (expressionBar *ExpressionBar) Build() {
	expressionBar.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	row := core.NewBaseWidget(expressionBar.ID() + "-row")
	row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	row.SetStretch(1, 0)
	text := NewTextInput(expressionBar.ID() + "-text")
	text.SetPlaceholder("field:value AND …")
	text.SetStretch(1, 0)
	row.AddChild(text)
	chips := NewButton(expressionBar.ID()+"-chips", "chips")
	catalog.ApplyVariant(chips, "Button", "Filled")
	chips.SetSize(theme.ButtonSizeSmall)
	row.AddChild(chips)
	expressionBar.AddChild(row)
	errline := core.NewBaseWidget(expressionBar.ID() + "-errline")
	errline.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	errline.SetVisible(false)
	error := NewLabel(expressionBar.ID()+"-error", "")
	error.TextColor = theme.ColorValue{Token: "Error"}
	error.Typography = theme.UITextStyleCaption
	errline.AddChild(error)
	fix := NewButton(expressionBar.ID()+"-fix", "")
	catalog.ApplyVariant(fix, "Button", "Filled")
	fix.SetVisible(false)
	fix.SetSize(theme.ButtonSizeSmall)
	errline.AddChild(fix)
	expressionBar.AddChild(errline)
}
