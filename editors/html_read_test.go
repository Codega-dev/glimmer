package editors

import (
	"strings"
	"testing"
)

func TestMarkdownFromHTML(t *testing.T) {
	const png = "data:image/png;base64,iVBORw0KGgo="
	for name, c := range map[string]struct{ in, want string }{
		"plain text is left to the plain paste": {`<meta charset='utf-8'><span style="color:red">just words</span>`, ""},
		"code from an editor is plain text":     {`<div style="font-family:Menlo,monospace;white-space:pre;"><div><span style="color:#569cd6">if</span> x {</div><div>    y()</div></div>`, ""},
		"headings and marks": {`<h1><b>Title</b></h1><p>Some <b>bold</b>, <em>slanted</em>, <s>struck</s> and <code>a_b</code> text.</p><h4>Deep<br>down</h4>`,
			"# Title\n\nSome **bold**, *slanted*, ~~struck~~ and `a_b` text.\n\n#### Deep down"},
		"white space as a page shows it":            {"<p>\n  one\n  <b> two </b>\tthree&nbsp;</p>\n<p> </p><p>four</p>", "one **two** three\n\nfour"},
		"a fragment between the marks of a browser": {`<html><body><!--StartFragment--><p>a <a href="https://a.test/x">link</a></p><!--EndFragment--></body></html>`, "a [link](https://a.test/x)"},
		"addresses that lead nowhere are text":      {`<p><a href="javascript:alert(1)">a</a> <a href="#x">b</a> <a href="file:///c:/x">c</a> <i>d</i></p>`, "a b c *d*"},
		"nested lists": {`<ul><li>one<ul><li>under</li></ul></li><li><p>two</p></li></ul><ol start="3"><li>three</li></ol>`,
			"- one\n  - under\n- two\n\n3. three"},
		"a list right inside a list, as Google Docs has it": {`<b style="font-weight:normal;" id="docs-internal-guid-1"><ul><li dir="ltr"><p><span style="font-weight:700">one</span></p></li><ul><li><p>under</p></li></ul><li><p>two</p></li></ul></b>`,
			"- **one**\n  - under\n- two"},
		"tasks": {`<ul class="contains-task-list"><li><input type="checkbox" checked> done</li><li><label><input type="checkbox"><span>open</span></label></li></ul>`,
			"- [x] done\n- [ ] open"},
		"quote, rule and breaks": {`<blockquote><p>said</p></blockquote><hr><p>a<br>b<br><br>c</p>`, "> said\n\n---\n\na\\\nb\n\nc"},
		"code": {`<pre class="language-go"><code>func f() {
	x()
}
</code></pre>`, "```go\nfunc f() {\n\tx()\n}\n```"},
		"table": {`<table><thead><tr><th><b>A</b></th><th>B|C</th></tr></thead><tbody><tr><td colspan="2"><p>one</p><p><b>two</b></p></td></tr><tr><td rowspan="2">x</td><td><ul><li>i</li><li>j</li></ul></td></tr><tr><td>y</td></tr></tbody></table>`,
			"| A | B\\|C |\n| --- | --- |\n| one<br>**two** |  |\n| x | • i<br>• j |\n|  | y |"},
		"a table around a mail is no table": {`<table><tr><td><h2>Hello</h2><p>there</p></td></tr></table>`, "## Hello\n\nthere"},
		"pictures": {`<p>Click <img src="` + png + `" alt="Edit"> now <img src="//cdn.test/a b.png" width="300"></p><img src="cid:1"><img src="file:///tmp/x.png"><img src="https://t.test/p.gif" width="1" height="1">`,
			"Click ![Edit](" + png + ") now ![](https://cdn.test/a%20b.png \"width=300\")"},
		"emoji drawn as pictures":     {`<p>Good <img src="https://mail.test/1f600.png" alt="😀"> <b>day</b></p>`, "Good 😀 **day**"},
		"a page's icon font":          {`<p><span class="material-icons" aria-label="Home">home</span> Start</p>`, "![Home](icon:home) Start"},
		"a frame opens as a card":     {`<p>See</p><iframe src="https://video.test/embed/1" title="A film"></iframe>`, "See\n\n![A film](https://video.test/embed/1)"},
		"what is not the page's text": {`<style>p{}</style><h2>Set up<a class="anchor" aria-hidden="true"><svg><path/></svg></a></h2><button>Copy</button><p style="display: none">no</p><p>yes</p>`, "## Set up\n\nyes"},
		"Word": {`<html xmlns:o="urn"><head><style>x</style></head><body>
<p class=MsoTitle><span>Plan<o:p></o:p></span></p>
<p class=MsoListParagraphCxSpFirst style='text-indent:-.25in;mso-list:l0 level1 lfo1'><![if !supportLists]><span style='font-family:Symbol'><span style='mso-list:Ignore'>·<span>&nbsp;&nbsp;</span></span></span><![endif]>one<o:p></o:p></p>
<p class=MsoListParagraphCxSpMiddle style='mso-list:l0 level2 lfo1'><![if !supportLists]><span><span style='mso-list:Ignore'>a)<span>&nbsp;</span></span></span><![endif]>under</p>
<p class=MsoListParagraphCxSpLast style='mso-list:l0 level1 lfo1'><![if !supportLists]><span><span style='mso-list:Ignore'>·<span>&nbsp;</span></span></span><![endif]>two</p>
<p class=MsoNormal>end</p></body></html>`, "# Plan\n\n- one\n  1. under\n- two\n\nend"},
		"characters that markdown would read": {`<h2>a * b_c</h2><p>1. not a list</p><p># nor a heading &lt;your name&gt;</p>`, "## a * b_c\n\n1\\. not a list\n\n\\# nor a heading \\<your name>"},
	} {
		t.Run(name, func(t *testing.T) {
			got := strings.TrimRight(MarkdownFromHTML(c.in), "\n")
			if got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
			if again := strings.TrimRight(MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(got)), "\n"); again != got {
				t.Errorf("opened again it is\n%s\nnot\n%s", again, got)
			}
		})
	}
}

func FuzzMarkdownFromHTML(f *testing.F) {
	f.Add(`<ul><li>a<table><tr><td>b|<td>c</table><pre>x</pre></li><ul><li></ul></ul><img src="data:,">`)
	f.Add(`<table><tr><td rowspan=9 colspan=9><h1><br></h1><th>` + "`" + `|\`)
	f.Add(`<p style="mso-list:l0 level3"><span style="mso-list:Ignore">1.</span>x<p style="mso-list:l0 level1"><span style="mso-list:Ignore">o</span>y`)
	f.Fuzz(func(t *testing.T, src string) {
		doc, _ := readHTML(src, MarkdownFlavor{})
		if doc == nil {
			return
		}
		once := MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(MarkdownFlavor{}.Serialize(doc)))
		if again := (MarkdownFlavor{}).Serialize(MarkdownFlavor{}.Parse(once)); again != once {
			t.Errorf("%q does not settle:\n%q\n%q", src, once, again)
		}
	})
}
