package charts

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// flowGeneralChart is the Chart behind a catalog accessor, or nil.
func flowGeneralChart(w core.Widget) *Chart {
	c, _ := w.(*Chart)
	return c
}

// flowGeneralLayer applies set to the chart's flow layer, if it has one,
// and repaints; rebuild re-resolves first, for the settings that change
// what the nodes are rather than how they draw.
func flowGeneralLayer(w core.Widget, rebuild bool, set func(*Layer)) {
	c := flowGeneralChart(w)
	if c == nil {
		return
	}
	if l := c.flowLayer(); l != nil {
		set(l)
		if rebuild {
			c.rebuild()
		}
		c.Repaint()
	}
}

// flowValueTextFields are the data-surface strings of a general flow: the
// text that wraps a printed value.
func flowValueTextFields() []catalog.FieldSpec {
	return []catalog.FieldSpec{
		{
			Name: "ValuePrefix", Label: "Value prefix", Type: catalog.FieldString, Default: "",
			Doc: "Text printed before a node's flow in a general flow (\"$\").",
			Get: func(w core.Widget) any { return flowLayerOf(w).ValuePrefix },
			Set: func(w core.Widget, v any) {
				flowGeneralLayer(w, false, func(l *Layer) { l.ValuePrefix, _ = v.(string) })
			},
		},
		{
			Name: "ValueSuffix", Label: "Value suffix", Type: catalog.FieldString, Default: "",
			Doc: "Text printed after a node's flow in a general flow (\" TWh\").",
			Get: func(w core.Widget) any { return flowLayerOf(w).ValueSuffix },
			Set: func(w core.Widget, v any) {
				flowGeneralLayer(w, false, func(l *Layer) { l.ValueSuffix, _ = v.(string) })
			},
		},
	}
}

// flowAlignField is the column-assignment behaviour of a general flow.
func flowAlignField() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "FlowAlign", Label: "Column alignment", Type: catalog.FieldEnum,
		Default: FlowAlignJustify,
		Doc:     "Which column a node sits in: Justify (nodes nothing leaves reach the last column), Left (longest path from a source), Right (longest path to the end) or Center.",
		Options: []catalog.FieldOption{
			{Value: FlowAlignJustify, Label: "Justify"},
			{Value: FlowAlignLeft, Label: "Left"},
			{Value: FlowAlignRight, Label: "Right"},
			{Value: FlowAlignCenter, Label: "Center"},
		},
		Get: func(w core.Widget) any { return flowLayerOf(w).FlowAlign },
		Set: func(w core.Widget, v any) {
			flowGeneralLayer(w, true, func(l *Layer) { l.FlowAlign, _ = v.(FlowAlign) })
		},
	}
}

// flowLinkStyleFields are the look of a general flow's ribbons and
// captions.
func flowLinkStyleFields() []catalog.FieldSpec {
	return []catalog.FieldSpec{
		{
			Name: "LinkColor", Label: "Link colour", Type: catalog.FieldEnum,
			Default: LinkColorSource,
			Doc:     "How a general flow colours its ribbons: by source node, by target node, as a gradient between the two, or in the one colour Link fill gives.",
			Options: []catalog.FieldOption{
				{Value: LinkColorSource, Label: "Source"},
				{Value: LinkColorTarget, Label: "Target"},
				{Value: LinkColorGradient, Label: "Gradient"},
				{Value: LinkColorFixed, Label: "Fixed"},
			},
			Get: func(w core.Widget) any { return flowLayerOf(w).LinkColor },
			Set: func(w core.Widget, v any) {
				flowGeneralLayer(w, false, func(l *Layer) { l.LinkColor, _ = v.(LinkColorMode) })
			},
		},
		{
			Name: "LinkFill", Label: "Link fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
			Doc: "Ribbon colour when Link colour is Fixed. Unset follows the theme's outline.",
			Get: func(w core.Widget) any { return flowLayerOf(w).LinkFill },
			Set: func(w core.Widget, v any) {
				flowGeneralLayer(w, false, func(l *Layer) { l.LinkFill, _ = v.(theme.ColorValue) })
			},
		},
		boolField("ShowValues", "Show values", func(c *Chart) any {
			if l := c.flowLayer(); l != nil {
				return l.ShowValues
			}
			return false
		},
			func(c *Chart, v any) {
				if l := c.flowLayer(); l != nil {
					l.ShowValues, _ = v.(bool)
					c.Repaint()
				}
			}, false, "Print each node's flow under its name in a general flow."),
	}
}

// The setters below are how a saved document restores the general-flow
// fields: each applies to the chart's flow layer and does nothing when the
// chart has none.

// FlowAlign returns how a general flow assigns columns: the flow layer's value, or the zero value without one.
func (c *Chart) FlowAlign() FlowAlign { return flowLayerOf(c).FlowAlign }

// SetFlowAlign picks how a general flow assigns columns and re-resolves.
func (c *Chart) SetFlowAlign(a FlowAlign) {
	flowGeneralLayer(c, true, func(l *Layer) { l.FlowAlign = a })
}

// LinkColor returns how a general flow colours its ribbons.
func (c *Chart) LinkColor() LinkColorMode { return flowLayerOf(c).LinkColor }

// SetLinkColor picks how a general flow colours its ribbons.
func (c *Chart) SetLinkColor(m LinkColorMode) {
	flowGeneralLayer(c, false, func(l *Layer) { l.LinkColor = m })
}

// LinkFill returns the ribbon colour used by LinkColorFixed.
func (c *Chart) LinkFill() theme.ColorValue { return flowLayerOf(c).LinkFill }

// SetLinkFill sets the ribbon colour used by LinkColorFixed.
func (c *Chart) SetLinkFill(v theme.ColorValue) {
	flowGeneralLayer(c, false, func(l *Layer) { l.LinkFill = v })
}

// ShowValues returns whether each node's flow is printed.
func (c *Chart) ShowValues() bool { return flowLayerOf(c).ShowValues }

// SetShowValues turns each node's printed flow on or off.
func (c *Chart) SetShowValues(on bool) {
	flowGeneralLayer(c, false, func(l *Layer) { l.ShowValues = on })
}

// ValuePrefix returns the text printed before a node's flow.
func (c *Chart) ValuePrefix() string { return flowLayerOf(c).ValuePrefix }

// SetValuePrefix sets the text printed before a node's flow.
func (c *Chart) SetValuePrefix(s string) {
	flowGeneralLayer(c, false, func(l *Layer) { l.ValuePrefix = s })
}

// ValueSuffix returns the text printed after a node's flow.
func (c *Chart) ValueSuffix() string { return flowLayerOf(c).ValueSuffix }

// SetValueSuffix sets the text printed after a node's flow.
func (c *Chart) SetValueSuffix(s string) {
	flowGeneralLayer(c, false, func(l *Layer) { l.ValueSuffix = s })
}
