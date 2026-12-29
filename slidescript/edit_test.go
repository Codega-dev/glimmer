package slidescript

import (
	"fmt"
	"strings"
	"testing"
)

const two = `---
title: Deck
---

---
title: One
---
# First

Alpha.

---
title: Two
---
# Second

Beta.

:::node x=10% y=20% width=25%
Hi
:::
`

func titles(t *testing.T, src string) []string {
	t.Helper()
	var out []string
	for _, s := range parse(t, src).Slides {
		out = append(out, s.Config.Title)
	}
	return out
}

func TestInsertAndDeleteElement(t *testing.T) {
	out, index := InsertElement(two, 0, KindNode)
	eq(t, index, 0)
	d := parse(t, out)
	eq(t, []int{len(d.Slides[0].Nodes), len(d.Slides[1].Nodes)}, []int{1, 1})
	removed := DeleteElement(out, 0, KindNode, 0)
	d = parse(t, removed)
	eq(t, len(d.Slides[0].Nodes), 0)
	eq(t, d.Slides[1].Nodes[0].Body, "Hi")
	for _, k := range []Kind{KindRegion, KindSpotlight} {
		out, index := InsertElement(two, 1, k)
		eq(t, index, 0)
		eq(t, len(Locate(out).Slides[1].Elements), 2)
	}
	_, index = InsertElement(two, 1, KindNode)
	eq(t, index, 1)
	out, index = InsertElement(two, 9, KindNode)
	eq(t, out, two)
	eq(t, index, -1)
}

func TestDeleteTheOnlyContent(t *testing.T) {
	for _, src := range []string{
		one(":::spotlight x=1% y=2%\n:::\n"),
		"---\ntitle: D\n---\n\n---\nbackground: a.png\n---\n:::node x=1%\nHi\n:::\n",
	} {
		e := Locate(src).Slides[0].Elements[0]
		eq(t, DeleteElement(src, 0, e.Kind, 0), src)
	}
	img := one("![x](a.png)\n")
	eq(t, DeleteImage(img, 0, 0), img)
	col := one("|| Solo\nText.\n")
	eq(t, DeleteColumn(col, 0, 0), col)
}

func TestSlideSpans(t *testing.T) {
	spans := SlideSpans(two)
	eq(t, len(spans), 2)
	first := at(two, spans[0])
	if !strings.Contains(first, "title: One") || strings.Contains(first, "title: Two") ||
		!strings.Contains(at(two, spans[1]), "title: Two") {
		t.Error(spans)
	}
}

func TestSlideEdits(t *testing.T) {
	eq(t, titles(t, MoveSlide(two, 0, 1)), []string{"Two", "One"})
	eq(t, titles(t, DuplicateSlide(two, 0)), []string{"One", "One", "Two"})
	eq(t, titles(t, DuplicateSlide(two, 1)), []string{"One", "Two", "Two"})
	eq(t, titles(t, DeleteSlide(two, 1)), []string{"One"})
	eq(t, titles(t, InsertSlide(two, 0)), []string{"One", "New Slide", "Two"})
	eq(t, titles(t, InsertSlide(two, 1)), []string{"One", "Two", "New Slide"})

	three := two + "---\ntitle: Three\n---\n# Third\n\nThird body.\n"
	eq(t, titles(t, MoveSlide(three, 0, 2)), []string{"Two", "Three", "One"})
	eq(t, titles(t, MoveSlide(three, 2, 0)), []string{"Three", "One", "Two"})
	eq(t, titles(t, MoveSlide(three, 1, 2)), []string{"One", "Three", "Two"})
	eq(t, MoveSlide(three, 1, 1), three)
	eq(t, MoveSlide(three, 1, 9), three)

	single := "---\ntitle: Deck\n---\n\n---\ntitle: Only\n---\n# Only\n"
	eq(t, DeleteSlide(single, 0), single)
	eq(t, InsertSlide(single, 4), single)
}

func TestSlideEditsWithoutFinalNewline(t *testing.T) {
	src := strings.TrimSuffix(two, "\n")
	for _, out := range []string{MoveSlide(src, 0, 1), MoveSlide(src, 1, 0), DuplicateSlide(src, 1), InsertSlide(src, 1)} {
		if strings.Contains(out, ".---") || strings.Contains(out, ":::---") {
			t.Errorf("%q", out)
		}
		parse(t, out)
	}
	eq(t, titles(t, MoveSlide(src, 0, 1)), []string{"Two", "One"})
	eq(t, titles(t, DuplicateSlide(src, 1)), []string{"One", "Two", "Two"})
	eq(t, titles(t, InsertSlide(src, 1)), []string{"One", "Two", "New Slide"})
}

// A first slide with no config shares its "---" line with the deck block.
func TestSlideEditsOnASlideWithoutConfig(t *testing.T) {
	for _, first := range []string{"Hello", "Note: this is text\n\nmore: [", "Note: looks like config"} {
		src := "---\ntitle: D\n---\n" + first + "\n---\ntitle: B\n---\nb\n"
		check := func(name, out string, want ...string) {
			t.Helper()
			var got []string
			for _, s := range parse(t, out).Slides {
				got = append(got, s.Lead)
			}
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("%s of %q: leads %q\n%s", name, first, got, out)
			}
		}
		check("delete", DeleteSlide(src, 0), "b")
		check("move", MoveSlide(src, 0, 1), "b", first)
		check("move up", MoveSlide(src, 1, 0), "b", first)
		check("duplicate", DuplicateSlide(src, 0), first, first, "b")
		check("insert", InsertSlide(src, 0), first, "New slide content.", "b")

		out := SetSlideConfig(src, 0, "align", "center")
		check("config", out, first, "b")
		eq(t, parse(t, out).Slides[0].Config.Align, "center")
		out = SetSpeakerNotes(src, 0, "Say hello")
		check("speaker", out, first, "b")
		eq(t, parse(t, out).Slides[0].Config.Speaker, "Say hello")
		eq(t, SetSlideConfig(src, 0, "align", ""), src)
	}
}

func TestInsertColumn(t *testing.T) {
	eq(t, headings(parse(t, InsertColumn(two, 0)).Slides[0]), []string{"New column"})
}

func TestSetSlideConfig(t *testing.T) {
	eq(t, SetSlideConfig(two, 0, "title", "Renamed"), strings.Replace(two, "title: One", "title: Renamed", 1))
	out := SetSlideConfig(two, 0, "title", "")
	eq(t, parse(t, out).Slides[0].Config.Title, "")
	if strings.Contains(out, "title: One") {
		t.Error(out)
	}
	d := parse(t, SetSlideConfig(two, 0, "align", "center"))
	eq(t, []string{d.Slides[0].Config.Align, d.Slides[1].Config.Title}, []string{"center", "Two"})
}

// Whatever is typed into a field comes back from the parser.
func TestSetSlideConfigKeepsAnyValue(t *testing.T) {
	long := strings.Repeat("long words ", 20) + "end: #1"
	for _, v := range []string{"#f4f4f4", "Results: Q3", "a # b", "[draft]", "\"quoted\"", "'x", "- dash", "null", "true",
		"3", "*star", "&amp", "{a}", "| pipe", "> gt", "%pc", "@at", "back\\slash \"q\": 1", "tab\there", "é: ü 🚀", long} {
		for _, out := range []string{
			SetSlideConfig(two, 0, "title", v),
			SetSlideConfig(SetSlideConfig(two, 0, "title", ""), 0, "title", v),
		} {
			d := parse(t, out)
			eq(t, len(d.Slides), 2)
			eq(t, d.Slides[0].Config.Title, v)
		}
		eq(t, parse(t, SetDeckKey(two, "title", v)).Config.Title, v)
		eq(t, parse(t, SetSpeakerNotes(two, 0, v)).Slides[0].Config.Speaker, v)
	}
}

func TestSetKeyOverAContinuedValue(t *testing.T) {
	src := "---\ndescription: >\n  folded\n\n  text\nlang: en\n---\nx\n"
	eq(t, SetDeckKey(src, "description", "new"), "---\ndescription: new\nlang: en\n---\nx\n")
	eq(t, SetDeckKey(src, "description", ""), "---\nlang: en\n---\nx\n")
	eq(t, SetDeckKey("---\ntitle:\n---\n", "title", "T"), "---\ntitle: T\n---\n")
}

// A two-column slide whose second column is interrupted by a fence: the case
// that makes column edits work in whole lines.
const cols = `---
title: Deck
---

---
title: One
---
|| Left
Alpha.

|| Right
Beta.

:::node x=10% y=20% width=25%
Hi
:::

---
title: Two
---
# Second
`

func colsOf(t *testing.T, src string) []string { return headings(parse(t, src).Slides[0]) }

func TestDeleteColumn(t *testing.T) {
	d := parse(t, DeleteColumn(cols, 0, 0))
	eq(t, headings(d.Slides[0]), []string{"Right"})
	eq(t, d.Slides[0].Columns[0].Body, "Beta.")
	eq(t, []any{len(d.Slides[0].Nodes), d.Slides[1].Config.Title}, []any{1, "Two"})
	d = parse(t, DeleteColumn(cols, 0, 1))
	eq(t, headings(d.Slides[0]), []string{"Left"})
	eq(t, d.Slides[0].Nodes[0].Body, "Hi")

	bare := one("|| Solo\nText.\n")
	eq(t, DeleteColumn(bare, 0, 0), bare)
	eq(t, DeleteColumn(cols, 0, 5), cols)
}

func TestMoveColumn(t *testing.T) {
	down := MoveColumn(cols, 0, 0, 1)
	eq(t, colsOf(t, down), []string{"Right", "Left"})
	eq(t, parse(t, down).Slides[0].Columns[0].Body, "Beta.")
	up := MoveColumn(cols, 0, 1, 0)
	eq(t, colsOf(t, up), []string{"Right", "Left"})
	eq(t, colsOf(t, MoveColumn(down, 0, 1, 0)), []string{"Left", "Right"})
	d := parse(t, up)
	eq(t, []any{len(d.Slides[0].Nodes), d.Slides[1].Config.Title}, []any{1, "Two"})
	eq(t, MoveColumn(cols, 0, 1, 1), cols)

	t.Run("headingless column", func(t *testing.T) {
		src := one("||\nAlpha.\n\n|| Right\nBeta.\n")
		got := parse(t, MoveColumn(src, 0, 0, 1)).Slides[0].Columns
		eq(t, got, []Column{{"Right", 3, "Beta."}, {"", 0, "Alpha."}})
	})
	t.Run("lead and other slides, and back", func(t *testing.T) {
		src := "---\ntitle: D\n---\n\n---\ntitle: One\n---\nAlpha.\n\n---\ntitle: Two\n---\n|| X\nXx.\n\n|| Y\nYy.\n"
		moved := MoveColumn(src, 1, 0, 1)
		d := parse(t, moved)
		eq(t, headings(d.Slides[1]), []string{"Y", "X"})
		eq(t, []any{len(d.Slides[0].Columns), d.Slides[0].Lead}, []any{0, "Alpha."})
		eq(t, MoveColumn(moved, 1, 1, 0), src)
	})
}

func TestInsertSlideHeading(t *testing.T) {
	out := InsertSlideHeading(cols, 0, "One")
	s := parse(t, out).Slides[0]
	eq(t, []any{s.Lead, s.Columns[0].Body, len(s.Nodes), s.Config.Title}, []any{"# One", "Alpha.", 1, "One"})
	eq(t, headings(s), []string{"Left", "Right"})
	eq(t, out, strings.Replace(cols, "|| Left", "# One\n\n|| Left", 1))

	src := "---\ntitle: D\n---\n\n---\nalign: left\n---\nAlpha.\n"
	eq(t, parse(t, InsertSlideHeading(src, 0, "  ")).Slides[0].Lead, "# Heading\n\nAlpha.")
	eq(t, parse(t, InsertSlideHeading(cols, 0, "Two\nlines")).Slides[0].Lead, "# Two lines")
}

func levels(t *testing.T, src string) []string {
	t.Helper()
	var out []string
	for _, c := range parse(t, src).Slides[0].Columns {
		out = append(out, fmt.Sprintf("%d %s", c.Level, c.Heading))
	}
	return out
}

func TestSetColumnHeading(t *testing.T) {
	src := one("||\nAlpha.\n\n|| Right\nBeta.\n")
	eq(t, SetColumnHeading(src, 0, 0, "Left"), one("|| ### Left\nAlpha.\n\n|| Right\nBeta.\n"))

	h2 := strings.Replace(cols, "|| Left", "|| ## Left", 1)
	eq(t, levels(t, SetColumnHeading(h2, 0, 0, "Renamed")), []string{"2 Renamed", "3 Right"})

	out := SetColumnHeading(cols, 0, 0, "")
	eq(t, out, strings.Replace(cols, "|| Left", "||", 1))
	d := parse(t, out)
	eq(t, []any{d.Slides[0].Columns[0].Body, len(d.Slides[0].Nodes), d.Slides[1].Config.Title}, []any{"Alpha.", 1, "Two"})
	eq(t, colsOf(t, SetColumnHeading(cols, 0, 0, "   ")), []string{"", "Right"})

	h3 := strings.Replace(cols, "|| Left", "|| ### Left", 1)
	eq(t, SetColumnHeading(SetColumnHeading(h3, 0, 0, ""), 0, 0, "Left"), h3)
	eq(t, SetColumnHeading(cols, 0, 7, "Nope"), cols)
}

func TestSetColumnHeadingLevel(t *testing.T) {
	markers := func(src string) (out []string) {
		for _, l := range strings.Split(src, "\n") {
			if strings.HasPrefix(l, "||") {
				out = append(out, l)
			}
		}
		return out
	}
	eq(t, markers(SetColumnHeadingLevel(cols, 0, 0, 2)), []string{"|| ## Left", "|| Right"})
	h2 := strings.Replace(cols, "|| Left", "|| ## Left", 1)
	eq(t, markers(SetColumnHeadingLevel(h2, 0, 0, 4)), []string{"|| #### Left", "|| Right"})
	bare := SetColumnHeadingLevel(cols, 0, 0, 0)
	eq(t, markers(bare), []string{"||", "|| Right"})
	eq(t, markers(SetColumnHeadingLevel(bare, 0, 0, 1)), []string{"|| # Heading", "|| Right"})
	eq(t, SetColumnHeadingLevel(cols, 0, 1, 3), strings.Replace(cols, "|| Right", "|| ### Right", 1))
}

func TestSpeakerNotes(t *testing.T) {
	deck := func(config string) string { return "---\ntitle: D\n---\n\n---\n" + config + "\n---\n# T\n\nAlpha.\n" }
	cfg := func(src string) SlideConfig {
		t.Helper()
		d := parse(t, src)
		if len(d.Slides) != 1 {
			t.Fatalf("%d slides\n%s", len(d.Slides), src)
		}
		return d.Slides[0].Config
	}
	last := deck("title: One\nspeaker: First")
	eq(t, cfg(SetSpeakerNotes(last, 0, "Second")).Speaker, "Second")
	eq(t, cfg(SetSpeakerNotes(last, 0, "")), SlideConfig{Title: "One"})

	block := deck("background: a.png\nspeaker: |\n  Line one.\n  Line two.")
	eq(t, cfg(SetSpeakerNotes(block, 0, "Short now")), SlideConfig{Background: "a.png", Speaker: "Short now"})

	first := deck("speaker: First\ntitle: One")
	eq(t, cfg(SetSpeakerNotes(first, 0, "Second")), SlideConfig{Title: "One", Speaker: "Second"})
	eq(t, cfg(SetSpeakerNotes(first, 0, "")), SlideConfig{Title: "One"})

	out := SetSpeakerNotes(deck("title: One\nspeaker: Old"), 0, "Line one.\nLine two.")
	if !strings.Contains(out, "speaker: |") {
		t.Error(out)
	}
	eq(t, cfg(out).Speaker, "Line one.\nLine two.")
	eq(t, cfg(SetSpeakerNotes(out, 0, "Back to one")).Speaker, "Back to one")

	// A blank line inside the block is part of the entry.
	gap := deck("speaker: |\n  Para one.\n\n  Para two.\ntitle: One")
	eq(t, cfg(SetSpeakerNotes(gap, 0, "New")), SlideConfig{Title: "One", Speaker: "New"})
	eq(t, cfg(SetSpeakerNotes(deck("title: One"), 0, "Added")).Speaker, "Added")
	eq(t, SetSpeakerNotes(deck("title: One"), 0, ""), deck("title: One"))
}

func TestImages(t *testing.T) {
	deck := func(body string) string { return "---\ntitle: D\n---\n\n---\ntitle: One\n---\n" + body }
	img := func(src string, i int) ImageRef { return *Locate(src).Slides[0].Image(i) }

	src := deck("![Main menu](images/menu.png)\n\nProse.\n")
	x := img(src, 0)
	eq(t, []string{x.Alt, x.Path, at(src, x.AltSpan), at(src, x.PathSpan), at(src, x.Span)},
		[]string{"Main menu", "images/menu.png", "Main menu", "images/menu.png", "![Main menu](images/menu.png)"})

	sizedSrc := deck("![Main menu](images/menu.png \"width=300\")\n\nProse.\n")
	x = img(sizedSrc, 0)
	eq(t, []any{x.Path, x.Width, at(sizedSrc, x.PathSpan)}, []any{"images/menu.png", 300, "images/menu.png"})

	sized := SetImageWidth(src, 0, 0, 300)
	eq(t, sized, sizedSrc)
	moved := SetImagePath(sized, 0, 0, "images/worklist.png")
	eq(t, moved, strings.Replace(sizedSrc, "menu.png", "worklist.png", 1))
	eq(t, SetImageWidth(moved, 0, 0, 0), deck("![Main menu](images/worklist.png)\n\nProse.\n"))
	eq(t, SetImagePath(src, 0, 0, "images/worklist.png"), deck("![Main menu](images/worklist.png)\n\nProse.\n"))
	captioned := deck("![a](x.png \"A caption\")\n")
	eq(t, SetImageWidth(captioned, 0, 0, 10), captioned)
	eq(t, SetImagePath(deck("![a](  x.png)\n"), 0, 0, "y.png"), deck("![a](  y.png)\n"))

	out := SetImageAlt(deck("![old](images/menu.png)\n"), 0, 0, "a ] bad \n alt")
	eq(t, out, deck("![a  bad  alt](images/menu.png)\n"))

	eq(t, DeleteImage(deck("![x](a.png)\n\nProse.\n"), 0, 0), deck("Prose.\n"))
	eq(t, DeleteImage(deck("A.\n\n![x](a.png)\n\nB.\n"), 0, 0), deck("A.\n\nB.\n"))
	eq(t, DeleteImage(deck("A.\n![x](a.png)\n\nB.\n"), 0, 0), deck("A.\n\nB.\n"))
	eq(t, DeleteImage(deck("Before ![x](a.png) after.\n"), 0, 0), deck("Before  after.\n"))

	three := deck("![one](a.png)\n\n|| C\n![two](b.png)\n\n:::node x=1% y=1%\n![three](c.png)\n:::\n")
	var alts []string
	for _, i := range Locate(three).Slides[0].Images {
		alts = append(alts, i.Alt)
	}
	eq(t, alts, []string{"one", "two", "three"})
	eq(t, SetImagePath(three, 0, 2, "z.png"), strings.Replace(three, "c.png", "z.png", 1))

	out, index := InsertImage(deck("Just prose.\n"), 0, "![Shot](images/shot.png)")
	eq(t, out, deck("Just prose.\n\n![Shot](images/shot.png)"))
	eq(t, index, 0)
	out, _ = InsertImage(deck("|| Left\nAlpha.\n\n|| Right\nBeta.\n"), 0, "![Shot](images/shot.png)")
	c := parse(t, out).Slides[0].Columns
	eq(t, []string{c[0].Body, c[1].Body}, []string{"Alpha.", "Beta.\n\n![Shot](images/shot.png)"})
	out, index = InsertImage(deck("Just prose.\n"), 0, "   ")
	eq(t, out, deck("Just prose.\n"))
	eq(t, index, -1)
}

func TestPatchFrontmatter(t *testing.T) {
	const fm = "title: Deck\nlang: en"
	eq(t, PatchFrontmatter(fm, "crop", "top=9%"), fm+"\ncrop: top=9%")
	twice := PatchFrontmatter(PatchFrontmatter(fm, "crop", "top=9%"), "crop", "top=12% bottom=3%")
	eq(t, twice, fm+"\ncrop: top=12% bottom=3%")
	eq(t, PatchFrontmatter(PatchFrontmatter(fm, "crop", "top=9%"), "crop", ""), fm)
	eq(t, PatchFrontmatter(fm, "crop", ""), fm)
	eq(t, PatchFrontmatter("", "crop", "top=9%"), "crop: top=9%")
	eq(t, PatchFrontmatter("title: Deck\n", "crop", "top=9%"), "title: Deck\ncrop: top=9%")
	eq(t, PatchFrontmatter("title: Deck\nowner: sam", "title", "Renamed deck"), "title: Renamed deck\nowner: sam")
	eq(t, PatchFrontmatter("title: Deck", "weight", "3"), "title: Deck\nweight: 3")

	out := SetDeckKey("---\n"+fm+"\n---\n\n---\ntitle: One\n---\n# First\n", "crop", "top=10%")
	eq(t, out, "---\n"+fm+"\ncrop: top=10%\n---\n\n---\ntitle: One\n---\n# First\n")
	eq(t, parse(t, out).Slides[0].Crop, &Crop{Top: 0.1})
}

const cropped = `---
title: Deck
crop: top=9%
---

---
title: Inherits
background: images/001.jpg
---
Alpha.

---
title: Adds a side
background: images/002.jpg
crop: bottom=4%
---
Beta.
`

func TestCropEdits(t *testing.T) {
	out := SetSlideConfig(cropped, 0, "crop", "top=0% left=5%")
	eq(t, parse(t, out).Slides[0].Crop, &Crop{Left: 0.05})
	out = SetSlideCrop(cropped, 0, &Crop{Top: 0.09, Left: 0.05})
	eq(t, parse(t, out).Slides[0].Config.Crop, "left=5%")
	eq(t, parse(t, SetSlideCrop(cropped, 0, nil)).Slides[0].Config.Crop, "none")
	eq(t, SetSlideCrop(cropped, 1, &Crop{Top: 0.09}), strings.Replace(cropped, "crop: bottom=4%\n", "", 1))

	d := parse(t, ApplyCropToDeck(cropped, 1, &Crop{Top: 0.09, Bottom: 0.04}))
	eq(t, []string{d.Config.Crop, d.Slides[1].Config.Crop}, []string{"top=9% bottom=4%", ""})
	eq(t, d.Slides[0].Crop, &Crop{Top: 0.09, Bottom: 0.04})
	d = parse(t, ApplyCropToDeck(cropped, 1, nil))
	eq(t, []string{d.Config.Crop, d.Slides[1].Config.Crop}, []string{"", "bottom=4%"})
}

// odd is a deck with CRLF line ends, non-ASCII text and uneven spacing. Its bare
// "||" ends in a lone "\n", or the format would not read it as a column.
var odd = strings.Replace(strings.ReplaceAll(`---
title:   Présentation ✓
crop:  top=5%
---


---
title:  Ünïts 🚀
align : left
speaker: |
  Première.

  Deuxième.
---

Intro — lead.

![Écran](images/é.png)

|| ###   Gauche
Alpha.

:::node   x=10%    y=20%
Héllo
:::

|| Droite
Beta.
:::region x=1% y=2% w=3% h=4%
:::

---
title: Zwei
---
||
Gamma  

|| Delta
Delta.

---
Ohne Titel.
`, "\n", "\r\n"), "||\r\n", "||\n", 1)

// Every edit changes one contiguous part, keeps CRLF, and leaves a deck that
// reads.
func TestEditsKeepTheRest(t *testing.T) {
	for _, tc := range []struct {
		name     string
		edit     func(string) string
		from, to string // text the change must lie between
	}{
		{"insert element", func(s string) string { s, _ = InsertElement(s, 0, KindNode); return s }, ":::region", "title: Zwei"},
		{"set attrs", func(s string) string {
			return SetElementAttrs(s, 0, KindNode, 0, AttrPatch{"x", "50%"}, AttrPatch{"step", "1"})
		}, ":::node", "Héllo"},
		{"delete element", func(s string) string { return DeleteElement(s, 0, KindNode, 0) }, "Alpha.", "|| Droite"},
		{"insert column", func(s string) string { return InsertColumn(s, 0) }, ":::region", "title: Zwei"},
		{"insert heading", func(s string) string { return InsertSlideHeading(s, 0, "Tête") }, "Deuxième.", "Intro"},
		{"heading", func(s string) string { return SetColumnHeading(s, 0, 0, "Links") }, "![Écran]", "Alpha."},
		{"no heading", func(s string) string { return SetColumnHeading(s, 0, 0, "") }, "![Écran]", "Alpha."},
		{"heading level", func(s string) string { return SetColumnHeadingLevel(s, 1, 0, 2) }, "title: Zwei", "Gamma"},
		{"delete column", func(s string) string { return DeleteColumn(s, 0, 0) }, "![Écran]", "|| Droite"},
		{"move column down", func(s string) string { return MoveColumn(s, 1, 0, 1) }, "title: Zwei", "Ohne"},
		{"move column up", func(s string) string { return MoveColumn(s, 1, 1, 0) }, "title: Zwei", "Ohne"},
		{"image path", func(s string) string { return SetImagePath(s, 0, 0, "images/ü.png") }, "![Écran](", ")"},
		{"image alt", func(s string) string { return SetImageAlt(s, 0, 0, "Bild") }, "![", "]("},
		{"image width", func(s string) string { return SetImageWidth(s, 0, 0, 200) }, "Intro", "|| ###"},
		{"delete image", func(s string) string { return DeleteImage(s, 0, 0) }, "Intro", "|| ###"},
		{"insert image", func(s string) string { s, _ = InsertImage(s, 0, "![n](n.png)"); return s }, ":::region", "title: Zwei"},
		{"set lead", func(s string) string { return SetText(s, 0, LeadText, 0, "Neu\nzwei") }, "---", "![Écran]"},
		{"set column body", func(s string) string { return SetText(s, 1, ColumnBodyText, 1, "D\nE") }, "|| Delta", "Ohne"},
		{"set node body", func(s string) string { return SetText(s, 0, NodeBodyText, 0, "Ça\nva") }, ":::node", "|| Droite"},
		{"set title", func(s string) string { return SetText(s, 0, TitleText, 0, "Neu") }, "title:  ", "align"},
		{"set config", func(s string) string { return SetSlideConfig(s, 0, "valign", "top") }, "Deuxième.", "Intro"},
		{"drop config", func(s string) string { return SetSlideConfig(s, 0, "title", "") }, "---", "align"},
		{"add config block", func(s string) string { return SetSlideConfig(s, 2, "align", "right") }, "Delta.", "Ohne"},
		{"deck key", func(s string) string { return SetDeckKey(s, "lang", "de") }, "crop:  top=5%", "title:  Ü"},
		{"speaker", func(s string) string { return SetSpeakerNotes(s, 0, "Eins\nZwei") }, "align", "Intro"},
		{"no speaker", func(s string) string { return SetSpeakerNotes(s, 0, "") }, "align", "Intro"},
		{"add speaker", func(s string) string { return SetSpeakerNotes(s, 1, "Salut") }, "title: Zwei", "||"},
		{"slide crop", func(s string) string { return SetSlideCrop(s, 1, &Crop{Top: 0.2}) }, "title: Zwei", "||"},
		{"delete slide", func(s string) string { return DeleteSlide(s, 1) }, "w=3%", "Ohne"},
		{"duplicate slide", func(s string) string { return DuplicateSlide(s, 1) }, "w=3%", "Ohne"},
		{"insert slide", func(s string) string { return InsertSlide(s, 0) }, "w=3%", "title: Zwei"},
		{"move slide", func(s string) string { return MoveSlide(s, 2, 1) }, "w=3%", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.edit(odd)
			if out == odd {
				t.Fatal("nothing changed")
			}
			// odd before the first marker and after the second is untouched.
			head := strings.Index(odd, tc.from)
			tail := len(odd)
			if tc.to != "" {
				tail = head + len(tc.from) + strings.Index(odd[head+len(tc.from):], tc.to)
			}
			if head < 0 || tail < head {
				t.Fatalf("bad markers %q %q", tc.from, tc.to)
			}
			if !strings.HasPrefix(out, odd[:head]) || !strings.HasSuffix(out, odd[tail:]) {
				t.Errorf("changed outside %q..%q:\n%q", tc.from, tc.to, out)
			}
			// The one LF the format needs is after a bare marker.
			rest := strings.ReplaceAll(strings.ReplaceAll(out, "\r\n", ""), "||\n", "||")
			if strings.ContainsAny(rest, "\r\n") {
				t.Errorf("mixed line ends:\n%q", out)
			}
			parse(t, out)
		})
	}
}

// The format reads a bare "||" only when "\n" follows it directly, so a column
// must survive being written or moved in a CRLF source.
func TestBareMarkerInCRLF(t *testing.T) {
	src := strings.ReplaceAll(one("|| A\na\n\n|| B\nb\n"), "\n", "\r\n")
	out := SetColumnHeading(src, 0, 0, "")
	eq(t, headings(parse(t, out).Slides[0]), []string{"", "B"})
	eq(t, headings(parse(t, MoveColumn(out, 0, 0, 1)).Slides[0]), []string{"B", ""})
	last := strings.ReplaceAll(one("|| A\na\n||"), "\n", "\r\n") + "\n"
	eq(t, headings(parse(t, MoveColumn(last, 0, 1, 0)).Slides[0]), []string{"", "A"})
}

func TestSetTextWhereThereIsNone(t *testing.T) {
	src := "---\ntitle: D\n---\n\n---\ntitle: A\n---\n|| ### One\n\n|| Two\n\ntext\n\n:::node x=1%\n:::\n"
	out := SetText(src, 0, LeadText, 0, "Lead")
	eq(t, parse(t, out).Slides[0].Lead, "Lead")
	out = SetText(src, 0, ColumnBodyText, 0, "body")
	eq(t, parse(t, out).Slides[0].Columns[0].Body, "body")
	eq(t, parse(t, out).Slides[0].Columns[1].Body, "text")
	out = SetText(src, 0, NodeBodyText, 0, "note")
	eq(t, parse(t, out).Slides[0].Nodes[0].Body, "note")
	eq(t, SetText(src, 0, LeadText, 0, " "), src)
	eq(t, SetText(src, 0, ColumnBodyText, 7, "x"), src)
}

func TestInsertFirstSlide(t *testing.T) {
	eq(t, titles(t, InsertSlide("---\ntitle: D\n---\n", 0)), []string{"New Slide"})
	eq(t, titles(t, InsertSlide("---\ntitle: D\n---", 0)), []string{"New Slide"})
}

func TestDeckValue(t *testing.T) {
	src := "---\ntitle: D\nweight: 30\ntags: [a]\n---\n"
	eq(t, []string{DeckValue(src, "weight"), DeckValue(src, "title"), DeckValue(src, "tags"), DeckValue(src, "none"), DeckValue("", "x")},
		[]string{"30", "D", "", "", ""})
}
