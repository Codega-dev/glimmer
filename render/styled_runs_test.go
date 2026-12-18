package render

import (
	"image/color"
	"testing"
)

func TestLayoutStyledRunsMatchesWrapRunes(t *testing.T) {
	text := "hello world  supercalifragilisticexpialidocious\nsecond line with spaces   and words"
	attr := TextAttr{}
	runes := []rune(text)
	for maxW := 60; maxW <= 400; maxW += 20 {
		rls := LayoutStyledRuns([]StyledRun{{Text: text, Attr: attr}}, maxW)
		lines, starts := WrapRunes(runes, maxW,
			func(s string) int { return MeasureRichText(s, attr) },
			func(s string) []int { return RichTextPrefixOffsets(s, attr) })
		if len(rls) != len(lines) {
			t.Fatalf("maxW=%d: got %d lines, want %d", maxW, len(rls), len(lines))
		}
		for i := range lines {
			if rls[i].Start != starts[i] {
				t.Fatalf("maxW=%d line %d: start %d, want %d", maxW, i, rls[i].Start, starts[i])
			}
			got := string(runes[rls[i].Start:rls[i].End])
			if got != lines[i] {
				t.Fatalf("maxW=%d line %d: text %q, want %q", maxW, i, got, lines[i])
			}
		}
	}
}

func TestLayoutStyledRunsEdgeCases(t *testing.T) {
	t.Run("no runs", func(t *testing.T) {
		rls := LayoutStyledRuns(nil, 100)
		if len(rls) != 1 || rls[0].Start != 0 || rls[0].End != 0 || rls[0].Width != 0 || len(rls[0].Pieces) != 0 {
			t.Fatalf("got %+v", rls)
		}
	})
	t.Run("empty run", func(t *testing.T) {
		rls := LayoutStyledRuns([]StyledRun{{Text: ""}}, 100)
		if len(rls) != 1 || rls[0].Start != 0 || rls[0].End != 0 || rls[0].Width != 0 || len(rls[0].Pieces) != 0 {
			t.Fatalf("got %+v", rls)
		}
	})
	t.Run("run of only spaces", func(t *testing.T) {
		rls := LayoutStyledRuns([]StyledRun{{Text: "     "}}, 20)
		if len(rls) < 1 {
			t.Fatal("no lines")
		}
		for _, rl := range rls {
			for _, p := range rl.Pieces {
				if p.Run != 0 {
					t.Fatalf("bad run index")
				}
			}
		}
	})
	t.Run("boundary inside a word", func(t *testing.T) {
		rls := LayoutStyledRuns([]StyledRun{{Text: "ab"}, {Text: "cd"}}, 20)
		// 4 chars wider than 2-char width -> mid-word break at maxW
		if len(rls) != 2 {
			t.Fatalf("got %d lines: %+v", len(rls), rls)
		}
		if rls[0].Start != 0 || rls[0].End != 2 {
			t.Fatalf("line0 %+v", rls[0])
		}
		if rls[1].Start != 2 || rls[1].End != 4 {
			t.Fatalf("line1 %+v", rls[1])
		}
	})
	t.Run("coloured run broken across lines", func(t *testing.T) {
		col := color.RGBA{R: 7, G: 8, B: 9, A: 10}
		rls := LayoutStyledRuns([]StyledRun{{Text: "abcdefghij", Attr: TextAttr{}, Color: col}}, 30)
		if len(rls) < 2 {
			t.Fatalf("expected wrap, got %d lines", len(rls))
		}
		for _, rl := range rls {
			for _, p := range rl.Pieces {
				if p.Color != col {
					t.Fatalf("color not carried: %+v", p.Color)
				}
			}
		}
	})
	t.Run("newline inside a run", func(t *testing.T) {
		rls := LayoutStyledRuns([]StyledRun{{Text: "a\nb"}}, 100)
		if len(rls) != 2 {
			t.Fatalf("got %d lines", len(rls))
		}
		if rls[0].Start != 0 || rls[0].End != 1 {
			t.Fatalf("line0 %+v", rls[0])
		}
		if rls[1].Start != 2 || rls[1].End != 3 {
			t.Fatalf("line1 %+v", rls[1])
		}
	})
	t.Run("empty line", func(t *testing.T) {
		rls := LayoutStyledRuns([]StyledRun{{Text: "a\n\nb"}}, 100)
		if len(rls) != 3 {
			t.Fatalf("got %d lines", len(rls))
		}
		if len(rls[1].Pieces) != 0 || rls[1].Width != 0 {
			t.Fatalf("empty line not empty: %+v", rls[1])
		}
	})
	t.Run("zero Color", func(t *testing.T) {
		rls := LayoutStyledRuns([]StyledRun{{Text: "hi", Color: color.RGBA{}}}, 100)
		if len(rls) != 1 || len(rls[0].Pieces) != 1 {
			t.Fatalf("got %+v", rls)
		}
		if rls[0].Pieces[0].Color != (color.RGBA{}) {
			t.Fatalf("zero color not carried")
		}
	})
	t.Run("link run broken across lines", func(t *testing.T) {
		link := "http://x"
		rls := LayoutStyledRuns([]StyledRun{{Text: "abcdefghij", Link: link}}, 30)
		if len(rls) < 2 {
			t.Fatalf("expected wrap, got %d lines", len(rls))
		}
		for _, rl := range rls {
			for _, p := range rl.Pieces {
				if p.Link != link {
					t.Fatalf("link not carried")
				}
			}
		}
	})
}

func TestLayoutStyledRunsPieceGeometry(t *testing.T) {
	runs := []StyledRun{
		{Text: "hello ", Attr: TextAttr{}},
		{Text: "bold ", Attr: TextAttr{Bold: true}},
		{Text: "colored ", Attr: TextAttr{}, Color: color.RGBA{R: 1, G: 2, B: 3, A: 4}},
		{Text: "italic ", Attr: TextAttr{Italic: true}},
		{Text: "link", Attr: TextAttr{}, Link: "L"},
	}
	attrs := make([]TextAttr, len(runs))
	for i := range runs {
		attrs[i] = EnsureAttrDefaults(runs[i].Attr)
	}
	rls := LayoutStyledRuns(runs, 200)
	for _, rl := range rls {
		x := 0
		sum := 0
		for _, p := range rl.Pieces {
			part := string([]rune(runs[p.Run].Text)[p.RuneStart:p.RuneEnd])
			w := MeasureRichText(part, attrs[p.Run])
			if p.Width != w {
				t.Fatalf("piece width %d, want %d (%q)", p.Width, w, part)
			}
			if p.X != x {
				t.Fatalf("piece X %d, want %d", p.X, x)
			}
			x += p.Width
			sum += p.Width
		}
		if rl.Width != sum {
			t.Fatalf("line width %d, want %d", rl.Width, sum)
		}
	}
}

func TestLayoutStyledRunsFixedPoint(t *testing.T) {
	runs := []StyledRun{
		{Text: "hello ", Attr: TextAttr{}},
		{Text: "bold ", Attr: TextAttr{Bold: true}},
		{Text: "colored ", Attr: TextAttr{}, Color: color.RGBA{R: 1, G: 2, B: 3, A: 4}},
		{Text: "italic ", Attr: TextAttr{Italic: true}},
		{Text: "link", Attr: TextAttr{}, Link: "L"},
	}
	attrs := make([]TextAttr, len(runs))
	for i := range runs {
		attrs[i] = EnsureAttrDefaults(runs[i].Attr)
	}
	runStarts := make([]int, len(runs))
	acc := 0
	for i := range runs {
		runStarts[i] = acc
		acc += len([]rune(runs[i].Text))
	}
	for maxW := 120; maxW <= 400; maxW += 20 {
		rls := LayoutStyledRuns(runs, maxW)
		for _, rl := range rls {
			// reconstruct runs for this line
			var sub []StyledRun
			for _, p := range rl.Pieces {
				part := string([]rune(runs[p.Run].Text)[p.RuneStart:p.RuneEnd])
				sub = append(sub, StyledRun{
					Text:  part,
					Attr:  runs[p.Run].Attr,
					Color: runs[p.Run].Color,
					Link:  runs[p.Run].Link,
				})
			}
			subRls := LayoutStyledRuns(sub, rl.Width)
			if len(subRls) != 1 {
				t.Fatalf("maxW=%d line width=%d: got %d lines, want 1", maxW, rl.Width, len(subRls))
			}
			if len(subRls[0].Pieces) != len(rl.Pieces) {
				t.Fatalf("maxW=%d: pieces %d, want %d", maxW, len(subRls[0].Pieces), len(rl.Pieces))
			}
			for i, p := range subRls[0].Pieces {
				if p.Width != rl.Pieces[i].Width {
					t.Fatalf("maxW=%d piece %d width %d, want %d", maxW, i, p.Width, rl.Pieces[i].Width)
				}
			}
		}
	}
}
