package catalog

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// BenchmarkVirtualChildSpecs is one child-kind lookup against a registry of
// 100 widgets that each declare a child kind — the lookup ApplyVariant makes
// per rule per child.
func BenchmarkVirtualChildSpecs(b *testing.B) {
	reset()
	b.Cleanup(reset)
	for i := 0; i < 100; i++ {
		Register(Widget{Name: fmt.Sprintf("Bench%03d", i), Category: "inputs", New: newFakeWidget,
			ChildKinds: []ChildKind{{Name: fmt.Sprintf("Bench%03dCell", i), Specs: []FieldSpec{
				{Name: "Border", Type: FieldInt, Default: 0, Get: func(w core.Widget) any { return 0 }, Set: func(w core.Widget, v any) {}},
			}}},
		})
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, ok := VirtualChildSpecs("Bench099Cell"); !ok {
			b.Fatal("kind not found")
		}
	}
}
