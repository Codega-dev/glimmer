package editors

import (
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
)

// caretAfter puts the caret right behind the first text of the document that holds mark.
func caretAfter(t *testing.T, e *Editor, mark string) {
	t.Helper()
	for _, l := range LeavesInOrder(e.Doc) {
		if i := strings.Index(l.Text(), mark); i >= 0 {
			e.Selection = collapsedSelection(Position{NodeID: l.NodeID(), Offset: len([]rune(l.Text()[:i+len(mark)]))})
			return
		}
	}
	t.Fatalf("no text %q in %q", mark, e.Source())
}

func putHTML(t *testing.T, text, html string) {
	t.Helper()
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
	if err := clipboard.SetClipboardHTML(text, html); err != nil {
		t.Fatal(err)
	}
}

// TestPasteHTML pastes at a caret and undoes it again.
func TestPasteHTML(t *testing.T) {
	tests := []struct{ name, src, after, html, want string }{
		{"a word goes into the line", "one two", "one", "<b>bold</b>", "one**bold** two"},
		{"a link in a sentence", "see here", "see", `<a href="https://example.com/a">this</a>`, "see[this](https://example.com/a) here"},
		{"a heading and text into an empty page", "", "", "<h2>Title</h2><p>Text</p>", "## Title\n\nText"},
		{"blocks part the paragraph", "left right", "left", "<h2>Title</h2><ul><li>a</li><li>b</li></ul>", "left\n\n## Title\n\n- a\n- b\n\n right"},
		{"the first paragraph goes on the line", "left right", "left", "<p><b>more</b></p><p>second</p>", "left**more**\n\nsecond\n\n right"},
		{"a list joins a list", "- one\n- two", "one", "<ul><li>a</li><li>b</li></ul>", "- one\n- a\n- b\n- two"},
		{"a list into an empty page", "", "", "<ol><li>a</li><li>b</li></ol>", "1. a\n2. b"},
		{"a table", "x", "x", "<table><tr><th>A</th><th>B</th></tr><tr><td>1</td><td>2</td></tr></table>", "x\n\n| A | B |\n| --- | --- |\n| 1 | 2 |"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newExploratoryEditor(t, tt.src)
			before := e.Source()
			if tt.after != "" {
				caretAfter(t, e, tt.after)
			}
			putHTML(t, "plain", tt.html)
			pressKey(e, core.KeyV, core.ModCtrl)
			if got := strings.TrimSpace(e.Source()); got != strings.TrimSpace(tt.want) {
				t.Errorf("source\n%s\nwant\n%s", got, tt.want)
			}
			assertCaretInDoc(t, e)
			pressKey(e, core.KeyZ, core.ModCtrl)
			if got := e.Source(); got != before {
				t.Errorf("after one undo\n%q\nwant\n%q", got, before)
			}
		})
	}
}

func assertCaretInDoc(t *testing.T, e *Editor) {
	t.Helper()
	l := FindNode(e.Doc, e.Selection.Focus.NodeID)
	if l == nil || !l.IsLeaf() || e.Selection.Focus.Offset > l.RuneCount() {
		t.Errorf("the caret %+v is in no text", e.Selection.Focus)
	}
}

// TestPasteHTML_KeepsLookBehindTheCaret cuts a bold run: both halves stay bold.
func TestPasteHTML_KeepsLookBehindTheCaret(t *testing.T) {
	e := newExploratoryEditor(t, "**strong**")
	caretAfter(t, e, "str")
	putHTML(t, "plain", "<h2>T</h2><p>x</p>")
	pressKey(e, core.KeyV, core.ModCtrl)
	if got, want := strings.TrimSpace(e.Source()), "**str**\n\n## T\n\nx\n\n**ong**"; got != want {
		t.Errorf("source\n%s\nwant\n%s", got, want)
	}
}

func TestPasteHTML_CodeTakesPlainText(t *testing.T) {
	e := newExploratoryEditor(t, "```\ncode\n```")
	caretAfter(t, e, "code")
	putHTML(t, " plain", "<h2>T</h2>")
	pressKey(e, core.KeyV, core.ModCtrl)
	if got := e.Source(); !strings.Contains(got, "code plain") || strings.Contains(got, "#") {
		t.Errorf("source %q", got)
	}
}

func TestPasteHTML_WhileSuggesting(t *testing.T) {
	e := newExploratoryEditor(t, "start")
	e.Author, e.Suggesting = "ann", true
	caretAfter(t, e, "start")
	putHTML(t, "plain", "<h2>Title</h2><p>Text</p>")
	pressKey(e, core.KeyV, core.ModCtrl)
	for _, l := range LeavesInOrder(e.Doc) {
		marks := suggestMarks(l)
		if s := l.Text(); (s == "Title" || s == "Text") && (len(marks) != 1 || marks[0].Kind != suggestIns || marks[0].By != "ann") {
			t.Errorf("%q is no insertion of ann: %+v", s, marks)
		}
	}
	if !strings.Contains(PlainTextFlavor{}.Serialize(e.Doc), "Title") {
		t.Error("the heading was not pasted")
	}
}

// fetched is an ImageImporter whose answers the test gives.
type fetched struct {
	done map[string]func(string, error)
}

func (f *fetched) ImportImage(src string, done func(string, error)) {
	if f.done == nil {
		f.done = map[string]func(string, error){}
	}
	f.done[src] = done
}

func TestPasteHTML_Pictures(t *testing.T) {
	raw := []byte("\x89PNG\r\n\x1a\nnot really a picture")
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)
	html := `<p>first</p><p><img src="https://example.com/a.png" alt="A"></p><p>second</p><p><img src="https://example.com/b.png"></p>` +
		`<table><tr><th>H</th></tr><tr><td>x</td></tr><tr><td><img src="https://example.com/a.png"></td></tr></table><p><img src="` + data + `" alt="D"></p>`

	e := newExploratoryEditor(t, "")
	host := &fetched{}
	var stored [][]byte
	e.ImageImporter = host
	e.OnInsertImage = func(data []byte, ext string) (string, error) {
		stored = append(stored, data)
		return "images/d." + ext, nil
	}
	putHTML(t, "plain", html)
	pressKey(e, core.KeyV, core.ModCtrl)
	if len(stored) != 1 || !slices.Equal(stored[0], raw) {
		t.Errorf("stored %q", stored)
	}
	if len(host.done) != 2 {
		t.Fatalf("asked for %d pictures, want each of the 2 once", len(host.done))
	}
	if got, want := e.ImageAddresses(), []string{"https://example.com/a.png", "https://example.com/b.png", "images/d.png"}; !slices.Equal(got, want) {
		t.Errorf("addresses %q, want %q", got, want)
	}
	host.done["https://example.com/a.png"]("images/a.png", nil)
	host.done["https://example.com/b.png"]("", errors.New("not found"))
	got := e.Source()
	if strings.Contains(got, "example.com") || strings.Contains(got, "data:") {
		t.Errorf("an address of another place stayed:\n%s", got)
	}
	if n := strings.Count(got, "](images/a.png)"); n != 2 {
		t.Errorf("the picture stands %d times, want in the text and in the cell:\n%s", n, got)
	}
	if !strings.Contains(got, "](images/d.png)") || !strings.Contains(got, "second") {
		t.Errorf("source\n%s", got)
	}
	pressKey(e, core.KeyZ, core.ModCtrl)
	if got := strings.TrimSpace(e.Source()); got != "" {
		t.Errorf("one undo left %q", got)
	}
	pressKey(e, core.KeyY, core.ModCtrl)
	if got := e.Source(); !strings.Contains(got, "second") {
		t.Errorf("redo gave %q", got)
	}
}

func TestPasteHTML_NoImporterKeepsNoForeignPicture(t *testing.T) {
	e := newExploratoryEditor(t, "")
	putHTML(t, "plain", `<p>text <img src="https://example.com/a.png"> more</p><h2>T</h2>`)
	pressKey(e, core.KeyV, core.ModCtrl)
	if got := e.Source(); strings.Contains(got, "example.com") || !strings.Contains(got, "more") {
		t.Errorf("source %q", got)
	}
}

// TestSettleImageAddress changes an address outside of a paste: undo does not bring
// the old one back.
func TestSettleImageAddress(t *testing.T) {
	e := newExploratoryEditor(t, "text\n\n![a](data:image/png;base64,AAAA)")
	caretAfter(t, e, "text")
	typeRunes(e, "!")
	if n := e.SettleImageAddress("data:image/png;base64,AAAA", "images/a.png"); n != 1 {
		t.Fatalf("changed %d images", n)
	}
	pressKey(e, core.KeyZ, core.ModCtrl)
	if got := e.Source(); !strings.Contains(got, "images/a.png") || strings.Contains(got, "text!") {
		t.Errorf("after undo %q", got)
	}
}

// TestCopyPasteStructure copies everything and pastes it into an empty page.
func TestCopyPasteStructure(t *testing.T) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
	for _, src := range []string{
		"# Title\n\nText with **bold** and a [link](/a/b.md).",
		"- one\n- two\n  - deep\n- three",
		"3. three\n4. four",
		"- [ ] open\n- [x] done",
		"> quoted\n>\n> twice",
		"```go\nfunc main() {}\n```\n\nafter",
		"| A | B |\n| --- | --- |\n| 1 | 2 |\n\n![pic](images/p.png)",
	} {
		from := newExploratoryEditor(t, src)
		want := from.Source()
		pressKey(from, core.KeyA, core.ModCtrl)
		pressKey(from, core.KeyC, core.ModCtrl)
		if html, ok := clipboard.GetClipboardHTML(); !ok || !strings.Contains(html, "<") {
			t.Errorf("no HTML beside the copy of %q", src)
		}
		to := newExploratoryEditor(t, "")
		pressKey(to, core.KeyV, core.ModCtrl)
		if got := to.Source(); strings.TrimSpace(got) != strings.TrimSpace(want) {
			t.Errorf("pasted\n%s\nwant\n%s", got, want)
		}
	}
}
