package mermaid

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

func TestFrame_FrontMatter(t *testing.T) {
	cases := []struct {
		name, src, title string
		has              bool
	}{
		{"plain", "---\ntitle: Hello\n---\ngraph TD\nA", "Hello", true},
		{"double quoted", "---\ntitle: \"A \\\"quoted\\\" title\"\n---\ngraph TD\nA", `A "quoted" title`, true},
		{"single quoted", "---\ntitle: 'It''s'\n---\ngraph TD\nA", "It's", true},
		{"other keys kept", "---\nconfig:\n  theme: dark\ntitle: T\n---\ngraph TD\nA", "T", true},
		{"no title", "---\nconfig: {}\n---\ngraph TD\nA", "", true},
		{"indented fences", "  ---\n  title: I\n  ---\ngraph TD\nA", "I", true},
		{"comment after value", "---\ntitle: Hi # note\n---\ngraph TD\nA", "Hi", true},
		{"never closed is not front matter", "---\ntitle: X\ngraph TD\nA", "", false},
		{"blank lines after", "---\ntitle: B\n---\n\n\ngraph TD\nA", "B", true},
	}
	for _, c := range cases {
		f := newFrame(c.src)
		if f.title != c.title || f.hasFrontmatter != c.has {
			t.Errorf("%s: title %q has %v, want %q %v", c.name, f.title, f.hasFrontmatter, c.title, c.has)
		}
		if c.has {
			d := mustParse(t, c.src)
			if d.Title != c.title || d.Kind != diagram.KindFlowchart || len(d.Raw) != 0 {
				t.Errorf("%s: doc title %q kind %s raw %q", c.name, d.Title, d.Kind, rawTexts(d))
			}
			if _, ok := d.Extras.Get("mermaid", "frontmatter"); !ok {
				t.Errorf("%s: front matter body not kept", c.name)
			}
		}
	}
}

func TestFrame_Directives(t *testing.T) {
	src := "%%{init: {\"theme\": \"dark\"}}%%\n%%{wrap}%%\ngraph TD\nA\n"
	d := mustParse(t, src)
	if got := d.Extras["mermaid"]["init"]; got != "%%{init: {\"theme\": \"dark\"}}%%\n%%{wrap}%%" {
		t.Errorf("init = %q", got)
	}
	kinds := ""
	for _, st := range d.Source.Stmts {
		kinds += st.Kind + " "
	}
	if kinds != "directive directive header node " {
		t.Errorf("kinds %q", kinds)
	}
	// A directive on a line with a statement leaves the statement readable.
	d = mustParse(t, "%%{init: {}}%% graph TD\nA-->B\n")
	if d.Kind != diagram.KindFlowchart || edgePairs(d) != "A>B" || len(d.Raw) != 0 {
		t.Errorf("same-line directive: %s %s raw %q", d.Kind, edgePairs(d), rawTexts(d))
	}
}

func TestFrame_TextPasses(t *testing.T) {
	f := newFrame("graph TD\r\nA[<a href=\"x\">go</a>]\r\nB[#quot;q#quot;]\n")
	got := string(f.text.b)
	if strings.Contains(got, "\r") {
		t.Errorf("CR left in %q", got)
	}
	if !strings.Contains(got, "<a href='x'>go</a>") {
		t.Errorf("tag attribute quotes not rewritten: %q", got)
	}
	if strings.Contains(got, "#quot;") || !strings.Contains(got, "ﬂ°quot¶ß") {
		t.Errorf("entity code not encoded: %q", got)
	}
	if !strings.HasSuffix(got, "\n\n") {
		t.Errorf("the newline Mermaid appends is missing: %q", got)
	}
	if decodeEntities("ﬂ°quot¶ß and ﬂ°°35¶ß") != "#quot; and #35;" {
		t.Errorf("decodeEntities = %q", decodeEntities("ﬂ°quot¶ß and ﬂ°°35¶ß"))
	}
	// Every byte maps to the source, in order.
	prev := 0
	for i, o := range f.text.o {
		if o < prev || o > len(f.src) {
			t.Fatalf("origin of byte %d = %d after %d", i, o, prev)
		}
		prev = o
	}
}

func TestFrame_CommentRule(t *testing.T) {
	cases := map[string]string{
		"A\n%% c\nB\n":              "A\nB\n",
		"A\n   %% indented\nB\n":    "A\nB\n",
		"A\n\n\n%% c after blank\n": "A\n",
		"A %% trailing\nB\n":        "A %% trailing\nB\n",
		"A\n%%\nB\n":                "A\n%%\nB\n",
		"A\n%%{init: {}}%%\nB\n":    "A\n%%{init: {}}%%\nB\n",
		"%% last, no newline":       "",
	}
	for in, want := range cases {
		b := newBuf(in).apply(commentEdits(in))
		if got := string(b.b); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}

func TestFrame_Trivia(t *testing.T) {
	src := "\n\n  %% lead\n\ngraph TD\n  A\n\n\n  %% mid\n  B\n\n"
	d := mustParse(t, src)
	var got []string
	for _, st := range d.Source.Stmts {
		got = append(got, st.Kind)
	}
	want := []string{"blank", "comment", "blank", "header", "node", "blank", "comment", "node", "blank"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("kinds %v, want %v", got, want)
	}
}

func TestParse_Unsupported(t *testing.T) {
	src := "%% leading\ntimeline\n    title History\n    2002 : LinkedIn\n"
	d := mustParse(t, src)
	if d.Kind != diagram.KindUnsupported || d.Graph != nil {
		t.Fatalf("kind %s", d.Kind)
	}
	if got := d.Extras["mermaid"]["keyword"]; got != "timeline" {
		t.Errorf("keyword %q", got)
	}
	if len(d.Raw) != 1 || d.Raw[0].Text != "timeline\n    title History\n    2002 : LinkedIn\n" || d.Raw[0].Line != 2 {
		t.Errorf("raw = %+v", d.Raw)
	}
	// A kind Mermaid draws and glimmer does later: no reader yet, so the same.
	d = mustParse(t, "stateDiagram-v2\n  [*] --> A\n")
	if d.Kind != diagram.KindUnsupported || len(d.Raw) != 1 || d.Extras["mermaid"]["keyword"] != "stateDiagram-v2" {
		t.Errorf("state: kind %s raw %v", d.Kind, d.Raw)
	}
	for _, src := range []string{"", "\n", "   \n\t\n", "%% only a comment\n", "---\ntitle: T\n---\n", "%%{init: {}}%%"} {
		d := mustParse(t, src)
		if d.Kind != diagram.KindUnsupported || len(d.Raw) != 0 {
			t.Errorf("%q: kind %s raw %v", src, d.Kind, d.Raw)
		}
	}
}

func TestParse_DocIsIndependent(t *testing.T) {
	d := mustParse(t, "flowchart TD\nA --> B\n")
	if d.Source.Orig == nil || d.Source.Orig.Source != nil {
		t.Fatal("Orig must be a copy of the model with no source map")
	}
	d.Graph.Nodes[0].Label.Raw = "changed"
	if d.Source.Orig.Graph.Nodes[0].Label.Raw != "A" {
		t.Error("editing the model changed Orig")
	}
}
