package inputs_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

const scrollRegressionAnswer = `I don't have a tool named mci_search available in this session, so I can't run that lookup directly.

What I can do instead:

- use the ` + "`context_search`" + ` tool to find pages that mention the topic
- fetch a page with ` + "`context_get`" + ` once you know its identifier
- read source files through ` + "`code_read`" + ` when the answer lives in the code

If one of those fits, tell me which and I will run it and summarise what comes back, including the places where the results disagree with each other.

Otherwise describe what you were hoping mci_search would return and I will look for the closest equivalent among the tools I do have, then explain any gap between the two.`

// TestChat_AssistantAnswerNeverScrollsInsideBubble pins the invariant: an
// assistant answer's bubble is always as tall as the editor's content; the
// editor's scrollbar never appears inside a chat bubble. It registers the same
// message view garnish does (a read-only EditorPage markdown editor with
// Space(1) padding) and checks, at two widths and across streaming growth,
// that the editor is laid out at least as tall as its content at the width it
// was laid out at, and that the row is exactly as tall as the bubble measures.
func TestChat_AssistantAnswerNeverScrollsInsideBubble(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	views := map[string]*editors.Editor{}
	inputs.RegisterChatMessageView(func(id, markdown string) inputs.ChatMessageView {
		e := editors.NewEditorFromSource(id, markdown, editors.MarkdownFlavor{})
		e.SetEditable(false)
		e.SetVariant(theme.EditorPage)
		pad := theme.Active().Tokens.Space(1)
		e.SetStyle(&render.Style{Padding: render.Box{Left: pad, Right: pad, Top: pad, Bottom: pad}})
		views[id] = e
		return e
	})

	check := func(t *testing.T, c *inputs.Chat, e *editors.Editor, w, h int, when string) {
		t.Helper()
		c.Layout(render.Rect{W: w, H: h})
		if e.Bounds().H <= 0 {
			t.Fatalf("%s: editor has no height", when)
		}
		// Scrolling as far as possible must go nowhere: content fits.
		e.SetScrollOffset(1 << 20)
		if off := e.ScrollOffset(); off != 0 {
			t.Errorf("%s: editor scrolls %dpx inside its bubble (bounds %v)", when, off, e.Bounds())
		}
		bubble := e.Parent()
		row := bubble.Parent()
		want := bubble.Measure(render.Constraints{MaxW: bubble.Bounds().W}).H
		if got := row.Bounds().H; got != want {
			t.Errorf("%s: row height %d != bubble measured height %d", when, got, want)
		}
		if bh := bubble.Bounds().H; bh != want {
			t.Errorf("%s: bubble laid out at %d, measured %d", when, bh, want)
		}
	}

	for _, w := range []int{600, 380, 300, 560} {
		t.Run(fmt.Sprintf("static/%d", w), func(t *testing.T) {
			c := inputs.NewChat("chat")
			c.AppendMessage(inputs.ChatRoleAssistant, scrollRegressionAnswer)
			check(t, c, views[firstViewID(views)], w, 800, "static")
		})
		t.Run(fmt.Sprintf("streaming/%d", w), func(t *testing.T) {
			clear(views)
			c := inputs.NewChat("chat")
			idx := c.AppendMessage(inputs.ChatRoleAssistant, "")
			e := views[firstViewID(views)]
			paras := strings.SplitAfter(scrollRegressionAnswer, "\n\n")
			acc := ""
			for i, p := range paras {
				acc += p
				c.SetMessageText(idx, acc)
				check(t, c, e, w, 800, fmt.Sprintf("stream step %d", i))
			}
		})
	}
}

func firstViewID(m map[string]*editors.Editor) string {
	for id := range m {
		return id
	}
	return ""
}
