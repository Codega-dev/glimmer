package inputs

import (
	"image"
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/nav"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// LinkUnderline selects when a Link draws its underline (MUI Link's
// `underline` prop).
type LinkUnderline int

const (
	LinkUnderlineHover  LinkUnderline = iota // underline only while hovered (default)
	LinkUnderlineAlways                      // always underlined
	LinkUnderlineNone                        // never underlined
)

// Link is an inline, clickable text label — MUI's Link
// (https://mui.com/material-ui/react-link/). It composes [Label] for the text
// and font, and adds a hover/focus underline, keyboard activation (Enter /
// Space), and a Clicked signal. Material 3 has no distinct link component, so MUI Link
// is the reference; reach for Link instead of a Label + OnMouseDown clone so
// the focus ring, keyboard activation, and underline come for free.
//
// The link colour defaults to the theme link tone (Tokens.LinkText); set
// TextColor to override it, which also tints the underline. Underline selects when the rule
// is drawn: Hover (default) / Always / None.
//
// On activation the href itself is routed through nav.Open: an app URL
// (`#/<page>`) navigates in-app, a web scheme (`https://…`) opens in the
// browser, and anchors / internal slugs stay with Activated subscribers.
//
// **invariant:** the underline spans the text width and shares the resolved
// text colour.
// **invariant:** Clicked and Activated both fire on left-click and on Enter /
// Space while the link holds keyboard focus; Activated carries the classified
// Href (a zero-value LinkTarget when no Href is set).
type Link struct {
	*Label

	// Underline selects when the underline rule is painted.
	Underline LinkUnderline

	href      string
	clicked   core.Publisher[struct{}]
	activated core.Publisher[core.LinkTarget]
	hovered   bool

	// linkStyle is the derived chrome syncLinkStyle last installed, keyed by
	// the colour it carries so an unchanged link reuses the same pointer.
	linkStyle    *render.Style
	linkStyleCol color.RGBA
}

// NewLink builds a clickable text link: hover-underline and the theme link
// colour (Tokens.LinkText) by default. Override the colour with TextColor and
// the rule with the Underline field. Set the navigation target with SetHref.
func NewLink(id, text string) *Link {
	l := &Link{Label: NewLabel(id, text)}
	l.SetSelf(l)
	l.Underline = LinkUnderlineHover
	l.Focusable = true
	// A link is interactive, not static text: it joins the Tab order even
	// though it is built on a Label (which opts itself out).
	l.SkipTabStop = false
	l.syncLinkStyle()
	l.OnHover = func(ev *core.HoverEvent) {
		l.hovered = ev.Entered
		l.RepaintSelf()
	}
	l.OnClick = func(*core.MouseEvent) { l.fire() }
	l.OnKeyDown = func(ev *core.KeyEvent) {
		if ev.Key == core.KeyEnter || ev.Key == core.KeySpace {
			l.fire()
			ev.Handled = true
		}
	}
	return l
}

// linkColor is the default link text colour: Tokens.LinkText, which the theme
// derives from Primary. Centralised so the editor and the widget agree.
func linkColor() color.RGBA {
	if lt := theme.Active().Tokens.LinkText; lt.A != 0 {
		return lt
	}
	return theme.Active().Tokens.Primary
}

// syncLinkStyle installs the link's text colour — TextColor over the theme
// link tone — as derived chrome, so an owner's SetStyle still overlays it.
// Re-run each Draw so a theme edit or a TextColor change lands next frame; an
// unchanged colour keeps the installed style.
func (l *Link) syncLinkStyle() {
	col := l.TextColor.Or(linkColor())
	if l.linkStyle != nil && l.linkStyleCol == col {
		return
	}
	c := col
	l.linkStyle = &render.Style{TextColor: &c}
	l.linkStyleCol = col
	l.SetDerivedStyle(l.linkStyle)
}

// effLinkTextColor reports the tone the property panel shows: the override when set,
// otherwise the theme link tone as a token.
func (l *Link) effLinkTextColor() theme.ColorValue {
	if !l.TextColor.IsZero() {
		return l.TextColor
	}
	return theme.ColorValueForColor(linkColor())
}

// fire publishes both the bare Clicked signal and the Activated signal with the
// classified Href, then routes the href itself: app URLs navigate in-app and
// web schemes open in the browser (see openHref).
func (l *Link) fire() {
	l.clicked.Publish(struct{}{})
	l.activated.Publish(core.ClassifyLink(l.href))
	l.openHref()
}

// openHref routes the href through nav.Open (see openLinkHref).
func (l *Link) openHref() {
	openLinkHref(l.href)
}

// openLinkHref routes the href through nav.Open: an app URL (`#/...`) navigates
// in the app via the default router, a web scheme (`https://…`) opens in the
// browser. Anchors (`#section`) and internal slugs stay with Activated
// subscribers — the consumer resolves them — so they never reach the browser.
// Routing errors (no router, no opener) are ignored: the signals above have
// already fired and a link must never fail a click.
func openLinkHref(href string) {
	href = strings.TrimSpace(href)
	if href == "" {
		return
	}
	if strings.HasPrefix(href, "#/") || strings.HasPrefix(href, "/") ||
		core.ClassifyLink(href).Kind == core.LinkExternal {
		_ = nav.Open(href)
	}
}

// SetHref sets the navigation target. The href is classified (external / anchor
// / internal) and delivered to Activated subscribers on click; consumers
// resolve internal targets (slugs, custom schemes) themselves.
func (l *Link) SetHref(href string) { l.href = href }

// Href returns the current navigation target ("" when unset).
func (l *Link) Href() string { return l.href }

// SubscribeClicked registers fn for click / keyboard-activation notifications.
// Returns an unsubscribe handle. Use SubscribeActivated when you need the href.
func (l *Link) SubscribeClicked(fn func()) func() {
	return l.clicked.Subscribe(func(struct{}) { fn() })
}

// SubscribeActivated registers fn to receive the classified LinkTarget on every
// click / keyboard activation. Returns an unsubscribe handle.
func (l *Link) SubscribeActivated(fn func(core.LinkTarget)) func() {
	return l.activated.Subscribe(fn)
}

// underlineActive reports whether the underline should be painted this frame.
func (l *Link) underlineActive() bool {
	switch l.Underline {
	case LinkUnderlineAlways:
		return true
	case LinkUnderlineNone:
		return false
	default: // LinkUnderlineHover
		return l.hovered
	}
}

// Draw paints the text (via the embedded Label) and, when active, a 1px
// underline beneath it in the resolved text colour.
func (l *Link) Draw(s canvas.Surface) {
	l.syncLinkStyle()
	l.Label.Draw(s)
	if !l.underlineActive() {
		return
	}
	tr := l.TextRect()
	if tr.W <= 0 {
		return
	}
	col := linkColor()
	if st := l.themedStyle(); st != nil && st.TextColor != nil {
		col = *st.TextColor
	}
	s.FillRect(image.Rect(tr.X, tr.Bottom()-1, tr.X+tr.W, tr.Bottom()), col)
}

var _ core.Widget = (*Link)(nil)
