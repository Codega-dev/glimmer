package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// panel embeds *Container the way editors.MetaPanel does.
type panel struct{ *inputs.Container }

// The designer writes a widget's own root variant as catalog.ApplyVariant. On
// a widget embedding *Container that call failed and its error was dropped,
// so the panel silently kept the default Filled look.
func TestContainerVariantReachesAnEmbeddingWidget(t *testing.T) {
	p := &panel{Container: inputs.NewContainer("p")}
	p.SetSelf(p)
	if err := catalog.ApplyVariant(p, "Container", "Plain"); err != nil {
		t.Fatal(err)
	}
	if got := p.Variant(); got != theme.ContainerPlain {
		t.Errorf("Variant = %v, want %v", got, theme.ContainerPlain)
	}
}
