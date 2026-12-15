package glimmer_test

import (
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/ricochet2200/glimmer/catalog/catalogscan"
)

// catalogSetFormBacklog lists the FieldSpecs whose Set closure catalogscan
// cannot read today, keyed "<Widget>.<List>.<Name>", each with the reason
// catalogscan gives. It only shrinks: convert a closure to a recognized form
// (see docs/kb/testing-and-conformance.md#catalog-set-form-gate) and delete
// its line; TestCatalogSetFormBacklogIsLive fails until you do.
var catalogSetFormBacklog = map[string]string{
	"Accordion.Style.BorderColor":                             "several statements",
	"Accordion.Style.BorderWidth":                             "several statements",
	"Accordion.Style.Fill":                                    "several statements",
	"Accordion.Style.TextColor":                               "several statements",
	"AnalogClock.Features.AMPM":                               "several statements",
	"Avatar.Style.Fill":                                       "several statements",
	"Avatar.Style.Ring":                                       "several statements",
	"Avatar.Style.RingUnits":                                  "several statements",
	"Avatar.Style.TextColor":                                  "several statements",
	"Backdrop.Style.Color":                                    "several statements",
	"Badge.Fields.Icon":                                       "several statements",
	"Badge.Style.Fill":                                        "several statements",
	"Badge.Style.TextColor":                                   "several statements",
	"BadgeOverlay.Features.Anchor":                            "several statements",
	"BadgeOverlay.Style.OverlapUnits":                         "several statements",
	"Button.Features.IconAbove":                               "several statements",
	"ButtonGroup.Features.CollapseToMenu":                     "several statements",
	"ButtonGroup.Features.Gap":                                "several statements",
	"ButtonGroup.Features.Look":                               "several statements",
	"ButtonGroup.Features.MultiToggle":                        "several statements",
	"ButtonGroup.Style.Elevation":                             "several statements",
	"ButtonGroup.Style.Fill":                                  "several statements",
	"ButtonGroup.Style.TextColor":                             "several statements",
	"Calendar.Features.DisplayWeekNumber":                     "several statements",
	"Calendar.Features.FixedWeekRows":                         "several statements",
	"Calendar.Features.RangeMode":                             "several statements",
	"Card.Features.Selectable":                                "several statements",
	"Card.Style.BorderColor":                                  "several statements",
	"Card.Style.BorderWidth":                                  "several statements",
	"Card.Style.Fill":                                         "several statements",
	"Card.Style.GapUnits":                                     "several statements",
	"Chart.Features.AutoBucket":                               "non-literal FieldSpec: built by helper boolField",
	"Chart.Features.Branches":                                 "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Features.DwellStat":                                "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Features.MaxDots":                                  "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Features.PointsPerPixel":                           "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Features.Shape":                                    "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Features.ShowDwell":                                "non-literal FieldSpec: built by helper boolField",
	"Chart.Features.ZoomX":                                    "non-literal FieldSpec: built by helper boolField",
	"Chart.Features.catalog_register.go:178":                  "non-literal FieldSpec: built by helper variantField",
	"Chart.Fields.EmptyAction":                                "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Fields.EmptyHint":                                  "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Fields.EmptyIcon":                                  "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Fields.EmptyTitle":                                 "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Fields.Title":                                      "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Fields.XTitle":                                     "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Fields.YTitle":                                     "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Style.BandMinMult":                                 "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Style.BarPad":                                      "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Style.Fill":                                        "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Style.InsideLabelOver":                             "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Style.LegendGapMult":                               "non-literal FieldSpec: built by helper spacingField",
	"Chart.Style.LineWidthMult":                               "non-literal FieldSpec: built by helper spacingField",
	"Chart.Style.NodeGapMult":                                 "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Style.NodeWidthFrac":                               "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Style.NodeWidthMult":                               "unrecognized statement shape: if is not a type-assertion guard",
	"Chart.Style.PlotInsetMult":                               "non-literal FieldSpec: built by helper spacingField",
	"Chart.Style.PointRadiusMult":                             "non-literal FieldSpec: built by helper spacingField",
	"Chart.Style.ShowColumnLines":                             "non-literal FieldSpec: built by helper boolField",
	"Chart.Style.ShowCrosshair":                               "non-literal FieldSpec: built by helper boolField",
	"Chart.Style.ShowGrid":                                    "non-literal FieldSpec: built by helper boolField",
	"Chart.Style.ShowLegend":                                  "non-literal FieldSpec: built by helper boolField",
	"Chart.Style.ShowTooltip":                                 "non-literal FieldSpec: built by helper boolField",
	"Chart.Style.ShowXAxis":                                   "non-literal FieldSpec: built by helper boolField",
	"Chart.Style.ShowYAxis":                                   "non-literal FieldSpec: built by helper boolField",
	"Chart.Style.SquareNodes":                                 "non-literal FieldSpec: built by helper boolField",
	"Chart.Style.TickGapMult":                                 "non-literal FieldSpec: built by helper spacingField",
	"Chart.Style.TickLenMult":                                 "non-literal FieldSpec: built by helper spacingField",
	"Chart.Style.TooltipPadMult":                              "non-literal FieldSpec: built by helper spacingField",
	"Chart.Style.XScale":                                      "non-literal FieldSpec: built by helper enumField",
	"Chart.Style.YScale":                                      "non-literal FieldSpec: built by helper enumField",
	"Chat.Style.FillIncoming":                                 "several statements",
	"Chat.Style.FillOutgoing":                                 "several statements",
	"Chip.Features.Checkable":                                 "several statements",
	"Chip.Features.Slot":                                      "several statements",
	"Chip.Fields.Label":                                       "receiver is not w asserted to a type",
	"Chip.Style.BorderColor":                                  "several statements",
	"Chip.Style.Fill":                                         "several statements",
	"Chip.Style.HeightUnits":                                  "several statements",
	"Chip.Style.TextColor":                                    "several statements",
	"ChipInput.Features.chipinput_catalog.go:56":              "list not statically resolvable",
	"ChipInput.Fields.chipinput_catalog.go:43":                "list not statically resolvable",
	"ColorField.Features.colorfield_catalog.go:29":            "list not statically resolvable",
	"ColorField.Fields.colorfield_catalog.go:28":              "list not statically resolvable",
	"ComboBox.Features.Enabled":                               "non-literal FieldSpec",
	"ComboBox.Features.Error":                                 "non-literal FieldSpec",
	"ComboBox.Features.ReadOnly":                              "non-literal FieldSpec",
	"ComboBox.Features.Required":                              "non-literal FieldSpec",
	"ComboBox.Features.Size":                                  "non-literal FieldSpec",
	"ComboBox.Features.ValidateOn":                            "non-literal FieldSpec",
	"ComboBox.Features.ValidationMessage":                     "non-literal FieldSpec",
	"ComboBox.Features.Variant":                               "non-literal FieldSpec",
	"ComboBox.Fields.ErrorText":                               "non-literal FieldSpec",
	"ComboBox.Fields.HelperText":                              "non-literal FieldSpec",
	"ComboBox.Fields.Label":                                   "non-literal FieldSpec",
	"ComboBox.Fields.Placeholder":                             "receiver is not w asserted to a type",
	"Container.Style.BorderColor":                             "several statements",
	"Container.Style.BorderWidth":                             "several statements",
	"Container.Style.Elevation":                               "several statements",
	"Container.Style.Fill":                                    "several statements",
	"Container.Style.TextColor":                               "several statements",
	"DateField.Features.catalog_register.go:314":              "list not statically resolvable",
	"DateField.Fields.catalog_register.go:313":                "list not statically resolvable",
	"DateRangePicker.Features.catalog_register.go:236":        "non-literal FieldSpec: built by helper dateRangeModeFeature",
	"DateRangePicker.Features.catalog_register.go:347":        "list not statically resolvable",
	"DateTimeField.Features.catalog_register.go:314":          "list not statically resolvable",
	"DateTimeField.Fields.catalog_register.go:313":            "list not statically resolvable",
	"DateTimeRangePicker.Features.catalog_register.go:347":    "list not statically resolvable",
	"Diagram.Style.EdgeLabelsOnHover":                         "several statements",
	"Diagram.Style.GridSpacing":                               "several statements",
	"Dialog.Features.BackdropBlur":                            "several statements",
	"Dialog.Features.HideBackdrop":                            "several statements",
	"Dialog.Style.Fill":                                       "several statements",
	"DigitalClock.Features.AMPM":                              "several statements",
	"DigitalClock.Features.SkipDisabled":                      "several statements",
	"DigitalClock.Features.StepMinutes":                       "several statements",
	"Discussion.Fields.discussion_catalog.go:65":              "list not statically resolvable",
	"DrawOverlay.Style.FrameColor":                            "several statements",
	"DrawOverlay.Style.StrokeColor":                           "several statements",
	"Drawer.Style.BorderColor":                                "several statements",
	"Drawer.Style.Fill":                                       "several statements",
	"Editor.Style.BorderColor":                                "several statements",
	"Editor.Style.BorderWidth":                                "several statements",
	"Editor.Style.Fill":                                       "several statements",
	"Editor.Style.TextColor":                                  "several statements",
	"EmptyState.Fields.ActionIcon":                            "unrecognized statement shape: method call does not take one argument",
	"EmptyState.Fields.ActionText":                            "unrecognized statement shape: method call does not take one argument",
	"FileExplorer.Style.IndentGuides":                         "several statements",
	"FileExplorer.Style.MinimalChrome":                        "several statements",
	"FontPicker.Features.FreeSolo":                            "unrecognized statement shape: if is not a type-assertion guard",
	"GanttBar.Features.Kind":                                  "several statements",
	"GanttBar.Fields.BarHeightUnits":                          "several statements",
	"GanttBar.Fields.Editable":                                "several statements",
	"GanttBar.Fields.LabelText":                               "several statements",
	"GanttBar.Fields.Progress":                                "several statements",
	"GanttBar.Style.Fill":                                     "several statements",
	"GanttBar.Style.MilestoneFill":                            "several statements",
	"GanttBar.Style.ProgressFill":                             "several statements",
	"GanttBar.Style.SummaryFill":                              "several statements",
	"GanttBar.Style.TextColor":                                "several statements",
	"GoEditor.Style.BorderColor":                              "several statements",
	"GoEditor.Style.BorderWidth":                              "several statements",
	"GoEditor.Style.Fill":                                     "several statements",
	"GoEditor.Style.TextColor":                                "several statements",
	"Graph.Style.EdgeLabelsOnHover":                           "several statements",
	"Graph.Style.EdgesVisible":                                "several statements",
	"Graph.Style.Fill":                                        "several statements",
	"Graph.Style.GridSpacing":                                 "several statements",
	"Kanban.Fields.kanban_catalog.go:29":                      "list not statically resolvable",
	"Label.Features.IconAbove":                                "several statements",
	"Label.Fields.EndIconName":                                "several statements",
	"Label.Fields.IconName":                                   "several statements",
	"Label.Style.TextColor":                                   "several statements",
	"Link.Features.Underline":                                 "several statements",
	"Link.Style.TextColor":                                    "several statements",
	"MultiSectionDigitalClock.Features.AMPM":                  "several statements",
	"MultiSectionDigitalClock.Features.WithSeconds":           "several statements",
	"Notice.Features.Dismissible":                             "several statements",
	"Notice.Features.Surface":                                 "several statements",
	"Notice.Features.Unread":                                  "several statements",
	"Notice.Fields.ActionLabel":                               "several statements",
	"Notice.Fields.Icon":                                      "several statements",
	"Notice.Fields.Meta":                                      "several statements",
	"Notice.Style.Accent":                                     "several statements",
	"Notice.Style.BorderColor":                                "several statements",
	"Notice.Style.BorderWidth":                                "several statements",
	"Notice.Style.Fill":                                       "several statements",
	"Notice.Style.TextColor":                                  "several statements",
	"NotificationList.Features.Open":                          "unrecognized statement shape",
	"NotificationList.Fields.notificationlist_catalog.go:209": "list not statically resolvable",
	"NotificationList.Style.GapMult":                          "several statements",
	"NumberInput.Features.Decimals":                           "several statements",
	"NumberInput.Features.Digits":                             "several statements",
	"NumberInput.Features.Enabled":                            "non-literal FieldSpec",
	"NumberInput.Features.Error":                              "non-literal FieldSpec",
	"NumberInput.Features.Max":                                "unrecognized statement shape: method call does not take one argument",
	"NumberInput.Features.Min":                                "unrecognized statement shape: method call does not take one argument",
	"NumberInput.Features.ReadOnly":                           "non-literal FieldSpec",
	"NumberInput.Features.Required":                           "non-literal FieldSpec",
	"NumberInput.Features.Size":                               "non-literal FieldSpec",
	"NumberInput.Features.ValidateOn":                         "non-literal FieldSpec",
	"NumberInput.Features.ValidationMessage":                  "non-literal FieldSpec",
	"NumberInput.Features.Variant":                            "non-literal FieldSpec",
	"NumberInput.Fields.ErrorText":                            "non-literal FieldSpec",
	"NumberInput.Fields.HelperText":                           "non-literal FieldSpec",
	"NumberInput.Fields.Label":                                "non-literal FieldSpec",
	"ProgressBar.Features.Form":                               "several statements",
	"ProgressBar.Style.TrackColor":                            "several statements",
	"RuleEditor.Fields.Density":                               "unexported target setDensityName",
	"SelectableList.Features.Color":                           "several statements",
	"SelectableList.Features.Enabled":                         "several statements",
	"SelectableList.Features.Indicator":                       "several statements",
	"SelectableList.Features.Mode":                            "several statements",
	"SelectableList.Features.Orientation":                     "several statements",
	"SelectableList.Features.Size":                            "several statements",
	"SelectableList.Style.OptionSpacingMult":                  "several statements",
	"SelectableList.Style.RowHeightMult":                      "several statements",
	"SelectableList.Style.TextColor":                          "several statements",
	"Separator.Style.Color":                                   "several statements",
	"Separator.Style.TextColor":                               "several statements",
	"Skeleton.Style.Fill":                                     "several statements",
	"Skeleton.Style.HeightUnits":                              "several statements",
	"Skeleton.Style.WidthUnits":                               "several statements",
	"Slider.Features.MarksAuto":                               "several statements",
	"Slider.Features.Track":                                   "several statements",
	"Slider.Features.ValueLabel":                              "several statements",
	"Slider.Style.HandleUnits":                                "several statements",
	"Slider.Style.TrackUnits":                                 "several statements",
	"SpaceField.Features.spacefield_catalog.go:40":            "list not statically resolvable",
	"SpaceField.Fields.spacefield_catalog.go:39":              "list not statically resolvable",
	"Splitter.Style.HandleMult":                               "several statements",
	"TabView.Features.NonLinear":                              "receiver is not w asserted to a type",
	"TabView.Style.BorderColor":                               "several statements",
	"TabView.Style.BorderWidth":                               "several statements",
	"TabView.Style.Fill":                                      "several statements",
	"TabView.Style.IndicatorColor":                            "several statements",
	"TabView.Style.SeparatorColor":                            "several statements",
	"TabView.Style.StripColor":                                "several statements",
	"TextInput.Features.Enabled":                              "non-literal FieldSpec",
	"TextInput.Features.Error":                                "non-literal FieldSpec",
	"TextInput.Features.MaxLength":                            "several statements",
	"TextInput.Features.ReadOnly":                             "non-literal FieldSpec",
	"TextInput.Features.Required":                             "non-literal FieldSpec",
	"TextInput.Features.ShowCounter":                          "several statements",
	"TextInput.Features.Size":                                 "non-literal FieldSpec",
	"TextInput.Features.ValidateOn":                           "non-literal FieldSpec",
	"TextInput.Features.ValidationMessage":                    "non-literal FieldSpec",
	"TextInput.Features.Variant":                              "non-literal FieldSpec",
	"TextInput.Fields.ErrorText":                              "non-literal FieldSpec",
	"TextInput.Fields.HelperText":                             "non-literal FieldSpec",
	"TextInput.Fields.Label":                                  "non-literal FieldSpec",
	"TextInput.Style.BorderColor":                             "several statements",
	"TextInput.Style.BorderWidth":                             "several statements",
	"TextInput.Style.Fill":                                    "several statements",
	"TextInput.Style.TextColor":                               "several statements",
	"TimeField.Features.catalog_register.go:314":              "list not statically resolvable",
	"TimeField.Fields.catalog_register.go:313":                "list not statically resolvable",
	"TimeRangePicker.Features.catalog_register.go:347":        "list not statically resolvable",
	"Timeline.Fields.EmptyAction":                             "Set is not a function literal",
	"Timeline.Fields.EmptyHint":                               "Set is not a function literal",
	"Timeline.Fields.EmptyIcon":                               "Set is not a function literal",
	"Timeline.Fields.EmptyTitle":                              "Set is not a function literal",
	"ToolTip.Style.Fill":                                      "several statements",
	"ToolTip.Style.TextColor":                                 "several statements",
	"Toolbar.Style.Elevation":                                 "several statements",
	"Toolbar.Style.Fill":                                      "several statements",
	"Tree.Child:TreeCell.CellBorder":                          "several statements",
	"Tree.Child:TreeCell.CellBorderColor":                     "several statements",
	"Tree.Child:TreeCell.CellGap":                             "several statements",
	"Tree.Features.PageLimit":                                 "several statements",
	"Tree.Features.RowVisible":                                "several statements",
	"Tree.Features.ShowTotals":                                "several statements",
	"Tree.Fields.TotalsLabel":                                 "several statements",
	"Tree.Fields.lists_catalog_register.go:235":               "list not statically resolvable",
	"Tree.Style.ColumnDividers":                               "several statements",
	"Tree.Style.Frameless":                                    "several statements",
	"Tree.Style.RowFill":                                      "several statements",
	"Tree.Style.RowTextColor":                                 "several statements",
	"Tree.Style.Shape":                                        "several statements",
	"Tree.Style.SuppressHeaderRule":                           "several statements",
}

var (
	catalogSetFormOnce    sync.Once
	catalogSetFormWidgets []catalogscan.Widget
	catalogSetFormErr     error
)

// catalogSetFormScan reads glimmer's own catalog once per test binary.
func catalogSetFormScan(t *testing.T) []catalogscan.Widget {
	t.Helper()
	catalogSetFormOnce.Do(func() {
		catalogSetFormWidgets, catalogSetFormErr = catalogscan.Load(".", "./...")
	})
	if catalogSetFormErr != nil {
		t.Fatalf("catalogscan.Load: %v", catalogSetFormErr)
	}
	return catalogSetFormWidgets
}

// catalogSetFormKey is a field's backlog key.
func catalogSetFormKey(f catalogscan.Field) string {
	return f.Widget + "." + f.List + "." + f.Name
}

// catalogSetFormProblems lists every unrecognized Set closure in ws that
// backlog does not name.
func catalogSetFormProblems(ws []catalogscan.Widget, backlog map[string]string) []string {
	var out []string
	for _, w := range ws {
		for _, f := range w.Fields {
			if f.Set != catalogscan.SetUnrecognized {
				continue
			}
			key := catalogSetFormKey(f)
			if _, ok := backlog[key]; ok {
				continue
			}
			out = append(out, key+" ("+f.Pos.String()+"): "+f.Reason+
				" — write Set as w.(*T).SetX(v.(U)), w.(*T).X = v.(U), or the if u, ok := v.(U); ok guard around either, with an exported target")
		}
	}
	sort.Strings(out)
	return out
}

// catalogSetFormStale lists every backlog key that names no field of ws, or a
// field whose Set is now recognized, and every entry without a reason.
func catalogSetFormStale(ws []catalogscan.Widget, backlog map[string]string) []string {
	kind := map[string]catalogscan.SetKind{}
	for _, w := range ws {
		for _, f := range w.Fields {
			kind[catalogSetFormKey(f)] = f.Set
		}
	}
	var out []string
	for key, reason := range backlog {
		k, ok := kind[key]
		switch {
		case !ok:
			out = append(out, key+": names no catalog field — delete the backlog line")
		case k != catalogscan.SetUnrecognized:
			out = append(out, key+": Set is now "+setKindName(k)+" — delete the backlog line")
		case reason == "":
			out = append(out, key+": backlog entry carries no reason")
		}
	}
	sort.Strings(out)
	return out
}

func setKindName(k catalogscan.SetKind) string {
	switch k {
	case catalogscan.SetMethod:
		return "SetMethod"
	case catalogscan.SetField:
		return "SetField"
	}
	return "SetUnrecognized"
}

// TestCatalogSetFormConformance requires every catalog FieldSpec's Set
// closure to be in a form catalogscan reads (a setter call or a field
// assignment on an exported target), unless catalogSetFormBacklog lists it.
func TestCatalogSetFormConformance(t *testing.T) {
	if problems := catalogSetFormProblems(catalogSetFormScan(t), catalogSetFormBacklog); len(problems) > 0 {
		t.Errorf("Set closures catalogscan cannot read:\n%s", strings.Join(problems, "\n"))
	}
}

// TestCatalogSetFormBacklogIsLive requires every backlog key to name a field
// whose Set is still unrecognized.
func TestCatalogSetFormBacklogIsLive(t *testing.T) {
	if stale := catalogSetFormStale(catalogSetFormScan(t), catalogSetFormBacklog); len(stale) > 0 {
		t.Errorf("stale catalogSetFormBacklog entries:\n%s", strings.Join(stale, "\n"))
	}
}

// TestCatalogSetFormBacklogFires proves both checks bite on synthetic
// backlogs: without any one of its lines the conformance check reports that
// field, and a bogus key or a recognized field's key is reported stale. It
// runs under -short.
func TestCatalogSetFormBacklogFires(t *testing.T) {
	ws := catalogSetFormScan(t)
	for key := range catalogSetFormBacklog {
		less := make(map[string]string, len(catalogSetFormBacklog))
		for k, v := range catalogSetFormBacklog {
			if k != key {
				less[k] = v
			}
		}
		got := catalogSetFormProblems(ws, less)
		if len(got) != 1 || !strings.HasPrefix(got[0], key+" (") {
			t.Errorf("backlog without %q: got %q, want one problem naming it", key, got)
		}
	}

	var recognized string
	for _, w := range ws {
		for _, f := range w.Fields {
			if f.Set != catalogscan.SetUnrecognized && recognized == "" {
				recognized = catalogSetFormKey(f)
			}
		}
	}
	if recognized == "" {
		t.Fatal("no recognized Set closure in the catalog")
	}
	more := map[string]string{"NoSuchWidget.Fields.Bogus": "bogus", recognized: "now recognized"}
	for k, v := range catalogSetFormBacklog {
		more[k] = v
	}
	got := catalogSetFormStale(ws, more)
	joined := strings.Join(got, "\n")
	if len(got) != 2 || !strings.Contains(joined, "NoSuchWidget.Fields.Bogus: names no catalog field") ||
		!strings.Contains(joined, recognized+": Set is now") {
		t.Errorf("backlog with a bogus key and %q: got %q, want both reported stale", recognized, got)
	}
}
