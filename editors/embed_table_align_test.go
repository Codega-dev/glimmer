package editors

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
)

// TestTableEmbedAlignWireKeepsOldNumbers pins the "colAligns" wire numbers:
// they predate inputs.ColumnAlignAuto, so Left/Center/Right keep 0/1/2 and
// Auto takes 3, and a document stored before Auto existed decodes unchanged.
func TestTableEmbedAlignWireKeepsOldNumbers(t *testing.T) {
	aligns := []inputs.ColumnAlign{
		inputs.ColumnAlignLeft, inputs.ColumnAlignCenter,
		inputs.ColumnAlignRight, inputs.ColumnAlignAuto,
	}
	g := gridSnapshot{
		headers: []gridCell{{plain: "A"}, {plain: "B"}, {plain: "C"}, {plain: "D"}},
		rows:    [][]gridCell{{{plain: "1"}, {plain: "2"}, {plain: "3"}, {plain: "4"}}},
		aligns:  aligns,
	}
	m := encodeGrid(g)
	if got, want := m["colAligns"], []any{0, 1, 2, 3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("encoded colAligns = %v, want %v", got, want)
	}
	if got := decodeGrid(m).aligns; !reflect.DeepEqual(got, aligns) {
		t.Errorf("decode(encode) aligns = %v, want %v", got, aligns)
	}

	old := map[string]any{
		"headers":   []any{"A", "B", "C"},
		"rows":      []any{[]any{"1", "2", "3"}},
		"colAligns": []any{0, 1, 2},
	}
	wantOld := []inputs.ColumnAlign{inputs.ColumnAlignLeft, inputs.ColumnAlignCenter, inputs.ColumnAlignRight}
	if got := decodeGrid(old).aligns; !reflect.DeepEqual(got, wantOld) {
		t.Errorf("old [0,1,2] decodes to %v, want %v", got, wantOld)
	}

	set := &OpSetAttr{NodeID: "t", Key: "grid", Value: m, AuthorID: "a", Stamp: 7}
	back, ok := codecRoundTrip(t, set).(*OpSetAttr)
	if !ok {
		t.Fatalf("round-trip op is not *OpSetAttr")
	}
	bm, ok := back.Value.(map[string]any)
	if !ok {
		t.Fatalf("round-trip value is %T, want map", back.Value)
	}
	if got := decodeGrid(bm).aligns; !reflect.DeepEqual(got, aligns) {
		t.Errorf("after MarshalOp/UnmarshalOp aligns = %v, want %v", got, aligns)
	}
}
