package editors

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

const primary = core.KeyControl

// shows is the text on the page.
func (p *person) shows(want string) {
	p.t.Helper()
	all := Range{Anchor: FirstPosition(p.e.Doc), Focus: LastPosition(p.e.Doc)}
	if got := p.e.textIn(all); got != want {
		p.t.Errorf("the page shows %q, want %q", got, want)
	}
}

func TestEscapesShowTheirCharacter(t *testing.T) {
	const src = `1\. Low\-tide at 4&nbsp;pm \[old\] \*x\* \& C:\dir &copy; &shy;`
	p := readMarkdown(t, src, 600, 100)
	p.shows("1. Low-tide at 4\u00a0pm [old] *x* & C:\\dir © &shy;")
	p.source(src)
	p.press(1, core.KeyEnd)
	p.write("!")
	p.source(src + "!")
}

// One press is one character, both ways, and with shift.
func TestCaretBesideAnEscape(t *testing.T) {
	p := readMarkdown(t, `a\-b\*\*c`, 300, 80)
	p.press(1, core.KeyHome)
	for _, want := range []string{"a", "a-", "a-b", "a-b*", "a-b**", "a-b**c", "a-b**c"} {
		p.press(1, core.KeyArrowRight)
		if got := p.before(); got != want {
			t.Fatalf("right: the caret is behind %q, want %q", got, want)
		}
	}
	for _, want := range []string{"a-b**", "a-b*", "a-b", "a-", "a", "", ""} {
		p.press(1, core.KeyArrowLeft)
		if got := p.before(); got != want {
			t.Fatalf("left: the caret is behind %q, want %q", got, want)
		}
	}
	p.press(3, core.KeyShift, core.KeyArrowRight)
	if got := p.e.selectedText(); got != "a-b" {
		t.Errorf("three presses with shift select %q", got)
	}
	// Bold still has its own stop on each side, where typing is bold or not.
	p = readMarkdown(t, `a**b**c`, 300, 80)
	p.press(1, core.KeyHome)
	p.press(2, core.KeyArrowRight)
	if p.before() != "a" {
		t.Errorf("two presses at a bold word went behind %q", p.before())
	}
}

func TestTypingBesideAnEscape(t *testing.T) {
	for _, c := range []struct {
		name string
		do   func(p *person)
		want string
	}{
		{"before it", func(p *person) { p.click(p.place("low"), 1); p.write("er ") }, `lower \-tide`},
		{"behind it", func(p *person) { p.click(p.place("low-"), 1); p.write("ish") }, `low\-ishtide`},
		{"delete it from behind", func(p *person) { p.click(p.place("low-"), 1); p.press(1, core.KeyBackspace) }, `lowtide`},
		{"delete it from before", func(p *person) { p.click(p.place("low"), 1); p.press(1, core.KeyDelete) }, `lowtide`},
		{"replace it", func(p *person) {
			p.drag(p.place("low"), p.place("low-"))
			p.write("+")
		}, `low+tide`},
		{"a new line behind it", func(p *person) { p.click(p.place("low-"), 1); p.press(1, core.KeyEnter) }, "low\\-\n\ntide"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := readMarkdown(t, `low\-tide`, 300, 100)
			c.do(p)
			p.source(c.want)
			p.press(4, primary, core.KeyZ)
			p.source(`low\-tide`)
		})
	}
}

// What is typed is text, and stays what was typed.
func TestTypedBackslashIsABackslash(t *testing.T) {
	p := readMarkdown(t, "x", 300, 80)
	p.press(1, core.KeyEnd)
	p.write(` \- &amp; C:\dir\`)
	p.shows(`x \- &amp; C:\dir\`)
	p.source(`x \\- \&amp; C:\dir\`)
	q := readMarkdown(t, p.e.Source(), 300, 80)
	q.shows(`x \- &amp; C:\dir\`)
}

func TestCopyOfAnEscape(t *testing.T) {
	p := readMarkdown(t, `See low\-tide **now\!** [a\_b](x.md) and`, 500, 80)
	p.click(p.place("See lo"), 2)
	if got := p.e.selectedText(); got != "low" {
		t.Errorf("a double-click selects %q", got)
	}
	// Text as it shows, into any program.
	p.drag(p.place("See "), p.place("See low-tide"))
	p.press(1, primary, core.KeyC)
	p.copied("low-tide")
	p.press(1, core.KeyEnd)
	p.write(" ")
	p.press(1, primary, core.KeyV)
	p.source(`See low\-tide **now\!** [a\_b](x.md) and low-tide`)

	// With marks it is source, whose escapes are read when it comes back.
	p.drag(p.place("See low"), p.place("See low-tide now!"))
	p.press(1, primary, core.KeyC)
	p.copied(`\-tide **now\!**`)
	p.press(1, core.KeyEnd)
	p.press(1, primary, core.KeyV)
	p.shows(`See low-tide now! a_b and low-tide-tide **now!**`)

	// Backslashes from elsewhere are part of the text.
	p = readMarkdown(t, "Go to ", 500, 80)
	p.press(1, core.KeyEnd)
	_ = clipboard.SetClipboard(`\\server\_share`)
	p.press(1, primary, core.KeyV)
	p.shows(`Go to\\server\_share`)
	p.source(`Go to\\\server\\\_share`)
}

func TestReadCopied(t *testing.T) {
	for in, want := range map[string]string{
		"a\\-b `a\\-b` \\`c\\-`":   "a-b `a\\-b` `c-`",
		"``a ` \\-`` \\- `open\\-": "``a ` \\-`` - `open-",
		`&nbsp;&copy;\\x`:          "\u00a0©\\x",
	} {
		if got := readCopied(in); got != want {
			t.Errorf("readCopied(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFindAcrossAnEscape(t *testing.T) {
	p := readMarkdown(t, `low\-tide and LOW\-TIDE, lowtide`, 500, 200)
	p.press(1, primary, core.KeyF)
	p.write("low-tide")
	if n := len(p.e.find.Matches); n != 2 {
		t.Fatalf("%d matches, want 2", n)
	}
	if got := p.e.selectedText(); got != "low-tide" {
		t.Errorf("the match selected is %q", got)
	}
	p.e.find.Replace = "ebb"
	p.e.replaceAll()
	p.source("ebb and ebb, lowtide")
	if n := CountWords(readMarkdown(t, `ti\_de a\-b`, 100, 50).e.Doc); n != 4 {
		t.Errorf("%d words, want 4", n)
	}
}

// A picture in a link opens it, as the link's text does.
func TestLinkedPictureOpens(t *testing.T) {
	fl := MarkdownFlavor{OnLoadImage: func(string) image.Image { return image.NewRGBA(image.Rect(0, 0, 60, 40)) }}
	e := NewEditorFromSource("e", `[![Pier](pier.png)](tides.md)`, fl)
	p := newPerson(t, e, 300, 100)
	var opened []string
	defer e.SubscribeLinkActivated(func(l core.LinkTarget) { opened = append(opened, l.Href) })()
	on := render.Point{X: 90, Y: 65}

	p.click(on, 1)
	if len(opened) != 0 || e.selectedEmbedID == "" {
		t.Errorf("a click while editing opened %q and selected %q; it selects the picture", opened, e.selectedEmbedID)
	}
	p.in.SetKey(primary, true)
	p.click(on, 1)
	p.in.SetKey(primary, false)
	p.frame()
	e.SetEditable(false)
	p.click(on, 1)
	if len(opened) != 2 || opened[0] != "tides.md" || opened[1] != "tides.md" {
		t.Errorf("opened %q, want tides.md with the command key, and with a plain click when reading", opened)
	}
}
