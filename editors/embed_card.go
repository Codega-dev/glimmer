package editors

import (
	"html"
	"image"
	"math"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Widths of a card, in ems of its title: alone in its paragraph, and between
// other text.
const (
	cardEms       = 36
	inlineCardEms = 16
)

// embedCard stands in for something the editor cannot draw: a page from
// another site, a picture that did not load. It names what is there and opens
// it, so the reader never meets an empty box.
type embedCard struct {
	title string
	place string // where it is: host and path, "" when the title says so
	href  string // what it opens, "" for nothing
	icon  string // the theme icon before the title
}

// cardFor is the card for the thing at address, called title by its author.
func cardFor(title, address, icon string) embedCard {
	c := embedCard{title: strings.Join(strings.Fields(title), " "), icon: icon}
	if u, err := url.Parse(strings.TrimSpace(address)); err == nil && u.Scheme != "data" {
		c.place = strings.TrimSuffix(u.Host+u.Path, "/")
		if u.Scheme == "http" || u.Scheme == "https" {
			c.href = u.String()
		}
	}
	if c.title == "" {
		c.title, c.place = c.place, ""
	}
	if c.title == "" {
		c.title = "Picture"
	}
	return c
}

// scaledSpace is Tokens.Space at the scale the document's text is drawn at.
func scaledSpace(mult float64) int {
	return int(math.Round(float64(theme.Active().Tokens.Space(mult)) * render.UIScale()))
}

func cardFaces() (title, place render.TextAttr) {
	face := func(v theme.UITextStyleVariant) render.TextAttr {
		var attr render.TextAttr
		if a := inputs.UITextAttr(v); a != nil {
			attr = *a
		}
		return render.EnsureAttrDefaults(attr)
	}
	return face(theme.UITextStyleBody), face(theme.UITextStyleCaption)
}

// cardBox is where the parts of a card go, from its top left corner.
type cardBox struct {
	size         render.Size
	icon         render.Rect
	open         render.Rect // the arrow, empty when the card opens nothing
	title, place render.Point
	textW        int
	twoLines     bool
}

// layout is the card in at most maxW (0 is no limit). An inline one stands
// between other text: smaller, and without its place.
func (c embedCard) layout(maxW int, inline bool) cardBox {
	pad, gap, edge, ems := scaledSpace(3), scaledSpace(2), scaledSpace(theme.IconUnitSm), float64(cardEms)
	if inline {
		pad, gap, edge, ems = scaledSpace(1), scaledSpace(1), scaledSpace(theme.IconUnitSm)*3/4, inlineCardEms
	}
	titleFace, placeFace := cardFaces()
	titleH, titleBase := render.RichTextMetrics(titleFace)
	placeH, placeBase := render.RichTextMetrics(placeFace)

	b := cardBox{twoLines: c.place != "" && !inline}
	textH, natural := titleH, render.MeasureRichText(c.title, titleFace)
	if b.twoLines {
		textH += placeH
		natural = max(natural, render.MeasureRichText(c.place, placeFace))
	}
	around := 2*pad + edge + gap
	if c.href != "" {
		around += gap + edge
	}
	w := min(around+natural, int(ems*render.UIEm()))
	if maxW > 0 {
		w = min(w, maxW)
	}
	b.textW = max(0, w-around)
	h := max(textH, edge) + 2*pad
	b.size = render.Size{W: max(1, w), H: h}
	b.icon = render.Rect{X: pad, Y: (h - edge) / 2, W: edge, H: edge}
	if c.href != "" {
		b.open = render.Rect{X: w - pad - edge, Y: (h - edge) / 2, W: edge, H: edge}
	}
	top := (h - textH) / 2
	b.title = render.Point{X: pad + edge + gap, Y: top + titleBase}
	b.place = render.Point{X: b.title.X, Y: top + titleH + placeBase}
	return b
}

func (c embedCard) paint(layer canvas.Surface, at render.Point, b cardBox) {
	tok := theme.Active().Tokens
	box := render.Rect{X: at.X, Y: at.Y, W: b.size.W, H: b.size.H}
	render.DrawRoundedOutline(layer, box, theme.ShapeRadius(render.Soft, box.W, box.H), max(1, int(math.Round(render.UIScale()))), tok.OutlineVariant)
	ink := tok.OnSurface
	if c.href != "" {
		ink = themedLinkText()
	}
	drawIcon := func(name string, r render.Rect) {
		if img := theme.Active().ResolveIcon(name, 2*r.W); img != nil && r.W > 0 {
			layer.DrawImageRectTinted(img, image.Rect(at.X+r.X, at.Y+r.Y, at.X+r.Right(), at.Y+r.Bottom()), tok.OnSurfaceVariant)
		}
	}
	drawIcon(c.icon, b.icon)
	drawIcon("open_in_new", b.open)
	titleFace, placeFace := cardFaces()
	render.DrawRichStyledText(layer, render.FitRichTextWithEllipsis(c.title, b.textW, titleFace),
		at.X+b.title.X, at.Y+b.title.Y, ink, titleFace)
	if b.twoLines {
		render.DrawRichStyledText(layer, render.FitRichTextWithEllipsis(c.place, b.textW, placeFace),
			at.X+b.place.X, at.Y+b.place.Y, tok.OnSurfaceVariant, placeFace)
	}
}

// cardStack is the cards of one embed, one under the other, and the widgets a
// reader's pointer and keyboard reach them by.
type cardStack struct {
	cards  []embedCard
	maxW   int
	inline bool

	// follow opens a card's href; the editor sets it (wireEmbedCallbacks).
	follow func(href string)
	hit    *cardStackWidget
}

func (s *cardStack) gap() int { return scaledSpace(2) }

// rects is where each card is, from the top left corner of the stack.
func (s *cardStack) rects() []render.Rect {
	out := make([]render.Rect, len(s.cards))
	y := 0
	for i, c := range s.cards {
		sz := c.layout(s.maxW, s.inline).size
		out[i] = render.Rect{Y: y, W: sz.W, H: sz.H}
		y += sz.H + s.gap()
	}
	return out
}

func (s *cardStack) measure() render.Size {
	var sz render.Size
	for _, r := range s.rects() {
		sz.W, sz.H = max(sz.W, r.W), r.Bottom()
	}
	return sz
}

func (s *cardStack) paint(layer canvas.Surface, at render.Point) {
	for i, r := range s.rects() {
		s.cards[i].paint(layer, render.Point{X: at.X + r.X, Y: at.Y + r.Y}, s.cards[i].layout(s.maxW, s.inline))
	}
}

// links is the areas that open something, for a stack painted at at.
func (s *cardStack) links(at render.Point) []linkRegion {
	var out []linkRegion
	for i, r := range s.rects() {
		if href := s.cards[i].href; href != "" {
			r.X, r.Y = r.X+at.X, r.Y+at.Y
			out = append(out, linkRegion{rect: r, href: href})
		}
	}
	return out
}

// widget is the stack's hit area while a card opens something, else nil.
func (s *cardStack) widget() core.Widget {
	if !slices.ContainsFunc(s.cards, func(c embedCard) bool { return c.href != "" }) {
		return nil
	}
	if s.hit == nil {
		s.hit = &cardStackWidget{BaseWidget: core.NewBaseWidget("cards-" + nextNodeID()), stack: s}
		s.hit.SetSelf(s.hit)
	}
	return s.hit
}

// cardStackWidget puts a cardWidget over each card that opens something.
type cardStackWidget struct {
	*core.BaseWidget
	stack *cardStack
	kids  []*cardWidget
}

func (w *cardStackWidget) Children() []core.Widget {
	at := w.Bounds()
	links := w.stack.links(render.Point{X: at.X, Y: at.Y})
	for len(w.kids) < len(links) {
		w.kids = append(w.kids, newCardWidget(w))
	}
	out := make([]core.Widget, len(links))
	for i, l := range links {
		w.kids[i].href = l.href
		w.kids[i].SetBounds(l.rect)
		out[i] = w.kids[i]
	}
	return out
}

func (w *cardStackWidget) Draw(s canvas.Surface) {
	for _, k := range w.Children() {
		k.Draw(s)
	}
}

// cardWidget is a card to a reader's pointer and keyboard. The card itself is
// painted with the document; this draws the ring of the keyboard's focus.
type cardWidget struct {
	*core.BaseWidget
	href    string
	focused bool
}

func newCardWidget(parent *cardStackWidget) *cardWidget {
	w := &cardWidget{BaseWidget: core.NewBaseWidget("card-" + nextNodeID())}
	w.SetSelf(w)
	w.SetParent(parent)
	w.Focusable = true
	open := func() {
		if follow := parent.stack.follow; follow != nil {
			follow(w.href)
		}
	}
	// The editor would follow the link on the press, as it does for text.
	w.OnMouseDown = func(ev *core.MouseEvent) { ev.Handled = ev.Button == core.MouseButtonLeft }
	w.OnClick = func(ev *core.MouseEvent) {
		if ev.Button == core.MouseButtonLeft {
			open()
			ev.Handled = true
		}
	}
	w.OnKeyDown = func(ev *core.KeyEvent) {
		if ev.Key == core.KeyEnter || ev.Key == core.KeySpace {
			open()
			ev.Handled = true
		}
	}
	w.OnFocus = func(ev *core.FocusEvent) {
		w.focused = ev.Gained
		w.Repaint()
	}
	w.OnHover = func(ev *core.HoverEvent) {
		shape := core.CursorShapeDefault
		if ev.Entered {
			shape = core.CursorShapePointer
		}
		core.SetCursorShape(shape)
	}
	return w
}

func (w *cardWidget) Draw(s canvas.Surface) {
	if !w.focused {
		return
	}
	b := w.Bounds()
	render.DrawRoundedOutline(s, b, theme.ShapeRadius(render.Soft, b.W, b.H), scaledSpace(0.5), theme.Active().Tokens.Primary)
}

var (
	htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	frameRe       = regexp.MustCompile(`(?is)<iframe\b([^>]*)>.*?</iframe\s*>`)
	divTagRe      = regexp.MustCompile(`(?i)</?div\b[^>]*>`)
	frameAttrRe   = regexp.MustCompile(`(?is)(?:^|\s)(src|title|name)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

// frameCards is the cards for a piece of HTML that is nothing but frames
// (<iframe>), with or without <div>s around them. It is nil for any other,
// which shows as its source: a card must not hide what it does not say.
func frameCards(src string) []embedCard {
	src = htmlCommentRe.ReplaceAllString(src, "")
	if rest := divTagRe.ReplaceAllString(frameRe.ReplaceAllString(src, ""), ""); strings.TrimSpace(rest) != "" {
		return nil
	}
	var out []embedCard
	for _, m := range frameRe.FindAllStringSubmatch(src, -1) {
		attrs := map[string]string{}
		for _, a := range frameAttrRe.FindAllStringSubmatch(m[1], -1) {
			attrs[strings.ToLower(a[1])] = html.UnescapeString(a[2] + a[3])
		}
		title := attrs["title"]
		if title == "" {
			title = attrs["name"]
		}
		address := attrs["src"]
		if strings.HasPrefix(address, "//") {
			address = "https:" + address
		}
		c := cardFor(title, address, pageIcon)
		if c.href == "" {
			return nil
		}
		out = append(out, c)
	}
	return out
}

const pageIcon = "web_asset"

// pictureSuffixes are the endings of an address that names a picture. Any
// other address on the web is taken for a page.
var pictureSuffixes = []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".tif", ".tiff", ".avif", ".ico"}

// pictureCard is the card for a picture address nothing can be drawn for.
func pictureCard(alt, address string) embedCard {
	icon := pageIcon
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.Host == "" || slices.Contains(pictureSuffixes, strings.ToLower(path.Ext(u.Path))) {
		icon = theme.IconImage
	}
	return cardFor(alt, address, icon)
}
