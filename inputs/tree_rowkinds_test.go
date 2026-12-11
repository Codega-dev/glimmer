package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// kindTree builds a three-level tree (root/class/domain/stratum) without
// any kinds configured.
func kindTree() (*Tree, *TreeNode, *TreeNode, *TreeNode) {
	tt := NewTree("kinds")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	class := &TreeNode{Label: "entailment", Expanded: true, Children: []*TreeNode{
		{Label: "verbatim", Expanded: true, Children: []*TreeNode{
			{Label: "v1"},
		}},
	}}
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{class}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	domain := class.Children[0]
	stratum := domain.Children[0]
	return tt, class, domain, stratum
}

// Without kinds everything is off: no chips, no lead, title placeholders.
func TestTree_RowKindsOffByDefault(t *testing.T) {
	tt, class, _, _ := kindTree()
	if got := tt.rowKind(class); got != "" {
		t.Errorf("rowKind = %q with no kinds configured", got)
	}
	if w := tt.kindBadgeW(class); w != 0 {
		t.Errorf("badge width = %d with no kinds configured", w)
	}
	tt.Insertable = true
	tt.beginDraft()
	ti := tt.draftNode.Cells[0].(*TextInput)
	if got := ti.Placeholder(); got != "Name" {
		t.Errorf("draft placeholder = %q, want column title", got)
	}
}

// Depths map to names in order; the root and the unnamed deep never take
// chips, with or without HideRoot.
func TestTree_RowKindsMapDepth(t *testing.T) {
	tt, class, domain, stratum := kindTree()
	tt.RowKinds = []string{"Class", "Domain", "Strata"}
	if got := tt.rowKind(class); got != "Class" {
		t.Errorf("class kind = %q", got)
	}
	if got := tt.rowKind(domain); got != "Domain" {
		t.Errorf("domain kind = %q", got)
	}
	if got := tt.rowKind(stratum); got != "Strata" {
		t.Errorf("stratum kind = %q", got)
	}
	if got := tt.rowKind(tt.Root()); got != "" {
		t.Errorf("root kind = %q, want none", got)
	}
	deep := &TreeNode{Label: "x"}
	stratum.Children = []*TreeNode{deep}
	tt.Refresh()
	if got := tt.rowKind(deep); got != "" {
		t.Errorf("beyond-list kind = %q, want none", got)
	}

	tt.HideRoot = true
	tt.Refresh()
	if got := tt.rowKind(class); got != "Class" {
		t.Errorf("HideRoot class kind = %q", got)
	}
}

// The badge reserves lead so the label never runs under the chip, and
// caret math explicitly excludes it.
func TestTree_RowKindsReserveLead(t *testing.T) {
	tt, class, _, _ := kindTree()
	plain := tt.col0LeadOffset(class, false, true)
	if plain <= 0 {
		t.Fatalf("base lead = %d, want the indent+caret reservation", plain)
	}
	// Caret addressing must not move when chips turn on.
	before := tt.caretXOf(class)
	tt.RowKinds = []string{"Class"}
	if got := tt.caretXOf(class); got != before {
		t.Errorf("caretX moved %d → %d with kinds on", before, got)
	}
	if full := plain + tt.kindBadgeFull(class); full <= plain {
		t.Errorf("badged lead = %d, want more than base %d", full, plain)
	}
	if w := tt.kindBadgeW(class); w <= 0 {
		t.Error("badge width not positive for a named depth")
	}
}

// Draft placeholders name the level being added to: top with no
// selection, the selected row's children otherwise, column titles past
// the named levels.
func TestTree_RowKindsDraftPlaceholders(t *testing.T) {
	tt, class, domain, stratum := kindTree()
	tt.RowKinds = []string{"Class", "Domain", "Strata"}
	tt.Insertable = true
	tt.beginDraft()
	ph := func() string { return tt.draftNode.Cells[0].(*TextInput).Placeholder() }
	if got := ph(); got != "Add Class…" {
		t.Errorf("root placeholder = %q, want Add Class…", got)
	}
	tt.Select(class)
	tt.refreshDraftPlaceholders()
	if got := ph(); got != "Add Domain…" {
		t.Errorf("under-class placeholder = %q, want Add Domain…", got)
	}
	tt.Select(domain)
	tt.refreshDraftPlaceholders()
	if got := ph(); got != "Add Strata…" {
		t.Errorf("under-domain placeholder = %q, want Add Strata…", got)
	}
	tt.Select(stratum)
	tt.refreshDraftPlaceholders()
	if got := ph(); got != "Name" {
		t.Errorf("past-list placeholder = %q, want column title", got)
	}
}

// A flat tree drafts at root level even with a selection, matching
// commitDraft's placement rule.
func TestTree_RowKindsFlatDraftsAtRoot(t *testing.T) {
	tt, class, _, _ := kindTree()
	tt.RowKinds = []string{"Class", "Domain"}
	tt.SuppressHierarchy = true
	tt.Insertable = true
	tt.beginDraft()
	tt.Select(class)
	tt.refreshDraftPlaceholders()
	if got := tt.draftNode.Cells[0].(*TextInput).Placeholder(); got != "Add Class…" {
		t.Errorf("flat placeholder = %q, want root-level Add Class…", got)
	}
	if got := tt.draftTargetKind(); got != "Class" {
		t.Errorf("flat target = %q, want Class", got)
	}
}

// Selection moves under an open draft retarget the hint through Update.
func TestTree_RowKindsPlaceholderFollowsSelection(t *testing.T) {
	tt, class, _, _ := kindTree()
	tt.RowKinds = []string{"Class", "Domain"}
	tt.Insertable = true
	tt.beginDraft()
	ph := func() string { return tt.draftNode.Cells[0].(*TextInput).Placeholder() }
	if got := ph(); got != "Add Class…" {
		t.Fatalf("initial placeholder = %q", got)
	}
	tt.Select(class)
	tt.Update()
	if got := ph(); got != "Add Domain…" {
		t.Errorf("after select placeholder = %q, want Add Domain…", got)
	}
}
