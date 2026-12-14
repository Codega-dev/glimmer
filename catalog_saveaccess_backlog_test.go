package glimmer_test

// catalogSaveAccessBacklog lists the catalog fields that fail the
// catalog-save-access rule today, keyed "<Widget>.<Name>", each with its
// finding. It only shrinks: give the widget a Set<Name> method or <Name>
// field that agrees with the spec's Set (see
// docs/kb/glimmer-files-and-catalog.md#how-a-catalog-field-is-saved) and
// delete its line; TestCatalogSaveAccessBacklogIsLive fails until you do.
//
// This file holds the backlog alone so entries merge one by one.
var catalogSaveAccessBacklog = map[string]string{
	"ButtonGroup.Checked":       "Fields: no save access: *inputs.ButtonGroup has no method SetChecked(bool) and no exported field Checked of a type bool is assignable to",
	"Chart.BandMinMult":         "Style: no save access: *charts.Chart has no method SetBandMinMult(float64) and no exported field BandMinMult of a type float64 is assignable to",
	"Chart.Branches":            "Features: no save access: *charts.Chart has no method SetBranches(charts.FlowBranches) and no exported field Branches of a type charts.FlowBranches is assignable to",
	"Chart.DwellStat":           "Features: no save access: *charts.Chart has no method SetDwellStat(charts.DwellStat) and no exported field DwellStat of a type charts.DwellStat is assignable to",
	"Chart.InsideLabelOver":     "Style: no save access: *charts.Chart has no method SetInsideLabelOver(float64) and no exported field InsideLabelOver of a type float64 is assignable to",
	"Chart.NodeGapMult":         "Style: no save access: *charts.Chart has no method SetNodeGapMult(float64) and no exported field NodeGapMult of a type float64 is assignable to",
	"Chart.NodeWidthFrac":       "Style: no save access: *charts.Chart has no method SetNodeWidthFrac(float64) and no exported field NodeWidthFrac of a type float64 is assignable to",
	"Chart.NodeWidthMult":       "Style: no save access: *charts.Chart has no method SetNodeWidthMult(float64) and no exported field NodeWidthMult of a type float64 is assignable to",
	"Chart.Shape":               "Features: no save access: *charts.Chart has no method SetShape(charts.FlowShape) and no exported field Shape of a type charts.FlowShape is assignable to",
	"Chart.ShowColumnLines":     "Style: no save access: *charts.Chart has no method SetShowColumnLines(bool) and no exported field ShowColumnLines of a type bool is assignable to",
	"Chart.ShowDwell":           "Features: no save access: *charts.Chart has no method SetShowDwell(bool) and no exported field ShowDwell of a type bool is assignable to",
	"Chart.SquareNodes":         "Style: no save access: *charts.Chart has no method SetSquareNodes(bool) and no exported field SquareNodes of a type bool is assignable to",
	"Chart.Variant":             "Features: no save access: *charts.Chart has no method SetVariant(string) and no exported field Variant of a type string is assignable to",
	"Checkbox.Enabled":          "Features: Set and SetEnabled disagree: Get reads different values after each (sample of type bool)",
	"Chip.Label":                "Fields: no save access: *inputs.Chip has no method SetLabel(string) and no exported field Label of a type string is assignable to",
	"Diagram.EdgeLabelsOnHover": "Style: no save access: *uml.Diagram has no method SetEdgeLabelsOnHover(bool) and no exported field EdgeLabelsOnHover of a type bool is assignable to",
	"Diagram.GridSpacing":       "Style: no save access: *uml.Diagram has no method SetGridSpacing(int) and no exported field GridSpacing of a type int is assignable to",
	"DigitalClock.StepMinutes":  "Features: no save access: *datetime.DigitalClock has no method SetStepMinutes(int) and no exported field StepMinutes of a type int is assignable to",
	"FontPicker.FreeSolo":       "Features: no save access: *inputs.FontPicker has no method SetFreeSolo(bool) and no exported field FreeSolo of a type bool is assignable to",
	"IconDropdown.Selected":     "Features: no save access: *inputs.IconDropdown has no method SetSelected(int) and no exported field Selected of a type int is assignable to",
	"RuleEditor.Density":        "Fields: no save access: *inputs.RuleEditor has no method SetDensity(string) and no exported field Density of a type string is assignable to",
	"SelectableList.Enabled":    "Features: Set and SetEnabled disagree: Get reads different values after each (sample of type bool)",
	"Slider.ValueLabel":         "Features: no save access: *inputs.Slider has no method SetValueLabel(inputs.SliderValueLabelDisplay) and no exported field ValueLabel of a type inputs.SliderValueLabelDisplay is assignable to",
	"TabView.NonLinear":         "Features: no save access: *inputs.TabView has no method SetNonLinear(bool) and no exported field NonLinear of a type bool is assignable to",
}
