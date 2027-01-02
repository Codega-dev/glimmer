package slideedit

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/slides"
	"github.com/ricochet2200/glimmer/slidescript"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

const deckText = `---
title: Tour
---

---
title: One   # kept as written
background: pier.png
---

# First

Lead text.

|| ### Pier

Bring cash.

|| Market

![Fish](fish.png)

- Bread

:::node x=10% y=70% width=20% step=1
Mind the step
:::

:::region x=50% y=10% w=20% h=20% grow=1.5
:::

---
title: Two
---

Second
`

// open returns an editor of deckText, w by h pixels, that applies its own edits
// to a text kept beside it as a host does.
func open(t *testing.T, th *theme.Theme, w, h int) (*DeckEditor, *string) {
	t.Helper()
	was := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(was) })
	d := dispatch.NewDispatcher()
	before := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(before) })
	e := NewDeckEditor("ed")
	e.SetFlavor(editors.MarkdownFlavor{OnLoadImage: func(string) image.Image {
		img := image.NewRGBA(image.Rect(0, 0, 160, 90))
		for y := range 90 {
			for x := range 160 {
				img.SetRGBA(x, y, color.RGBA{uint8(80 + x/2), uint8(140 + y/2), 200, 255})
			}
		}
		return img
	}})
	doc := deckText
	e.SetSource(doc)
	e.SubscribeEdited(func(c Edited) {
		doc = doc[:c.Span.Start] + c.Text + doc[c.Span.End:]
		if doc != c.Source {
			t.Fatalf("the reported range does not make the reported text")
		}
		e.SetSource(doc)
	})
	e.Layout(render.Rect{W: w, H: h})
	return e, &doc
}

func (s *stage) pixelPoint(x, y float64) render.Point {
	px, py := s.pixel(x, y)
	return render.Point{X: int(px), Y: int(py)}
}

func drag(e *DeckEditor, x0, y0, x1, y1 float64, mods core.Modifiers) {
	s := e.stage
	s.press(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: s.pixelPoint(x0, y0), Modifiers: mods})
	s.move(&core.MouseMoveEvent{Pos: s.pixelPoint((x0+x1)/2, (y0+y1)/2)})
	s.move(&core.MouseMoveEvent{Pos: s.pixelPoint(x1, y1)})
	s.release(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: s.pixelPoint(x1, y1)})
}

func click(e *DeckEditor, x, y float64) { drag(e, x, y, x, y, 0) }

func value(t *testing.T, e *DeckEditor, key string) any {
	t.Helper()
	for _, r := range e.rows.rows {
		if r.Key == data.Key(key) {
			return r.Value
		}
	}
	t.Fatalf("no row %q", key)
	return nil
}

func has(e *DeckEditor, key string) bool {
	for _, r := range e.rows.rows {
		if r.Key == data.Key(key) {
			return true
		}
	}
	return false
}

// near allows for the pixels a pointer moves in.
func near(t *testing.T, what, got string, want float64) {
	t.Helper()
	if v := 100 * slidescript.PercentFraction(got); v < want-0.3 || v > want+0.3 || !strings.HasSuffix(got, "%") {
		t.Errorf("%s is %s, want about %v%%", what, got, want)
	}
}

func wantOnly(t *testing.T, doc, old, now string) {
	t.Helper()
	if want := strings.Replace(deckText, old, now, 1); doc != want {
		t.Errorf("the deck is\n%s\nwant %q for %q only", doc, now, old)
	}
}

func TestDragMovesACallout(t *testing.T) {
	e, doc := open(t, themes.Light(), 1400, 800)
	edits := 0
	e.SubscribeEdited(func(Edited) { edits++ })
	drag(e, 140, 510, 268, 438, 0)
	if e.Selection() != (Selection{Kind: SelectOverlay, Overlay: slidescript.KindNode}) {
		t.Fatalf("selected %+v", e.Selection())
	}
	if edits != 1 {
		t.Errorf("a drag is %d edits, want one", edits)
	}
	n := e.Show().Deck().Slides[0].Nodes[0]
	near(t, "x", n.X, 20)
	near(t, "y", n.Y, 60)
	wantOnly(t, *doc, "x=10% y=70%", "x="+n.X+" y="+n.Y)
	drag(e, 300, 450, 5000, 5000, 0)
	n = e.Show().Deck().Slides[0].Nodes[0]
	if n.X != "80%" {
		t.Errorf("dragged out of the slide it is at %s, want 80%%", n.X)
	}
}

func TestCancelledDragChangesNothing(t *testing.T) {
	e, doc := open(t, themes.Light(), 1400, 800)
	s := e.stage
	s.press(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: s.pixelPoint(140, 510)})
	s.move(&core.MouseMoveEvent{Pos: s.pixelPoint(400, 300)})
	if e.Show().Source() == deckText {
		t.Error("the drag does not show")
	}
	s.key(&core.KeyEvent{Key: core.KeyEscape})
	if *doc != deckText || e.Show().Source() != deckText {
		t.Error("Escape left the drag in the deck")
	}
}

func TestResizeAndTurn(t *testing.T) {
	e, _ := open(t, themes.Light(), 1400, 800)
	e.Select(Selection{Kind: SelectOverlay, Overlay: slidescript.KindRegion})
	drag(e, 896, 216, 1024, 288, 0)
	r := e.Show().Deck().Slides[0].Regions[0]
	near(t, "width", r.W, 30)
	near(t, "height", r.H, 30)
	o, _ := e.stage.selected()
	x, y := e.stage.turnPoint(o)
	cx, cy := o.Box.X+o.Box.W/2, o.Box.Y+o.Box.H/2
	drag(e, x, y, cx+200, cy+10, core.ModShift)
	if r = e.Show().Deck().Slides[0].Regions[0]; r.Rotate != "-90deg" && r.Rotate != "90deg" {
		t.Errorf("turned to %q, want a quarter", r.Rotate)
	}
	e.Select(Selection{Kind: SelectOverlay, Overlay: slidescript.KindNode})
	o, _ = e.stage.selected()
	drag(e, o.Box.X+o.Box.W, o.Box.Y+o.Box.H, o.Box.X+o.Box.W+128, o.Box.Y+o.Box.H+50, 0)
	near(t, "callout width", e.Show().Deck().Slides[0].Nodes[0].Width, 30)
}

func TestCroppedPictureKeepsWhatARegionPointsAt(t *testing.T) {
	e, _ := open(t, themes.Light(), 1400, 800)
	e.setValue("crop/left", 20.0)
	e.setValue("crop/top", 20.0)
	e.Select(Selection{Kind: SelectOverlay, Overlay: slidescript.KindRegion})
	o, _ := e.stage.selected()
	drag(e, o.Box.X+20, o.Box.Y+20, o.Box.X+148, o.Box.Y+20, 0)
	moved, _ := e.stage.selected()
	if dx := moved.Box.X - o.Box.X; dx < 125 || dx > 131 {
		t.Errorf("the region moved %.1f on the slide, the pointer 128", dx)
	}
	near(t, "x in the picture", e.Show().Deck().Slides[0].Regions[0].X, 58)
}

func TestCropTool(t *testing.T) {
	e, doc := open(t, themes.Light(), 1400, 800)
	e.runCommand("crop")
	if !e.cropping || e.stage.slide.IsVisible() {
		t.Fatal("cropping does not show the whole picture")
	}
	drag(e, 0, 360, 128, 360, 0)
	drag(e, 704, 720, 704, 648, 0)
	c := e.Show().Deck().Slides[0].Crop
	if c == nil || c.Left < 0.098 || c.Left > 0.102 || c.Bottom < 0.098 || c.Bottom > 0.102 || c.Top != 0 || c.Right != 0 {
		t.Fatalf("crop is %+v", c)
	}
	drag(e, 640, 360, 0, 360, 0)
	if c = e.Show().Deck().Slides[0].Crop; c.Left != 0 || c.Right < 0.098 {
		t.Errorf("moved left the crop is %+v", c)
	}
	e.runCommand("cropall")
	if !strings.Contains(*doc, "title: Tour\ncrop: ") {
		t.Errorf("the deck has no crop:\n%s", *doc)
	}
	e.stage.key(&core.KeyEvent{Key: core.KeyEscape})
	if e.cropping {
		t.Error("Escape does not end cropping")
	}
}

func TestClickSelectsTextAndPictures(t *testing.T) {
	e, _ := open(t, themes.Light(), 1400, 800)
	d := e.Show().Slide(0)
	mid := func(b slidescript.Rect) (float64, float64) { return b.X + 5, b.Y + 5 }
	for _, p := range d.Texts() {
		click(e, 1279, 719)
		x, y := mid(p.Box)
		click(e, x, y)
		if want := (Selection{Kind: SelectText, Text: p.Region, Index: p.Index}); e.Selection() != want && p.Index != 1 {
			t.Errorf("a click on %+v selects %+v", want, e.Selection())
		}
	}
	pictures := d.Pictures(e.layout())
	if len(pictures) != 1 {
		t.Fatalf("%d pictures on the slide", len(pictures))
	}
	click(e, 1279, 719)
	if e.Selection() != (Selection{}) {
		t.Errorf("a click on nothing selects %+v", e.Selection())
	}
	x, y := mid(pictures[0].Box)
	click(e, x, y)
	if e.Selection() != (Selection{Kind: SelectPicture}) {
		t.Errorf("a click on the picture selects %+v", e.Selection())
	}
}

func TestTypedTextGoesIntoItsPlace(t *testing.T) {
	e, doc := open(t, themes.Light(), 1400, 800)
	e.Select(Selection{Kind: SelectText, Text: slidescript.ColumnBodyText})
	if got := e.text.Source(); got != "Bring cash." {
		t.Fatalf("the field has %q", got)
	}
	e.typed("Bring *coins*.")
	wantOnly(t, *doc, "Bring cash.", "Bring *coins*.")
	e.typed("")
	e.typed("Again")
	if b := e.Show().Deck().Slides[0].Columns[0].Body; b != "Again" {
		t.Errorf("typed into an emptied column: %q", b)
	}
	e.SetIndex(1)
	e.typed("Two\nlines")
	if s := e.Show().Deck().Slides[1].Config.Speaker; strings.TrimSpace(s) != "Two\nlines" {
		t.Errorf("speaker notes are %q", s)
	}
	e.Select(Selection{Kind: SelectText, Text: slidescript.LeadText})
	e.typed("")
	if e.Show().Len() != 2 {
		t.Error("deleting a slide's last word deleted the slide")
	}
	e.typed("Third")
	if l := e.Show().Deck().Slides[1].Lead; l != "Third" {
		t.Errorf("the lead is %q", l)
	}
}

func TestInspectorWritesOnlyItsValue(t *testing.T) {
	e, doc := open(t, themes.Light(), 1400, 800)
	reloads := 0
	e.rows.changes.Subscribe(func(data.Change[inputs.PropertyRow]) { reloads++ })
	e.setValue("slide/align", "center")
	wantOnly(t, *doc, "background: pier.png\n", "background: pier.png\nalign: center\n")
	e.setValue("slide/align", "left")
	wantOnly(t, *doc, "", "")
	e.setValue("slide/background", "#0b3d91")
	if e.Show().Deck().Slides[0].Config.Background != "#0b3d91" {
		t.Error("a colour is not written so that it reads back")
	}
	e.setValue("slide/background", "pier.png")
	reloads = 0
	e.setValue("slide/title", "A")
	e.setValue("slide/title", "Ab")
	if reloads != 0 {
		t.Error("typing a name builds the fields anew")
	}
	e.Select(Selection{Kind: SelectOverlay, Overlay: slidescript.KindNode})
	e.setValue("over/step", 3)
	e.setValue("over/rotate", -8.0)
	n := e.Show().Deck().Slides[0].Nodes[0]
	if n.Step != 3 || n.Rotate != "-8deg" || value(t, e, "over/rotate") != -8.0 {
		t.Errorf("the callout is %+v", n)
	}
	e.Select(Selection{Kind: SelectPicture})
	e.setValue("picture/width", 200)
	if w := e.layout().Images[0].Width; w != 200 {
		t.Errorf("the picture is %d wide", w)
	}
	e.runCommand("delete")
	if len(e.layout().Images) != 0 || e.Selection() != (Selection{}) {
		t.Error("the picture is still there, or selected")
	}
}

func TestSlidesAreAddedMovedAndDeleted(t *testing.T) {
	e, _ := open(t, themes.Light(), 1400, 800)
	names := func() string {
		var out []string
		for i := range e.Show().Len() {
			out = append(out, e.Show().Name(i))
		}
		return strings.Join(out, ",")
	}
	want := func(list string, at int) {
		t.Helper()
		if names() != list || e.Index() != at || e.strip.Selected() != at {
			t.Errorf("slides %s at %d (strip %d), want %s at %d", names(), e.Index(), e.strip.Selected(), list, at)
		}
	}
	e.addSlide()
	want("One,New Slide,Two", 1)
	e.moveSlide(1)
	want("One,Two,New Slide", 2)
	e.moveSlide(1)
	want("One,Two,New Slide", 2)
	e.SetIndex(0)
	e.duplicateSlide()
	want("One,One,Two,New Slide", 1)
	for _, item := range e.addItems() {
		if item.Label != "Slide" {
			item.OnClick()
		}
	}
	s := e.Show().Deck().Slides[1]
	if len(s.Columns) != 3 || len(s.Nodes) != 2 || len(s.Regions) != 2 || len(s.Spotlights) != 1 {
		t.Errorf("added %+v", s)
	}
	if e.Selection() != (Selection{Kind: SelectOverlay, Overlay: slidescript.KindSpotlight}) {
		t.Errorf("what was added is not selected: %+v", e.Selection())
	}
}

func TestLockedDeckIsOnlyShown(t *testing.T) {
	e, doc := open(t, themes.Light(), 1400, 800)
	if e.SetEditable(false); !e.readOnly() {
		t.Error("not locked")
	}
	e.SetEditable(true)
	e.SetAccess(core.AccessRead)
	e.Layout(e.Bounds())
	drag(e, 140, 510, 400, 300, 0)
	e.runCommand("heading")
	e.setValue("slide/title", "x")
	e.addSlide()
	if *doc != deckText {
		t.Error("a locked deck changed")
	}
	if has(e, "column") || !has(e, "select/column/0") {
		t.Error("a locked deck offers changes, or cannot be looked through")
	}
}

func TestSourceThatIsNoDeck(t *testing.T) {
	e, _ := open(t, themes.Light(), 1400, 800)
	e.SetSource("just words")
	if e.canEdit() || !has(e, "broken") {
		t.Error("a text that is no deck can be edited, or nothing says so")
	}
	e = NewDeckEditor("empty")
	e.SetSource("---\ntitle: D\n---\n")
	e.addSlide()
	if e.Show().Len() != 1 || e.Index() != 0 {
		t.Errorf("the first slide: %d slides at %d", e.Show().Len(), e.Index())
	}
}

func TestPictures(t *testing.T) {
	dir := os.Getenv("SLIDES_OUT")
	if dir == "" {
		t.Skip("SLIDES_OUT is where pictures to look at go")
	}
	for _, th := range []struct {
		name string
		th   *theme.Theme
	}{{"light", themes.Light()}, {"dark", themes.Dark()}} {
		for _, c := range []struct {
			name string
			w, h int
			do   func(e *DeckEditor)
		}{
			{"slide", 1280, 760, func(*DeckEditor) {}},
			{"callout", 1280, 760, func(e *DeckEditor) {
				e.Select(Selection{Kind: SelectOverlay, Overlay: slidescript.KindNode})
				e.setValue("over/rotate", -12.0)
			}},
			{"region", 1280, 760, func(e *DeckEditor) { e.Select(Selection{Kind: SelectOverlay, Overlay: slidescript.KindRegion}) }},
			{"crop", 1280, 760, func(e *DeckEditor) {
				e.setValue("crop/left", 20.0)
				e.setValue("crop/bottom", 10.0)
				e.runCommand("crop")
			}},
			{"deck", 1280, 760, func(e *DeckEditor) { e.Select(Selection{Kind: SelectDeck}) }},
			{"column", 1280, 760, func(e *DeckEditor) {
				e.Select(Selection{Kind: SelectText, Text: slidescript.ColumnBodyText, Index: 1})
			}},
			{"phone", 390, 700, func(*DeckEditor) {}},
		} {
			e, _ := open(t, th.th, c.w, c.h)
			c.do(e)
			s := canvas.NewCPUSurface(c.w, c.h)
			for range 3 {
				e.Update()
				e.Layout(render.Rect{W: c.w, H: c.h})
				e.Draw(s)
			}
			f, err := os.Create(filepath.Join(dir, "edit-"+c.name+"-"+th.name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, s.Image()); err != nil {
				t.Fatal(err)
			}
			_ = f.Close()
		}
	}
	_ = slides.CanvasW
}

// The ground reaches every place that shows a slide, the one being cropped included.
func TestGroundOfTheEditor(t *testing.T) {
	e, _ := open(t, themes.Dark(), 1200, 800)
	e.SetGround(slides.GroundWindow)
	if a, b := e.Show().Ground(), e.stage.wholeShow.Ground(); a != slides.GroundWindow || b != a {
		t.Errorf("the slides are on %v, the one being cropped on %v", a, b)
	}
}

// A link clicked while the deck is presented is reported by the editor.
func TestLinkFollowedInAPresentation(t *testing.T) {
	e, _ := open(t, themes.Light(), 1200, 800)
	e.SetSource("---\ntitle: Tour\n---\n\n---\ntitle: One\n---\n\n# [The pier](/pier/)\n")
	var got []string
	cancel := e.SubscribeLinkFollowed(func(href string) { got = append(got, href) })

	follow := func() {
		e.Present()
		shown, ok := dispatch.Focused().(*slides.Presenter)
		if !ok {
			t.Fatalf("not presenting: the focus is on %T", dispatch.Focused())
		}
		var slide *slides.Slide
		var find func(core.Widget)
		find = func(w core.Widget) {
			if s, ok := w.(*slides.Slide); ok && (slide == nil || s.Bounds().W > slide.Bounds().W) {
				slide = s
			}
			for _, c := range w.Children() {
				find(c)
			}
		}
		find(shown)
		b := slide.SlideRect()
		for y := b.Y; y < b.Bottom(); y += 5 {
			for x := b.X; x < b.Right(); x += 5 {
				ev := &core.MouseEvent{Pos: render.Point{X: x, Y: y}}
				if slide.OnClick(ev); ev.Handled {
					return
				}
			}
		}
		t.Fatal("the slide has no link to click")
	}
	follow()
	if len(got) != 1 || got[0] != "/pier/" {
		t.Errorf("heard %q, want one /pier/", got)
	}
	if e.Deck().Presenting() {
		t.Error("the presentation still covers what the link leads to")
	}
	cancel()
	follow()
	if len(got) != 1 {
		t.Errorf("heard %q after cancelling", got)
	}
}
