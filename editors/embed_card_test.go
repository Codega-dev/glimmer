package editors

import (
	"image"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const tideFrame = `<iframe title="Tide &amp; wind table" width="600" height="371" src="https://sheets.example.com/tides/pubhtml?gid=1"></iframe>`

// cardReader is a person reading or editing src, and the links they opened.
func cardReader(t *testing.T, src string, w int, access core.Access) (*person, *[]string) {
	t.Helper()
	e := NewEditorFromSource("e", src, MarkdownFlavor{OnLoadImage: func(url string) image.Image {
		if strings.HasSuffix(url, "here.png") {
			return image.NewRGBA(image.Rect(0, 0, 40, 30))
		}
		return nil
	}})
	e.SetAccess(access)
	opened := &[]string{}
	t.Cleanup(e.SubscribeLinkActivated(func(l core.LinkTarget) { *opened = append(*opened, l.Href) }))
	return newPerson(t, e, w, 400), opened
}

func onlyEmbed(t *testing.T, e *Editor) *EmbedNode {
	t.Helper()
	var out *EmbedNode
	for _, l := range LeavesInOrder(e.Doc) {
		if eb, ok := l.(*EmbedNode); ok {
			if out != nil {
				t.Fatal("more than one embed")
			}
			out = eb
		}
	}
	if out == nil {
		t.Fatal("no embed")
	}
	return out
}

func cardsOf(eb *EmbedNode) []embedCard {
	if c, ok := eb.Renderer.(interface{ card() *cardStack }); ok {
		if s := c.card(); s != nil {
			return s.cards
		}
	}
	return nil
}

// TestUndrawableEmbedIsACard — **invariant:** what the editor cannot draw says
// what it is, and where.
func TestUndrawableEmbedIsACard(t *testing.T) {
	for _, tc := range []struct{ name, src, title, place, href string }{
		{"a frame", tideFrame, "Tide & wind table", "sheets.example.com/tides/pubhtml", "https://sheets.example.com/tides/pubhtml?gid=1"},
		{"a frame in a div", `<div class="wide"> <iframe name="Pilot's notice" src='//files.example.com/d/1/view'></iframe> </div>`,
			"Pilot's notice", "files.example.com/d/1/view", "https://files.example.com/d/1/view"},
		{"a frame with a comment", `<iframe src="https://a.example.com/"></iframe><!-- per week -->`, "a.example.com", "", "https://a.example.com/"},
		{"a page in picture syntax", `![Arrivals](https://charts.example.com/embed/7 "width=600 height=371")`,
			"Arrivals", "charts.example.com/embed/7", "https://charts.example.com/embed/7"},
		{"a page without a title", `![](https://charts.example.com/embed/7)`, "charts.example.com/embed/7", "", "https://charts.example.com/embed/7"},
		{"a picture that is not there", `![Mooring plan](plans/quay.png)`, "Mooring plan", "plans/quay.png", ""},
		{"a linked picture that is not there", `[![Mooring plan](quay.png)](berths.md)`, "Mooring plan", "berths.md", "berths.md"},
		{"a linked picture of another site", `[![Sign in](https://bank.example/login.png)](https://other.example/a?b=1&amp;c=2)`, "Sign in", "other.example/a", "https://other.example/a?b=1&c=2"},
		{"a linked picture without a title", `[![](quay.png)](mailto:crew@example.com)`, "mailto:crew@example.com", "", "mailto:crew@example.com"},
		{"an address with references", `![Tides](https://a.example.com/embed?a=1&amp;gid=2)`, "Tides", "a.example.com/embed", "https://a.example.com/embed?a=1&gid=2"},
		{"an address with an escape", `![Tides](https://a.example.com/\&amp;_b)`, "Tides", "a.example.com/&amp;_b", "https://a.example.com/&amp;_b"},
		{"an address without slashes", `![Tides](https:other.example)`, "Tides", "https:other.example", "https:other.example"},
		{"an address with one slash", `![](https:/other.example/a)`, "https:/other.example/a", "", "https:/other.example/a"},
		{"characters nobody sees", "![Low\u202e\u0007 tide](https://a.example.com/x%E2%80%AEgnp.exe%0Ab)", "Low tide", "a.example.com/x%E2%80%AEgnp.exe%0Ab", "https://a.example.com/x%E2%80%AEgnp.exe%0Ab"},
		{"a picture with nothing to say", `![](data:image/png;base64,AAAA)`, "Picture", "", ""},
	} {
		p, _ := cardReader(t, tc.src, 500, core.AccessRead)
		cards := cardsOf(onlyEmbed(t, p.e))
		if len(cards) != 1 {
			t.Errorf("%s: %d cards, want 1", tc.name, len(cards))
			continue
		}
		if c := cards[0]; c.title != tc.title || c.place != tc.place || c.href != tc.href {
			t.Errorf("%s: the card says %q at %q and opens %q, want %q, %q, %q", tc.name, c.title, c.place, c.href, tc.title, tc.place, tc.href)
		}
		if got := strings.TrimSpace(p.e.Source()); got != tc.src && !strings.Contains(tc.src, `\&`) {
			t.Errorf("%s: the file has %q", tc.name, got)
		}
	}
}

// TestHTMLThatIsMoreThanFramesShowsItsSource — **invariant:** a card never
// hides words, or an address that is not on the web.
func TestHTMLThatIsMoreThanFramesShowsItsSource(t *testing.T) {
	for _, src := range []string{
		`<div>Read this first. <iframe src="https://a.example.com/"></iframe></div>`,
		`<details><summary>More</summary>Words</details>`,
		`<iframe src="javascript:alert(1)"></iframe>`,
		`<iframe data-src="https://a.example.com/"></iframe>`,
		`<!-- a note -->`,
		`<div></div>`,
	} {
		if c := frameCards(src); c != nil {
			t.Errorf("%s shows as %v, want its source", src, c)
		}
	}
	if got := len(frameCards(`<div>` + tideFrame + tideFrame + `</div>`)); got != 2 {
		t.Errorf("two frames in a block are %d cards, want 2", got)
	}
}

func cardMiddle(t *testing.T, p *person) render.Point {
	t.Helper()
	r, ok := p.e.embedBounds[onlyEmbed(t, p.e).NodeID()]
	if !ok || r.H < 20 {
		t.Fatalf("the card is drawn at %v", r)
	}
	return render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

// TestCardOpensItsLink — **invariant:** a reader opens a card with a click or
// with Tab and Enter; a writer's click selects it, and Primary+click opens it.
func TestCardOpensItsLink(t *testing.T) {
	shapeTheme(t, render.Soft)
	const page = "https://sheets.example.com/tides/pubhtml?gid=1"
	for _, src := range []string{"Before.\n\n" + tideFrame + "\n\nAfter.", "Before.\n\n![Tides](" + page + ")\n\nAfter."} {
		p, opened := cardReader(t, src, 500, core.AccessRead)
		p.click(cardMiddle(t, p), 1)
		if len(*opened) != 1 || (*opened)[0] != page {
			t.Errorf("a reader's click opened %q, want %q", *opened, page)
		}

		p, opened = cardReader(t, src, 500, core.AccessRead)
		before := cloneImage(t, p.img)
		p.press(1, core.KeyTab)
		if at := cardMiddle(t, p); samePixels(before, p.img, at.Y-40, at.Y+40) {
			t.Error("nothing shows that the keyboard is on the card")
		}
		p.press(1, core.KeyEnter)
		if len(*opened) != 1 || (*opened)[0] != page {
			t.Errorf("Tab and Enter opened %q, want %q", *opened, page)
		}

		p, opened = cardReader(t, src, 500, core.AccessWrite)
		at := cardMiddle(t, p)
		p.click(at, 1)
		if len(*opened) != 0 {
			t.Errorf("a writer's click opened %q", *opened)
		}
		p.in.SetKey(core.KeyControl, true)
		p.in.SetKey(core.KeyMeta, true)
		p.click(at, 1)
		if len(*opened) != 1 || (*opened)[0] != page {
			t.Errorf("a writer's Primary+click opened %q, want %q", *opened, page)
		}
	}
}

func cloneImage(t *testing.T, src image.Image) image.Image {
	t.Helper()
	dst := image.NewRGBA(src.Bounds())
	for y := src.Bounds().Min.Y; y < src.Bounds().Max.Y; y++ {
		for x := src.Bounds().Min.X; x < src.Bounds().Max.X; x++ {
			dst.Set(x, y, src.At(x, y))
		}
	}
	return dst
}

func samePixels(a, b image.Image, y0, y1 int) bool {
	for y := max(0, y0); y < min(y1, a.Bounds().Dy()); y++ {
		for x := range a.Bounds().Dx() {
			if a.At(x, y) != b.At(x, y) {
				return false
			}
		}
	}
	return true
}

// TestCardFitsTheText — **invariant:** a card, and HTML shown as source, is no
// wider than the text it stands in.
func TestCardFitsTheText(t *testing.T) {
	long := "https://charts.example.com/" + strings.Repeat("very-long-name/", 20)
	for _, src := range []string{
		"![](" + long + ")", "- ![](" + long + ")", "> ![](" + long + ")", "Words ![](" + long + ") words",
		`<iframe src="` + long + `"></iframe>`, "<details>" + strings.Repeat("words and ", 40) + "</details>",
	} {
		for _, w := range []int{500, 240} {
			p, _ := cardReader(t, src, w, core.AccessRead)
			eb := onlyEmbed(t, p.e)
			r := p.e.embedBounds[eb.NodeID()]
			if pad := p.e.themedStyle().Padding; r.W < 40 || r.Right() > w-pad.Right {
				t.Errorf("%.30s… is at %v in a window of %d", src, r, w)
			}
		}
	}
}

// TestCardIsWorkedOutOnce — **invariant:** a frame draws a card from what the
// frames before worked out, whatever its address weighs, until the picture, the
// link, the width or the look changes.
func TestCardIsWorkedOutOnce(t *testing.T) {
	big := "data:image/svg+xml;base64," + strings.Repeat("QUJD", 750000)
	for _, src := range []string{"![Plan](" + big + ")", "[![Plan](" + big + ")](berths.md)", tideFrame} {
		p, _ := cardReader(t, src+"\n\nAfter.", 500, core.AccessRead)
		stack := onlyEmbed(t, p.e).Renderer.(interface{ card() *cardStack }).card
		card, laid := &stack().cards[0], stack().layout()
		for range 3 {
			p.frame()
			p.e.Repaint()
		}
		if &stack().cards[0] != card || stack().layout() != laid {
			t.Errorf("%.40s…: a frame works the card out again", src)
		}
		p.e.Layout(render.Rect{W: 200, H: 400})
		p.w = 200
		p.frame()
		if got := stack().layout(); got == laid || got.size.W >= laid.size.W {
			t.Errorf("%.40s…: the card is %v in a window of 200, %v in one of 500", src, got.size, laid.size)
		}
	}
}

// TestCardShapeComesFromTheTheme — **invariant:** a card and its focus ring are
// Soft whatever the global shape, unless EditorStyles.CardShape says otherwise.
func TestCardShapeComesFromTheTheme(t *testing.T) {
	shapeTheme(t, render.Sharp)
	for _, tc := range []struct {
		name  string
		role  render.ShapeRole
		round bool
	}{
		{"unset", render.ShapeInherit, true},
		{"sharp", render.Sharp, false},
		{"pill", render.Pill, true},
	} {
		theme.Active().Editor.CardShape = tc.role
		theme.Active().Tokens.OutlineVariant = theme.Active().Tokens.Primary // the card's edge
		c := cardFor("Tides", "https://a.example.com/", pageIcon)
		card := newShapeSurface()
		b := c.layout(300, false)
		c.paint(card, render.Point{}, b)

		ring := newShapeSurface()
		w := &cardWidget{BaseWidget: core.NewBaseWidget("card"), focused: true}
		w.SetBounds(render.Rect{W: b.size.W, H: b.size.H})
		w.Draw(ring)

		for what, s := range map[string]*canvas.CPUSurface{"card": card, "ring": ring} {
			// A square corner paints the two pixels beside it; a rounded one neither.
			img := s.Image()
			bare := img.RGBAAt(1, 0) == shapeBackdrop && img.RGBAAt(0, 1) == shapeBackdrop
			if bare != tc.round {
				t.Errorf("%s: the %s has a rounded corner = %v, want %v", tc.name, what, bare, tc.round)
			}
		}
	}
}
