package editors

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestPasteIsBounded pastes HTML that asks for far more than its length, or that is only
// long. Work that grows with the square of the length takes minutes at these sizes; the
// bound leaves room for a loaded machine. What is pasted has to be there in some form:
// structured, or as the plain text.
func TestPasteIsBounded(t *testing.T) {
	const bound = 20 * time.Second
	many := strings.Repeat
	numbered := func(n int, format string) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, format, i)
		}
		return b.String()
	}
	for _, c := range []struct {
		name, html string
		plain      bool // too large to keep its structure
	}{
		{"joined cells", "<table><tr>" + many("<td colspan=100>a</td>", 700) + "</tr>" + many("<tr><td>b</td></tr>", 200) + "</table>", true},
		{"many joined cells", "<table><tr>" + many("<td colspan=100>a</td>", 20000) + "</tr>" + many("<tr><td>b</td></tr>", 20000) + "</table>", true},
		{"cells joined down", "<table><tr>" + many("<td rowspan=999999>a</td>", 4000) + "</tr>" + many("<tr><td>b</td></tr>", 4000) + "</table>", true},
		{"open formatting", numbered(400, "<b id=%d>") + many("<p>x</p>", 100000), true},
		{"text parted by stray tags", "<b>x</b>" + many("a</x>", 200000), true},
		{"elements in each other", many("<div>", 100000) + "<b>x</b>", true},
		{"a hundred thousand paragraphs", many("<p>a</p>", 100000) + "<b>x</b>", true},
		{"an article", many("<h2>a</h2><p>some <b>bold</b> text</p>", 1500), false},
		{"a sheet", "<table>" + many("<tr>"+many("<td>1</td>", 10)+"</tr>", 1500) + "</table>", false},
		{"pieces of one line", "<b>x</b>" + many("<span>word </span>", 10000), false},
		{"signs", "<h2>x</h2><p>" + many("*[_`|(&amp;", 2000) + "</p>", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newExploratoryEditor(t, "")
			e.Layout(render.Rect{W: 600, H: 400})
			told := 0
			e.SubscribeChanged(func(string) { told++ })
			putHTML(t, "the plain text", c.html)
			start := time.Now()
			pressKey(e, core.KeyV, core.ModCtrl)
			if took := time.Since(start); took > bound {
				t.Errorf("%d KB took %v", len(c.html)>>10, took)
			}
			if plain := strings.TrimSpace(e.Source()) == "the plain text"; plain != c.plain {
				t.Errorf("pasted as plain text: %v, want %v", plain, c.plain)
			}
			if told != 1 {
				t.Errorf("one paste was told of %d times", told)
			}
			if !e.Undo() || strings.TrimSpace(e.Source()) != "" {
				t.Errorf("one undo leaves %.60q", e.Source())
			}
		})
	}
}
