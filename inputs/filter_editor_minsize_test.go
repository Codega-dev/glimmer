package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestFilterEditorKeepsMinSize(t *testing.T) {
	e := NewFilterEditor("e", nil, nil, ColumnFilter{})
	min := e.Base().Hints.Min
	if min.W <= 0 || min.H <= 0 {
		t.Fatalf("FilterEditor declares no minimum: Hints.Min = %+v", min)
	}
	got := e.Measure(render.Constraints{MaxW: 4, MaxH: 4})
	if got.W < min.W || got.H < min.H {
		t.Fatalf("tight measure %v crushed declared min %+v", got, min)
	}
}
