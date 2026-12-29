package htmlmd

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func TestRewrite(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"break", "one<br>two <br/>\nthree<br>\n", "one\\\ntwo\\\nthree\n"},
		{"break in a list", "* a<br>b\n* c <br>\n", "* a\\\n  b\n* c\n"},
		{"break in a quote", "> a<br>b\n", "> a\\\n> b\n"},
		{"break before a marker", "a<br>- b<br>1. c\n", "a\\\n\\- b\\\n1\\. c\n"},
		{"breaks that part paragraphs", "a<br><br>b\n", "a\n\nb\n"},
		{"break in a cell", "| a |\n| --- |\n| x<br/>y<br> |\n", "| a |\n| --- |\n| x<br>y |\n"},
		{"break as a spacer", "a\n\n<br>\n<br>\n\nb\n", "a\n\nb\n"},
		{"break in a heading", "# a<br>b\n", "# a b\n"},
		{"emphasis", "a <b>bold </b>b <i>c</i> <del>d</del>\n", "a **bold** b *c* ~~d~~\n"},
		{"emphasis that markdown would not read", "a<b>(b)</b>c\n", "a(b)c\n"},
		{"code", "press <kbd>a_b</kbd>\n", "press `a_b`\n"},
		{"link", `<a href="https://x.test/?a=1&amp;b=2" target="_blank">to *it*</a>` + "\n", "[to *it*](https://x.test/?a=1&b=2)\n"},
		{"image", `see <img src="a b.png" alt="x [y]" width="50%">` + "\n", "see ![x \\[y\\]](<a b.png> \"width=400\")\n"},
		{"raised", "10<sup>-3</sup> m<sup>2</sup> H<sub>2</sub>O 4<sup>th</sup>\n", "10^-3 m² H₂O 4th\n"},
		{"text in angle brackets", "to <your name> at <some-host>\n", "to \\<your name> at \\<some-host>\n"},
		{"frame", `<div><iframe title="Film" src="https://x.test/v" width="640" height="360"></iframe></div>` + "\n", "![Film](https://x.test/v \"width=640 height=360\")\n"},
		{"frame with attributes run together", `<iframe name="Film"src="https://x.test/v"></iframe>` + "\n", "![Film](https://x.test/v)\n"},
		{"frame named by a link", "[Film](https://x.test/w)\n\n<iframe src=\"https://x.test/v\"></iframe>\n", "[Film](https://x.test/w)\n\n![Film](https://x.test/v)\n"},
		{"list", "<ul><li>a *b*</li><li>c<ol><li>d</li></ol></li></ul>\n", "- a \\*b\\*\n- c\n  1. d\n"},
		{"table", "<table><tr><th>a</th><th>b</th></tr><tr><td colspan=2>c|d</td></tr></table>\n", "| a | b |\n| --- | --- |\n| c\\|d | |\n"},
		{"table with a quote too many", "<table width=\"9\"\"><tr><th>a</th></tr></table>\n", "| a |\n| --- |\n"},
		{"preformatted", "<pre>\na &lt;b&gt;\n  c\n</pre>\n", "```\na <b>\n  c\n```\n"},
		{"fold with more after it", "<details><summary>More</summary>\n\ntext\n\n</details>\n\nafter\n", "**More**\n\ntext\n\nafter\n"},
		{"fold at the end", "## A\n\n<details><summary>More</summary>\n\ntext\n\n</details>\n", "## A\n\n### More\n\ntext\n"},
		{"fold that repeats its title", "<details><summary>More</summary>\n\n## More\n\ntext\n\n</details>\n", "## More\n\ntext\n"},
		{"fold without an end", "<details> <summary>More</summary>\n\n## More\n\ntext\n", "## More\n\ntext\n"},
		{"comment without an end", "<!-- a --> <!-- b\n\nc\n", "c\n"},
		{"comment behind a comment", "<!-- a --> <!-- b\n\n* c\n* d -->\n\ne\n", "e\n"},
		{"comment", "a <!-- b --> c\n\n<!-- d\n\ne -->\n\nf\n", "a c\n\nf\n"},
		{"start of a line that a tag hid", "<sup>3. x</sup>\n", "3\\. x\n"},
		{"front matter", "---\ntitle: a<br>b\n---\nc<br>d\n", "---\ntitle: a<br>b\n---\nc\\\nd\n"},
		{"code is left", "`<br>`\n\n```\n<div>\n```\n\n    <b>x</b>\n", "`<br>`\n\n```\n<div>\n```\n\n    <b>x</b>\n"},
		{"carriage returns", "a<br>b\r\n\r\nc\r\n", "a\\\r\nb\r\n\r\nc\r\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := Rewrite(c.in, Options{PageWidth: 800})
			if got.Text != c.want {
				t.Errorf("Rewrite(%q)\n got %q\nwant %q", c.in, got.Text, c.want)
			}
			if again := Rewrite(got.Text, Options{PageWidth: 800}); again.Text != got.Text {
				t.Errorf("a second run changes %q to %q", got.Text, again.Text)
			}
		})
	}
}

func TestChangesSayWhatWasLost(t *testing.T) {
	r := Rewrite("---\na: b\n---\n\n<u>x</u> <!-- y -->\n", Options{})
	if len(r.Changes) != 2 || r.Changes[0].Lost != "underline" || r.Changes[1].Old != "<!-- y -->" || r.Changes[1].Line != 5 {
		t.Errorf("Changes = %+v", r.Changes)
	}
}

// TestEveryEditIsAChange: a document that differs says why, a cell's idle break included.
func TestLinesOfTheDocument(t *testing.T) {
	r := Rewrite("---\n---\n<b>x</b>\n\n<!-- a --> <!-- b\n\nc -->\n\n<i>y</i>\n", Options{})
	var lines []int
	for _, c := range r.Changes {
		lines = append(lines, c.Line)
	}
	if want := []int{3, 5, 5, 9}; !slices.Equal(lines, want) {
		t.Errorf("lines %v, want %v: %+v", lines, want, r.Changes)
	}
}

func TestEveryEditIsAChange(t *testing.T) {
	for _, in := range []string{"| a |\n| --- |\n| x<br> |\n", "| a |\n| --- |\n| <br>x |\n", "a<br>\n", "<div>a</div>\n", "<x y>\n\nb\n"} {
		if r := Rewrite(in, Options{}); r.Text != in && len(r.Changes) == 0 {
			t.Errorf("%q became %q without a word", in, r.Text)
		}
	}
}

func TestElement(t *testing.T) {
	var got Element
	r := Rewrite("Click *Menu* (<span class=\"glyph\">menu</span>)\n", Options{Element: func(e Element) (string, bool) {
		got = e
		return "![Menu](icon:menu)", e.Name == "span"
	}})
	if r.Text != "Click *Menu* (![Menu](icon:menu))\n" {
		t.Errorf("Text = %q", r.Text)
	}
	if got.Attrs["class"] != "glyph" || got.Text != "menu" || got.Before != "Click *Menu* (" {
		t.Errorf("Element = %+v", got)
	}
}

// TestRandomDocuments holds the package's invariants against documents made of parts that
// meet in ways nobody writes on purpose.
func TestRandomDocuments(t *testing.T) {
	parts := []string{"word", " ", " ", "\n", "\n\n", "\n\n", "<br>", "<br/>", "<b>", "</b>", "<i>", "</i>", "**", "*", "`", "<div>", "</div>", "<ul>", "<li>", "</li>", "</ul>",
		"<table>", "<tr>", "<td>", "</td>", "</tr>", "</table>", "<details>", "<summary>", "</summary>", "</details>", "<!-- c -->", "- ", "1. ", "> ", "# ", "| a | b |\n| --- | --- |\n| c | d |\n",
		"```\n", "<pre>", "</pre>", "<a href=\"/x\">", "</a>", "<img src=\"y.png\">", "<iframe src=\"https://x.test/\"></iframe>", "<your name>", "&lt;", "\\", "    ", "<sup>2</sup>", "<p>", "</p>"}
	r := rand.New(rand.NewPCG(1, 2))
	bad := 0
	for range 8000 {
		var b strings.Builder
		for range 2 + r.IntN(14) {
			b.WriteString(parts[r.IntN(len(parts))])
		}
		in := b.String()
		once := Rewrite(in, Options{}).Text
		twice := Rewrite(once, Options{}).Text
		lost := strings.Count(in, "word") - strings.Count(once, "word")
		code := strings.Contains(in, "`") || strings.Contains(in, "    ") // see the package's comment
		if once != twice && !code || lost > 0 {
			if bad++; bad <= 6 {
				t.Errorf("%q\n once %q\ntwice %q (%d words lost)", in, once, twice, lost)
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d of 8000 documents", bad)
	}
}
