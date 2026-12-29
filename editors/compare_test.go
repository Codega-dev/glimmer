package editors_test

import (
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// comparison writes a compared document out: [-gone-] and {+new+} in the text,
// <-…-> and <+…+> around a block that is marked as a whole.
func comparison(t *testing.T, was, now string, o editors.ComparisonOptions) (string, int) {
	t.Helper()
	fl := editors.MarkdownFlavor{FrontMatter: true}
	doc, n := editors.Compare(fl, fl.Parse(was), fl.Parse(now), o)
	return strings.Join(editors.DescribeComparison(doc), "\n"), n
}

func TestCompare(t *testing.T) {
	for _, tc := range []struct {
		name, was, now, want string
		changes              int
	}{
		{"equal", "# A\n\nOne.\n", "# A\n\nOne.\n", "# A\nOne.", 0},
		{"a word", "Keep the sample cold.\n", "Keep the sample dry.\n", "Keep the sample [-cold-]{+dry+}.", 1},
		{"words beside each other are one change", "Use two small red cups now.\n", "Use two big blue cups now.\n", "Use two [-small red-]{+big blue+} cups now.", 1},
		{"formatting", "Keep it cold.\n", "Keep it **cold**.\n", "Keep it [-cold-]{+cold+}.", 1},
		{"code in text", "Run `a` or `b`.\n", "Run `a` or `c`.\n", "Run a or [-b-] {+c+}.", 1},
		{"a new paragraph", "One.\n\nThree.\n", "One.\n\nTwo.\n\nThree.\n", "One.\n{+Two.+}\nThree.", 1},
		{"a paragraph gone", "One.\n\nTwo.\n\nThree.\n", "One.\n\nThree.\n", "One.\n[-Two.-]\nThree.", 1},
		{"another paragraph in its place", "One.\n\nThe cat sat on the mat.\n", "One.\n\nEvery boat needs an anchor.\n", "One.\n[-The cat sat on the mat.-]\n{+Every boat needs an anchor.+}", 1},
		{"a heading's level", "# Tide\n", "## Tide\n", "# [-Tide-]\n## {+Tide+}", 1},
		{"a list item", "- one\n- two\n- three\n", "- one\n- two boats\n- three\n- four\n", "- one\n- two{+ boats+}\n- three\n- {+four+}", 2},
		{"a list inside a list", "- a\n  - b\n", "- a\n  - b\n  - c\n", "- a\n- - b\n- - {+c+}", 1},
		{"code by line", "```go\na\nb\n```\n", "```go\na\nc\n```\n", "```\n  a\n- b\n+ c\n```", 1},
		{"new code", "One.\n", "One.\n\n```\na\n```\n", "One.\n```\n+ a\n```", 1},
		{"a table by cell", "| a | b |\n| --- | --- |\n| one | two |\n| red | blue |\n", "| a | b |\n| --- | --- |\n| one | ten |\n| red | blue |\n| up | down |\n", "|one|[-two-]{+ten+}|\n|red|blue|\n|{+up+}|{+down+}|", 2},
		{"a table with other columns", "| a |\n| --- |\n| one |\n", "| a | b |\n| --- | --- |\n| one | two |\n", "<-table->\n<+table+>", 1},
		{"a picture", "One.\n\n![x](a.png)\n", "One.\n\n![x](b.png)\n", "One.\n<-image->\n<+image+>", 1},
		{"a picture in text", "See ![x](a.png) here now.\n", "See ![x](b.png) here now.\n", "See [-(image)-]{+(image)+} here now.", 1},
		{"a rule", "One.\n", "One.\n\n---\n", "One.\n<+thematic_break+>", 1},
		{"metadata", "---\ntitle: A\nowner: x\n---\nOne.\n", "---\ntitle: B\nowner: x\n---\nOne.\n", "```\n- title: A\n+ title: B\n```\nOne.", 1},
		{"a script without spaces", "潮汐表很重要。\n", "潮汐图很重要。\n", "潮汐[-表-]{+图+}很重要。", 1},
		{"from nothing", "", "# A\n\nOne.\n", "# {+A+}\n{+One.+}", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, n := comparison(t, tc.was, tc.now, editors.ComparisonOptions{})
			if got != tc.want || n != tc.changes {
				t.Errorf("%d changes:\n%s\nwant %d:\n%s", n, got, tc.changes, tc.want)
			}
		})
	}
}

func TestCompare_ChangesOnly(t *testing.T) {
	was := "# Harbour\n\na\n\nb\n\n## Boats\n\nc\n\nd\n\ne one two\n\nf\n\ng\n\nh\n"
	got, n := comparison(t, was, strings.Replace(was, "one two", "one three", 1), editors.ComparisonOptions{ChangesOnly: true})
	if want := "…\n## Boats\n…\nd\ne one [-two-]{+three+}\nf\n…"; got != want || n != 1 {
		t.Errorf("%d changes:\n%s\nwant\n%s", n, got, want)
	}
	if got, n := comparison(t, was, was, editors.ComparisonOptions{ChangesOnly: true}); got != "…" || n != 0 {
		t.Errorf("%d changes in the same text: %q", n, got)
	}
}

func TestShowComparison(t *testing.T) {
	e := editors.NewEditorFromSource("e", "x", editors.MarkdownFlavor{})
	defer e.Close()
	if n := e.ShowComparison("One two three.\n", "One ten three.\n", editors.ComparisonOptions{}); n != 1 {
		t.Errorf("%d changes, want 1", n)
	}
	if e.IsDirty() || len(e.Suggestions()) != 0 {
		t.Error("a comparison counts as an edit, or offers something to accept")
	}
	before := len(editors.LeavesInOrder(e.Doc))
	e.InsertText(editors.FirstPosition(e.Doc), "no")
	if len(editors.LeavesInOrder(e.Doc)) != before || strings.Contains(editors.LeavesInOrder(e.Doc)[0].Text(), "no") {
		t.Error("a comparison can be edited")
	}
}

// Every kind of change draws in the tones of a change, in both themes.
func TestShowComparison_Paints(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	table := func(cell string) string { return "| a |\n| --- |\n| " + cell + " |\n" }
	for _, th := range []*theme.Theme{themes.Light(), themes.Dark()} {
		theme.SetTheme(th)
		for name, v := range map[string][2]string{
			"text": {"aa bb cc", "aa dd cc"}, "code": {"```\na\nb\n```", "```\na\nc\n```"}, "rule": {"a\n\n---", "a"}, "table": {table("aa bb"), table("aa cc")},
			"picture": {"a b ![x](a.png)", "a b ![x](b.png)"},
		} {
			e := editors.NewEditorFromSource("e", "", editors.MarkdownFlavor{})
			e.SetVariant(theme.EditorPage)
			tinted := func() (red, green int) {
				e.Layout(render.Rect{W: 400, H: 300})
				s := canvas.NewCPUSurface(400, 300)
				render.DrawRoundedFilled(s, render.Rect{W: 400, H: 300}, 0, th.Tokens.Surface)
				e.Draw(s)
				for _, c := range e.Children() {
					c.Layout(c.Bounds())
					c.Draw(s)
				}
				img := s.Image()
				for y := range 300 {
					for x := range 400 {
						c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
						if int(c.R) > int(c.G)+8 && int(c.R) > int(c.B)+5 {
							red++
						}
						if int(c.G) > int(c.R)+8 && int(c.G) > int(c.B)+3 {
							green++
						}
					}
				}
				return red, green
			}
			e.ShowComparison(v[1], v[1], editors.ComparisonOptions{})
			r0, g0 := tinted()
			e.ShowComparison(v[0], v[1], editors.ComparisonOptions{})
			r1, g1 := tinted()
			if r1 < r0+20 || name != "rule" && g1 < g0+20 {
				t.Errorf("%s: red %d→%d, green %d→%d", name, r0, r1, g0, g1)
			}
			e.Close()
		}
	}
}
