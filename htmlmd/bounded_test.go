package htmlmd

import (
	"strings"
	"testing"
	"time"
)

// TestMalformedInputIsBounded gives Rewrite documents that are made to be slow: nothing is
// closed, or everything asks to be looked at again. Work that grows with the square of the
// length takes minutes at this size, and what grows with the length well under a second: the
// bound leaves room for a loaded machine.
func TestMalformedInputIsBounded(t *testing.T) {
	const size, bound = 64 << 10, 15 * time.Second
	many := func(s string) func(int) string {
		return func(size int) string { return strings.Repeat(s, size/len(s)) }
	}
	for _, c := range []struct {
		name string
		make func(size int) string
	}{
		{"unclosed folds", many("<details><summary>a</summary>\n\nb\n\n")},
		{"unclosed folds on one line", many("<details>")},
		{"unclosed folds and one end", func(n int) string { return strings.Repeat("<details>\n\nb\n\n", n/14) + "</details>\n" }},
		{"stray ends", many("</div>\n\n")},
		{"comments in a row", many("<!-- a --> <!-- b\n-->")},
		{"comments with text between", many("<!-- a --> <!-- b\n-->\n\nc\n\n")},
		{"a comment without an end", many("<!-- a --> <!-- b\n\n")},
		{"breaks", many("a<br>")},
		{"empty elements", many("<p></p>")},
		{"empty inline elements", func(n int) string { return "a " + strings.Repeat("<b></b>", n/7) }},
		{"open emphasis", func(n int) string { return "a " + strings.Repeat("<b>c", n/4) }},
		{"open lists", many("<ul><li>a")},
		{"lists in a list", func(n int) string { return "<ul><li>a</li>" + strings.Repeat("<ul><li>b</li></ul>", n/19) + "</ul>\n" }},
		{"joined cells", func(n int) string {
			return "<table><tr>" + strings.Repeat("<td colspan=100>a</td>", n/44) + "</tr>" + strings.Repeat("<tr><td>b</td></tr>", n/38) + "</table>\n"
		}},
		{"cells joined down", func(n int) string {
			return "<table><tr>" + strings.Repeat("<td rowspan=999999>a</td>", n/50) + "</tr>" + strings.Repeat("<tr><td>b</td></tr>", n/38) + "</table>\n"
		}},
		{"backticks", func(n int) string { return "<pre>" + strings.Repeat("`", n) + "</pre>\n" }},
		{"lines of a paragraph", many("a <b>b</b>\n")},
		{"a long table", func(n int) string {
			return "<table>\n" + strings.Repeat("<tr><td>a</td><td>b</td></tr>\n", n/30) + "</table>\n"
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			in := c.make(size)
			start := time.Now()
			Rewrite(in, Options{})
			if took := time.Since(start); took > bound {
				t.Errorf("%d KB took %v", len(in)>>10, took)
			}
		})
	}
}
