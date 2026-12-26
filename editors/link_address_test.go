package editors

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestLinkOpensWhatItsSpellingNames — **invariant:** a link opens the address
// its source names, with escapes and character references read, wherever it is
// drawn, and the file keeps the spelling.
func TestLinkOpensWhatItsSpellingNames(t *testing.T) {
	for source, want := range map[string]string{
		`[tides](https://a.example.com/t?a=1&amp;b=2)`:    "https://a.example.com/t?a=1&b=2",
		`[tides](low\_tide.md)`:                           "low_tide.md",
		`[tides](low_tide.md)`:                            "low_tide.md",
		`<https://a.example.com/t?a=1&amp;b=2>`:           "https://a.example.com/t?a=1&b=2",
		`<https://a.example.com/low\_tide>`:               `https://a.example.com/low\_tide`,
		`[![here](here.png)](https://a.example.com/&lt;)`: "https://a.example.com/<",
	} {
		p, opened := cardReader(t, source, 500, core.AccessRead)
		if len(p.e.linkRegions) == 0 {
			t.Fatalf("%s: no link is drawn", source)
		}
		b := p.e.Bounds()
		r := p.e.linkRegions[0].rect
		r.X, r.Y = r.X+b.X, r.Y+b.Y
		p.click(p.middle(r), 1)
		if !slices.Equal(*opened, []string{want}) {
			t.Errorf("%s: a click opened %q, want %q", source, *opened, want)
		}

		p, opened = cardReader(t, "| A |\n| --- |\n| "+source+" |", 500, core.AccessRead)
		p.click(p.linkIn(p.cellAt(0, 0), 0), 1)
		p.tableAt(0).table.SetCellCursor(0, 0)
		p.press(1, core.KeyEnter)
		if !slices.Equal(*opened, []string{want, want}) {
			t.Errorf("%s in a cell: a click and Enter opened %q, want %q", source, *opened, want)
		}
	}
}

// TestPictureLoadsWhatItsSpellingNames — **invariant:** the host is asked for
// the picture the source names.
func TestPictureLoadsWhatItsSpellingNames(t *testing.T) {
	var asked []string
	src := `![Quay](low\_tide&amp;quay.png)`
	e := NewEditorFromSource("e", src, MarkdownFlavor{OnLoadImage: func(url string) image.Image {
		asked = append(asked, url)
		return nil
	}})
	newPerson(t, e, 300, 200)
	if !slices.Equal(asked, []string{"low_tide&quay.png"}) {
		t.Errorf("the host is asked for %q", asked)
	}
}

// TestBareAddressIsSavedAsWritten — **invariant:** an address that is its own
// text is written between angle brackets with the spelling it had, shows its
// character references read, and is the same address after any number of saves.
func TestBareAddressIsSavedAsWritten(t *testing.T) {
	for _, tc := range []struct{ src, saved, shows string }{
		{`https://a.example.com/?a=1&amp;b=2`, `<https://a.example.com/?a=1&amp;b=2>`, "https://a.example.com/?a=1&b=2"},
		{`<https://a.example.com/?a=1&amp;b=2>`, ``, "https://a.example.com/?a=1&b=2"},
		{`<https://a.example.com/x\_y>`, ``, `https://a.example.com/x\_y`},
		{`<https://a.example.com/x\\y\>`, ``, `https://a.example.com/x\\y\`},
		{`<https://a.example.com/a\&amp;b>`, ``, `https://a.example.com/a\&b`},
		{`**https://a.example.com/?a=1&amp;b=2**`, `[**https://a.example.com/?a=1&amp;b=2**](https://a.example.com/?a=1&amp;b=2)`, "https://a.example.com/?a=1&b=2"},
		{`[https://a.example.com/x\_y](https://a.example.com/x\_y)`, `<https://a.example.com/x_y>`, "https://a.example.com/x_y"},
		{`[https://a.example.com/x\\_y](https://a.example.com/x\\_y)`, `<https://a.example.com/x\_y>`, `https://a.example.com/x\_y`},
		{`[https://a.example.com/x_y](https://b.example.com/x_y)`, ``, "https://a.example.com/x_y"},
	} {
		want := tc.saved
		if want == "" {
			want = tc.src
		}
		p := readMarkdown(t, tc.src, 500, 200)
		p.shows(tc.shows)
		saved := strings.TrimSpace(p.e.Source())
		if saved != want {
			t.Errorf("%s is saved as %s, want %s", tc.src, saved, want)
		}
		if again := (MarkdownFlavor{}).Serialize(MarkdownFlavor{}.Parse(saved)); again != saved {
			t.Errorf("%s is saved as %s the second time, %s the first", tc.src, again, saved)
		}
	}
}

// TestRetargetedAddressChangesItsText — **invariant:** an address that is its
// own text shows the new address after its target is changed.
func TestRetargetedAddressChangesItsText(t *testing.T) {
	p := readMarkdown(t, `<https://a.example.com/?a=1&amp;b=2>`, 500, 200)
	at := FirstPosition(p.e.Doc)
	p.e.SetLink(Range{Anchor: at, Focus: at}, "", "https://b.example.com/")
	p.source("<https://b.example.com/>")
}
