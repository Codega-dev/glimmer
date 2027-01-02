package editors

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/emojinames"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const waving = "\U0001F44B" // the waving hand

// withIcons gives the theme the bundled icon set, and colours to draw it in,
// for the test.
func withIcons(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	th := *prev
	th.Icons = material.Set
	th.Tokens.Surface = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	th.Tokens.OnSurface = color.RGBA{A: 255}
	th.Tokens.Info = color.RGBA{B: 200, A: 255}
	theme.SetTheme(&th)
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// symbolEditor is an editor of src under its toolbar, with the caret in the
// first line at offset, and a host's set of two icons beside the theme's.
func symbolEditor(t *testing.T, src string, offset int) (*dispatch.Dispatcher, core.Widget, *EditorToolbar, *Editor) {
	t.Helper()
	d, root, tb, e := toolbarOverEditor(t, src)
	withIcons(t)
	e.Flavor = MarkdownFlavor{IconSets: func() []IconSet {
		return []IconSet{{Name: "Brand", Icons: []Icon{{Name: "logo", Address: "icon:brand/logo"}, {Name: "logo_dark", Address: "icon:brand/logo_dark"}}}}
	}}
	tb.Refresh()
	tb.Layout(render.Rect{W: 1200, H: 40})
	leaf := LeavesInOrder(e.Doc)[0]
	at := Position{NodeID: leaf.NodeID(), Offset: offset}
	e.Selection = Range{Anchor: at, Focus: at}
	return d, root, tb, e
}

// openSymbols presses the toolbar button and lays the picker out on a w by h
// screen.
func openSymbols(t *testing.T, d *dispatch.Dispatcher, root core.Widget, tb *EditorToolbar, w, h int) *SymbolPicker {
	t.Helper()
	clickCommand(t, d, root, tb, "Emoji and icons")
	p := tb.Editor.SymbolPicker()
	if p == nil {
		t.Fatal("the button opened no picker")
	}
	if d.Focused() != core.Widget(p.search) {
		t.Fatalf("focus is on %v, want the search field", d.Focused())
	}
	drawSymbols(tb.Editor, w, h)
	return p
}

func drawSymbols(e *Editor, w, h int) *canvas.CPUSurface {
	s := canvas.NewCPUSurface(w, h)
	e.symbolPopover.Draw(s)
	return s
}

// clickSymbol presses the open grid's cell of the symbol called name.
func clickSymbol(t *testing.T, d *dispatch.Dispatcher, root core.Widget, p *SymbolPicker, name string) {
	t.Helper()
	g := p.page().grid
	for i, s := range g.symbols {
		if s.Name == name {
			c := g.cell(i)
			d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: c.X + c.W/2, Y: c.Y + c.H/2}, 0, time.Now())
			return
		}
	}
	t.Fatalf("the grid shows no %q", name)
}

// An emoji is searched for across all groups, put in at the caret with Enter,
// and typing goes on after it. One undo takes it out.
func TestSymbolPickerEmoji(t *testing.T) {
	d, root, tb, e := symbolEditor(t, "onetwo", 3)
	p := openSymbols(t, d, root, tb, 1200, 800)
	button := btnForLabel(tb, "Emoji and icons").Bounds()
	if b := e.symbolPopover.Bounds(); b.Y != button.Bottom() || b.X != button.X && b.Right() != 1200 {
		t.Errorf("the picker is at %+v, want under the button at %+v", b, button)
	}
	if got := len(p.pages); got != len(emojinames.Groups())+2 {
		t.Errorf("%d tabs, want the emoji groups, the theme's icons and the host's", got)
	}
	typeFocused(d, "waving") // of the second group, while the first is open
	if shown := p.Shown(); len(shown) != 1 || shown[0].Emoji != waving {
		t.Fatalf("searching for waving shows %v", shown)
	}
	d.SimulateKeyDown(root, core.KeyEnter, 0)
	if e.SymbolPicker() != nil {
		t.Error("the picker stayed open after a pick")
	}
	if got := e.Source(); got != "one"+waving+"two" {
		t.Errorf("source = %q", got)
	}
	if d.Focused() != core.Widget(e) {
		t.Errorf("focus is on %v, want the document", d.Focused())
	}
	e.Undo()
	if got := e.Source(); got != "onetwo" {
		t.Errorf("after one undo source = %q", got)
	}
	e.Redo()
	typeFocused(d, "x")
	if got := e.Source(); got != "one"+waving+"xtwo" {
		t.Errorf("typing after the pick gives %q", got)
	}
}

// An icon goes into the line, in the middle of a word, with the chosen colour.
func TestSymbolPickerIcon(t *testing.T) {
	d, root, tb, e := symbolEditor(t, "onetwo", 3)
	p := openSymbols(t, d, root, tb, 1200, 800)
	icons := len(emojinames.Groups())
	if p.colors.IsVisible() {
		t.Error("the colours show on an emoji tab")
	}
	p.tabs.Select(icons)
	if !p.colors.IsVisible() || p.search.Label() != symbolSearchIcons {
		t.Errorf("on the icon tab the colours are shown: %v, and the field is called %q", p.colors.IsVisible(), p.search.Label())
	}
	p.SetSearch("add circle")
	if shown := p.Shown(); len(shown) != 1 || shown[0].Address != "icon:add_circle" {
		t.Fatalf("searching for add circle shows %v", shown)
	}
	plain := drawSymbols(e, 1200, 800).Image()
	p.colors.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	p.colors.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	if got := p.Shown()[0].Address; got != "icon:add_circle?color=info" {
		t.Fatalf("in the second colour the address is %q", got)
	}
	colored := drawSymbols(e, 1200, 800).Image()
	glyph, _ := p.page().grid.parts(p.page().grid.cell(0))
	same := true
	for y := glyph.Y; y < glyph.Bottom(); y++ {
		for x := glyph.X; x < glyph.Right(); x++ {
			same = same && plain.At(x, y) == colored.At(x, y)
		}
	}
	if same {
		t.Error("the preview is not drawn in the colour")
	}

	clickSymbol(t, d, root, p, "add_circle")
	if e.SymbolPicker() != nil || d.Focused() != core.Widget(e) {
		t.Error("a click on a cell left the picker open or the focus elsewhere")
	}
	const want = "one![add circle](icon:add_circle?color=info)two"
	if got := e.Source(); got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	if n := len(e.Doc.Children()); n != 1 {
		t.Errorf("the icon made a block of its own: %d blocks", n)
	}
	e.Undo()
	if got := e.Source(); got != "onetwo" {
		t.Errorf("after one undo source = %q", got)
	}
	e.Redo()
	if got := e.Source(); got != want {
		t.Errorf("after redo source = %q", got)
	}
}

// The caret is after the icon that went in.
func TestSymbolPickerIconCaret(t *testing.T) {
	d, root, tb, e := symbolEditor(t, "onetwo", 3)
	p := openSymbols(t, d, root, tb, 1200, 800)
	p.tabs.Select(len(emojinames.Groups()) + 1)
	drawSymbols(e, 1200, 800)
	clickSymbol(t, d, root, p, "logo")
	typeFocused(d, "x")
	if got := e.Source(); got != "one![logo](icon:brand/logo)xtwo" {
		t.Errorf("source = %q, want the host's address and the typing after it", got)
	}
}

// All of the words must be in the name, in any order and case, and a name with
// words that start so comes first.
func TestSymbolSearch(t *testing.T) {
	withIcons(t)
	p := NewSymbolPicker("p")
	names := func(query string) string {
		p.SetSearch(query)
		var out []string
		for _, s := range p.Shown() {
			out = append(out, s.Name)
		}
		return strings.Join(out, ",")
	}
	red := names("red")
	if heart, apple, tired := strings.Index(red, "red heart"), strings.Index(red, "red apple"), strings.Index(red, "tired face"); heart < 0 || apple < heart || tired < apple {
		t.Errorf("red finds %s, want the heart, the apple of another group, then the tired face", red)
	}
	if got := names("HAND waving"); got != "waving hand" {
		t.Errorf("HAND waving finds %q", got)
	}
	if got := names("nosuchthing"); got != "" {
		t.Errorf("nosuchthing finds %q", got)
	}
	if !p.OpenTab("Icons") || p.OpenTab("nosuchtab") {
		t.Error("OpenTab found the wrong tabs")
	}
	if a, b := names("add circle"), names("circle add_"); a != "add_circle" || b != a {
		t.Errorf("add circle finds %q, circle add_ finds %q", a, b)
	}
}

func TestSymbolPickerCloses(t *testing.T) {
	d, root, tb, e := symbolEditor(t, "onetwo", 3)
	openSymbols(t, d, root, tb, 1200, 800)
	typeFocused(d, "cat")
	d.SimulateKeyDown(root, core.KeyEscape, 0)
	if e.SymbolPicker() != nil || d.Focused() != core.Widget(e) {
		t.Errorf("after Escape the picker is open: %v, focus on %v", e.SymbolPicker() != nil, d.Focused())
	}
	openSymbols(t, d, root, tb, 1200, 800)
	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 5, Y: 700}, 0, time.Now())
	if e.SymbolPicker() != nil || d.Focused() != core.Widget(e) {
		t.Errorf("after a click outside the picker is open: %v, focus on %v", e.SymbolPicker() != nil, d.Focused())
	}
	if got := e.Source(); got != "onetwo" {
		t.Errorf("closing changed the document to %q", got)
	}
}

// The grid is used with the keys alone.
func TestSymbolPickerKeys(t *testing.T) {
	d, root, tb, e := symbolEditor(t, "", 0)
	p := openSymbols(t, d, root, tb, 1200, 800)
	d.SimulateKeyDown(root, core.KeyEnter, 0)
	if e.SymbolPicker() == nil {
		t.Fatal("Enter with nothing searched for picked something")
	}
	g := p.page().grid
	cols := g.cols(g.Bounds().W)
	press := func(keys ...core.Key) {
		for _, k := range keys {
			d.SimulateKeyDown(root, k, 0)
		}
	}
	press(core.KeyArrowDown)
	if d.Focused() != core.Widget(g) || g.at != 0 {
		t.Fatalf("arrow down: focus on %v at %d, want the grid's first cell", d.Focused(), g.at)
	}
	press(core.KeyArrowRight, core.KeyArrowDown, core.KeyArrowDown, core.KeyArrowDown, core.KeyArrowDown, core.KeyArrowDown, core.KeyArrowLeft)
	if want := 5 * cols; g.at != want {
		t.Errorf("the keys are on %d, want %d", g.at, want)
	}
	if c, view := g.cell(g.at), g.box.Bounds(); c.Y < view.Y || c.Bottom() > view.Bottom() {
		t.Errorf("the cell at %+v is not scrolled into %+v", c, view)
	}
	if _, name := g.named(); name != g.symbols[g.at].Name {
		t.Errorf("the full name shown is %q, want %q", name, g.symbols[g.at].Name)
	}
	press(core.KeyEnd)
	if g.at != len(g.symbols)-1 {
		t.Errorf("End goes to %d of %d", g.at, len(g.symbols))
	}
	press(core.KeyArrowDown, core.KeyArrowRight)
	if g.at != len(g.symbols)-1 {
		t.Errorf("past the end the keys are on %d of %d", g.at, len(g.symbols))
	}
	press(core.KeyHome, core.KeyArrowUp)
	if d.Focused() != core.Widget(p.search) {
		t.Errorf("arrow up from the first row: focus on %v, want the search field", d.Focused())
	}
	press(core.KeyArrowDown)
	typeFocused(d, "cat")
	if d.Focused() != core.Widget(p.search) || p.search.Text() != "cat" {
		t.Errorf("typing on the grid: focus on %v, search %q", d.Focused(), p.search.Text())
	}
	drawSymbols(e, 1200, 800)
	want := p.Shown()[1]
	press(core.KeyArrowDown, core.KeyArrowRight, core.KeyEnter)
	if got := e.Source(); got != want.Emoji {
		t.Errorf("source = %q, want %s", got, want.Name)
	}
}

// While suggesting, an emoji is a suggestion as typing is. An icon goes in
// directly, as pictures do.
func TestSymbolSuggesting(t *testing.T) {
	_, _, _, e := symbolEditor(t, "onetwo", 3)
	e.Suggesting, e.Author = true, "ann"
	if !e.InsertSymbol(Symbol{Name: "waving hand", Emoji: waving}) {
		t.Fatal("refused")
	}
	list := e.Suggestions()
	if len(list) != 1 || list[0].Insert != waving || list[0].By != "ann" {
		t.Fatalf("suggestions = %+v, want the emoji by ann", list)
	}
	if got := e.Source(); got != "onetwo" {
		t.Errorf("the pending emoji is in the source: %q", got)
	}
	e.Undo()
	if len(e.Suggestions()) != 0 || shownText(e) != "onetwo" {
		t.Errorf("one undo leaves %v in %q", e.Suggestions(), shownText(e))
	}
	at := Position{NodeID: LeavesInOrder(e.Doc)[0].NodeID(), Offset: 3}
	e.Selection = Range{Anchor: at, Focus: at}
	if !e.InsertSymbol(Symbol{Name: "home", Address: "icon:home"}) || len(e.Suggestions()) != 0 || e.Source() != "one![home](icon:home)two" {
		t.Errorf("an icon gives %q with suggestions %v", e.Source(), e.Suggestions())
	}
}

// Where the caret can be, the icon goes in there, and the text reads the same
// after it is saved and opened again.
func TestInsertIconPlaces(t *testing.T) {
	home := Symbol{Name: "home", Address: "icon:home"}
	const pic = "![home](icon:home)"
	for _, tt := range []struct {
		name, src    string
		leaf, offset int
		want         string
	}{
		{"start", "one", 0, 0, pic + "xone"},
		{"end", "one", 0, 3, "one" + pic + "x"},
		{"empty page", "", 0, 0, pic + "x"},
		{"in bold", "**onetwo**", 0, 3, "**one" + pic + "xtwo**"},
		{"in a link", "[onetwo](/a/)", 0, 3, "[one" + pic + "xtwo](/a/)"},
		{"heading", "# onetwo", 0, 3, "# one" + pic + "xtwo"},
		{"list item", "- onetwo", 0, 3, "- one" + pic + "xtwo"},
	} {
		_, _, _, e := symbolEditor(t, tt.src, 0)
		leaf := LeavesInOrder(e.Doc)[tt.leaf]
		at := Position{NodeID: leaf.NodeID(), Offset: tt.offset}
		e.Selection = Range{Anchor: at, Focus: at}
		if !e.InsertSymbol(home) {
			t.Errorf("%s: refused", tt.name)
			continue
		}
		e.OnTextInput('x')
		got := e.Source()
		if strings.TrimSpace(got) != tt.want {
			t.Errorf("%s: source = %q, want %q", tt.name, got, tt.want)
		}
		if again := (MarkdownFlavor{}).Serialize((MarkdownFlavor{}).Parse(got)); again != got {
			t.Errorf("%s: %q reads back as %q", tt.name, got, again)
		}
	}
}

// Two icons one after the other, then one in the place of a selection.
func TestInsertIconTwiceAndOverSelection(t *testing.T) {
	home := Symbol{Name: "home", Address: "icon:home"}
	_, _, _, e := symbolEditor(t, "onetwo", 3)
	e.InsertSymbol(home)
	e.InsertSymbol(home)
	if got := e.Source(); got != "one![home](icon:home)![home](icon:home)two" {
		t.Errorf("two icons give %q", got)
	}
	_, _, _, e = symbolEditor(t, "one two six", 0)
	leaf := LeavesInOrder(e.Doc)[0].NodeID()
	e.Selection = Range{Anchor: Position{NodeID: leaf, Offset: 4}, Focus: Position{NodeID: leaf, Offset: 7}}
	e.InsertSymbol(home)
	if got := e.Source(); got != "one ![home](icon:home) six" {
		t.Errorf("over a selection: %q", got)
	}
	e.Undo()
	if got := e.Source(); got != "one two six" {
		t.Errorf("after one undo: %q", got)
	}
}

func TestSymbolPickerRefused(t *testing.T) {
	_, _, tb, e := symbolEditor(t, "```\none\n```", 1)
	if e.CanInsertSymbol() || e.OpenSymbolPicker(nil) || e.InsertSymbol(Symbol{Emoji: waving}) {
		t.Error("a code block takes a symbol")
	}
	tb.Refresh()
	if btnForLabel(tb, "Emoji and icons").Enabled {
		t.Error("the button is enabled in a code block")
	}
	_, _, _, e = symbolEditor(t, "one", 1)
	e.SetEditable(false)
	if e.OpenSymbolPicker(nil) {
		t.Error("a read-only editor opened the picker")
	}
}

// Opened without a button, as from a key, it is beneath the caret.
func TestSymbolPickerAtCaret(t *testing.T) {
	_, _, _, e := symbolEditor(t, "onetwo", 3)
	e.Draw(canvas.NewCPUSurface(1200, 800))
	if !e.OpenSymbolPicker(nil) {
		t.Fatal("refused")
	}
	caret := e.pointForPosition(e.Selection.Focus)
	drawSymbols(e, 1200, 800)
	if b := e.symbolPopover.Bounds(); b.X != e.Bounds().X+caret.X || b.Y != e.Bounds().Y+caret.Y+render.BasicTextHeight {
		t.Errorf("the picker is at %+v, the caret at %+v", b, caret)
	}
}

// On a phone the whole picker is on the screen, colours included.
func TestSymbolPickerOnAPhone(t *testing.T) {
	d, root, tb, e := symbolEditor(t, "one", 1)
	for _, size := range [][2]int{{360, 740}, {740, 360}} {
		p := openSymbols(t, d, root, tb, size[0], size[1])
		p.tabs.Select(len(emojinames.Groups()))
		drawSymbols(e, size[0], size[1])
		screen := render.Rect{W: size[0], H: size[1]}
		if b := e.symbolPopover.Bounds(); b.Intersect(screen) != b {
			t.Errorf("%v: the picker is %+v", size, b)
		}
		for _, w := range []core.Widget{p.search, p.tabs, p.colors, p.page().box} {
			if b := w.Base().Bounds(); b.Intersect(screen) != b || b.H < symbolCellH()/2 {
				t.Errorf("%v: %s is %+v", size, w.Base().ID(), b)
			}
		}
		e.CloseSymbolPicker()
	}
}

// A host's picture of an icon is what its cell shows.
func TestSymbolPickerHostPicture(t *testing.T) {
	withIcons(t)
	asked := map[string]int{}
	p := NewSymbolPicker("p")
	p.SetIconSets([]IconSet{{Name: "Brand", Icons: []Icon{{Name: "logo", Address: "icon:brand/logo"}}}})
	p.SetImageLoader(func(url string) image.Image { asked[url]++; return nil })
	p.tabs.Select(len(emojinames.Groups()) + 1)
	for range 2 {
		pop := inputs.NewPopover("pop", core.NewBaseWidget("a"), p)
		pop.Draw(canvas.NewCPUSurface(500, 500))
	}
	if asked["icon:brand/logo"] != 1 {
		t.Errorf("the host was asked %v, want once for the logo", asked)
	}
}

// Each open builds a picker: the one that closed keeps nothing of the editor.
func TestSymbolPickerIsUnmountedOnClose(t *testing.T) {
	d, root, tb, e := symbolEditor(t, "one", 1)
	before := theme.LiveThemeChangeHooks()
	openSymbols(t, d, root, tb, 1200, 800)
	if theme.LiveThemeChangeHooks() == before {
		t.Fatal("the picker holds no theme hook: the test proves nothing")
	}
	e.CloseSymbolPicker()
	if got := theme.LiveThemeChangeHooks() - before; got != 0 {
		t.Errorf("%d theme hooks left after closing the picker", got)
	}
}

// A second click on the button closes the picker.
func TestSymbolPickerButtonClosesIt(t *testing.T) {
	d, root, tb, e := symbolEditor(t, "one", 1)
	b := btnForLabel(tb, "Emoji and icons").Bounds()
	for i, open := range []bool{true, false, true, false} {
		d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0, time.Now())
		if (e.symbolPopover != nil) != open {
			t.Fatalf("after click %d: open=%v, want %v", i+1, e.symbolPopover != nil, open)
		}
	}
}
