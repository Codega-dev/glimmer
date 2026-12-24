package charts

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// A general flow's settings live on its flow layer. Garnish's designer saves
// a setting only when the Chart has both halves of the pair, so each setter
// must read back through its getter.
func TestFlowSettingsReadBack(t *testing.T) {
	c := NewChart("c")
	if got := c.ValuePrefix(); got != "" {
		t.Errorf("ValuePrefix without a flow layer = %q, want empty", got)
	}
	c.SetLayers([]Layer{{Mark: MarkSankey}})
	fill := theme.ColorValue{Token: "Primary"}
	c.SetFlowAlign(FlowAlignRight)
	c.SetLinkColor(LinkColorFixed)
	c.SetLinkFill(fill)
	c.SetShowValues(true)
	c.SetValuePrefix("$")
	c.SetValueSuffix(" TWh")
	if got := c.FlowAlign(); got != FlowAlignRight {
		t.Errorf("FlowAlign = %v, want %v", got, FlowAlignRight)
	}
	if got := c.LinkColor(); got != LinkColorFixed {
		t.Errorf("LinkColor = %v, want %v", got, LinkColorFixed)
	}
	if got := c.LinkFill(); got != fill {
		t.Errorf("LinkFill = %v, want %v", got, fill)
	}
	if !c.ShowValues() {
		t.Error("ShowValues = false after SetShowValues(true)")
	}
	if got := c.ValuePrefix(); got != "$" {
		t.Errorf("ValuePrefix = %q, want $", got)
	}
	if got := c.ValueSuffix(); got != " TWh" {
		t.Errorf("ValueSuffix = %q, want TWh", got)
	}
}
