package print_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/testutil"
)

// printBox is a test-only widget whose Go type name doubles as its catalog
// name, so ApplyPrintVariants resolves it through baseNameOf.
type printBox struct {
	*core.BaseWidget
}

func newPrintBox(id string, children ...core.Widget) *printBox {
	b := &printBox{BaseWidget: core.NewBaseWidget(id)}
	for _, c := range children {
		b.AddChild(c)
	}
	return b
}

func ensurePrintBoxCatalog(t *testing.T) {
	t.Helper()
	if _, ok := catalog.Get("printBox"); ok {
		return
	}
	catalog.Register(catalog.Widget{
		Name: "printBox",
		New:  func(id string) core.Widget { return newPrintBox(id) },
		Features: []catalog.FieldSpec{{
			Name: "Inert", Type: catalog.FieldBool, Default: false,
			Get: func(w core.Widget) any { return w.Base().Inert },
			Set: func(w core.Widget, v any) { w.Base().Inert = v.(bool) },
		}},
	})
}

func TestForPrint(t *testing.T) {
	if got := print.ForPrint(nil); got != nil {
		t.Errorf("ForPrint(nil) = %v, want nil", got)
	}
	plain := testutil.NewFakeContainer("plain")
	if got := print.ForPrint(plain); got != plain {
		t.Error("ForPrint(non-builder) did not return the root itself")
	}
	b := &builderBox{BaseWidget: core.NewBaseWidget("b")}
	if got := print.ForPrint(b); got != b.printed {
		t.Error("ForPrint(builder) did not return BuildPrint")
	}
	nb := &nilBuilderBox{BaseWidget: core.NewBaseWidget("nb")}
	if got := print.ForPrint(nb); got != nb {
		t.Error("ForPrint(nil-returning builder) should fall back to root")
	}
}

type builderBox struct {
	*core.BaseWidget
	printed core.Widget
}

func (b *builderBox) BuildPrint() core.Widget {
	if b.printed == nil {
		b.printed = testutil.NewFakeContainer("printed")
	}
	return b.printed
}

type nilBuilderBox struct {
	*core.BaseWidget
}

func (b *nilBuilderBox) BuildPrint() core.Widget { return nil }

func TestApplyPrintVariantsNoop(t *testing.T) {
	// No registered Print variant anywhere: must not panic, must not mutate.
	root := testutil.NewFakeContainer("root",
		testutil.NewFakeLeaf("a", 10, 10),
		testutil.NewFakeContainer("mid", testutil.NewFakeLeaf("b", 10, 10)),
	)
	print.ApplyPrintVariants(nil)
	print.ApplyPrintVariants(root)
	if root.Base().Inert {
		t.Error("noop walk mutated a widget")
	}
}

func TestApplyPrintVariantsAppliesPrint(t *testing.T) {
	ensurePrintBoxCatalog(t)
	catalog.RegisterVariant(catalog.Variant{
		Base:           "printBox",
		Name:           "Print",
		FieldOverrides: []catalog.FieldOverride{{Field: "Inert", Value: true}},
	})
	t.Cleanup(func() { catalog.UnregisterVariant("printBox", "Print") })

	child := newPrintBox("child")
	root := newPrintBox("root", child)
	print.ApplyPrintVariants(root)
	if !root.Base().Inert || !child.Base().Inert {
		t.Errorf("Inert = root %v child %v, want true/true (recursive apply)",
			root.Base().Inert, child.Base().Inert)
	}
}

func TestBlocksOf(t *testing.T) {
	if got := print.BlocksOf(nil); got != nil {
		t.Errorf("BlocksOf(nil) = %v, want nil", got)
	}
	leaf := testutil.NewFakeLeaf("solo", 10, 10)
	if got := print.BlocksOf(leaf); len(got) != 1 || got[0] != leaf {
		t.Error("BlocksOf(leaf) should return the leaf itself")
	}
	a := testutil.NewFakeLeaf("a", 10, 10)
	root := testutil.NewFakeContainer("root", a, nil)
	if got := print.BlocksOf(root); len(got) != 1 || got[0] != core.Widget(a) {
		t.Error("BlocksOf should return non-nil children")
	}
}
