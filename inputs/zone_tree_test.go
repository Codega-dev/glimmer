package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/predicate"
)

func TestZoneTreeTimeFilterKeepsRows(t *testing.T) {
	installCardTheme(t)
	saved := time.Local
	time.Local = time.FixedZone("shift", -4*3600)
	t.Cleanup(func() { time.Local = saved })

	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "When"}})
	rows := []Row{
		{Key: "a", Label: "2026-03-01 09:00:00", Texts: []string{"2026-03-01 09:00:00"}},
		{Key: "b", Label: "2026-03-01 10:00:00", Texts: []string{"2026-03-01 10:00:00"}},
		{Key: "c", Label: "2026-03-01 15:00:00", Texts: []string{"2026-03-01 15:00:00"}},
	}
	tt.SetSource(&SliceSource[Row]{Items: rows, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }})
	tt.SetColumnRule(0, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpAfter, Ref: "When", Val: "2026-03-01 09:30:00"},
		{Op: predicate.OpBefore, Ref: "When", Val: "2026-03-01T14:30:00Z"},
	}})
	t.Logf("visible: %d", len(tt.VisibleNodes()))
	for _, n := range tt.VisibleNodes() {
		t.Logf("node %v", n)
	}
	if len(tt.VisibleNodes()) != 1 {
		t.Fatalf("want 1 visible row, got %d", len(tt.VisibleNodes()))
	}
}
