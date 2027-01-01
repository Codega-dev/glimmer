package editors

import (
	"bytes"
	"fmt"
	"html"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

// TestSaveKeepsWhatTheReaderSees saves many made-up documents and asks another
// reader, goldmark's own HTML, whether the page still says the same: every
// character with the marks and the link on it, every picture, every code span.
// It also checks that escapes and character references are still spelled as they
// were, and that a second save changes nothing.
func TestSaveKeepsWhatTheReaderSees(t *testing.T) {
	fl := MarkdownFlavor{}
	failed := 0
	for seed := range uint64(shortCount(3000, 400)) {
		src := randomPage(rand.New(rand.NewPCG(seed, 1)))
		saved := fl.Serialize(fl.Parse(src))
		was, is := readPage(t, src), readPage(t, saved)
		problem := ""
		switch {
		case !slices.Equal(was, is):
			problem = "the page changed: " + firstDifference(was, is)
		case fl.Serialize(fl.Parse(saved)) != saved:
			problem = "a second save changes it again"
		default:
			for _, s := range spellings(src) {
				if strings.Count(saved, s) < strings.Count(src, s) {
					problem = "lost the spelling " + s
				}
			}
		}
		if problem == "" {
			continue
		}
		t.Errorf("seed %d: %s\n  written: %q\n  saved:   %q", seed, problem, src, saved)
		if failed++; failed == 8 {
			t.Fatal("and maybe more")
		}
	}
}

// The cases a trial on real pages found, and those beside them.
func TestSaveLosesNothing(t *testing.T) {
	fl := MarkdownFlavor{}
	for _, src := range []string{
		"[![Pier](pier.png)](tides.md)",
		"[![Pier](pier.png \"width=40\")](tides.md \"Times\") and more",
		"See [the ![](icon:sailing) harbour **map**](map.md).",
		"**Bold ![Pier](pier.png) on**",
		"&nbsp;",
		"One&nbsp;boat &amp; two, &copy; &#8217;24 &shy;",
		"**Note**: the form `[a](b)` is a link",
		"**Note** [1], then `](`",
		`**Note** \[x](y)`,
		`A \- B \[c\] \*d\* 1\. e\_f \\ g`,
		`~~a \~ b~~ and \~ ~~c~~`,
		`C:\dir and C:\\dir\`,
		"<!--\nnote\n-->\n\nText",
		"<!-- note\n\n- more -->\n\nText",
		"<pre>\na\n\nb\n</pre>\n\nText",
		"- one\n\n  <!-- a\n\n  b -->\n\n- two",
		"~~[Tide](tides.md) *high*~~",
	} {
		saved := fl.Serialize(fl.Parse(src))
		if was, is := readPage(t, src), readPage(t, saved); !slices.Equal(was, is) {
			t.Errorf("%q is saved as %q: %s", src, saved, firstDifference(was, is))
		}
		// The last one is written with the marks inside the link.
		if saved != src && !strings.HasPrefix(src, "~~[") {
			t.Errorf("%q is saved as %q", src, saved)
		}
	}
}

// TestSaveKeepsReferencesInCells: a page's link definitions are not kept, so a
// cell has to take the address with it.
func TestSaveKeepsReferencesInCells(t *testing.T) {
	src := "| A | B |\n| --- | --- |\n" +
		"| ![][pier] and ![Boat][boat] | [tides][], [boat] and [the ![][pier]][tides] |\n" +
		"| [plain](x.md) `[boat]` | **[a\\|b][pipe]** [none] |\n\n" +
		"[pier]: <images/old pier.png>\n[boat]: boat.png \"A \\\"boat\\\"\"\n[tides]: tides.md\n[pipe]: x.md?a|b\n"
	fl := MarkdownFlavor{}
	saved := fl.Serialize(fl.Parse(src))
	if was, is := readPage(t, src), readPage(t, saved); !slices.Equal(was, is) {
		t.Errorf("saved as\n%s\n%s", saved, firstDifference(was, is))
	}
	if again := fl.Serialize(fl.Parse(saved)); again != saved {
		t.Errorf("a second save changes it again:\n%s\n%s", saved, again)
	}
}

// The parts pages are made of. None of them means something else beside
// another, so what goldmark reads is what was meant.
var (
	pageWords = []string{"anchor", "tide", "Moor the boat", "x", "12", "rope, line", "a_b", "über", "2 * 3", "C:\\dir"}
	pageSpell = []string{
		`\-`, `\[`, `\]`, `\*`, `\_`, `\\`, "\\`", `\&`, `\#`, `\<`, `\(`, `\!`, `\.`, `\|`,
		`&nbsp;`, `&amp;`, `&lt;`, `&copy;`, `&#8217;`, `&#x2014;`, `&shy;`, `&#10;`, `&hearts;`,
	}
	pageCode = []string{"`go`", "`[a](b)`", "`](`", "`a \\- b`", "``a ` b``", "`&amp;`", "`**`"}
	pagePics = []string{"![Pier](pier.png)", `![](a%20b.png "width=40")`, `![Boat \[old\]](boat.png "A \"boat\"")`}
	pageHTML = []string{"<kbd>K</kbd>", `<a id="x">`, "<!-- [n](o) -->"}
	pageURLs = []string{"tides.md", "https://example.test/a?b=1&c=2", "#top", `tides.md "Times"`}
)

func pick(r *rand.Rand, of []string) string { return of[r.IntN(len(of))] }

func randomInline(r *rand.Rand, depth int, marks string) string {
	var parts []string
	for range 1 + r.IntN(4) {
		n := r.IntN(12)
		switch {
		case n < 3:
			parts = append(parts, pick(r, pageWords))
		case n < 5:
			parts = append(parts, pick(r, pageWords)+pick(r, pageSpell)+pick(r, pageWords))
		case n == 5:
			parts = append(parts, pick(r, pageSpell))
		case n == 6:
			parts = append(parts, pick(r, pageCode))
		case n == 7:
			parts = append(parts, pick(r, pagePics))
		case n == 8:
			parts = append(parts, pick(r, pageHTML))
		case n == 9 && depth > 0 && !strings.Contains(marks, "["):
			parts = append(parts, "["+randomInline(r, depth-1, marks+"[")+"]("+pick(r, pageURLs)+")")
		case depth > 0:
			m := pick(r, []string{"**", "*", "~~"})
			if strings.Contains(marks, m) || strings.HasSuffix(marks, "*") {
				continue
			}
			parts = append(parts, m+randomInline(r, depth-1, marks+m)+m)
		}
	}
	if len(parts) == 0 {
		return pick(r, pageWords)
	}
	return strings.Join(parts, " ")
}

func randomPage(r *rand.Rand) string {
	var blocks []string
	for range 1 + r.IntN(3) {
		text := randomInline(r, 2, "")
		if r.IntN(4) == 0 {
			text += "\\\nAnd " + randomInline(r, 1, "")
		}
		switch r.IntN(5) {
		case 0:
			text = "- " + strings.ReplaceAll(text, "\n", "\n  ") + "\n- " + randomInline(r, 1, "")
		case 1:
			text = "> " + strings.ReplaceAll(text, "\n", "\n> ")
		case 2:
			text = "### " + strings.ReplaceAll(text, "\\\n", " ")
		}
		if r.IntN(8) == 0 {
			text = "<!-- " + pick(r, pageWords) + "\n\n- " + pick(r, pageWords) + " -->"
		}
		blocks = append(blocks, text)
	}
	return strings.Join(blocks, "\n\n")
}

var pageSpelling = regexp.MustCompile(`&#?[0-9A-Za-z]+;`)

// spellings lists the character references of a page: goldmark shows most of
// them as the character they stand for, so the HTML does not tell.
func spellings(src string) []string { return pageSpelling.FindAllString(src, -1) }

var (
	seenPage = goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(gmhtml.WithUnsafe()))
	seenTag  = regexp.MustCompile(`(?s)<!--.*?-->|</?([a-z][a-z0-9]*)[^>]*>|&[#0-9A-Za-z]+;|.`)
)

// readPage is a page as goldmark reads it: one entry for each character, picture or
// piece of inline HTML, with the marks and the link around it in one order
// however they are nested, since a save may nest them another way.
func readPage(t *testing.T, src string) []string {
	t.Helper()
	var b bytes.Buffer
	if err := seenPage.Convert([]byte(src), &b); err != nil {
		t.Fatal(err)
	}
	var out, open []string
	for _, m := range seenTag.FindAllStringSubmatch(strings.Join(strings.Fields(b.String()), " "), -1) {
		s, tag := m[0], m[1]
		switch tag {
		case "strong", "em", "del", "a", "code", "li", "blockquote", "h3", "p", "ul":
			if strings.HasPrefix(s, "</") {
				for i := len(open) - 1; i >= 0; i-- {
					if strings.HasPrefix(open[i], "<"+tag) {
						open = slices.Delete(open, i, i+1)
						break
					}
				}
				continue
			}
			if tag != "a" || strings.Contains(s, "href") {
				open = append(open, s)
				continue
			}
		}
		if strings.HasPrefix(s, "&") {
			s = html.UnescapeString(s)
		}
		if strings.TrimSpace(s) == "" && s != "\u00a0" {
			continue // where white space goes around a mark is the writer's business
		}
		around := slices.Clone(open)
		if s == "<br>" {
			around = nil
		}
		slices.Sort(around)
		out = append(out, fmt.Sprint(s, " ", slices.Compact(around)))
	}
	return out
}

func firstDifference(a, b []string) string {
	for i := range a {
		if i >= len(b) {
			return fmt.Sprintf("%q is gone", a[i])
		}
		if a[i] != b[i] {
			return fmt.Sprintf("%q is now %q", a[i], b[i])
		}
	}
	return fmt.Sprintf("%q is new", b[len(a)])
}
