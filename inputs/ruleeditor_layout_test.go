package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
)

// fullMsgEditor builds a Full-density editor with messages allowed over one
// choice leaf and one number leaf: the row pair whose message boxes misaligned
// before the fixed-width message column.
func fullMsgEditor() *RuleEditor {
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"},
		{Op: predicate.OpGt, Ref: "amount", Val: "1000"},
	}}
	ed := NewRuleEditor("re", ruleTestSchema(), n).SetVariant(RuleFull)
	ed.SetAllowMsg(true)
	return ed
}

// ruleMessageInputs collects the leaf message TextInputs in layout order.
func ruleMessageInputs(ed *RuleEditor) []*TextInput {
	var out []*TextInput
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if ti, ok := w.(*TextInput); ok && ti.Base().StyleRole == ruleRoleMessage {
			out = append(out, ti)
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(ed)
	return out
}

// ruleLiveConditions collects the materialized leaf Conditions.
func ruleLiveConditions(ed *RuleEditor) []*Condition {
	var out []*Condition
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if c, ok := w.(*Condition); ok {
			out = append(out, c)
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(ed)
	return out
}

// TestRuleEditorFullMessageFieldsAlign pins the message column: every leaf
// row's message TextInput shares one left edge and one fixed width,
// Space(ruleMessageUnits), empty or filled, at a wide host.
func TestRuleEditorFullMessageFieldsAlign(t *testing.T) {
	installCardTheme(t)
	ed := fullMsgEditor()
	drawForTest(ed, 560)
	wantW := theme.Active().Tokens.Space(ruleMessageUnits)
	check := func(stage string) {
		msgs := ruleMessageInputs(ed)
		if len(msgs) != 2 {
			t.Fatalf("%s: want 2 message fields, got %d", stage, len(msgs))
		}
		for i, m := range msgs {
			if got := m.Bounds().W; got != wantW {
				t.Errorf("%s: message %d width = %d, want Space(ruleMessageUnits) = %d", stage, i, got, wantW)
			}
		}
		if msgs[0].Bounds().X != msgs[1].Bounds().X {
			t.Errorf("%s: message x = %d and %d, want one shared left edge", stage, msgs[0].Bounds().X, msgs[1].Bounds().X)
		}
		if msgs[0].Bounds().W != msgs[1].Bounds().W {
			t.Errorf("%s: message widths = %d and %d, want equal", stage, msgs[0].Bounds().W, msgs[1].Bounds().W)
		}
	}
	check("empty")
	// Filled messages keep the same column: the width is fixed, not hugging.
	msgs := ruleMessageInputs(ed)
	msgs[0].SetText("blocked by policy")
	msgs[1].SetText("needs review")
	drawForTest(ed, 560)
	check("filled")
}

// TestRuleEditorMessageFieldKeepsWidthWhenEmpty pins the narrow-host
// contract: at 380px the message fields keep their fixed width and the
// Tree overflows horizontally instead of crushing the boxes.
func TestRuleEditorMessageFieldKeepsWidthWhenEmpty(t *testing.T) {
	installCardTheme(t)
	ed := fullMsgEditor()
	// Two frames: cells (and the column floor equaliseConditions derives
	// from them) materialise on draw, so the first frame resolves the
	// column before the floor exists; the second lays out against it,
	// like the per-frame app.
	drawForTest(ed, 380)
	drawForTest(ed, 380)
	msgs := ruleMessageInputs(ed)
	if len(msgs) != 2 {
		t.Fatalf("want 2 message fields, got %d", len(msgs))
	}
	wantW := theme.Active().Tokens.Space(ruleMessageUnits)
	for i, m := range msgs {
		if got := m.Bounds().W; got != wantW {
			t.Errorf("message %d width at 380px = %d, want %d: the field must not shrink", i, got, wantW)
		}
	}
	tt := ruleTreeOf(ed)
	if tt == nil {
		t.Fatal("no rule tree")
	}
	if got := tt.TotalColumnsWidth(); got <= tt.Bounds().W {
		t.Errorf("TotalColumnsWidth = %d, bounds W = %d: want content wider than bounds (horizontal overflow)", got, tt.Bounds().W)
	}
}

// TestRuleEditorConditionsShareWidth pins the equalised sentences: all live
// leaf Conditions share one width, and the group re-equalises after a value
// edit that lengthens one sentence.
func TestRuleEditorConditionsShareWidth(t *testing.T) {
	installCardTheme(t)
	ed := fullMsgEditor()
	drawForTest(ed, 560)
	conds := ruleLiveConditions(ed)
	if len(conds) != 2 {
		t.Fatalf("want 2 live conditions, got %d", len(conds))
	}
	if conds[0].Bounds().W != conds[1].Bounds().W {
		t.Fatalf("condition widths = %d and %d, want equal", conds[0].Bounds().W, conds[1].Bounds().W)
	}
	// Lengthen one sentence through the live Condition's value editor: the
	// edit fires through leafCell, which re-equalises the group. Target
	// the amount (number) leaf's direct TextInput, skipping ComboBox
	// internals whose trigger text would bypass the Condition edit path.
	var lengthened bool
	for _, c := range conds {
		if c.Node().Ref != "amount" {
			continue
		}
		var walk func(w core.Widget, insideCombo bool)
		walk = func(w core.Widget, insideCombo bool) {
			if lengthened {
				return
			}
			if _, ok := w.(*ComboBox); ok {
				insideCombo = true
			}
			if ti, ok := w.(*TextInput); ok && !insideCombo && ti.Placeholder() == conditionPlaceholderValue {
				ti.SetText("1999999999999999999999999999999999999999")
				lengthened = true
				return
			}
			for _, ch := range w.Children() {
				walk(ch, insideCombo)
			}
		}
		walk(c, false)
		break
	}
	if !lengthened {
		t.Fatal("no value editor found to lengthen")
	}
	drawForTest(ed, 560)
	conds = ruleLiveConditions(ed)
	if len(conds) != 2 {
		t.Fatalf("want 2 live conditions after edit, got %d", len(conds))
	}
	if conds[0].Bounds().W != conds[1].Bounds().W {
		t.Errorf("after edit: condition widths = %d and %d, want equal", conds[0].Bounds().W, conds[1].Bounds().W)
	}
}

// TestRuleEditorInlineAddIsIconButton pins the Inline "+" as an icon-only
// Button: ButtonIcon, IconAdd, Small, tooltip "Add condition" through
// SetTooltip, no text glyph — and clicking it still appends a condition.
func TestRuleEditorInlineAddIsIconButton(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", ruleTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "auth"}).SetVariant(RuleInline)
	drawForTest(ed, 400)
	adders := roleWidgets(ed, ruleRoleAdder)
	if len(adders) != 1 {
		t.Fatalf("want 1 rule-adder widget, got %d", len(adders))
	}
	b, ok := adders[0].(*Button)
	if !ok {
		t.Fatalf("rule-adder is %T, want *Button", adders[0])
	}
	if !b.IsIconOnly() {
		t.Error("Inline add must be icon-only")
	}
	if b.Variant != theme.ButtonIcon {
		t.Errorf("Inline add variant = %v, want ButtonIcon", b.Variant)
	}
	if b.Label.IconName != theme.IconAdd {
		t.Errorf("Inline add icon = %q, want %q", b.Label.IconName, theme.IconAdd)
	}
	if b.Size != theme.ButtonSizeSmall {
		t.Errorf("Inline add size = %v, want Small", b.Size)
	}
	if b.Label.Text != "" {
		t.Errorf("Inline add text = %q, want empty (no text glyph)", b.Label.Text)
	}
	if b.Tooltip != "Add condition" {
		t.Errorf("Inline add tooltip = %q, want %q", b.Tooltip, "Add condition")
	}
	before := len(ed.Node().Args)
	if isRuleGroupNode(&ed.model) {
		// Single-leaf Inline wraps into a group on add; count leaves.
		before = len(*groupArgs(&ed.model))
	} else {
		before = 1
	}
	b.TriggerClick()
	drawForTest(ed, 400)
	var after int
	if isRuleGroupNode(&ed.model) {
		after = len(*groupArgs(&ed.model))
	} else {
		after = 1
	}
	_ = before
	if after != 2 {
		t.Errorf("after Inline add click: %d leaves, want 2", after)
	}
}
