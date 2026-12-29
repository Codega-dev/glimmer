package editors

import (
	"image"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/emojinames"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Texts of a SymbolPicker.
const (
	symbolSearchEmoji = "Search emoji"
	symbolSearchIcons = "Search icons"
	symbolThemeSet    = "Icons"
	symbolNoMatch     = "Nothing found"
	symbolTextColor   = "Text color"
)

// symbolColorPalette names the palette of the colour choices in their refs.
const symbolColorPalette = "Icon color"

// Icon is one icon of a set: the name it is shown and searched by, and the
// image address that draws it, as in "icon:notes".
type Icon struct{ Name, Address string }

// IconSet is a named set of icons to pick from.
type IconSet struct {
	Name  string
	Icons []Icon
}

// Symbol is what a SymbolPicker gives: an emoji as text, or an icon as the
// address of an image, its colour included.
type Symbol struct {
	Name    string // "waving hand", "add_circle"
	Emoji   string // the emoji's text, "" for an icon
	Address string // the icon's image address, "" for an emoji
}

// SymbolPicker is a panel to pick an emoji or an icon from: a search field, a
// tab for each of Unicode's emoji groups and one for each icon set, a scrolling
// grid of the open tab, and, on an icon tab, the colours an icon can have. The
// theme's own icons are the first set; SetIconSets adds a host's.
//
// What is typed narrows the open tab's grid: on an emoji tab to the matching
// emoji of every group, on an icon tab to those of its set. All of the words
// must be in the name; names with words that start so come first.
//
// A colour is a name the markdown format has for icons (`primary`, `info`,
// `success`, `warning`, `error` and the categorical palette's), so a picked
// icon keeps to the theme it is read in. It is drawn on the whole grid and
// added to the address that is given.
//
// Keys: the arrow down goes from the search field to the grid, where the arrows,
// Home, End, Page Up and Page Down move; Enter picks, in the field the first
// match; the arrow up from the first row, or typing, goes back to the field;
// Escape asks to close.
//
// Editor.OpenSymbolPicker shows it over an editor and inserts what is picked. A
// host that wants it elsewhere puts it in a popover of its own.
//
// **invariant:** there is one tab, one grid and one scroll box per emoji group and per icon set, in that order.
// **invariant:** the open tab's grid shows exactly what matches the search field; another tab's is made anew when it opens.
type SymbolPicker struct {
	*inputs.Container

	search *inputs.TextInput
	tabs   *inputs.TabView
	colors *inputs.SwatchPicker

	pages []symbolPage
	sets  []IconSet
	color string

	loader func(string) image.Image
	tip    *inputs.ToolTip

	picked    core.Publisher[Symbol]
	dismissed core.Publisher[struct{}]
}

// symbolPage is one tab: the symbols it holds, its grid, and the box that
// scrolls it.
type symbolPage struct {
	name    string
	symbols []Symbol
	icons   bool
	grid    *symbolGrid
	box     *inputs.Container
}

// NewSymbolPicker returns a picker of the emoji and the theme's icons.
func NewSymbolPicker(id string) *SymbolPicker {
	p := &SymbolPicker{Container: inputs.NewContainer(id)}
	p.SetSelf(p)
	tok := theme.Active().Tokens
	p.SetMinSize(tok.Space(symbolPickerMinW), tok.Space(symbolPickerMinH))
	p.Build()
	p.wire()
	p.addPages()
	return p
}

// wire resolves the parts Build declared by their fixed ids, adds the colours under
// them, and attaches the behaviour.
func (p *SymbolPicker) wire() {
	id := p.ID()
	p.search, _ = core.FindByID(p, id+".search").(*inputs.TextInput)
	p.tabs, _ = core.FindByID(p, id+".tabs").(*inputs.TabView)
	p.colors = inputs.NewSwatchPicker(id + ".colors")
	p.colors.SetMaxSize(theme.Active().Tokens.Space(symbolColorsWidth), 0)
	p.AddChild(p.colors)
	p.tip = inputs.NewToolTip(id+".tip", "")

	p.search.SubscribeChanged(func(string) { p.refresh() })
	p.search.SubscribeSubmitted(func() { p.pick() })
	p.tabs.SubscribeTabChanged(func(int) { p.refresh() })
	p.colors.SetPalettes([]theme.Palette{symbolColors()})
	p.colors.SetSelectedRef(symbolColorRef(symbolTextColor))
	p.colors.SubscribeRefChanged(func(ref string) {
		for _, sw := range p.colors.Palettes()[0].Swatches {
			if symbolColorRef(sw.Name) == ref {
				p.SetColor(sw.Name)
			}
		}
	})
	p.colors.OnTextInput = p.typeOn
	p.OnKeyDown = p.keyDown
}

// symbolColors are the colours to choose from: the text's, which is no colour
// in the address, and each the format has a name for, as the theme draws them.
func symbolColors() theme.Palette {
	th := theme.Active()
	pal := theme.Palette{Name: symbolColorPalette, Swatches: []theme.Swatch{{Name: symbolTextColor, Color: iconColor(th, "")}}}
	for _, name := range append([]string{"Primary", "Info", "Success", "Warning", "Error"}, theme.CategoricalNames[:]...) {
		pal.Swatches = append(pal.Swatches, theme.Swatch{Name: name, Color: iconColor(th, name)})
	}
	return pal
}

func symbolColorRef(name string) string { return theme.EncodeColorRef(symbolColorPalette, name) }

// SetIconSets sets the sets shown after the theme's own.
func (p *SymbolPicker) SetIconSets(sets []IconSet) {
	p.sets = sets
	p.addPages()
}

// SetImageLoader sets what resolves an icon's address to a picture, as
// MarkdownFlavor.OnLoadImage does: an address it answers is drawn as that
// picture, and one it does not from the theme's set.
func (p *SymbolPicker) SetImageLoader(load func(url string) image.Image) {
	p.loader = load
	p.addPages()
}

// SubscribePicked registers fn for each pick. Returns a handle that
// unsubscribes fn.
func (p *SymbolPicker) SubscribePicked(fn func(Symbol)) func() { return p.picked.Subscribe(fn) }

// SubscribeDismissed registers fn for Escape. Returns a handle that
// unsubscribes fn.
func (p *SymbolPicker) SubscribeDismissed(fn func()) func() {
	return p.dismissed.Subscribe(func(struct{}) { fn() })
}

// FocusSearch puts the keyboard focus in the search field.
func (p *SymbolPicker) FocusSearch() { dispatch.SetFocus(p.search) }

// SetSearch replaces the search text, as typing does.
func (p *SymbolPicker) SetSearch(s string) {
	p.search.SetText(s)
	p.refresh()
}

// SetColor sets the colour icons are shown and given in, by its name in any
// case; a name that is not among the colours is the text's.
func (p *SymbolPicker) SetColor(name string) {
	p.color = ""
	selected := symbolTextColor
	for _, sw := range p.colors.Palettes()[0].Swatches[1:] {
		if strings.EqualFold(sw.Name, name) {
			selected, p.color = sw.Name, strings.ToLower(name)
		}
	}
	p.colors.SetSelectedRef(symbolColorRef(selected))
	p.refresh()
}

// OpenTab opens the tab of the emoji group or icon set called name, and reports
// whether there is one.
func (p *SymbolPicker) OpenTab(name string) bool {
	for i, page := range p.pages {
		if page.name == name {
			p.tabs.Select(i)
			return true
		}
	}
	return false
}

// Shown returns the symbols of the open tab's grid, in order.
func (p *SymbolPicker) Shown() []Symbol {
	return append([]Symbol(nil), p.page().grid.symbols...)
}

// addPages makes the tabs anew. A tab of emoji is headed by its first emoji
// and named by its tooltip; an icon set's by its name.
func (p *SymbolPicker) addPages() {
	for p.tabs.Stack().Count() > 0 {
		p.tabs.RemoveTab(0)
	}
	p.pages = nil
	for _, g := range emojinames.Groups() {
		symbols := make([]Symbol, len(g.Emoji))
		for i, e := range g.Emoji {
			symbols[i] = Symbol{Name: e.Name, Emoji: e.Text}
		}
		p.addPage(g.Emoji[0].Text, symbolPage{name: g.Name, symbols: symbols})
	}
	own := IconSet{Name: symbolThemeSet}
	if th := theme.Active(); th.Icons != nil {
		for _, name := range th.Icons.Names() {
			own.Icons = append(own.Icons, Icon{Name: name, Address: iconScheme + name})
		}
	}
	for _, set := range append([]IconSet{own}, p.sets...) {
		symbols := make([]Symbol, len(set.Icons))
		for i, ic := range set.Icons {
			symbols[i] = Symbol{Name: ic.Name, Address: ic.Address}
		}
		p.addPage(set.Name, symbolPage{name: set.Name, symbols: symbols, icons: true})
	}
	p.tabs.Select(0)
	p.refresh()
}

func (p *SymbolPicker) addPage(label string, page symbolPage) {
	id := p.ID() + ".page" + strconv.Itoa(len(p.pages))
	page.grid = newSymbolGrid(id+".grid", p.loader)
	page.grid.onPick = p.picked.Publish
	page.grid.onLeave = p.FocusSearch
	page.grid.OnTextInput = p.typeOn
	page.box = inputs.NewContainer(id)
	page.box.SetVariant(theme.ContainerPlain)
	page.box.SetLayout(layout.NewVerticalLayout(0))
	page.box.OverflowY = inputs.OverflowAuto
	page.box.SetMinSize(0, symbolCellH())
	page.box.SetMaxSize(0, symbolRowsShown*symbolCellH())
	page.box.AddChild(page.grid)
	page.grid.box = page.box
	p.pages = append(p.pages, page)
	p.tabs.AddTab(label, page.box)
	if label != page.name {
		p.tabs.SetTabTooltip(len(p.pages)-1, page.name)
	}
}

// page is the open tab.
func (p *SymbolPicker) page() symbolPage { return p.pages[max(p.tabs.Active(), 0)] }

// refresh gives the open tab's grid what matches the search field, and the
// field and the colours what goes with the tab.
func (p *SymbolPicker) refresh() {
	if len(p.pages) == 0 || p.tabs.Active() >= len(p.pages) {
		return // the tabs are being made
	}
	page := p.page()
	label := symbolSearchEmoji
	if page.icons {
		label = symbolSearchIcons
	}
	p.search.SetLabel(label)
	p.colors.SetVisible(page.icons)

	symbols := page.symbols
	words := strings.Fields(strings.ToLower(strings.ReplaceAll(p.search.Text(), "_", " ")))
	if len(words) > 0 {
		if !page.icons {
			symbols = nil
			for _, group := range p.pages[:len(emojinames.Groups())] {
				symbols = append(symbols, group.symbols...)
			}
		}
		symbols = searchSymbols(symbols, words)
	}
	if page.icons && p.color != "" {
		colored := make([]Symbol, len(symbols))
		for i, s := range symbols {
			s.Address = colorIconAddress(s.Address, p.color)
			colored[i] = s
		}
		symbols = colored
	}
	page.grid.show(symbols, len(words) > 0)
	p.Repaint()
}

// searchSymbols returns the symbols whose name holds every one of the words.
// Those where each of them starts a word of the name come first: a red heart
// before a tired face.
func searchSymbols(symbols []Symbol, words []string) []Symbol {
	var starts, within []Symbol
next:
	for _, s := range symbols {
		name, all := " "+strings.ToLower(symbolWords(s)), true
		for _, w := range words {
			if !strings.Contains(name, w) {
				continue next
			}
			all = all && strings.Contains(name, " "+w)
		}
		if all {
			starts = append(starts, s)
		} else {
			within = append(within, s)
		}
	}
	return append(starts, within...)
}

// colorIconAddress adds a colour name to an icon address. An address of
// another kind, or with a query of its own, is left as it is.
func colorIconAddress(address, colour string) string {
	if !strings.HasPrefix(address, iconScheme) || strings.Contains(address, "?") {
		return address
	}
	return address + "?color=" + colour
}

// pick publishes the highlighted symbol, if there is one.
func (p *SymbolPicker) pick() { p.page().grid.pick() }

// typeOn sends what is typed on the grid or the colours to the search field.
func (p *SymbolPicker) typeOn(r rune) {
	p.FocusSearch()
	p.search.OnTextInput(r)
}

// keyDown handles the keys that the search field and the grid leave.
func (p *SymbolPicker) keyDown(ev *core.KeyEvent) {
	switch ev.Key {
	case core.KeyArrowDown:
		if dispatch.Focused() != core.Widget(p.search) || !p.page().grid.enter() {
			return
		}
	case core.KeyEscape:
		p.dismissed.Publish(struct{}{})
	default:
		return
	}
	ev.Handled = true
}

// Measure is the picker's own width, or the width it is offered where that is
// less: a strip of tabs would ask for the length of all of them.
func (p *SymbolPicker) Measure(c render.Constraints) render.Size {
	w := theme.Active().Tokens.Space(symbolPickerWidth)
	if c.MaxW > 0 {
		w = max(min(w, c.MaxW), p.Hints.Min.W)
	}
	return render.Size{W: w, H: p.Container.Measure(render.Constraints{MaxW: w, MaxH: c.MaxH}).H}
}

// Draw paints the picker, and over it the full name of the symbol under the
// pointer, or of the one the keys are on.
func (p *SymbolPicker) Draw(s canvas.Surface) {
	p.Container.Draw(s)
	if at, name := p.page().grid.named(); name != "" {
		p.tip.DrawAnchored(s, at, name)
	}
}
