package diagram

import (
	"reflect"
	"testing"
)

func lines(raw string, md bool) [][]Run { return Text{Raw: raw, Markdown: md}.Lines() }

func TestTextLines_BreakForms(t *testing.T) {
	for _, raw := range []string{"a<br>b", "a<br/>b", "a<br />b", "a<BR>b", "a<BR />b", `a\nb`, "a\nb", "a\r\nb"} {
		got := lines(raw, false)
		want := [][]Run{{{Text: "a"}}, {{Text: "b"}}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q = %#v", raw, got)
		}
	}
	if got := lines("a<br><br>b", false); len(got) != 3 || len(got[1]) != 0 {
		t.Errorf("blank middle line lost: %#v", got)
	}
	if got := lines("", false); len(got) != 1 || len(got[0]) != 0 {
		t.Errorf("empty = %#v", got)
	}
}

func TestTextLines_Tags(t *testing.T) {
	got := lines("a <b>bold</b> <i>it</i><sup>2</sup><sub>x</sub> <strong>S</strong><em>E</em>", false)[0]
	want := []Run{
		{Text: "a "}, {Text: "bold", Bold: true}, {Text: " "}, {Text: "it", Italic: true},
		{Text: "2", Super: true}, {Text: "x", Sub: true}, {Text: " "},
		{Text: "S", Bold: true}, {Text: "E", Italic: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v", got)
	}
	// A style carried across a break applies to both lines.
	two := lines("<b>a<br>b</b>", false)
	if !two[0][0].Bold || !two[1][0].Bold {
		t.Errorf("bold lost across break: %#v", two)
	}
	if r := lines("</b>x", false)[0]; len(r) != 1 || r[0].Bold {
		t.Errorf("stray closer: %#v", r)
	}
}

func TestTextLines_LinkAndUnknownTags(t *testing.T) {
	got := lines(`see <a href="https://example.test/x?a=1&amp;b=2">docs</a> or <span class="q">plain</span> and a < b`, false)[0]
	want := []Run{
		{Text: "see "}, {Text: "docs", Href: "https://example.test/x?a=1&b=2"},
		{Text: " or plain and a < b"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v", got)
	}
}

func TestTextLines_EntityCodes(t *testing.T) {
	for raw, want := range map[string]string{
		"#quot;hi#quot;":      `"hi"`,
		"a #35; b":            "a # b",
		"love #9829;":         "love \u2665",
		"x &amp; y &lt;z&gt;": "x & y <z>",
		"&#35;":               "#",
		"&#9829;":             "\u2665",
		"#bogus; #;":          "#bogus; #;",
		"issue #12":           "issue #12",
	} {
		if got := (Text{Raw: raw}).Plain(); got != want {
			t.Errorf("%q -> %q, want %q", raw, got, want)
		}
	}
	// An escaped tag is text, not markup.
	if r := lines("&lt;b&gt;x", false)[0]; len(r) != 1 || r[0].Bold || r[0].Text != "<b>x" {
		t.Errorf("escaped tag: %#v", r)
	}
}

func TestTextLines_Markdown(t *testing.T) {
	got := lines("a **b** __c__ *d* _e_ f", true)[0]
	want := []Run{
		{Text: "a "}, {Text: "b", Bold: true}, {Text: " "}, {Text: "c", Bold: true}, {Text: " "},
		{Text: "d", Italic: true}, {Text: " "}, {Text: "e", Italic: true}, {Text: " f"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v", got)
	}
	if got := (Text{Raw: "snake_case_name and 2*3", Markdown: true}).Plain(); got != "snake_case_name and 2*3" {
		t.Errorf("literal delimiters eaten: %q", got)
	}
	if got := (Text{Raw: "a **b", Markdown: true}).Plain(); got != "a **b" {
		t.Errorf("unclosed opener must stay text: %q", got)
	}
	// Markdown delimiters mean nothing in a plain label.
	if got := (Text{Raw: "**b**"}).Plain(); got != "**b**" {
		t.Errorf("plain label parsed markdown: %q", got)
	}
	m := lines("one\n**two**<br>three", true)
	if len(m) != 3 || !m[1][0].Bold {
		t.Errorf("got %#v", m)
	}
}

func TestTextLines_UnknownTagTextKept(t *testing.T) {
	if got := (Text{Raw: "<u>under</u><foo bar='1'>kept</foo>"}).Plain(); got != "underkept" {
		t.Errorf("got %q", got)
	}
}
