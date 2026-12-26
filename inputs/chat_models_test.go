package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// threeModels is the acceptance fixture: three models, two groups, the
// second with low/medium/high and a default of medium.
func threeModels() []ChatModel {
	return []ChatModel{
		{ID: "m1", Label: "Alpha", Group: "Local", Efforts: []string{"low", "medium", "high", "xhigh"}},
		{ID: "m2", Label: "Beta", Group: "Local", Efforts: []string{"low", "medium", "high"}, DefaultEffort: "medium"},
		{ID: "m3", Label: "Gamma", Group: "Remote"},
	}
}

func openModelPicker(t *testing.T, c *Chat) *ComboBox {
	t.Helper()
	if c.modelCombo == nil {
		t.Fatal("model picker not built")
	}
	c.modelCombo.SetBounds(render.Rect{X: 0, Y: 0, W: 220, H: 28})
	c.modelCombo.Layout(c.modelCombo.Bounds())
	c.modelCombo.SetExpanded(true)
	if !c.modelCombo.Expanded() {
		t.Fatal("model picker did not open")
	}
	return c.modelCombo
}

func pickerRows(cb *ComboBox) []string {
	var out []string
	for _, n := range cb.content.list.VisibleNodes() {
		if n.IsSubheader {
			out = append(out, "H:"+n.Label)
		} else {
			out = append(out, n.Label)
		}
	}
	return out
}

func TestChatModelPickerRowsInOrderNoSorting(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	// Deliberately out of alphabetical order: sorting must not apply.
	c.SetModels([]ChatModel{
		{ID: "z", Label: "Zeta", Group: "Local"},
		{ID: "a", Label: "Alpha", Group: "Local"},
		{ID: "m", Label: "Mike", Group: "Remote"},
	})
	cb := openModelPicker(t, c)
	want := []string{"H:Local", "Zeta", "Alpha", "H:Remote", "Mike"}
	got := pickerRows(cb)
	if len(got) != len(want) {
		t.Fatalf("rows = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rows = %v, want %v", got, want)
		}
	}
}

func TestChatModelPickAppliesDefaultEffort(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SetModels(threeModels())
	c.SetModelChoice("m1", "xhigh")
	var fired []ChatModelChoice
	c.SubscribeModelChanged(func(ch ChatModelChoice) { fired = append(fired, ch) })
	cb := openModelPicker(t, c)
	clickComboRow(cb, 1) // Beta
	if m, e := c.ModelChoice(); m != "m2" || e != "medium" {
		t.Fatalf("ModelChoice = %q/%q, want m2/medium", m, e)
	}
	if len(fired) != 1 || fired[0] != (ChatModelChoice{Model: "m2", Effort: "medium"}) {
		t.Fatalf("SubscribeModelChanged fired %v, want once with m2/medium", fired)
	}
}

func TestChatModelEffortButtonKeepsListOpen(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SetModels(threeModels())
	c.SetModelChoice("m2", "medium")
	cb := openModelPicker(t, c)
	holder, ok := cb.FooterContent().(*Container)
	if !ok || holder == nil {
		t.Fatalf("FooterContent = %T, want *Container", cb.FooterContent())
	}
	grp, ok := holder.Children()[0].(*ButtonGroup)
	if !ok {
		t.Fatalf("footer child = %T, want *ButtonGroup", holder.Children()[0])
	}
	// Click the button the way the dispatcher does: mouse down, then the
	// click dispatch — the handler Chat wired on the button fires.
	btn := grp.Button(2)
	btn.Base().OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: btn.Bounds().X + 2, Y: btn.Bounds().Y + 2}})
	btn.Base().OnClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: btn.Bounds().X + 2, Y: btn.Bounds().Y + 2}})
	if !cb.Expanded() {
		t.Fatal("effort pick closed the list")
	}
	if _, e := c.ModelChoice(); e != "high" {
		t.Fatalf("effort = %q, want high", e)
	}
}

func TestChatModelChoiceInSubmissionContext(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SetModels(threeModels())
	var got *ChatSubmission
	c.SubscribeSend(func(sub ChatSubmission) { got = &sub })
	c.SetModelChoice("m2", "high")
	c.input.SetText("hi")
	c.trySend()
	if got == nil {
		t.Fatal("no submission")
	}
	if got.Context.Get(ChatContextModel) != "m2" || got.Context.Get(ChatContextEffort) != "high" {
		t.Fatalf("context = %+v, want model=m2 effort=high", got.Context.Values)
	}
	c.SetModelChoice("m3", "")
	c.input.SetText("hi again")
	c.trySend()
	if got.Context.Get(ChatContextModel) != "m3" {
		t.Fatalf("context model = %q, want m3", got.Context.Get(ChatContextModel))
	}
	if _, present := got.Context.Values[ChatContextEffort]; present {
		t.Fatalf("effort key present for model without levels: %+v", got.Context.Values)
	}
}

func TestChatSetModelsNilHidesPickerSameHeight(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 620})
	before := c.composerBox.Bounds().H
	c.SetModels(threeModels())
	c.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 620})
	withPicker := c.composerBox.Bounds().H
	if c.modelCombo == nil || !c.modelCombo.Base().IsVisible() {
		t.Fatal("model picker not visible with models set")
	}
	c.SetModels(nil)
	c.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 620})
	after := c.composerBox.Bounds().H
	if c.modelCombo != nil {
		t.Fatal("model picker still present after SetModels(nil)")
	}
	if withPicker != before || after != before {
		t.Fatalf("composer heights: none=%d with=%d after-clear=%d, want all equal", before, withPicker, after)
	}
}

func TestChatNoConnectionKeepsTextAndNoticesOnce(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.input.SetText("hello")
	c.trySend()
	c.trySend()
	if c.input.Text() != "hello" {
		t.Fatalf("input = %q, want text kept", c.input.Text())
	}
	msgs := c.Messages()
	if len(msgs) != 1 {
		t.Fatalf("messages = %v, want exactly one", msgs)
	}
	if msgs[0].Role != ChatRoleSystem || msgs[0].Text != "No AI is connected." {
		t.Fatalf("message = %+v, want the not-connected system row", msgs[0])
	}
}

func TestChatModelPickerEffortLabelFormatting(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SetModels(threeModels())
	if got := formatEffort("xhigh"); got != "XHigh" {
		t.Fatalf("formatEffort(xhigh) = %q, want XHigh", got)
	}
	if got := formatEffort("high"); got != "High" {
		t.Fatalf("formatEffort(high) = %q, want High", got)
	}
	c.SetModelChoice("m1", "xhigh")
	if !c.effortLabel.Base().IsVisible() || c.effortLabel.Text != "XHigh" {
		t.Fatalf("effort label = %q visible=%v, want XHigh visible", c.effortLabel.Text, c.effortLabel.Base().IsVisible())
	}
	c.SetModelChoice("m3", "")
	if c.effortLabel.Base().IsVisible() {
		t.Fatal("effort label visible for a model with no levels")
	}
}

// The effort buttons are added after the list opens, so the list has to widen
// for them: at its rows' width every label was cut ("low" read "lov").
func TestModelPickerListIsWideEnoughForTheEffortButtons(t *testing.T) {
	for _, efforts := range [][]string{{"low", "medium", "high"}, {"low", "medium", "high", "xhigh"}} {
		c := NewChat("chat")
		c.SetModels([]ChatModel{{ID: "a", Label: "A", Efforts: efforts}})
		c.Layout(render.Rect{W: 640, H: 620})
		c.ModelPicker().SetExpanded(true)
		content := c.ModelPicker().FooterContent()
		if content == nil {
			t.Fatal("the open list shows no effort buttons")
		}
		buttons := content.Children()[0].Children()
		if len(buttons) != len(efforts) {
			t.Fatalf("%d effort buttons, want %d", len(buttons), len(efforts))
		}
		paper := c.ModelPicker().pop.Bounds()
		for i, b := range buttons {
			need := b.Measure(render.Constraints{MaxW: 1 << 30, MaxH: 1 << 30}).W
			got := b.Bounds()
			if got.W < need {
				t.Errorf("%q gets %d px, needs %d", efforts[i], got.W, need)
			}
			if got.X < paper.X || got.X+got.W > paper.X+paper.W {
				t.Errorf("%q at %v leaves the list %v", efforts[i], got, paper)
			}
		}
	}
}
