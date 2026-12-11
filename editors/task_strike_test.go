package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestCompletedTask_Serialize_Unchanged is the critical cross-component guard:
// the completed-task strike is a paint treatment, so painting a checked task
// item must not mutate the model — it still serializes to `- [x] text` with no
// literal `~~`.
func TestCompletedTask_Serialize_Unchanged(t *testing.T) {
	const src = "- [x] done\n- [ ] todo"
	e := NewEditorFromSource("e", src, MarkdownFlavor{StrikeCompletedTasks: true})
	defer e.Close()

	before := e.Source()
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 160})
	e.Draw(core.NewOffscreenSurface(320, 160)) // paint runs the strike treatment
	after := e.Source()

	if before != after {
		t.Fatalf("paint mutated the document:\n before=%q\n after =%q", before, after)
	}
	if strings.Contains(after, "~~") {
		t.Errorf("completed task serialized with literal strikethrough: %q", after)
	}
	for _, want := range []string{"[x]", "[ ]", "done", "todo"} {
		if !strings.Contains(after, want) {
			t.Errorf("serialized output %q missing %q", after, want)
		}
	}
}

// checkedCheckboxParagraph builds a paragraph-embed task item (the editor's
// "insert checkbox" shape) with the given checked state and label.
func checkedCheckboxParagraph(checked bool, label string) *ParagraphNode {
	p := NewParagraphNode()
	emb := NewEmbedNode(NewCheckboxEmbedRenderer())
	emb.SetAttr("kind", "checkbox")
	emb.SetAttr("checked", checked)
	p.AppendChild(emb)
	p.AppendChild(NewTextRunNode(label))
	return p
}

// TestParagraphStrikeTask covers the gating of the completed-task treatment
// across both task-item shapes and the flavor opt-in.
func TestParagraphStrikeTask(t *testing.T) {
	on := &RenderCtx{StrikeCompletedTasks: true}
	off := &RenderCtx{StrikeCompletedTasks: false}

	// Rep #2: paragraph leading with a checked / unchecked checkbox embed.
	checked := checkedCheckboxParagraph(true, "done")
	unchecked := checkedCheckboxParagraph(false, "todo")

	if !paragraphStrikeTask(checked, on) {
		t.Error("checked checkbox paragraph should strike when the flavor opts in")
	}
	if paragraphStrikeTask(checked, off) {
		t.Error("flavor opt-out must never strike")
	}
	if paragraphStrikeTask(unchecked, on) {
		t.Error("unchecked checkbox paragraph must not strike")
	}

	// Rep #1: a checked GFM item's child paragraph, flagged by ListNode.Paint.
	plain := NewParagraphNode()
	plain.AppendChild(NewTextRunNode("done"))
	if !paragraphStrikeTask(plain, &RenderCtx{StrikeCompletedTasks: true, inCompletedTask: true}) {
		t.Error("in-completed-task paragraph should strike when the flavor opts in")
	}
	if paragraphStrikeTask(plain, on) {
		t.Error("a plain paragraph with no task context must not strike")
	}
}

// TestMarkdownFlavor_StrikesCompletedTasks verifies the flavor seam the editor
// reads through, including GlimmerDocFlavor inheriting it by embedding.
func TestMarkdownFlavor_StrikesCompletedTasks(t *testing.T) {
	var f Flavor = MarkdownFlavor{StrikeCompletedTasks: true}
	sc, ok := f.(strikeCompletedTasksFlavor)
	if !ok || !sc.strikesCompletedTasks() {
		t.Errorf("MarkdownFlavor should report strikesCompletedTasks()=true, ok=%v", ok)
	}

	gd := NewGlimmerDocFlavor()
	gd.StrikeCompletedTasks = true
	var gf Flavor = gd
	sc2, ok := gf.(strikeCompletedTasksFlavor)
	if !ok || !sc2.strikesCompletedTasks() {
		t.Errorf("GlimmerDocFlavor should inherit strikesCompletedTasks()=true, ok=%v", ok)
	}
}
