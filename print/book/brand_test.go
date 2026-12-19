package book

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// onPaper lays tests out as an application does, for the rest of the test.
func onPaper(t *testing.T, tokens func() theme.Tokens) {
	t.Helper()
	scale, active := render.UIScale(), theme.Active()
	t.Cleanup(func() { render.SetUIScale(scale); theme.SetTheme(active) })
	render.SetUIScale(themes.PrintScale)
	theme.SetTheme(themes.Paper(tokens()))
}

func paperSpec(s print.PageSpec) print.PageSpec {
	const k = themes.PrintScale
	return print.PageSpec{PageW: s.PageW * k, PageH: s.PageH * k, DPI: themes.PrintDPI,
		Margin: render.Box{Left: 64 * k, Right: 64 * k, Top: 40 * k, Bottom: 36 * k}}
}

var (
	navy  = color.RGBA{R: 0x12, G: 0x43, B: 0x5b, A: 0xff}
	sand  = color.RGBA{R: 0xf1, G: 0xe7, B: 0xd3, A: 0xff}
	slate = color.RGBA{R: 0x7a, G: 0x7a, B: 0x7a, A: 0xff}
	flame = color.RGBA{R: 0xe8, G: 0x55, B: 0x2d, A: 0xff}
	coral = color.RGBA{R: 0xf2, G: 0xa6, B: 0x5a, A: 0xff}
	white = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// slab is a picture of one colour with a clear edge.
func slab(w, h int, c color.RGBA) image.Image {
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			im.SetRGBA(x, y, c)
		}
	}
	return im
}

func ferry() Brand {
	return Brand{Name: "Harbour Ferry", LegalName: "Harbour Ferry Company Ltd", Website: "www.harbourferry.example",
		Confidential: "Confidential. For crew only.", Logo: slab(600, 200, white), Mark: slab(90, 90, navy), Cover: navy, Accent: coral}
}

const ferryTitle = "Safe operation of passenger ferries"

// manual is a book of n sections, printed from markdown, with sub headings
// under each.
func manual(n, sub int) Book {
	var md strings.Builder
	for i := range n {
		fmt.Fprintf(&md, "# Crossing %c\n\n", 'A'+i%26)
		for range 3 {
			md.WriteString(strings.Repeat("The crew checks each item before the first crossing. ", 12) + "\n\n")
		}
		for j := range sub {
			fmt.Fprintf(&md, "## Check %c%d\n\nIt is written down.\n\n", 'A'+i%26, j)
		}
	}
	fl := editors.MarkdownFlavor{}
	doc := fl.Parse(md.String())
	b := Book{Title: ferryTitle, Description: "How every crew prepares a vessel.", Edition: "Version 4", Note: "Printed copy",
		Facts: []Fact{{"Version", "4"}, {"Approved", "2031-05-14"}},
		Pages: editors.PrintBlocks(doc, fl, editors.PrintOptions{Name: "p", OutlineLevel: 1})}
	for _, h := range editors.PrintOutline(doc, "p") {
		b.Contents = append(b.Contents, Entry{Level: h.Level, Title: h.Title, Place: h.Place})
	}
	return b
}

// TestBookBrand covers the brand, the cover, where the contents go and the
// section numbers.
func TestBookBrand(t *testing.T) {
	onPaper(t, themes.LightTokens)
	letter := paperSpec(print.Letter())

	t.Run("empty", func(t *testing.T) {
		b := manual(3, 0)
		got := read(t, b, letter)
		cover := got.sheets[0]
		want := []string{ferryTitle, "How every crew prepares a vessel.", "Version", "4", "Approved", "2031-05-14", "Contents",
			"Crossing A", "2", "Crossing B", "2", "Crossing C", "3"}
		if have := got.all(1); !sameWords(have, strings.Join(want, " ")) {
			t.Errorf("the cover says %q, want only %q", have, want)
		}
		images := 0
		for _, sh := range got.sheets {
			images += sh.images
		}
		if images != 0 {
			t.Errorf("a book with no brand draws %d pictures", images)
		}
		if cover.fills[1].col != theme.Active().Tokens.Primary {
			t.Errorf("the ground is %v, want the theme's Primary", cover.fills[1].col)
		}
		if bare := read(t, Book{}, letter); len(bare.sheets) != 1 || len(bare.sheets[0].texts) != 0 {
			t.Errorf("a book of nothing prints %d sheets, the first saying %q", len(bare.sheets), bare.all(1))
		}
	})

	t.Run("full", func(t *testing.T) {
		b := manual(3, 0)
		b.Brand = ferry()
		got := read(t, b, letter)
		cover := got.all(1)
		for _, want := range []string{"© 2031 Harbour Ferry Company Ltd", "www.harbourferry.example", "Confidential. For crew only."} {
			if !strings.Contains(cover, want) {
				t.Errorf("the cover lacks %q: %q", want, cover)
			}
		}
		if strings.Contains(strings.ReplaceAll(cover, "Harbour Ferry Company", ""), "Harbour Ferry") {
			t.Errorf("the name stands beside the logo: %q", cover)
		}
		if got.sheets[0].images != 1 {
			t.Errorf("the cover has %d pictures, want the logo", got.sheets[0].images)
		}
		if c := got.sheets[0].fills[1].col; c != navy {
			t.Errorf("the ground is %v, want the brand's %v", c, navy)
		}
		for n := 2; n <= len(got.sheets); n++ {
			if !strings.Contains(got.all(n), "Confidential. For crew only.") || got.sheets[n-1].images != 1 {
				t.Errorf("sheet %d has %d marks and says %q", n, got.sheets[n-1].images, got.all(n))
			}
			title := got.find(t, n, ferryTitle)
			if got.find(t, n, "Confidential. For crew only.").y < got.sheets[n-1].h/2 || title.y > got.sheets[n-1].h/2 {
				t.Errorf("sheet %d: the title or the confidentiality line is at the wrong end", n)
			}
			if left := 64 * 0.75; title.x <= left {
				t.Errorf("sheet %d: the title at %.1f leaves the mark no room", n, title.x)
			}
		}
	})

	t.Run("name only", func(t *testing.T) {
		got := read(t, Book{Title: ferryTitle, Brand: Brand{Name: "Harbour Ferry"}}, letter)
		if have := got.all(1); !sameWords(have, "Harbour Ferry "+ferryTitle) {
			t.Errorf("the cover says %q", have)
		}
		if got.find(t, 1, "Harbour Ferry").y >= got.sheets[0].texts[1].y {
			t.Error("the name is not above the title")
		}
	})

	t.Run("year and words", func(t *testing.T) {
		for name, c := range map[string]struct {
			year  string
			facts []Fact
			legal string
			want  string
		}{
			"from a fact":     {"", []Fact{{"Crew", "2019 crew"}, {"Approved", "2031-05-14"}, {"Review", "2033-05-14"}}, "", "© 2031 Harbour Ferry Company Ltd"},
			"from the caller": {"2029", []Fact{{"Approved", "2031-05-14"}}, "", "© 2029 Harbour Ferry Company Ltd"},
			"none":            {"", []Fact{{"Approved", "May 2031"}}, "", "© Harbour Ferry Company Ltd"},
			"translated":      {"2029", nil, "%[2]s, alle Rechte vorbehalten, %[1]s", "Harbour Ferry Company Ltd, alle Rechte vorbehalten, 2029"},
		} {
			b := Book{Title: "T", Year: c.year, Facts: c.facts, Brand: Brand{LegalName: "Harbour Ferry Company Ltd"}, Words: Words{Legal: c.legal}}
			if got := read(t, b, letter).all(1); !strings.Contains(got, c.want) || strings.Contains(strings.Replace(got, c.want, "", 1), "©") {
				t.Errorf("%s: the cover says %q, want %q", name, got, c.want)
			}
		}
		b := manual(9, 0)
		b.Words = Words{Contents: "Inhalt", Page: "Seite %d von %d"}
		got := read(t, b, letter)
		if s := got.all(2); !strings.Contains(s, "Inhalt") || !strings.Contains(s, "Seite 2 von") || strings.Contains(s, "Contents") {
			t.Errorf("the words are not the caller's: %q", s)
		}
	})

	t.Run("contents", func(t *testing.T) {
		long := manual(8, 0)
		long.Title = strings.Repeat("Safe operation and emergency readiness of ferries ", 4)
		for i := range 18 {
			long.Facts = append(long.Facts, Fact{"Vessel " + strconv.Itoa(i), "Cleared for service"})
		}
		deeper := manual(4, 1)
		for i := range deeper.Contents { // as a document whose headings start at the second level
			deeper.Contents[i].Level++
		}
		for name, c := range map[string]struct {
			book    Book
			sheets  int // of contents; 0 on the cover
			columns int
		}{
			"eight":                {manual(8, 0), 0, 0},
			"nine":                 {manual(9, 0), 1, 1},
			"eight with no room":   {long, 1, 1},
			"four with sub levels": {deeper, 0, 0},
			"many sub levels":      {manual(8, 6), 1, 2},
			"twenty":               {manual(20, 0), 1, 1}, // one column holds them
			"sixty":                {manual(60, 0), 2, 2},
			"thirty":               {manual(30, 0), 1, 2},
		} {
			for _, numbered := range []bool{false, true} {
				for sheet, spec := range map[string]print.PageSpec{"letter": letter, "A4": paperSpec(print.A4())} {
					b := c.book
					b.Brand, b.Numbered = ferry(), numbered
					name := fmt.Sprintf("%s, %s, numbered %v", name, sheet, numbered)
					checkContents(t, name, b, read(t, b, spec), c.sheets, c.columns)
				}
			}
		}
	})

	t.Run("numbers", func(t *testing.T) {
		b := manual(3, 1)
		plain := read(t, b, letter)
		b.Numbered = true
		got := read(t, b, letter)
		for i, title := range []string{"Crossing A", "Crossing B", "Crossing C"} {
			n := strconv.Itoa(i + 1)
			at := got.places[b.Contents[2*i].Place]
			above := sheetText{}
			heading, _ := got.sheets[at.sheet-1].line(title)
			for _, run := range got.sheets[at.sheet-1].texts {
				if run.text == n && run.y > at.y && above.text == "" {
					above = run
				}
			}
			if above.text == "" || heading.text == "" || above.y >= heading.y || heading.y-above.y > 40 || heading.y-above.y < heading.size || math.Abs(above.x-heading.x) > 2 {
				t.Errorf("section %s: its number %+v does not stand over its heading %+v", n, above, heading)
			}
			if above.y-at.y > above.size*1.5 {
				t.Errorf("section %s: a link goes to %.1f, past the number at %.1f", n, at.y, above.y)
			}
			mark := got.marks[2*i]
			if mark.title != n+" "+title || mark.at != at {
				t.Errorf("section %s: bookmark %+v, want one with the number at %+v", n, mark, at)
			}
			if was := plain.marks[2*i].title; was != title {
				t.Errorf("a book without numbers has the bookmark %q", was)
			}
			if sub := got.marks[2*i+1].title; sub != "Check "+string(rune('A'+i))+"0" {
				t.Errorf("a heading below a section has the bookmark %q", sub)
			}
		}
	})

	t.Run("number stays with a split block", func(t *testing.T) {
		fl := editors.MarkdownFlavor{}
		doc := fl.Parse(strings.Repeat("The crew checks each item before the first crossing. ", 400))
		b := Book{Title: "T", Numbered: true, Contents: []Entry{{1, "All", "p"}}, Pages: editors.PrintBlocks(doc, fl, editors.PrintOptions{Name: "p"})}
		got := read(t, b, letter)
		if len(got.sheets) < 3 {
			t.Fatalf("a long paragraph took %d sheets", len(got.sheets))
		}
		for n := 2; n <= len(got.sheets); n++ {
			has := slices.ContainsFunc(got.sheets[n-1].texts, func(r sheetText) bool { return r.text == "1" })
			if has != (n == 2) {
				t.Errorf("sheet %d: the section number is there: %v", n, has)
			}
			inside(t, fmt.Sprint("split, sheet ", n), got.sheets[n-1])
		}
	})

	t.Run("colours", func(t *testing.T) {
		grounds := map[string]color.RGBA{"none": {}, "pale": sand, "dark": navy, "mid": slate, "saturated": flame,
			"white": white, "black": {A: 0xff}, "blue": {B: 0xff, A: 0xff}, "yellow": {R: 0xff, G: 0xff, A: 0xff}}
		for mode, tokens := range map[string]func() theme.Tokens{"light": themes.LightTokens, "dark": themes.DarkTokens} {
			onPaper(t, tokens)
			for name, ground := range grounds {
				for _, accent := range []color.RGBA{{}, coral, ground} {
					b := manual(1, 1)
					b.Brand = ferry()
					b.Brand.Cover, b.Brand.Accent, b.Numbered = ground, accent, true
					readable(t, fmt.Sprintf("%s theme, %s cover, accent %v", mode, name, accent), read(t, b, letter))
				}
			}
			// Every tone of a few hues, through the middle where no ink has much
			// to spare.
			for v := range 256 {
				tone := uint8(v)
				for _, ground := range []color.RGBA{{R: tone, G: tone, B: tone, A: 0xff}, {R: tone, A: 0xff}, {G: tone, A: 0xff}, {R: 0xff, G: tone, A: 0xff}, {R: tone, G: 0x80, B: 0xff, A: 0xff}} {
					in := Book{Brand: Brand{Cover: ground, Accent: ground}}.coverInks()
					for _, c := range []color.RGBA{in.ink, in.quiet, in.accent} {
						if r := render.ContrastRatio(c, in.ground); in.ground != ground || r < render.TextContrastMin {
							t.Errorf("%s theme: %v on %v has a contrast of %.2f", mode, c, ground, r)
						}
					}
				}
			}
		}
	})

	t.Run("pictures", func(t *testing.T) {
		sp := theme.Active().Tokens.Space
		for name, c := range map[string]struct {
			img      image.Image
			w, h     int
			plate    bool
			onGround color.RGBA
		}{
			"large":           {slab(2000, 1000, white), 2 * sp(coverLogoHMult), sp(coverLogoHMult), false, navy},
			"wide":            {slab(4000, 400, white), sp(coverLogoWMult), sp(coverLogoWMult) / 10, false, navy},
			"small":           {slab(60, 20, white), 60, 20, false, navy},
			"dark on dark":    {slab(600, 200, navy), 2, 1, true, navy},
			"pale on pale":    {slab(600, 200, sand), 2, 1, false, white}, // no plate helps it
			"dark on pale":    {slab(600, 200, navy), 2, 1, false, sand},
			"nothing to show": {image.NewRGBA(image.Rect(0, 0, 0, 0)), 0, 0, false, navy},
		} {
			cv := newCover(Book{Title: "T", Brand: Brand{Name: "Harbour Ferry", Logo: c.img, Cover: c.onGround}}, letter, nil)
			cv.Layout(render.Rect{W: letter.PageW, H: letter.PageH})
			if c.w == 0 {
				if cv.logo != nil || cv.name == nil {
					t.Errorf("%s: an empty logo takes the name's place", name)
				}
				continue
			}
			if cv.plate != c.plate {
				t.Errorf("%s: plate = %v", name, cv.plate)
			}
			got := cv.logo.DisplayedRect()
			src := c.img.Bounds()
			if got.W > src.Dx() || got.H > src.Dy() || got.W > sp(coverLogoWMult) || got.H > sp(coverLogoHMult) {
				t.Errorf("%s: a picture of %v is drawn at %v", name, src, got)
			}
			if off := math.Abs(float64(got.W)/float64(got.H)/(float64(src.Dx())/float64(src.Dy())) - 1); off > 0.02 {
				t.Errorf("%s: the proportions are off by %.3f", name, off)
			}
			if c.w > 2 && (got.W != c.w || got.H != c.h) {
				t.Errorf("%s: drawn at %d by %d, want %d by %d", name, got.W, got.H, c.w, c.h)
			}
		}
	})

	t.Run("cover holds anything", func(t *testing.T) {
		for name, change := range map[string]func(*Book){
			"plain":         func(*Book) {},
			"no brand":      func(b *Book) { b.Brand = Brand{} },
			"long title":    func(b *Book) { b.Title = strings.Repeat("Safe operation of every ferry in the harbour ", 5) },
			"endless title": func(b *Book) { b.Title = strings.Repeat("Safe operation of every ferry in the harbour ", 60) },
			"one long word": func(b *Book) { b.Title = strings.Repeat("Fahrgastschiff", 12) },
			"long texts":    func(b *Book) { b.Description = strings.Repeat("Every crew, in any weather. ", 40) },
			"many facts":    func(b *Book) { b.Facts = slices.Repeat(b.Facts, 40) },
			"long fact": func(b *Book) {
				b.Facts = append(b.Facts, Fact{strings.Repeat("Applies to ", 8), strings.Repeat("crews ", 80)})
			},
			"long legal text": func(b *Book) { b.Brand.Confidential = strings.Repeat("Do not copy this document. ", 20) },
			"long website":    func(b *Book) { b.Brand.Website = "www." + strings.Repeat("harbourferry", 12) + ".example" },
			"long entries": func(b *Book) {
				b.Contents = slices.Clone(b.Contents)
				for i := range b.Contents {
					b.Contents[i].Title = strings.Repeat("A long crossing ", 12)
				}
			},
		} {
			for sheet, spec := range map[string]print.PageSpec{"letter": letter, "A4": paperSpec(print.A4()), "a small sheet": {PageW: 1000, PageH: 1300, DPI: themes.PrintDPI}} {
				for _, n := range []int{0, 8} {
					b := manual(n, 0)
					b.Brand = ferry()
					change(&b)
					b.Words, b.Contents = b.Words.orEnglish(), fromLevelOne(b.Contents)
					var rows []*contentsRow
					if b.contentsOnCover(spec) {
						rows = b.rows(noPage)
					}
					cv := newCover(b, spec, rows)
					cv.Layout(render.Rect{W: spec.PageW, H: spec.PageH})
					name := fmt.Sprintf("%s, %s, %d entries", name, sheet, n)
					if len(rows) > 0 && cv.shrink != 1 {
						t.Errorf("%s: contents on a cover drawn at %.2f", name, cv.shrink)
					}
					apart(t, name, cv.canvas(), cv.Children())
				}
			}
		}
	})

	t.Run("title", func(t *testing.T) {
		for title, want := range map[string]struct {
			role  theme.UITextStyleVariant
			lines int
		}{
			"Ferries":  {theme.UITextStyleDisplayLarge, 1},
			ferryTitle: {theme.UITextStyleDisplayLarge, 2},
			"Safe operation, maintenance and emergency readiness of passenger and vehicle ferries on the inner harbour": {theme.UITextStyleDisplayMedium, 3},
			"Fahrgastschifffahrtssicherheitsvorschriften":                                                               {theme.UITextStyleDisplaySmall, 1},
		} {
			cv := newCover(Book{Title: title}, letter, nil)
			cv.Layout(render.Rect{W: letter.PageW, H: letter.PageH})
			line := inputs.NewLabel("line", "X")
			line.Typography = cv.title.Typography
			if lines := cv.title.Bounds().H / heightAt(line, letter.PageW); cv.title.Typography != want.role || lines != want.lines {
				t.Errorf("%q is set in role %d on %d lines, want %d on %d", title, cv.title.Typography, lines, want.role, want.lines)
			}
		}
		// The measure is as narrow as the number of lines allows.
		cv := newCover(Book{Title: ferryTitle}, letter, nil)
		cv.Layout(render.Rect{W: letter.PageW, H: letter.PageH})
		if h := cv.title.Bounds().H; heightAt(cv.title, cv.titleW-1) <= h {
			t.Errorf("the title could be narrower than %d and keep its lines", cv.titleW)
		}
	})

	t.Run("running header and footer", func(t *testing.T) {
		long := strings.Repeat("Safe operation of every ferry in the harbour ", 6)
		w := letter.ContentW()
		for name, change := range map[string]func(*Book){
			"short":        func(*Book) {},
			"long title":   func(b *Book) { b.Title = long },
			"long edition": func(b *Book) { b.Title, b.Edition = long, long },
			"long notice":  func(b *Book) { b.Brand.Confidential = long },
			"long page":    func(b *Book) { b.Words.Page = "Sheet %d of the %d sheets that make up this whole document for crews" },
			"endless page": func(b *Book) { b.Words.Page = long + "%d %d" },
			"all long":     func(b *Book) { b.Title, b.Edition, b.Note, b.Brand.Confidential = long, long, long, long },
			"wide mark":    func(b *Book) { b.Brand.Mark = slab(3000, 100, navy) },
			"no brand":     func(b *Book) { b.Brand = Brand{} },
		} {
			b := Book{Title: ferryTitle, Edition: "Version 4", Note: "Printed copy", Brand: ferry()}
			change(&b)
			b.Words = b.Words.orEnglish()
			height := map[bool]int{}
			for _, page := range []int{1, 10, 1000} {
				for foot, chrome := range map[bool]core.Widget{false: b.header(print.PageContext{Page: page, Total: page}), true: b.footer(print.PageContext{Page: page, Total: page})} {
					h := chrome.Measure(render.Constraints{MaxW: w}).H
					if was, ok := height[foot]; ok && was != h {
						t.Errorf("%s: the height changes with the page number, from %d to %d", name, was, h)
					}
					height[foot] = h
					chrome.Layout(render.Rect{W: w, H: h})
					apart(t, name, chrome.Base().Bounds(), chrome.Base().Children())
				}
			}
		}
		b := Book{Title: long, Edition: "Version 4", Note: "Printed copy", Brand: ferry(), Words: Words{}.orEnglish()}
		b.Brand.Confidential = long
		r := b.footer(print.PageContext{Page: 1, Total: 1}).(*running)
		r.Layout(render.Rect{W: w, H: r.Measure(render.Constraints{MaxW: w}).H})
		if r.notice.Truncate != inputs.TruncateNone || heightAt(r.notice, r.notice.Bounds().W) > r.notice.Bounds().H {
			t.Error("the confidentiality line is cut")
		}
	})
}

// sameWords reports whether two texts hold the same words, in any order.
func sameWords(a, b string) bool {
	x, y := strings.Fields(a), strings.Fields(b)
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(x, y)
}

// checkContents checks where the contents of b are, that every entry's link,
// page number and bookmark lead to its heading, and that nothing leaves a
// sheet.
func checkContents(t *testing.T, name string, b Book, got readBook, sheets, columns int) {
	t.Helper()
	first, last := 1, 1
	if sheets > 0 {
		first, last = 2, 1+sheets
	}
	var links []sheetLink
	var on []int
	for n, sh := range got.sheets {
		inside(t, fmt.Sprintf("%s, sheet %d", name, n+1), sh)
		for _, l := range sh.links {
			links, on = append(links, l), append(on, n+1)
		}
	}
	if len(links) != len(b.Contents) || len(got.marks) != len(b.Contents) {
		t.Fatalf("%s: %d links and %d bookmarks for %d entries", name, len(links), len(got.marks), len(b.Contents))
	}
	if on[0] != first || on[len(on)-1] != last {
		t.Errorf("%s: contents on sheets %d to %d, want %d to %d", name, on[0], on[len(on)-1], first, last)
	}
	if head := strings.Contains(got.all(first), "Contents"); !head {
		t.Errorf("%s: the list has no heading", name)
	}
	at := map[int]bool{}
	section := 0
	for i, l := range links {
		at[int(l.x0)] = true
		e := b.Contents[i]
		place, ok := got.places[e.Place]
		if l.place != e.Place || !ok {
			t.Fatalf("%s: link %d goes to %q, want %q", name, i, l.place, e.Place)
		}
		var row []string
		for _, run := range got.sheets[on[i]-1].texts {
			if run.x >= l.x0-1 && run.x < l.x1 && run.y > l.y0 && run.y <= l.y1 {
				row = append(row, run.text)
			}
		}
		want := []string{e.Title, strconv.Itoa(place.sheet)}
		top := e.Level == b.Contents[0].Level
		if top {
			section++
		}
		if b.Numbered && top {
			want = append(want, strconv.Itoa(section))
		}
		if !sameWords(strings.Join(row, " "), strings.Join(want, " ")) {
			t.Errorf("%s: row %d says %q, want %q", name, i, row, want)
		}
		if heading := got.find(t, place.sheet, e.Title); heading.y < place.y || heading.y-place.y > 60 {
			t.Errorf("%s: %q is at %.1f, its place at %.1f", name, e.Title, heading.y, place.y)
		}
		if got.marks[i].at != place || !strings.HasSuffix(got.marks[i].title, e.Title) {
			t.Errorf("%s: bookmark %+v, want %q at %+v", name, got.marks[i], e.Title, place)
		}
		for j := range i {
			if o := links[j]; on[j] == on[i] && o.x0 < l.x1-.1 && l.x0 < o.x1-.1 && o.y0 < l.y1-.1 && l.y0 < o.y1-.1 {
				t.Errorf("%s: links %d and %d overlap", name, j, i)
			}
		}
	}
	if right := links[0].x1; columns == 1 && right < got.sheets[0].w-64*0.75-1 {
		t.Errorf("%s: a list in one column ends at %.1f", name, right)
	}
	if columns > 0 && len(at) != columns {
		t.Errorf("%s: the list is in %d columns, want %d", name, len(at), columns)
	}
}

// inside checks that every text and link of a sheet is within it.
func inside(t *testing.T, name string, sh readSheet) {
	t.Helper()
	const edge = 20 // points: no text of a book is nearer to the edge
	for _, r := range sh.texts {
		face := r.size * 0.4 // a character is wider than this on average
		if r.x < edge || r.x+face*float64(len([]rune(r.text))) > sh.w-edge/2 || r.y-r.size < edge/2 || r.y > sh.h-edge {
			t.Errorf("%s: %q at %.1f, %.1f leaves the sheet of %.0f by %.0f", name, r.text, r.x, r.y, sh.w, sh.h)
		}
	}
	for _, l := range sh.links {
		if l.x0 < edge || l.x1 > sh.w-edge || l.y0 < edge || l.y1 > sh.h-edge {
			t.Errorf("%s: link %+v leaves the sheet", name, l)
		}
	}
}

// readable checks every text of the book against the last ground painted
// under it.
func readable(t *testing.T, name string, got readBook) {
	t.Helper()
	for n, sh := range got.sheets {
		for _, r := range sh.texts {
			ground := color.RGBA{}
			for _, f := range sh.fills {
				if f.x0 <= r.x && r.x < f.x1 && f.y0 < r.y && r.y <= f.y1 {
					ground = f.col
				}
			}
			if c := render.ContrastRatio(r.col, ground); c < render.TextContrastMin {
				t.Errorf("%s: sheet %d: %q in %v on %v has a contrast of %.2f", name, n+1, r.text, r.col, ground, c)
			}
		}
	}
}

// apart checks that widgets are inside b, do not overlap, and are as large as
// what they show.
func apart(t *testing.T, name string, b render.Rect, kids []core.Widget) {
	t.Helper()
	rects := make([]render.Rect, len(kids))
	for i, w := range kids {
		r := w.Base().Bounds()
		rects[i] = r
		l, isText := w.(*inputs.Label)
		if isText && l.Text == "" {
			rects[i] = render.Rect{}
			continue
		}
		if r.X < b.X || r.Y < b.Y || r.Right() > b.Right() || r.Bottom() > b.Bottom() {
			t.Errorf("%s: %s at %v is outside %v", name, w.ID(), r, b)
		}
		if isText {
			room := render.Constraints{}
			if l.Wrap {
				room.MaxW = r.W
			}
			need := l.Measure(room)
			if l.Truncate == inputs.TruncateEllipsis {
				need.W = 0
			}
			if need.H > r.H || need.W > r.W {
				t.Errorf("%s: %s needs %v and has %v", name, w.ID(), need, r)
			}
		}
		for j := range i {
			o := rects[j]
			if o.X < r.Right() && r.X < o.Right() && o.Y < r.Bottom() && r.Y < o.Bottom() {
				t.Errorf("%s: %s at %v overlaps %s at %v", name, w.ID(), r, kids[j].ID(), o)
			}
		}
		if row, ok := w.(*contentsRow); ok {
			apart(t, name, row.Bounds(), row.Children())
		}
	}
}

var _ canvas.Annotator = (*numberedSurface)(nil)
