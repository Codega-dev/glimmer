package charts

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/stats"
)

// A chart type is a variant, not a widget. Each entry below is a layer recipe
// plus the property panel fields that matter for it — the same mechanism that turns
// Tree into TreeGrid or TreeTable.
//
// The recipes are what make composition visible: ScatterRegression is not a
// special renderer, it is a dot layer with a fitted line layer over it, and
// ErrorBand is a line layer with one enum set. Adding a new chart type is
// adding a recipe here, and never a new draw path.

// ChartVariant is a named layer recipe.
type ChartVariant struct {
	Name    string
	Summary string
	Layers  []Layer
	// Apply tunes chart-level settings the layers alone cannot express.
	Apply func(*Chart)
	// Inspector is the field allow-list the host surfaces for this type.
	Inspector []string
}

// chartVariants is the shipped vocabulary.
var chartVariants = []ChartVariant{
	{
		Name:      "TimeSeries",
		Summary:   "One line per series over time — the default.",
		Layers:    []Layer{{Mark: MarkLine}},
		Inspector: baseInspector,
	},
	{
		Name:    "Area",
		Summary: "Filled line, for a magnitude read against zero.",
		Layers:  []Layer{{Mark: MarkArea}},
		Apply: func(c *Chart) {
			c.Layers[0].Nulls = NullGap
		},
		Inspector: baseInspector,
	},
	{
		Name:      "StackedArea",
		Summary:   "Areas accumulated so the top edge is the total.",
		Layers:    []Layer{{Mark: MarkArea, Stack: StackNormal}},
		Inspector: baseInspector,
	},
	{
		Name:      "PercentArea",
		Summary:   "Areas normalised per position — composition, not magnitude.",
		Layers:    []Layer{{Mark: MarkArea, Stack: StackPercent}},
		Inspector: baseInspector,
	},
	{
		Name:    "Bar",
		Summary: "Bars from the baseline, grouped when several series share a slot.",
		Layers:  []Layer{{Mark: MarkBar}},
		Apply: func(c *Chart) {
			// A categorical axis has no sub-slot to zoom into, so drag-zoom
			// starts life off; a bar chart over a time axis can re-enable
			// it in the property panel.
			c.ZoomX = false
		},
		Inspector: append([]string{"BarPad"}, baseInspector...),
	},
	{
		Name:    "StackedBar",
		Summary: "Bars accumulated per position.",
		Layers:  []Layer{{Mark: MarkBar, Stack: StackNormal}},
		Apply: func(c *Chart) {
			c.ZoomX = false
		},
		Inspector: append([]string{"BarPad"}, baseInspector...),
	},
	{
		Name:    "Donut",
		Summary: "Parts of a whole as a ring: sectors in series colours, the total and a caption in the hole, a legend of value and percent.",
		Layers:  []Layer{{Mark: MarkArc, InnerRadius: 0.68}},
		Apply: func(c *Chart) {
			c.ZoomX = false
		},
		Inspector: arcInspector,
	},
	{
		Name:    "Pie",
		Summary: "Parts of a whole as a disc: the donut with no hole and no centre total.",
		Layers:  []Layer{{Mark: MarkArc}},
		Apply: func(c *Chart) {
			c.ZoomX = false
		},
		Inspector: arcInspector,
	},
	{
		Name:    "Funnel",
		Summary: "Horizontal bar per stage (share of entry, one linear scale) plus the lost wedge between steps — the flow diagram with Branches set to Main path. Bind X to the stage column and Y to the count; percentages read of the previous stage, dwell bars median time in stage.",
		Layers:  []Layer{{Mark: MarkFunnel, Branches: BranchMain, Shape: ShapeFunnel, ShowDwell: true, DwellStat: DwellMedianP90}},
		Apply: func(c *Chart) {
			c.ShowXAxis = false
			c.ShowYAxis = false
			c.ShowGrid = false
			c.ShowLegend = false
			c.ZoomX = false
		},
		Inspector: append([]string{"Branches", "ShowDwell", "DwellStat", "NodeWidthMult", "InsideLabelOver"}, withoutBase("ShowXAxis", "ShowYAxis", "ShowGrid", "ShowLegend")...),
	},
	{
		Name:    "Flow",
		Summary: "Pillars-and-bands flow with every exit kept: answers where they went. Same mark and fields as Funnel — only Branches differs.",
		Layers:  []Layer{{Mark: MarkSankey, Branches: BranchAll, Shape: ShapeFlow, ShowDwell: true, DwellStat: DwellMedianP90, NodeWidthFrac: 0.3, SquareNodes: true, ShowColumnLines: true}},
		Apply: func(c *Chart) {
			c.ShowXAxis = false
			c.ShowYAxis = false
			c.ShowGrid = false
			c.ShowCrosshair = false
			c.ShowTooltip = false
			c.ShowLegend = false
			c.ZoomX = false
		},
		Inspector: append([]string{"Branches", "ShowDwell", "DwellStat", "NodeWidthMult", "NodeWidthFrac", "NodeGapMult", "BandMinMult", "InsideLabelOver", "SquareNodes", "ShowColumnLines"}, withoutBase("ShowXAxis", "ShowYAxis", "ShowGrid", "ShowCrosshair", "ShowTooltip", "ShowLegend")...),
	},
	{
		Name:    "FlowGeneral",
		Summary: "Any directed graph of flows from one frame of source, target and value rows: columns by longest path, node height the larger of what enters and leaves, ribbons coloured by source from the categorical palette, values printed. Bind X to the source column, Target to the target and Y to the value.",
		Layers:  []Layer{{Mark: MarkSankey, FlowMode: FlowGeneral, ShowValues: true, NodeWidthMult: 2.5, NodeGapMult: 3}},
		Apply: func(c *Chart) {
			c.ShowXAxis = false
			c.ShowYAxis = false
			c.ShowGrid = false
			c.ShowCrosshair = false
			c.ShowLegend = false
			c.ZoomX = false
		},
		Inspector: append([]string{"FlowAlign", "LinkColor", "LinkFill", "ShowValues", "ValuePrefix", "ValueSuffix", "NodeWidthMult", "NodeGapMult", "SquareNodes"}, withoutBase("ShowXAxis", "ShowYAxis", "ShowGrid", "ShowCrosshair", "ShowLegend")...),
	},
	{
		Name:    "SalesFunnel",
		Summary: "Cohort-funnel preset: main path only, dwell on, indexed to entry.",
		Layers:  []Layer{{Mark: MarkFunnel, Branches: BranchMain, Shape: ShapeFunnel, ShowDwell: true, DwellStat: DwellMedian}},
		Apply: func(c *Chart) {
			c.ShowXAxis = false
			c.ShowYAxis = false
			c.ShowGrid = false
			c.ShowLegend = false
			c.ZoomX = false
		},
		Inspector: append([]string{"Branches", "ShowDwell", "DwellStat", "NodeWidthMult", "InsideLabelOver"}, withoutBase("ShowXAxis", "ShowYAxis", "ShowGrid", "ShowLegend")...),
	},
	{
		Name:    "StepLine",
		Summary: "A line that holds each value until the next reading — the honest shape for state-like metrics.",
		Layers:  []Layer{{Mark: MarkLine, Step: StepAfter}},
		Apply: func(c *Chart) {
			c.MaxDots = 0
		},
		Inspector: baseInspector,
	},
	{
		Name:    "Scatter",
		Summary: "One marker per record over two numeric columns.",
		Layers:  []Layer{{Mark: MarkDot}},
		Apply: func(c *Chart) {
			c.XScale = ScaleLinear
			c.ShowCrosshair = false
		},
		Inspector: baseInspector,
	},
	{
		Name:    "ScatterRegression",
		Summary: "Scatter with a least-squares trend line and its 95% confidence band; r² shown in the legend.",
		Layers: []Layer{
			{Mark: MarkDot},
			{Mark: MarkLine, Stat: StatLinReg, Uncertainty: UncertaintyCI, Level: 0.95},
		},
		Apply: func(c *Chart) {
			c.XScale = ScaleLinear
			c.ShowCrosshair = false
		},
		Inspector: baseInspector,
	},
	{
		Name:    "ErrorBand",
		Summary: "A line wrapped in its own error margin — pick the statistic with one setting.",
		Layers: []Layer{
			{Mark: MarkLine, Uncertainty: UncertaintySD},
		},
		Inspector: baseInspector,
	},
	{
		Name:    "Histogram",
		Summary: "Distribution of one column, binned automatically.",
		Layers: []Layer{
			{Mark: MarkBar, Stat: StatBins, BinRule: stats.BinAuto},
		},
		Apply: func(c *Chart) {
			c.XScale = ScaleLinear
			c.ShowLegend = false
			c.ShowCrosshair = false
			// Histogram bins abut. The gap between bars is what tells a reader
			// a bar chart's x is categorical; a histogram's x is continuous,
			// and separating its bins misreports the data as discrete.
			c.BarPad = 0
		},
		Inspector: append([]string{"BarPad"}, baseInspector...),
	},
	{
		Name:    "Trend",
		Summary: "A moving average over the raw series, so the shape shows through the noise.",
		Layers: []Layer{
			{Mark: MarkLine},
			{Mark: MarkLine, Stat: StatRolling, Reducer: stats.ReduceMean, Window: 7},
		},
		Inspector: baseInspector,
	},
	{
		Name:    "Sparkline",
		Summary: "Bare inline trend line — no axes, legend or interaction, for a table cell or a summary tile.",
		Layers:  []Layer{{Mark: MarkLine}},
		Apply: func(c *Chart) {
			c.ShowLegend = false
			c.ShowGrid = false
			c.ShowXAxis = false
			c.ShowYAxis = false
			c.ShowCrosshair = false
			c.ShowTooltip = false
			c.ZoomX = false
			c.MaxDots = 0
			c.PlotInsetMult = 0.5
			c.SetMinSize(sparklineMinWidth, sparklineMinHeight)
		},
		Inspector: []string{"LineWidthMult", "YScale", "PointsPerPixel", "MaxDots"},
	},
}

// baseInspector is the field set a chart type surfaces unless it narrows it.
// Fill leads because every chart sits on a panel that follows the theme
// unless overridden.
var baseInspector = []string{
	"Fill",
	"Title", "XTitle", "YTitle",
	"XScale", "YScale",
	"ShowLegend", "ShowGrid", "ShowCrosshair", "ShowTooltip",
	"ShowXAxis", "ShowYAxis", "ZoomX", "AutoBucket",
	"LineWidthMult", "PointRadiusMult", "PlotInsetMult",
	"TickLenMult", "TickGapMult", "LegendGapMult", "TooltipPadMult",
	"PointsPerPixel", "MaxDots",
}

// arcInspector is the field list of the donut and pie: the legend, tooltip and
// fill still apply; axes, grid, scales, crosshair and zoom do not.
var arcInspector = []string{"Fill", "Title", "ShowLegend", "ShowTooltip", "PlotInsetMult", "LegendGapMult", "TooltipPadMult"}

// withoutBase returns baseInspector minus the named fields, as a fresh slice.
// Chart types whose Apply forces fields off (Funnel hides the axes, Sankey
// strips every readout) narrow the host surface the same way Sparkline
// does, so the property panel cannot contradict the recipe on first edit.
func withoutBase(except ...string) []string {
	skip := make(map[string]bool, len(except))
	for _, n := range except {
		skip[n] = true
	}
	out := make([]string, 0, len(baseInspector))
	for _, n := range baseInspector {
		if !skip[n] {
			out = append(out, n)
		}
	}
	return out
}

const (
	// A sparkline lives inside a table row, so its floor is far below a full
	// chart's — but it still owns one, so a shrinking column cannot crush it
	// to nothing.
	sparklineMinWidth  = 40
	sparklineMinHeight = 16
)

// chartVariantAlias is a chart type kept only so a document saved under a
// retired name still resolves. Its recipe is Target's, not a second
// hand-maintained copy: LookupChartVariant builds the alias's ChartVariant
// from Target's Layers/Apply, patched by whichever of LayerPatch/ExtraApply
// is set — the "alias with overrides" case. A plain alias (Sankey) sets
// neither and resolves byte-identical to Target.
type chartVariantAlias struct {
	Name    string
	Target  string
	Summary string
	// Inspector overrides Target's property panel list; nil inherits it.
	Inspector []string
	// LayerPatch, given a copy of Target's first layer, returns the
	// alias's — FunnelClassic turns Funnel's dwell readout back off.
	LayerPatch func(Layer) Layer
	// ExtraApply, when set, runs after Target's own Apply.
	ExtraApply func(*Chart)
	// CatalogOverrides are the catalog-registration half of LayerPatch:
	// extra FieldOverrides layered onto the alias's catalog.Variant, through
	// the registered FieldSpecs a LayerPatch's fields back onto (ShowDwell,
	// DwellStat), since catalog.Variant carries no Layer of its own.
	CatalogOverrides []catalog.FieldOverride
}

// chartVariantAliases is the "kept for old documents" vocabulary. New pages
// pick Flow or Funnel; these three exist so a chart whose VariantName was
// saved before the dedup keeps resolving to the same shape.
var chartVariantAliases = []chartVariantAlias{
	{
		Name:    "Sankey",
		Target:  "Flow",
		Summary: "Alias of Flow, kept so a document saved under the old name still resolves.",
	},
	{
		Name:    "WorkflowFlow",
		Target:  "Flow",
		Summary: "Alias of Flow with a minimum-size floor for the ticket-flow preset, kept so a document saved under the old name still resolves.",
		ExtraApply: func(c *Chart) {
			c.flowMinSize(4)
		},
	},
	{
		Name:      "FunnelClassic",
		Target:    "Funnel",
		Summary:   "Alias of Funnel with the dwell readout pinned off, kept so a document saved under the old name still resolves.",
		Inspector: withoutBase("ShowXAxis", "ShowYAxis", "ShowGrid", "ShowLegend"),
		LayerPatch: func(l Layer) Layer {
			l.ShowDwell = false
			l.DwellStat = DwellMedian
			return l
		},
		CatalogOverrides: []catalog.FieldOverride{
			{Field: "ShowDwell", Value: false},
			{Field: "DwellStat", Value: DwellMedian},
		},
	},
}

// lookupDeclaredChartVariant is LookupChartVariant restricted to
// chartVariants, with no alias fallback — an alias's Target must name one of
// these.
func lookupDeclaredChartVariant(name string) (ChartVariant, bool) {
	for _, v := range chartVariants {
		if v.Name == name {
			return v, true
		}
	}
	return ChartVariant{}, false
}

// resolveChartVariantAlias builds name's ChartVariant from its
// chartVariantAliases entry, or reports false if name is not one.
func resolveChartVariantAlias(name string) (ChartVariant, bool) {
	for _, a := range chartVariantAliases {
		if a.Name != name {
			continue
		}
		target, ok := lookupDeclaredChartVariant(a.Target)
		if !ok {
			return ChartVariant{}, false
		}
		out := target
		out.Name = a.Name
		out.Summary = a.Summary
		if a.Inspector != nil {
			out.Inspector = a.Inspector
		}
		if a.LayerPatch != nil && len(target.Layers) > 0 {
			layers := append([]Layer(nil), target.Layers...)
			layers[0] = a.LayerPatch(layers[0])
			out.Layers = layers
		}
		if a.ExtraApply != nil {
			targetApply := target.Apply
			out.Apply = func(c *Chart) {
				if targetApply != nil {
					targetApply(c)
				}
				a.ExtraApply(c)
			}
		}
		return out, true
	}
	return ChartVariant{}, false
}

// LookupChartVariant returns the named recipe, resolving a retired name to
// its alias target's recipe (patched, where the alias narrows it).
func LookupChartVariant(name string) (ChartVariant, bool) {
	if v, ok := lookupDeclaredChartVariant(name); ok {
		return v, true
	}
	return resolveChartVariantAlias(name)
}

// Variant returns the layer recipe in force — the ChartVariant whose Name
// matches VariantName. The second result is false when VariantName names no
// shipped recipe: a fresh NewChart (whose layers are TimeSeries-shaped but
// unnamed) or a hand-built composition. Pair with ApplyChartVariant, the
// setter half; the catalog's Variant field reads VariantName and writes
// through ApplyChartVariant.
func (c *Chart) Variant() (ChartVariant, bool) {
	return LookupChartVariant(c.VariantName)
}

// ChartVariants lists the shipped chart type names in declaration order,
// the retired aliases (chartVariantAliases) trailing the recipes they
// resolve to.
func ChartVariants() []string {
	out := make([]string, 0, len(chartVariants)+len(chartVariantAliases))
	for _, v := range chartVariants {
		out = append(out, v.Name)
	}
	for _, a := range chartVariantAliases {
		out = append(out, a.Name)
	}
	return out
}

// ApplyChartVariant reconfigures a chart as the named type, preserving the
// channel bindings already set on its first layer. Preserving them is what
// makes the type picker usable: switching from Line to Area to Bar must not
// discard the columns someone just mapped.
func ApplyChartVariant(c *Chart, name string) bool {
	v, ok := LookupChartVariant(name)
	if !ok || c == nil {
		return false
	}
	var carried Layer
	if len(c.Layers) > 0 {
		carried = c.Layers[0]
	}
	layers := make([]Layer, len(v.Layers))
	for i, l := range v.Layers {
		l.X, l.Y = carried.X, carried.Y
		l.Color = carried.Color
		l.Lo, l.Hi = carried.Lo, carried.Hi
		l.Spread, l.Count = carried.Spread, carried.Count
		l.Target = carried.Target
		layers[i] = l
	}
	c.Layers = layers
	if v.Apply != nil {
		v.Apply(c)
	}
	c.VariantName = name
	c.rebuild()
	c.Repaint()
	return true
}

// registerVariants publishes the chart types to the catalog. Each declared
// recipe is a FieldOverride on the widget's Variant field, so the host's
// variant picker and a saved document both address them by name. Each
// retired alias is registered through catalog.RegisterVariantAlias instead,
// so it resolves without a second hand-maintained catalog.Variant.
func registerVariants() {
	for _, v := range chartVariants {
		catalog.RegisterBuiltinVariant(catalog.Variant{
			Base:    "Chart",
			Name:    v.Name,
			Summary: v.Summary,
			FieldOverrides: []catalog.FieldOverride{
				{Field: "Variant", Value: v.Name},
			},
			InspectorFields: v.Inspector,
		})
	}
	for _, a := range chartVariantAliases {
		a := a
		resolved, _ := resolveChartVariantAlias(a.Name)
		catalog.RegisterVariantAlias("Chart", a.Name, a.Target, func(v *catalog.Variant) {
			v.Summary = a.Summary
			v.InspectorFields = resolved.Inspector
			v.FieldOverrides = append(v.FieldOverrides, a.CatalogOverrides...)
		})
	}
}

// variantField is the registered field a variant override writes through.
func variantField() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Variant", Label: "Chart type", Type: catalog.FieldEnum,
		Default: "TimeSeries",
		Doc:     "The chart type — a layer recipe. Channel bindings are preserved when it changes.",
		Options: variantOptions(),
		Get: func(w core.Widget) any {
			if c, ok := w.(*Chart); ok {
				return c.VariantName
			}
			return ""
		},
		Set: func(w core.Widget, v any) {
			c, ok := w.(*Chart)
			if !ok {
				return
			}
			name, _ := v.(string)
			ApplyChartVariant(c, name)
		},
	}
}

func variantOptions() []catalog.FieldOption {
	out := make([]catalog.FieldOption, 0, len(chartVariants))
	for _, v := range chartVariants {
		out = append(out, catalog.FieldOption{Value: v.Name, Label: v.Name})
	}
	return out
}
