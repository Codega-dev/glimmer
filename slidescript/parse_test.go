package slidescript

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const example = `---
title: Team Review
description: "Review of performance and metrics"
lang: en_US
---

Welcome to the presentation.

---
title: Team Metrics
align: center
valign: middle
background: "#f4f4f4"
speaker: "Ensure you review the growth before moving to the next slide."
---

|| Core Logic
- High throughput
- 2ms Latency

|| Data Persistence
- Distributed Ledger
- Encrypted at rest
`

// one is a deck with a single slide whose body is given.
func one(body string) string { return "---\ntitle: Deck\n---\n---\ntitle: Slide\n---\n" + body }

func parse(t *testing.T, src string) *Document {
	t.Helper()
	d, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse: %v\n%s", err, src)
	}
	return d
}

func body(t *testing.T, src string) Slide {
	t.Helper()
	d := parse(t, one(src))
	if len(d.Slides) != 1 {
		t.Fatalf("got %d slides", len(d.Slides))
	}
	return d.Slides[0]
}

func headings(s Slide) []string {
	out := []string{}
	for _, c := range s.Columns {
		out = append(out, c.Heading)
	}
	return out
}

func eq(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %#v\nwant %#v", got, want)
	}
}

func TestIsDeckPath(t *testing.T) {
	for path, want := range map[string]bool{
		"deck.ss": true, "dir/deck.SS": true, "en/training/x.ss": true,
		"page.md": false, "notes.txt": false, "deck.ss.md": false, "": false,
	} {
		if got := IsDeckPath(path); got != want {
			t.Errorf("IsDeckPath(%q) = %v", path, got)
		}
	}
}

func TestParse(t *testing.T) {
	d := parse(t, example)
	eq(t, d.Config, DeckConfig{Title: "Team Review", Description: "Review of performance and metrics", Lang: "en_US"})
	if len(d.Slides) != 2 {
		t.Fatalf("got %d slides", len(d.Slides))
	}
	s := d.Slides[0]
	eq(t, s.Config, SlideConfig{})
	eq(t, s.Lead, "Welcome to the presentation.")
	eq(t, s.Columns, []Column{})
	s = d.Slides[1]
	eq(t, s.Config, SlideConfig{Title: "Team Metrics", Align: "center", Valign: "middle", Background: "#f4f4f4",
		Speaker: "Ensure you review the growth before moving to the next slide."})
	eq(t, s.Columns, []Column{
		{"Core Logic", 3, "- High throughput\n- 2ms Latency"},
		{"Data Persistence", 3, "- Distributed Ledger\n- Encrypted at rest"},
	})
}

func TestParseErrors(t *testing.T) {
	for _, src := range []string{"# Hello\n\nNo frontmatter.", "", "---\n- a list\n---\n", "---\nplain\n---\n"} {
		if _, err := Parse(src); !errors.Is(err, ErrNotDeck) {
			t.Errorf("Parse(%q) error = %v", src, err)
		}
	}
	// Any deck block will do: no key is required.
	eq(t, parse(t, "---\ntitle: Regular doc\n---\n\nHello.\n").Config.Title, "Regular doc")
}

func TestParseBodies(t *testing.T) {
	t.Run("headings stay in the lead", func(t *testing.T) {
		for _, src := range []string{"\n# A Heading One\n\nSome body text.\n", "\n## A Real Heading\n\nSome text.\n"} {
			s := body(t, src)
			eq(t, s.Lead, strings.TrimSpace(src))
			eq(t, len(s.Columns), 0)
		}
	})
	t.Run("column starts the body", func(t *testing.T) {
		s := body(t, "\n|| Alpha\nAlpha content\n\n|| Beta\nBeta content\n")
		eq(t, s.Lead, "")
		eq(t, headings(s), []string{"Alpha", "Beta"})
	})
	t.Run("lead above columns", func(t *testing.T) {
		s := body(t, "\nIntro text.\n\n![diagram](diagram.png)\n\n|| Alpha\nAlpha content\n\n|| Beta\nBeta content\n")
		eq(t, s.Lead, "Intro text.\n\n![diagram](diagram.png)")
		eq(t, headings(s), []string{"Alpha", "Beta"})
		eq(t, s.Columns[0].Body, "Alpha content")
	})
	t.Run("bare marker is a headingless column", func(t *testing.T) {
		s := body(t, "\n||\nNo heading here.\n\n|| Named\nHas a heading.\n")
		eq(t, s.Columns, []Column{{"", 0, "No heading here."}, {"Named", 3, "Has a heading."}})
	})
	t.Run("three columns", func(t *testing.T) {
		s := body(t, "|| One\ncontent one\n\n|| Two\ncontent two\n\n|| Three\ncontent three\n")
		eq(t, s.Lead, "")
		eq(t, headings(s), []string{"One", "Two", "Three"})
	})
	t.Run("column heading levels", func(t *testing.T) {
		s := body(t, "|| # One\na\n\n|| ## Two\nb\n\n|| ### Three\nc\n\n|| #### Four\nd\n\n"+
			"|| Plain\ne\n\n||\nf\n\n|| ###\ng\n\n|| #NoSpace\nh\n\n|| ####### Seven\ni\n")
		want := []Column{{"One", 1, "a"}, {"Two", 2, "b"}, {"Three", 3, "c"}, {"Four", 4, "d"},
			{"Plain", 3, "e"}, {"", 0, "f"}, {"", 0, "g"}, {"#NoSpace", 3, "h"}, {"####### Seven", 3, "i"}}
		eq(t, s.Columns, want)
	})
}

func TestParseSlides(t *testing.T) {
	d := parse(t, "---\ntitle: Big Deck\n---\n---\ntitle: Slide A\n---\nContent A\n---\ntitle: Slide B\n---\nContent B\n---\ntitle: Slide C\n---\nContent C\n")
	var got []string
	for _, s := range d.Slides {
		got = append(got, s.Config.Title)
	}
	eq(t, got, []string{"Slide A", "Slide B", "Slide C"})

	t.Run("empty slide block", func(t *testing.T) {
		d := parse(t, "---\ntitle: Deck\n---\n\nContent here.\n\n---\n\n---\n\nMore content.\n")
		if len(d.Slides) == 0 {
			t.Fatal("no slides")
		}
	})
	t.Run("no slides is an empty list", func(t *testing.T) {
		d := parse(t, "---\ntitle: New deck\n---\n\n")
		if d.Slides == nil || len(d.Slides) != 0 {
			t.Errorf("Slides = %#v", d.Slides)
		}
	})
}

func TestParseOverlays(t *testing.T) {
	t.Run("one node", func(t *testing.T) {
		s := body(t, "Some intro text.\n\n:::node x=20% y=30%\n**Hello**\n:::\n\nMore text.\n")
		eq(t, s.Nodes, []Node{{X: "20%", Y: "30%", Body: "**Hello**"}})
		eq(t, s.Lead, "Some intro text.\n\n\nMore text.")
	})
	t.Run("all node attributes", func(t *testing.T) {
		s := body(t, ":::node x=10% y=80% rotate=15deg width=30% align=center\nLabel text\n:::\n")
		eq(t, s.Nodes, []Node{{X: "10%", Y: "80%", Rotate: "15deg", Width: "30%", Align: "center", Body: "Label text"}})
	})
	t.Run("several nodes and steps", func(t *testing.T) {
		s := body(t, ":::node x=5% y=10% step=2\nFirst\n:::\n\n:::node x=60% y=70% rotate=45deg\nSecond\n:::\n")
		eq(t, []string{s.Nodes[0].X, s.Nodes[1].X, s.Nodes[1].Rotate}, []string{"5%", "60%", "45deg"})
		eq(t, []int{s.Nodes[0].Step, s.Nodes[1].Step, s.MaxStep()}, []int{2, 0, 2})
		eq(t, s.Lead, "")
	})
	t.Run("no fences", func(t *testing.T) {
		s := body(t, "## Column\nSome content\n")
		eq(t, []int{len(s.Nodes), len(s.Regions), len(s.Spotlights), s.MaxStep()}, []int{0, 0, 0, 0})
		if s.Nodes == nil || s.Regions == nil || s.Spotlights == nil || s.Columns == nil {
			t.Error("nil slice")
		}
	})
	t.Run("unclosed node stays in the text", func(t *testing.T) {
		s := body(t, ":::node x=10% y=20%\nContent without close\n")
		eq(t, len(s.Nodes), 0)
		eq(t, s.Lead, ":::node x=10% y=20%\nContent without close")
	})
	t.Run("unclosed region keeps only its own line", func(t *testing.T) {
		for _, kind := range []string{"region", "spotlight"} {
			s := body(t, ":::"+kind+" x=10% y=20% w=30% h=40%\nno closing\n|| Lost\n")
			eq(t, len(s.Regions)+len(s.Spotlights), 0)
			eq(t, s.Lead, ":::"+kind+" x=10% y=20% w=30% h=40%")
			eq(t, len(s.Columns), 0)
		}
	})
	t.Run("region", func(t *testing.T) {
		s := body(t, "Some text.\n\n:::region x=62% y=8% w=30% h=18% grow=1.15\n:::\n\nMore text.\n")
		eq(t, s.Regions, []Region{{X: "62%", Y: "8%", W: "30%", H: "18%", Grow: "1.15"}})
		eq(t, s.Lead, "Some text.\n\n\nMore text.")
	})
	t.Run("spotlight and its default shape", func(t *testing.T) {
		s := body(t, ":::spotlight x=60% y=5% w=35% h=25% shape=circle\n:::\n:::spotlight x=10% y=20% w=30% h=40%\n:::\n")
		eq(t, []string{s.Spotlights[0].X, s.Spotlights[0].Shape, s.Spotlights[1].Shape}, []string{"60%", "circle", "rect"})
		eq(t, s.Lead, "")
	})
	t.Run("all overlay kinds on a background", func(t *testing.T) {
		d := parse(t, "---\ntitle: Training Deck\n---\n---\ntitle: Dashboard\nbackground: /shots/dashboard.png\n---\n"+
			":::region x=62% y=8% w=30% h=18% grow=1.12\n:::\n\n:::spotlight x=62% y=8% w=30% h=18%\n:::\n\n"+
			":::node x=63% y=28% width=30% step=1\n**Step 1:** Click Save\n:::\n\n:::node x=63% y=38% width=30% step=2\n**Step 2:** Confirm\n:::\n")
		s := d.Slides[0]
		eq(t, []string{s.Regions[0].Grow, s.Spotlights[0].X}, []string{"1.12", "62%"})
		eq(t, []int{len(s.Nodes), s.Nodes[0].Step, s.Nodes[1].Step, len(s.Columns)}, []int{2, 1, 2, 0})
		eq(t, s.Lead, "")
	})
}

func TestParseCropCascade(t *testing.T) {
	d := parse(t, "---\ntitle: Demo\ncrop: top=9%\n---\n\n---\ntitle: a\nbackground: images/001.jpg\n---\n&#8203;\n\n"+
		"---\ntitle: b\ncrop: bottom=4%\n---\n&#8203;\n\n---\ntitle: c\ncrop: none\n---\n&#8203;\n")
	eq(t, d.Config.Crop, "top=9%")
	eq(t, []*Crop{d.Slides[0].Crop, d.Slides[1].Crop, d.Slides[2].Crop},
		[]*Crop{{Top: 0.09}, {Top: 0.09, Bottom: 0.04}, nil})
	for _, s := range parse(t, example).Slides {
		eq(t, s.Crop, (*Crop)(nil))
	}
}

func TestSlideHelpers(t *testing.T) {
	eq(t, Slide{}.Name(2), "Slide 3")
	eq(t, Slide{Config: SlideConfig{Title: "Intro"}}.Name(2), "Intro")
	for lead, want := range map[string]bool{"# A": true, "A\n===": true, "## A": false, "#A": false, "a": false, "": false} {
		eq(t, Slide{Lead: lead}.HasHeading(), want)
	}
	for bg, want := range map[string]bool{"#fff": true, "rgb(1,2,3)": true, "hsl(1,2%,3%)": true, "red": true,
		"Transparent": true, "currentColor": true, "shot.png": false, "/img/a": false, "linear-gradient(red)": false, "": false} {
		eq(t, IsColor(bg), want)
	}
	eq(t, Preview("\n**Node 1**\nTop"), "Node 1")
	eq(t, Preview(" \n"), "")
}

func FuzzParse(f *testing.F) {
	for _, seed := range []string{example, "", "---", "---\n---", "---\n---\n---", "---\na: 1\n---\n:::node\n:::",
		one(":::region\n"), one("||"), one("![a](b \"width=1\")"), "---\r\n\r\n---\r\n||\r\n", "\xff\n---\n\x00: [",
		"---\ncrop: top=NaN\n---\n\n---\ncrop: left=Inf\n---\nx"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		d, err := Parse(src)
		l := Locate(src)
		if err != nil {
			return
		}
		if len(d.Slides) != len(l.Slides) {
			t.Fatalf("parser has %d slides, locator %d", len(d.Slides), len(l.Slides))
		}
		for i, s := range d.Slides {
			if len(s.Columns) != len(l.Slides[i].Columns) ||
				len(s.Nodes)+len(s.Regions)+len(s.Spotlights) != len(l.Slides[i].Elements) {
				t.Fatalf("slide %d: columns or elements differ", i)
			}
		}
		// No edit may panic.
		for i := -1; i <= len(l.Slides); i++ {
			InsertElement(src, i, KindNode)
			DeleteElement(src, i, KindRegion, 0)
			SetElementAttrs(src, i, KindNode, 0, AttrPatch{"x", "1%"})
			InsertColumn(src, i)
			InsertSlideHeading(src, i, "h")
			SetColumnHeading(src, i, 0, "h")
			DeleteColumn(src, i, 0)
			MoveColumn(src, i, 1, 0)
			SetImagePath(src, i, 0, "p")
			SetImageAlt(src, i, 0, "a")
			SetImageWidth(src, i, 0, 5)
			DeleteImage(src, i, 0)
			InsertImage(src, i, "![a](b)")
			SetText(src, i, LeadText, 0, "t\nu")
			SetSlideConfig(src, i, "align", "left")
			SetSpeakerNotes(src, i, "a\nb")
			ApplyCropToDeck(src, i, &Crop{Top: 0.1})
			DeleteSlide(src, i)
			DuplicateSlide(src, i)
			MoveSlide(src, i, 0)
			InsertSlide(src, i)
		}
	})
}
