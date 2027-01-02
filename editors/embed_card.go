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
	"github.com/ricochet2200/glimmer/dispatch"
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
	shape render.ShapeRole
}

// cardFor is the card for the thing at address, called title by its author.
func cardFor(title, address, icon string) embedCard {
	c := embedCard{icon: icon}
	if !isDataAddress(address) {
		c.place = addressText(address)
		if u, err := url.Parse(strings.TrimSpace(address)); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
			c.href = u.String()
		}
	}
	return c.called(title)
}

// called gives the card its title: where it leads when the author gave none.
func (c embedCard) called(title string) embedCard {
	c.title = plainText(title)
	if c.title == "" {
		c.title, c.place = c.place, ""
	}
	if c.title == "" {
		c.title = "Picture"
	}
	return c
}

// Shape returns the card's shape role: the role it was given, or, when none
// was, EditorStyles.CardShape, or Soft when the theme names none.
func (c embedCard) Shape() render.ShapeRole {
	if c.shape != render.ShapeInherit {
		return c.shape
	}
	return cardShape()
}

// SetShape gives the card its shape role.
func (c *embedCard) SetShape(r render.ShapeRole) { c.shape = r }

// cardShape is the shape role a card and its focus ring take when neither
// was given one: EditorStyles.CardShape, Soft when the theme names none.
func cardShape() render.ShapeRole {
	if r := theme.Active().Editor.CardShape; r != render.ShapeInherit {
		return r
	}
	return render.Soft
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
	// titleText and placeText are what of them fits.
	titleText, placeText string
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
	b.titleText = render.FitRichTextWithEllipsis(c.title, b.textW, titleFace)
	if b.twoLines {
		b.placeText = render.FitRichTextWithEllipsis(c.place, b.textW, placeFace)
	}
	return b
}

func (c embedCard) paint(layer canvas.Surface, at render.Point, b cardBox) {
	tok := theme.Active().Tokens
	box := render.Rect{X: at.X, Y: at.Y, W: b.size.W, H: b.size.H}
	render.DrawRoundedOutline(layer, box, theme.ShapeRadius(c.Shape(), box.W, box.H), max(1, int(math.Round(render.UIScale()))), tok.OutlineVariant)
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
	render.DrawRichStyledText(layer, b.titleText, at.X+b.title.X, at.Y+b.title.Y, ink, titleFace)
	if b.twoLines {
		render.DrawRichStyledText(layer, b.placeText, at.X+b.place.X, at.Y+b.place.Y, tok.OnSurfaceVariant, placeFace)
	}
}

// cardStack is the cards of one embed, one under the other, and the widgets a
// reader's pointer and keyboard reach them by.
//
// **invariant:** laid is the layout of cards for the look it names. Every frame
// asks for it several times, so whoever changes cards clears it (show), and
// nothing else about a card is worked out while drawing.
type cardStack struct {
	cards  []embedCard
	maxW   int
	inline bool
	laid   *laidCards

	// follow opens a card's href; the editor sets it (wireEmbedCallbacks).
	follow func(href string)
	hit    *cardStackWidget
}

// laidCards is where the cards of a stack go, from its top left corner.
type laidCards struct {
	look  cardLook
	rects []render.Rect
	boxes []cardBox
	size  render.Size
}

// cardLook is all that a layout depends on besides the cards.
type cardLook struct {
	maxW      int
	inline    bool
	scale, em float64
	theme     *theme.Theme
}

// show puts cards in the stack.
func (s *cardStack) show(cards []embedCard) { s.cards, s.laid = cards, nil }

func (s *cardStack) layout() *laidCards {
	look := cardLook{maxW: s.maxW, inline: s.inline, scale: render.UIScale(), em: render.UIEm(), theme: theme.Active()}
	if s.laid != nil && s.laid.look == look {
		return s.laid
	}
	s.laid = &laidCards{look: look}
	y := 0
	for _, c := range s.cards {
		b := c.layout(s.maxW, s.inline)
		r := render.Rect{Y: y, W: b.size.W, H: b.size.H}
		s.laid.boxes, s.laid.rects = append(s.laid.boxes, b), append(s.laid.rects, r)
		s.laid.size.W, s.laid.size.H = max(s.laid.size.W, r.W), r.Bottom()
		y += r.H + scaledSpace(2)
	}
	return s.laid
}

func (s *cardStack) measure() render.Size { return s.layout().size }

func (s *cardStack) paint(layer canvas.Surface, at render.Point) {
	l := s.layout()
	for i, r := range l.rects {
		s.cards[i].paint(layer, render.Point{X: at.X + r.X, Y: at.Y + r.Y}, l.boxes[i])
	}
}

// links is the areas that open something, for a stack painted at at.
func (s *cardStack) links(at render.Point) []linkRegion {
	var out []linkRegion
	for i, r := range s.layout().rects {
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
	j := 0 // the card behind links[j], in stack order
	for i, l := range links {
		for w.stack.cards[j].href == "" {
			j++
		}
		w.kids[i].href = l.href
		w.kids[i].SetShape(w.stack.cards[j].Shape())
		w.kids[i].SetBounds(l.rect)
		j++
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
	shape   render.ShapeRole
}

// Shape returns the card's shape role, so its focus ring matches the card:
// the role the card gave it, or, when none, EditorStyles.CardShape, or Soft
// when the theme names none.
func (w *cardWidget) Shape() render.ShapeRole {
	if w.shape != render.ShapeInherit {
		return w.shape
	}
	return cardShape()
}

// SetShape gives the card's focus ring its shape role.
func (w *cardWidget) SetShape(r render.ShapeRole) { w.shape = r }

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
	if !w.focused || !dispatch.FocusVisible() {
		return
	}
	b := w.Bounds()
	render.DrawRoundedOutline(s, b, theme.ShapeRadius(w.Shape(), b.W, b.H), scaledSpace(0.5), theme.Active().Tokens.Primary)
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
			if name := strings.ToLower(a[1]); attrs[name] == "" { // the first counts
				attrs[name] = html.UnescapeString(a[2] + a[3])
			}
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

// pictureCard is the card for a picture nothing can be drawn for. address and
// link, where a linked picture leads ("" for none), are as the source spells
// them. The card of a linked picture opens the link, so that is the place it
// tells.
func pictureCard(alt, address, link string) embedCard {
	address = linkAddress(address)
	icon := theme.IconImage
	if !isDataAddress(address) {
		u, err := url.Parse(strings.TrimSpace(address))
		if err == nil && u.Host != "" && !slices.Contains(pictureSuffixes, strings.ToLower(path.Ext(u.Path))) {
			icon = pageIcon
		}
	}
	if link == "" {
		return cardFor(alt, address, icon)
	}
	to := linkAddress(link)
	return embedCard{icon: icon, place: addressText(to), href: to}.called(alt)
}
