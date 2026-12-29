package slidescript

import (
	"strings"
	"testing"
)

const located = `---
title: Demo
---

---
title: Welcome
valign: middle
---
# Intro

Some text here.

---
title: Annotated
background: /img/shot.png
---
|| Left

Body copy.

:::node x=10% y=80% width=25% align=center
**Node 1**
Top-left
:::

:::node x=65% y=15% width=28% rotate=5deg step=2
**Node 2**
:::

:::region x=8% y=23% w=60% h=15% grow=1.2
:::

:::spotlight x=45% y=30% w=50% h=40% shape=circle
:::
`

func at(src string, s Span) string { return src[s.Start:s.End] }

func textOf(t *testing.T, src string, slide int, region TextRegion, index int) string {
	t.Helper()
	x, ok := Locate(src).Slide(slide).Text(region, index)
	if !ok {
		t.Fatalf("no %s %d on slide %d", region, index, slide)
	}
	return at(src, x.Span)
}

func paths(src string) []string {
	var out []string
	for _, i := range Locate(src).Slides[0].Images {
		out = append(out, i.Path)
	}
	return out
}

func TestLocateImagesStayOutOfText(t *testing.T) {
	src := one("![Main menu](images/6b9y.png)\n\nFinding answers\n\nMore prose.\n\n![Trailing](images/z.png)\n")
	eq(t, textOf(t, src, 0, LeadText, 0), "Finding answers\n\nMore prose.")
	eq(t, paths(src), []string{"images/6b9y.png", "images/z.png"})

	src = one("![only](a.png)\n")
	if _, ok := Locate(src).Slide(0).Text(LeadText, 0); ok {
		t.Error("a picture alone has no text range")
	}
	eq(t, len(paths(src)), 1)
}

func TestLocateAgreesWithParse(t *testing.T) {
	for _, src := range []string{
		one("|| L\nLeft.\n\n|| R\nRight.\n"),
		one("Lead text.\n\n|| R\nRight.\n"),
		one(":::spotlight x=1% y=2% w=3% h=4%\n:::\n"),
		one("Just some text.\n"),
		one(":::node\n|| not a column\n:::region\n:::\n|| C\n"),
		one(":::region\nlost\n|| lost\n"),
		located,
	} {
		d, l := parse(t, src), Locate(src)
		eq(t, len(l.Slides), len(d.Slides))
		for i, s := range d.Slides {
			eq(t, len(l.Slides[i].Columns), len(s.Columns))
			eq(t, len(l.Slides[i].Elements), len(s.Nodes)+len(s.Regions)+len(s.Spotlights))
		}
	}
	cols := Locate(one("Lead text.\n\n|| R\nRight.\n")).Slides[0].Columns
	eq(t, len(cols), 1)
	if cols[0].HeadingLine < 0 {
		t.Error("no heading line")
	}
	if Locate("no separator") != nil {
		t.Error("want nil")
	}
}

func TestLocateElements(t *testing.T) {
	s := Locate(located).Slide(1)
	var got []string
	for _, e := range s.Elements {
		got = append(got, string(e.Kind)+string(rune('0'+e.Index)))
	}
	eq(t, got, []string{"node0", "node1", "region0", "spotlight0"})
	eq(t, at(located, s.Element(KindNode, 0).Span), ":::node x=10% y=80% width=25% align=center\n**Node 1**\nTop-left\n:::")

	n := s.Element(KindNode, 1)
	eq(t, at(located, n.Attrs["x"].ValueSpan), "65%")
	eq(t, at(located, n.Attrs["step"].ValueSpan), "2")
	eq(t, at(located, n.Attrs["step"].TokenSpan), "step=2")
	eq(t, at(located, n.AttrSpan), "x=65% y=15% width=28% rotate=5deg step=2")
}

func TestPatchAttrs(t *testing.T) {
	out := SetElementAttrs(located, 1, KindRegion, 0, AttrPatch{"x", "20%"}, AttrPatch{"shape", "circle"})
	eq(t, out, strings.Replace(located, "region x=8% y=23% w=60% h=15% grow=1.2", "region x=20% y=23% w=60% h=15% grow=1.2 shape=circle", 1))
	r := parse(t, out).Slides[1].Regions[0]
	eq(t, []string{r.X, r.Y, r.W}, []string{"20%", "23%", "60%"})
	eq(t, SetElementAttrs(located, 1, KindRegion, 4, AttrPatch{"x", "1%"}), located)
	out = SetElementAttrs(located, 1, KindNode, 1, AttrPatch{"a", "1"}, AttrPatch{"b", "2"})
	if !strings.Contains(out, "step=2 a=1 b=2\n") {
		t.Error(out)
	}
}

func TestLocateTexts(t *testing.T) {
	eq(t, textOf(t, located, 1, TitleText, 0), "Annotated")
	eq(t, textOf(t, located, 1, ColumnHeadingText, 0), "Left")
	eq(t, textOf(t, located, 1, ColumnBodyText, 0), "Body copy.")
	eq(t, textOf(t, located, 1, NodeBodyText, 0), "**Node 1**\nTop-left")

	edited := SetText(located, 1, ColumnHeadingText, 0, "Updated Heading")
	eq(t, parse(t, edited).Slides[1].Columns[0].Heading, "Updated Heading")
	edited = SetText(edited, 1, NodeBodyText, 1, "**Renamed**")
	nodes := parse(t, edited).Slides[1].Nodes
	eq(t, []string{nodes[0].Body, nodes[1].Body}, []string{"**Node 1**\nTop-left", "**Renamed**"})
	eq(t, SetText(located, 1, ColumnBodyText, 3, "x"), located)
}

func TestLocateOffsets(t *testing.T) {
	l := Locate(located)
	r := l.Slide(1).Element(KindRegion, 0)
	mid := (r.Span.Start + r.Span.End) / 2
	eq(t, l.SlideAt(mid), 1)
	eq(t, l.Slide(1).ElementAt(mid).Kind, KindRegion)
	eq(t, l.SlideAt(0), -1)
	eq(t, l.SlideAt(len(located)+5), 1)
	// Each slide is revealed from the "---" line that opens it.
	for i, s := range SlideSpans(located) {
		if !strings.HasPrefix(located[s.Start:], "---\ntitle: ") || l.Slide(i).Config.Start != s.Start+4 {
			t.Errorf("slide %d starts at %d", i, s.Start)
		}
	}
}

func TestLocateNonASCII(t *testing.T) {
	src := "---\ntitle: Café ✓\n---\n\n---\ntitle: Überblick 🚀\n---\n|| ### Résumé\nNaïve — déjà vu.\n\n:::node x=1%\n日本語\n:::\n![ü](ñ.png)\n"
	eq(t, textOf(t, src, 0, TitleText, 0), "Überblick 🚀")
	eq(t, textOf(t, src, 0, ColumnHeadingText, 0), "Résumé")
	eq(t, textOf(t, src, 0, ColumnBodyText, 0), "Naïve — déjà vu.")
	eq(t, textOf(t, src, 0, NodeBodyText, 0), "日本語")
	eq(t, SetImagePath(src, 0, 0, "é.png"), strings.Replace(src, "ñ.png", "é.png", 1))
	eq(t, SetText(src, 0, NodeBodyText, 0, "中"), strings.Replace(src, "日本語", "中", 1))
}

func TestLocateHeadingKeepsLevel(t *testing.T) {
	src := "---\ntitle: D\n---\n\n---\ntitle: S\n---\n|| ### Results\nBody.\n\n|| Plain\nMore.\n\n||\nBare.\n"
	eq(t, textOf(t, src, 0, ColumnHeadingText, 0), "Results")
	eq(t, textOf(t, src, 0, ColumnHeadingText, 1), "Plain")
	out := SetText(src, 0, ColumnHeadingText, 0, "Findings")
	eq(t, out, strings.Replace(src, "Results", "Findings", 1))
	// Typing into a bare marker's empty heading keeps it a marker.
	out = SetText(src, 0, ColumnHeadingText, 2, "Third")
	eq(t, headings(parse(t, out).Slides[0]), []string{"Results", "Plain", "Third"})
}
