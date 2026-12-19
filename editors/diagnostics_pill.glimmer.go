package editors

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build declares this pill's fixed chrome: a row holding the count button,
// which opens the list, and the icon button that steps to the next problem.
// It declares structure only: text, icon, tone and visibility come from the
// bound editor's diagnostics and are applied by sync(), and the clicks are
// attached in wire() (diagnostics_pill.go), which resolves the parts by their
// fixed ids. Ids are prefixed with the pill's own id so several pills
// coexist.
func (diagnosticsPill *DiagnosticsPill) Build() {
	tok := theme.Active().Tokens
	diagnosticsPill.SetVariant(theme.ContainerPlain)
	diagnosticsPill.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitTight)))

	count := inputs.NewButton(diagnosticsPill.ID()+"-count", "")
	count.SetSize(theme.ButtonSizeSmall)
	count.SetShape(render.Pill)
	diagnosticsPill.AddChild(count)

	next := inputs.NewButton(diagnosticsPill.ID()+"-next", "")
	catalog.ApplyVariant(next, "Button", "Icon")
	next.SetIconName(theme.IconArrowDown)
	next.SetSize(theme.ButtonSizeSmall)
	next.SetTooltip(diagnosticsPillNextTip)
	diagnosticsPill.AddChild(next)
}
