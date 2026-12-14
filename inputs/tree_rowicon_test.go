package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestTreeRowIconLeadsRow(t *testing.T) {
	tt := NewTable("tickets")
	tt.SetColumns([]TreeColumn{
		{Title: "Order"},
		{Title: "Status", Field: "status", RowIcon: true,
			ValueIcons: []ValueIcon{
				{Value: "paid", Icon: "check_circle", Tone: ToneSuccess},
				{Value: "overdue", Icon: "error", Tone: ToneError},
			},
		},
	})
	rows := []Row{
		{Key: "a", Label: "A-001", Record: map[string]any{"status": "paid"}},
		{Key: "b", Label: "B-002", Record: map[string]any{"status": "overdue"}},
	}
	tt.SetSource(&SliceSource[Row]{Items: rows, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }})
	tt.Layout(render.Rect{W: 400, H: 300})
	visible := tt.VisibleNodes()
	if len(visible) != 2 {
		t.Fatalf("visible nodes = %d, want 2", len(visible))
	}
	// Row A-001 (status paid) should have check_circle icon
	nA := visible[0]
	cellA := tt.cellFor(nA, 0)
	lblA, okA := cellA.(*Label)
	if !okA {
		t.Fatalf("column-0 cell is %T, want *Label", cellA)
	}
	if lblA.IconName != "check_circle" {
		t.Fatalf("node A-001 column-0 IconName = %q, want check_circle", lblA.IconName)
	}
	if !lblA.IconTint {
		t.Fatalf("node A-001 column-0 IconTint should be true (glyph tinted with text colour)")
	}
	if lblA.IconSize != theme.Active().Tokens.Space(theme.IconUnitSm) {
		t.Fatalf("node A-001 column-0 IconSize = %d, want Space(IconUnitSm)=%d", lblA.IconSize, theme.Active().Tokens.Space(theme.IconUnitSm))
	}
	// Row B-002 (status overdue) should have error icon
	nB := visible[1]
	cellB := tt.cellFor(nB, 0)
	lblB, okB := cellB.(*Label)
	if !okB {
		t.Fatalf("column-0 cell is %T, want *Label", cellB)
	}
	if lblB.IconName != "error" {
		t.Fatalf("node B-002 column-0 IconName = %q, want error", lblB.IconName)
	}
	if !lblB.IconTint {
		t.Fatalf("node B-002 column-0 IconTint should be true (glyph tinted with text colour)")
	}
	if lblB.IconSize != theme.Active().Tokens.Space(theme.IconUnitSm) {
		t.Fatalf("node B-002 column-0 IconSize = %d, want Space(IconUnitSm)=%d", lblB.IconSize, theme.Active().Tokens.Space(theme.IconUnitSm))
	}
	// The Status cells should be plain text labels with no icon
	for _, n := range visible {
		statusCell := tt.cellFor(n, 1)
		statusLbl, statusOk := statusCell.(*Label)
		if !statusOk {
			t.Fatalf("status cell is %T, want *Label", statusCell)
		}
		if statusLbl.IconName != "" {
			t.Fatalf("status cell IconName = %q, want empty (no icon)", statusLbl.IconName)
		}
		if statusLbl.Text != n.Record["status"].(string) {
			t.Fatalf("status cell text = %q, want %q", statusLbl.Text, n.Record["status"])
		}
	}
}

func TestTreeRowIconUnmatchedKeepsNodeIcon(t *testing.T) {
	tt := NewTable("tickets")
	tt.SetColumns([]TreeColumn{
		{Title: "Order"},
		{Title: "Status", Field: "status", RowIcon: true,
			ValueIcons: []ValueIcon{
				{Value: "paid", Icon: "check_circle", Tone: ToneSuccess},
			},
		},
	})
	rows := []Row{
		{Key: "a", Label: "A-001", Icon: "schedule", Record: map[string]any{"status": "pending"}},
	}
	tt.SetSource(&SliceSource[Row]{Items: rows, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }})
	tt.Layout(render.Rect{W: 400, H: 300})
	visible := tt.VisibleNodes()
	if len(visible) != 1 {
		t.Fatalf("visible nodes = %d, want 1", len(visible))
	}
	n := visible[0]
	// column-0 should show node.Icon = "schedule" with today's tint
	cell := tt.cellFor(n, 0)
	lbl, ok := cell.(*Label)
	if !ok {
		t.Fatalf("column-0 cell is %T, want *Label", cell)
	}
	if lbl.IconName != "schedule" {
		t.Fatalf("column-0 IconName = %q, want schedule", lbl.IconName)
	}
	if !lbl.IconTint {
		t.Fatalf("column-0 IconTint should be true (glyph follows text colour)")
	}
	if lbl.IconSize != theme.Active().Tokens.Space(theme.IconUnitSm) {
		t.Fatalf("column-0 IconSize = %d, want Space(IconUnitSm)=%d", lbl.IconSize, theme.Active().Tokens.Space(theme.IconUnitSm))
	}
	// Status cell should be plain text
	statusCell := tt.cellFor(n, 1)
	statusLbl, statusOk := statusCell.(*Label)
	if !statusOk {
		t.Fatalf("status cell is %T, want *Label", statusCell)
	}
	if statusLbl.IconName != "" {
		t.Fatalf("status cell IconName = %q, want empty (no icon)", statusLbl.IconName)
	}
}

func TestTreeRowIconIgnoresColor(t *testing.T) {
	tt := NewTable("tickets")
	tt.SetColumns([]TreeColumn{
		{Title: "Order"},
		{Title: "Status", Field: "status", RowIcon: true,
			ValueIcons: []ValueIcon{
				{Value: "paid", Icon: "check_circle", Tone: ToneNeutral, Color: theme.TokenColor(theme.ColorErrorContainer)},
			},
		},
	})
	rows := []Row{
		{Key: "a", Label: "A-001", Record: map[string]any{"status": "paid"}},
	}
	tt.SetSource(&SliceSource[Row]{Items: rows, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }})
	tt.Layout(render.Rect{W: 400, H: 300})
	visible := tt.VisibleNodes()
	if len(visible) != 1 {
		t.Fatalf("visible nodes = %d, want 1", len(visible))
	}
	n := visible[0]
	cell := tt.cellFor(n, 0)
	lbl, ok := cell.(*Label)
	if !ok {
		t.Fatalf("column-0 cell is %T, want *Label", cell)
	}
	// ToneNeutral should draw today's tint, not the colour set in the entry
	if !lbl.TextColor.IsZero() {
		t.Fatalf("column-0 TextColor should be zero (today's tint) when Tone is Neutral, got %v", lbl.TextColor)
	}
	// The Status cell should also not show the colour
	statusCell := tt.cellFor(n, 1)
	statusLbl, statusOk := statusCell.(*Label)
	if !statusOk {
		t.Fatalf("status cell is %T, want *Label", statusCell)
	}
	if !statusLbl.TextColor.IsZero() {
		t.Fatalf("status cell TextColor should be zero (today's tint) when Tone is Neutral, got %v", statusLbl.TextColor)
	}
}

func TestTreeRowIconOnColumnZero(t *testing.T) {
	tt := NewTable("tickets")
	tt.SetColumns([]TreeColumn{
		{Title: "Status", Field: "status", RowIcon: true,
			ValueIcons: []ValueIcon{
				{Value: "paid", Icon: "check_circle", Tone: ToneSuccess},
			},
		},
		{Title: "Order"},
	})
	rows := []Row{
		{Key: "a", Label: "A-001", Record: map[string]any{"status": "paid"}},
	}
	tt.SetSource(&SliceSource[Row]{Items: rows, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }})
	tt.Layout(render.Rect{W: 400, H: 300})
	visible := tt.VisibleNodes()
	if len(visible) != 1 {
		t.Fatalf("visible nodes = %d, want 1", len(visible))
	}
	n := visible[0]
	// column-0 cell should have the leading icon AND the row's own text
	cell := tt.cellFor(n, 0)
	lbl, ok := cell.(*Label)
	if !ok {
		t.Fatalf("column-0 cell is %T, want *Label", cell)
	}
	// The icon should be check_circle (from the first RowIcon column's ValueIcons)
	if lbl.IconName != "check_circle" {
		t.Fatalf("column-0 IconName = %q, want check_circle", lbl.IconName)
	}
	if !lbl.IconTint {
		t.Fatalf("column-0 IconTint should be true (glyph tinted with text colour)")
	}
	if lbl.IconSize != theme.Active().Tokens.Space(theme.IconUnitSm) {
		t.Fatalf("column-0 IconSize = %d, want Space(IconUnitSm)=%d", lbl.IconSize, theme.Active().Tokens.Space(theme.IconUnitSm))
	}
	// The text should be the column's value from the record (since Field is set)
	if lbl.Text != "paid" {
		t.Fatalf("column-0 text = %q, want paid", lbl.Text)
	}
}
