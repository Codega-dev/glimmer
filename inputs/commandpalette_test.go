package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func testPalette() *CommandPalette {
	p := NewCommandPalette("pal")
	p.SetItems([]PaletteItem{
		{ID: "ticket.assign-me", Label: "Assign to me", Hint: "selection"},
		{ID: "ticket.priority-urgent", Label: "Set priority: urgent"},
		{ID: "queue.triage", Label: "Triage queue", Hint: "agent", Skill: true},
	})
	return p
}

func TestPaletteFilterNarrows(t *testing.T) {
	p := testPalette()
	if len(p.Filtered()) != 3 {
		t.Fatalf("unfiltered = %d, want 3", len(p.Filtered()))
	}
	p.SetFilter("urgent")
	got := p.Filtered()
	if len(got) != 1 || got[0].ID != "ticket.priority-urgent" {
		t.Fatalf("filtered = %+v, want the urgent entry", got)
	}
	if p.Highlighted() != "ticket.priority-urgent" {
		t.Fatalf("highlight = %q, want top hit", p.Highlighted())
	}
	p.SetFilter("zzz")
	if len(p.Filtered()) != 0 || p.Highlighted() != "" {
		t.Fatal("empty filter should clear rows and highlight")
	}
}

func TestPaletteHighlightMovesAndClamps(t *testing.T) {
	p := testPalette()
	if p.Highlighted() != "ticket.assign-me" {
		t.Fatalf("initial highlight = %q", p.Highlighted())
	}
	p.MoveHighlight(1)
	if p.Highlighted() != "ticket.priority-urgent" {
		t.Fatalf("after +1 = %q", p.Highlighted())
	}
	p.MoveHighlight(10)
	if p.Highlighted() != "queue.triage" {
		t.Fatalf("after +10 = %q, want clamp to last", p.Highlighted())
	}
	p.MoveHighlight(-10)
	if p.Highlighted() != "ticket.assign-me" {
		t.Fatalf("after -10 = %q, want clamp to first", p.Highlighted())
	}
}

func TestPalettePickPublishesID(t *testing.T) {
	p := testPalette()
	var got string
	unsub := p.SubscribePicked(func(id string) { got = id })
	defer unsub()
	p.MoveHighlight(2)
	p.Pick()
	if got != "queue.triage" {
		t.Fatalf("picked = %q, want queue.triage", got)
	}
}

func TestPaletteKeys(t *testing.T) {
	p := testPalette()
	p.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	if p.Highlighted() != "ticket.priority-urgent" {
		t.Fatalf("down = %q", p.Highlighted())
	}
	var picked string
	p.SubscribePicked(func(id string) { picked = id })
	p.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if picked != "ticket.priority-urgent" {
		t.Fatalf("enter picked = %q", picked)
	}
	dismissed := false
	p.SubscribeDismissed(func() { dismissed = true })
	p.OnKeyDown(&core.KeyEvent{Key: core.KeyEscape})
	if !dismissed {
		t.Fatal("escape did not dismiss")
	}
}

func TestPaletteSkillIcon(t *testing.T) {
	p := testPalette()
	if p.list.Options[2] != "Triage queue" {
		t.Fatalf("skill row = %q, want plain label", p.list.Options[2])
	}
	if p.list.OptionIcons[2] != "bolt" {
		t.Fatalf("skill row icon = %q, want bolt", p.list.OptionIcons[2])
	}
	if p.list.Options[0] != "Assign to me" {
		t.Fatalf("normal row = %q, want plain label", p.list.Options[0])
	}
	if p.list.Descriptions[0] != "selection" {
		t.Fatalf("hint line = %q", p.list.Descriptions[0])
	}
}

// TestPaletteSkillRowsCarryBolt pins the palette's per-option icon mapping:
// skill rows carry the bolt icon, every other row carries none.
func TestPaletteSkillRowsCarryBolt(t *testing.T) {
	p := testPalette()
	for i, it := range p.Filtered() {
		want := ""
		if it.Skill {
			want = "bolt"
		}
		if p.list.OptionIcons[i] != want {
			t.Errorf("row %d (%q) icon = %q, want %q", i, it.ID, p.list.OptionIcons[i], want)
		}
	}
}

func TestPaletteSelectionMirrorsHighlight(t *testing.T) {
	p := testPalette()
	p.MoveHighlight(1)
	if !p.list.Selected[1] || p.list.SelectedIndex != 1 {
		t.Fatal("list selection does not mirror highlight 1")
	}
	p.SetFilter("zzz")
	if len(p.list.Selected) != 0 || p.list.SelectedIndex != -1 {
		t.Fatal("empty filter should clear list selection")
	}
}
