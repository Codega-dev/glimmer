package slidescript

import (
	"fmt"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	const head = "---\ntitle: T\n---\n\n"
	for _, c := range []struct {
		name, src string
		want      []string // "the line: a part of the message"
	}{
		{"a good deck", head + "---\ntitle: A\n---\n\n# Hi\n\n:::node x=1%\nq\n:::\n", nil},
		{"rules in the first slide", head + "Text\n\n---\n\nMore: text\n", nil},
		{"no deck", "# Page\n", []string{"# Page: starts with its settings"}},
		{"bad deck settings", "---\ntitle: [\n---\n", []string{"---: starts with its settings"}},
		{"a colon in a title", head + "---\ntitle: A: b\n---\n\nx\n", []string{"title: A: b: cannot be read"}},
		{"only a picture", head + "---\nbackground: a.png\n---\n\n---\n---\n\nx\n", []string{"background: a.png: no text"}},
		{"an open node", head + "Hi\n\n:::node x=1%\nq\n", []string{":::node x=1%: no closing"}},
		{"an unknown block", head + "Hi\n\n:::box\nq\n:::\n", []string{":::box: no :::box", ":::: closes nothing"}},
		{"CRLF", strings.ReplaceAll(head+"Hi\n\n:::region x=1%\nq\n", "\n", "\r\n"), []string{":::region x=1%: no closing"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := Check(c.src)
			if len(got) != len(c.want) {
				t.Fatalf("%d problems %+v, want %q", len(got), got, c.want)
			}
			for i, p := range got {
				text := c.src[p.Span.Start:p.Span.End]
				part, ok := strings.CutPrefix(c.want[i], text+": ")
				if !ok || !strings.Contains(p.Message, part) {
					t.Errorf("on %q: %q, want %q", text, p.Message, c.want[i])
				}
			}
		})
	}
}

func TestMarks(t *testing.T) {
	src := "---\ntitle: T # x\n# note\n---\n\n---\ntitle: A\nspeaker: |\n  Say: this\n---\n\n## Hi\n\nplain\n\n" +
		"```\n# code\n```\n\n|| Left\n\n:::node x=1% bold y=2%\nq\n:::\n"
	names := map[MarkKind]string{MarkSeparator: "sep", MarkKey: "key", MarkValue: "val", MarkComment: "com", MarkHeading: "head", MarkColumn: "col", MarkFence: "fence"}
	for _, src := range []string{src, strings.ReplaceAll(src, "\n", "\r\n")} {
		var got []string
		at := 0
		for _, m := range Marks(src) {
			if m.Span.Start < at || strings.ContainsAny(src[m.Span.Start:m.Span.End], "\r\n") {
				t.Errorf("mark %v overlaps or crosses a line", m)
			}
			at = m.Span.End
			got = append(got, fmt.Sprintf("%s %s", names[m.Kind], src[m.Span.Start:m.Span.End]))
		}
		want := "sep ---|key title:|val T # x|com # note|sep ---|sep ---|key title:|val A|key speaker:|val ||val Say: this|sep ---|" +
			"head ## Hi|col || Left|fence :::node|key x=|val 1%|key y=|val 2%|fence :::"
		if s := strings.Join(got, "|"); s != want {
			t.Errorf("got  %s\nwant %s", s, want)
		}
	}
	for _, s := range []string{"", "\n", "---", "---\n", "x\n---"} {
		Marks(s)
		Check(s)
	}
}
