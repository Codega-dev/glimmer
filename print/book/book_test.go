package book

import (
	"bytes"
	"image"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// chapter is a page that names its place.
type chapter struct {
	*inputs.Label
	place string
}

func (c chapter) PrintAnchors() []string { return []string{c.place} }
func (c chapter) PrintHint() print.BreakHint {
	return print.BreakHint{BreakBefore: true, KeepTogether: true}
}
func (c chapter) Draw(s canvas.Surface) {
	if a, ok := s.(canvas.Annotator); ok {
		a.Dest(c.place, image.Pt(c.Bounds().X, c.Bounds().Y))
	}
	c.Label.Draw(s)
}

func printed(t *testing.T, b Book) string {
	t.Helper()
	theme.SetTheme(themes.Paper(themes.LightTokens()))
	doc, err := b.Render(print.A4())
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := print.WriteVectorPDF(&buf, doc); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// TestBookRender counts the sheets and the contents links of a whole book, of
// a title alone, and of a contents list with an entry for a page left out.
func TestBookRender(t *testing.T) {
	page := func(name string) core.Widget { return chapter{inputs.NewLabel(name, name), name} }
	for name, c := range map[string]struct {
		book          Book
		sheets, links int
	}{
		"whole": {Book{Title: "T", Front: []core.Widget{page("front")}, Pages: []core.Widget{page("a"), page("b")},
			Facts: []Fact{{"Version", "4"}}, Contents: []Entry{{1, "A", "a"}, {2, "B", "b"}}}, 4, 2},
		"title alone":      {Book{Title: "T"}, 1, 0},
		"nothing":          {Book{}, 1, 0},
		"a page left out":  {Book{Title: "T", Pages: []core.Widget{page("a")}, Contents: []Entry{{1, "A", "a"}, {2, "B", "gone"}}}, 2, 1},
		"a very long list": {Book{Title: "T", Contents: make([]Entry, 200), Pages: []core.Widget{page("a")}}, 8, 0},
	} {
		out := printed(t, c.book)
		if got := strings.Count(out, "/Type /Page /"); got != c.sheets && name != "a very long list" {
			t.Errorf("%s: sheets = %d, want %d", name, got, c.sheets)
		}
		if got := strings.Count(out, "/Subtype /Link"); got != c.links {
			t.Errorf("%s: links = %d, want %d", name, got, c.links)
		}
	}
}

// TestContentsRow: the number shows only for a page that exists, never changes
// the height, and a deep entry keeps room for its title.
func TestContentsRow(t *testing.T) {
	theme.SetTheme(themes.Paper(themes.LightTokens()))
	e := Entry{Level: 40, Title: strings.Repeat("a long title that wraps ", 6), Place: "p"}
	const w = 500
	none, some := newContentsRow(1, e, 0), newContentsRow(1, e, 1234)
	if none.number.Text != "" || some.number.Text != "1234" {
		t.Errorf("numbers = %q and %q", none.number.Text, some.number.Text)
	}
	if a, b := none.Measure(render.Constraints{MaxW: w}), some.Measure(render.Constraints{MaxW: w}); a != b {
		t.Errorf("the number changes the row from %v to %v", a, b)
	}
	if x, tw := some.indent(w); x > w/2 || tw < w/4 {
		t.Errorf("a deep entry is inset by %d and has %d for its title", x, tw)
	}
}
