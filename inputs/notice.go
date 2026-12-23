package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/nav"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// NoticeSeverity selects the notice's colour role + default icon: Info /
// Success / Warning / Error. Mirrors AlertTone — a notice carries its
// severity as data (one feed can mix an error row and an info row), unlike
// Alert where tone was variant-owned.
type NoticeSeverity int

const (
	NoticeInfo NoticeSeverity = iota
	NoticeSuccess
	NoticeWarning
	NoticeError
)

// NoticeSurface selects the item's surface treatment.
type NoticeSurface int

const (
	// NoticeStandard is the soft-tone background (Alert's default): the
	// severity's *Container fill, its icon, title and affordances in the
	// On*Container shade.
	NoticeStandard NoticeSurface = iota
	// NoticeFilled is the saturated background: the severity's role fill,
	// everything on it in the role's on-colour.
	NoticeFilled
	// NoticeOutlined is border-only: a transparent body, so the parent
	// surface shows through, under a 1px ring; ring, icon, title and
	// affordances are the severity's On*Container shade, which reads on any
	// surface tone where the saturated role would not.
	NoticeOutlined
	// NoticeInverse is the dark bar, tone-agnostic (Snackbar's inverse
	// surface). It is the one surface that floats: it casts the Material 3
	// snackbar's level-3 drop shadow (snackbarElevation), fixed by the
	// surface choice rather than a field.
	NoticeInverse
	// NoticeRow is flat: no fill, no ring, for List rows. Its icon is the
	// severity's On*Container shade; its title is OnSurface.
	NoticeRow
)

// Notice is one message: an icon, a title, a wrapped body, an optional
// trailing meta (relative time), an unread dot, an optional action button
// and an optional dismiss button. It is the single item widget behind every
// NotificationList layout (List, Stack, Toasts) — what used to be three
// widgets (Alert, AlertGroup's Alert, Snackbar) is one Notice whose Surface
// field picks the look.
//
// Nothing here is hand-painted: the icon, title, body, meta and unread dot
// are child Labels, and the action/close affordances are child Buttons (the
// action in the ButtonText variant, the close in ButtonIcon) — so every
// pixel still derives from tokens and keeps its ripple, focus ring and
// accessibility. Notice's own Draw paints only the background fill/ring
// (frame-only, like Container.Draw) and, for the Inverse surface, its
// level-3 drop shadow beneath the frame; it calls no text painter. Notice
// has no elevation field: the shadow follows the Surface choice (the
// snackbar floats at level 3, every other surface sits in the page at 0).
//
// Notice is registered in the catalog with an empty Category: it is a
// member part, never offered as a top-level palette entry (the
// precedent is "Category == ” is skipped" in the palette projection —
// there is no dedicated member-only widget flag in glimmer, so this is the
// narrowest existing one). Its look is driven by the owning
// NotificationList's Descendants rules for the "Notice" StyleRole, applied
// through SetDescendantRules exactly as Tree maps the TreeCell role.
//
// **invariant:** the colour role derives from the Accent severity token;
// Surface only changes how that role is rendered (fill vs border vs soft vs
// inverse vs flat row).
// **invariant:** no action button exists when ActionLabel is empty; no
// close button exists when Dismissible is false. Never a disabled one.
type Notice struct {
	*core.BaseWidget

	Title       string
	Body        string
	Icon        string
	Severity    NoticeSeverity
	ActionLabel string
	ActionURL   string
	Meta        string
	Unread      bool
	Dismissible bool

	Surface NoticeSurface

	// Style fields; a zero value means "follow the Severity / Surface
	// derivation". Mirrors Alert's orDerive model exactly.
	Accent      theme.ColorValue
	Fill        theme.ColorValue
	TextColor   theme.ColorValue
	BorderColor theme.ColorValue
	BorderWidth theme.DimValue

	closed    core.Publisher[struct{}]
	actionTap core.Publisher[struct{}]

	icon       *Label
	dot        *Label
	titleLabel *Label
	bodyLabel  *Label
	metaLabel  *Label
	actionBtn  *Button
	closeBtn   *Button

	// floating marks a Notice presented as a toast: every toast floats at the
	// snackbar's level-3 elevation regardless of its Surface. Set by the owning
	// NotificationList's Toasts layout; never a catalog field.
	floating bool

	hotAction bool
}

// NewNotice builds a notice with the given body, Info severity, Standard
// surface, and no action/close affordances.
func NewNotice(id, body string) *Notice {
	n := &Notice{
		BaseWidget: core.NewBaseWidget(id),
		Body:       body,
	}
	n.SetSelf(n)
	n.SetStretch(1, 0)

	n.icon = NewLabel(id+".icon", "")
	n.AddChild(n.icon)
	n.dot = NewLabel(id+".dot", "●")
	n.AddChild(n.dot)
	n.titleLabel = NewLabel(id+".title", "")
	n.titleLabel.Typography = theme.UITextStyleStrong
	// The title wraps like the body instead of clipping: a long title grows
	// the notice vertically, and the meta stays on the first title line.
	n.titleLabel.Wrap = true
	n.AddChild(n.titleLabel)
	n.bodyLabel = NewLabel(id+".body", body)
	n.bodyLabel.Wrap = true
	n.AddChild(n.bodyLabel)
	n.metaLabel = NewLabel(id+".meta", "")
	n.AddChild(n.metaLabel)

	n.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if n.actionBtn == nil {
			return
		}
	}
	return n
}

// SetTitle updates the title text.
func (n *Notice) SetTitle(title string) {
	n.Title = title
	n.titleLabel.Text = title
	n.Repaint()
}

// SetBody updates the body text.
func (n *Notice) SetBody(body string) {
	n.Body = body
	n.bodyLabel.Text = body
	n.Repaint()
}

// BodyText returns the text the notice paints as its body.
func (n *Notice) BodyText() string {
	n.syncText()
	return n.bodyLabel.Text
}

// syncText makes the composed labels follow the exported fields. A
// .glimmer.go file, the host's writer and the catalog's generated setters all
// assign Title, Body and Meta directly — the same contract Alert met by
// painting straight from its fields — so the labels cannot depend on the
// setters having been called. It repaints only when a text actually changed.
func (n *Notice) syncText() {
	changed := false
	for _, p := range []struct {
		l    *Label
		text string
	}{{n.titleLabel, n.Title}, {n.bodyLabel, n.Body}, {n.metaLabel, n.Meta}} {
		if p.l.Text != p.text {
			p.l.Text = p.text
			changed = true
		}
	}
	if changed {
		n.Repaint()
	}
}

// SetSeverity switches the notice's severity, which selects the colour role
// the surface derives from; the Severity field stays authoritative and
// Accent remains an explicit override a caller can write directly.
func (n *Notice) SetSeverity(s NoticeSeverity) {
	n.Severity = s
	n.Repaint()
}

// accentToken returns the severity's saturated role token.
func (s NoticeSeverity) accentToken() theme.ColorToken {
	switch s {
	case NoticeSuccess:
		return theme.ColorSuccess
	case NoticeWarning:
		return theme.ColorWarning
	case NoticeError:
		return theme.ColorError
	default:
		return theme.ColorInfo
	}
}

// SubscribeClosed registers fn for the close-button signal.
func (n *Notice) SubscribeClosed(fn func()) func() {
	return n.closed.Subscribe(func(struct{}) { fn() })
}

// SubscribeActionTapped registers fn for the action-button click.
func (n *Notice) SubscribeActionTapped(fn func()) func() {
	return n.actionTap.Subscribe(func(struct{}) { fn() })
}

// onAction publishes ActionTapped then navigates to ActionURL when set. An
// ErrNoRouter is swallowed after the signal fired.
func (n *Notice) onAction() {
	n.actionTap.Publish(struct{}{})
	if n.ActionURL != "" {
		_ = nav.Open(n.ActionURL)
	}
}

// syncActionButton builds or tears down the action Button so it tracks
// ActionLabel: no button when the label is empty, never a disabled one.
func (n *Notice) syncActionButton() {
	switch {
	case n.ActionLabel != "" && n.actionBtn == nil:
		b := NewButton(n.ID()+".action", n.ActionLabel)
		b.SetVariant(theme.ButtonText)
		b.SubscribeClicked(n.onAction)
		n.actionBtn = b
		n.AddChild(b)
	case n.ActionLabel == "" && n.actionBtn != nil:
		n.RemoveChild(n.actionBtn)
		n.actionBtn = nil
	case n.actionBtn != nil:
		n.actionBtn.Text = n.ActionLabel
	}
}

// syncCloseButton builds or tears down the close Button so it tracks
// Dismissible: no button when false, never a disabled one.
func (n *Notice) syncCloseButton() {
	switch {
	case n.Dismissible && n.closeBtn == nil:
		b := NewButton(n.ID()+".close", "")
		b.SetVariant(theme.ButtonIcon)
		b.SetIconName(theme.IconClose)
		b.SetIconSize(theme.Active().Tokens.Space(theme.IconUnitSm))
		b.SubscribeClicked(func() { n.closed.Publish(struct{}{}) })
		n.closeBtn = b
		n.AddChild(b)
	case !n.Dismissible && n.closeBtn != nil:
		n.RemoveChild(n.closeBtn)
		n.closeBtn = nil
	}
}

// severityColors returns (accent, on-accent) for the notice's severity.
func (n *Notice) severityColors() (accent, onAccent color.RGBA) {
	tok := theme.Active().Tokens
	switch n.severity() {
	case NoticeSuccess:
		return tok.Success, tok.OnSuccess
	case NoticeWarning:
		return tok.Warning, tok.OnWarning
	case NoticeError:
		return tok.Error, tok.OnError
	default:
		return tok.Info, tok.OnInfo
	}
}

// severityContainerColors returns (container, on-container) for the
// notice's severity — the soft tonal pair a Standard notice paints.
func (n *Notice) severityContainerColors() (container, onContainer color.RGBA) {
	tok := theme.Active().Tokens
	switch n.severity() {
	case NoticeSuccess:
		return tok.SuccessContainer, tok.OnSuccessContainer
	case NoticeWarning:
		return tok.WarningContainer, tok.OnWarningContainer
	case NoticeError:
		return tok.ErrorContainer, tok.OnErrorContainer
	default:
		return tok.InfoContainer, tok.OnInfoContainer
	}
}

// severity is the Severity field itself: SetSeverity no longer touches
// Accent, so the field is always authoritative and an author's direct
// Accent write is a pure style override that never changes the icon
// default.
func (n *Notice) severity() NoticeSeverity { return n.Severity }

// defaultIconName returns the default glyph for the notice's severity.
func (n *Notice) defaultIconName() string {
	if n.Icon != "" {
		return n.Icon
	}
	switch n.severity() {
	case NoticeSuccess:
		return "check_circle"
	case NoticeWarning:
		return "warning"
	case NoticeError:
		return "error"
	default:
		return "info"
	}
}

// inverseTones mirrors Snackbar.tones(): a dark bar, tone-agnostic — the
// Inverse surface ignores severity, exactly like a Snackbar message never
// recolors for its tone.
func (n *Notice) inverseTones() (bg, fg, accent color.RGBA) {
	tok := theme.Active().Tokens
	bg = tok.InverseSurface
	if (color.RGBA{} == bg) {
		bg = tok.OnSurface
	}
	fg = tok.InverseOnSurface
	if (color.RGBA{} == fg) {
		fg = tok.SurfaceDim
	}
	accent = tok.InversePrimary
	if (color.RGBA{} == accent) {
		accent = tok.Primary
	}
	return bg, fg, accent
}

// paintColors returns the three tones Draw and the children paint with:
// accent tints the icon/action/close (and an Outlined ring); textFg tones the
// title; bgColor is the surface fill, zero for none.
//
// A status hue drawn as an icon, text or a ring on anything but its own
// saturated fill (Standard, Outlined, Row) is the On*Container shade: the
// saturated role falls below render.MarkContrastMin as an icon and
// render.TextContrastMin as text on the page (amber worst of all), while
// On*Container is built to read on its container and on every surface tone.
// Only Filled, which paints the saturated role as its fill, uses the
// on-colour; Inverse is tone-agnostic.
func (n *Notice) paintColors() (accent, textFg, bgColor color.RGBA) {
	tok := theme.Active().Tokens
	switch n.Surface {
	case NoticeFilled:
		acc, onAcc := n.severityColors()
		return onAcc, onAcc, acc
	case NoticeOutlined:
		// Transparent: the parent shows through the ring.
		_, onContainer := n.severityContainerColors()
		return onContainer, onContainer, color.RGBA{}
	case NoticeInverse:
		bg, fg, accent := n.inverseTones()
		return accent, fg, bg
	case NoticeRow:
		_, onContainer := n.severityContainerColors()
		return onContainer, tok.OnSurface, color.RGBA{}
	default: // NoticeStandard
		container, onContainer := n.severityContainerColors()
		return onContainer, onContainer, container
	}
}

// effectiveBorderWidth resolves the ring width: the BorderWidth override
// when set, else 1 for Outlined, 0 otherwise.
func (n *Notice) effectiveBorderWidth() int {
	if !n.BorderWidth.IsZero() {
		return n.BorderWidth.Resolve(theme.Active().Tokens)
	}
	if n.Surface == NoticeOutlined {
		// conformance:ignore custom-spacing -- Outlined hairline ring is fixed at 1px by design
		return 1
	}
	return 0
}

// effFill, effAccent, effText, effBorderColor, effBorderWidthValue recover
// each style slot's effective authored value, mirroring Alert's eff*
// accessors: the override when set, else the derived colour recovered to a
// token-bound ColorValue so the Variants editor always shows a concrete
// value.
func (n *Notice) effFill() theme.ColorValue {
	if !n.Fill.IsZero() {
		return n.Fill
	}
	_, _, bg := n.paintColors()
	return theme.ColorValueForColor(bg)
}

func (n *Notice) effAccent() theme.ColorValue {
	if !n.Accent.IsZero() {
		return n.Accent
	}
	fg, _, _ := n.paintColors()
	return theme.ColorValueForColor(fg)
}

func (n *Notice) effText() theme.ColorValue {
	if !n.TextColor.IsZero() {
		return n.TextColor
	}
	_, textFg, _ := n.paintColors()
	return theme.ColorValueForColor(textFg)
}

func (n *Notice) effBorderColor() theme.ColorValue {
	if !n.BorderColor.IsZero() {
		return n.BorderColor
	}
	fg, _, _ := n.paintColors()
	return theme.ColorValueForColor(fg)
}

func (n *Notice) effBorderWidthValue() theme.DimValue {
	if !n.BorderWidth.IsZero() {
		return n.BorderWidth
	}
	return theme.DimValue{Literal: n.effectiveBorderWidth()}
}

// ── Geometry (Space multiples, never raw literals) ───────────────────────

func (n *Notice) padding() int  { return theme.Active().Tokens.Space(theme.InsetUnitLg) }
func (n *Notice) gap() int      { return theme.Active().Tokens.Space(theme.GapUnitLoose) }
func (n *Notice) iconSize() int { return theme.Active().Tokens.Space(theme.IconUnitLg) }
func (n *Notice) dotGap() int   { return theme.Active().Tokens.Space(theme.GapUnitDefault) }
func (n *Notice) lineGap() int  { return theme.Active().Tokens.Space(theme.GapUnitTight) }

// titleTextW is the width the title text gets at a given text-column width:
// the whole column minus the meta that rides on the first title line.
// A zero column (natural width) returns the unwrapped title width, meta
// included.
func (n *Notice) titleTextW(textW int) int {
	if textW == 0 {
		w := render.MeasureRichText(n.Title, theme.UIText(theme.UITextStyleStrong))
		if n.Meta != "" {
			w += n.gap() + render.MeasureUITextWidth(n.Meta)
		}
		return w
	}
	titleW := textW
	if n.Meta != "" {
		titleW -= render.MeasureUITextWidth(n.Meta) + n.gap()
	}
	if titleW < 0 {
		titleW = 0
	}
	return titleW
}

func (n *Notice) dotSize() render.Size {
	return n.dot.Measure(render.Constraints{})
}

// leadWidth is the width consumed before the text column: padding, icon,
// optional unread dot, and the gap to the text.
func (n *Notice) leadWidth() int {
	w := n.padding() + n.iconSize()
	if n.Unread {
		w += n.dotGap() + n.dotSize().W
	}
	return w + n.gap()
}

// trailWidth is the width consumed after the text column: the action
// button, the close button, and the trailing padding. Measures the real
// child buttons so the reported width matches what Layout places.
func (n *Notice) trailWidth() int {
	n.syncActionButton()
	n.syncCloseButton()
	w := n.padding()
	if n.actionBtn != nil {
		w += n.actionBtn.Measure(render.Constraints{}).W + n.gap()
	}
	if n.closeBtn != nil {
		w += n.closeBtn.Measure(render.Constraints{}).W + n.gap()
	}
	return w
}

// hasTwoLines reports whether both the title and body occupy their own
// line (Alert's rule): when either is empty, the other alone fills the
// single text line.
func (n *Notice) hasTwoLines() bool {
	return n.Title != "" && n.Body != ""
}

func (n *Notice) Measure(c render.Constraints) render.Size {
	leadW, trailW := n.leadWidth(), n.trailWidth()
	textW := 0
	if c.MaxW > 0 {
		textW = c.MaxW - leadW - trailW
	}
	if textW < 0 {
		textW = 0
	}

	titleW := 0
	titleH := render.UITextHeight
	if n.Title != "" || n.Meta != "" {
		titleW = n.titleTextW(textW)
		if textW > 0 {
			titleH = n.titleLabel.Measure(render.Constraints{MaxW: titleW}).H
			if titleH < render.UITextHeight {
				titleH = render.UITextHeight
			}
		}
	}
	h := n.padding() * 2
	if n.Title != "" || n.Meta != "" {
		h += titleH
	}
	if n.Body != "" {
		bw := textW
		if bw == 0 {
			bw = render.MeasureUITextWidth(n.Body)
		}
		bh := n.bodyLabel.Measure(render.Constraints{MaxW: bw}).H
		if n.Title != "" || n.Meta != "" {
			h += n.lineGap()
		}
		h += bh
	}
	minH := n.padding()*2 + n.iconSize()
	if h < minH {
		h = minH
	}

	w := leadW + trailW
	if c.MaxW > 0 {
		w = c.MaxW
	} else {
		bodyW := render.MeasureUITextWidth(n.Body)
		contentW := titleW
		if bodyW > contentW {
			contentW = bodyW
		}
		w += contentW
	}
	return n.ClampToHints(render.Size{W: w, H: h}, c)
}

func (n *Notice) Layout(r render.Rect) {
	n.SetBounds(r)
	// No unconditional Repaint: SetBounds dirties on a geometry change,
	// syncText on a text change, and the action/close buttons' Add/RemoveChild
	// repaint themselves. An unconditional repaint here re-rasterises the whole
	// tree at the frame rate (the same fix Alert.Layout had before Plan 90
	// retired it).
	n.syncText()
	n.syncActionButton()
	n.syncCloseButton()

	pad := n.padding()
	leadW := n.leadWidth()
	trailW := n.trailWidth()
	textW := r.W - leadW - trailW
	if textW < 0 {
		textW = 0
	}
	textX := r.X + leadW

	ix := r.X + pad
	iy := r.Y + (r.H-n.iconSize())/2
	n.icon.Layout(render.Rect{X: ix, Y: iy, W: n.iconSize(), H: n.iconSize()})

	dx := ix + n.iconSize() + n.dotGap()
	ds := n.dotSize()
	n.dot.SetVisible(n.Unread)
	n.dot.Layout(render.Rect{X: dx, Y: r.Y + (r.H-ds.H)/2, W: ds.W, H: ds.H})

	titleLine := n.Title != "" || n.Meta != ""
	y := r.Y + pad
	if titleLine {
		titleW := n.titleTextW(textW)
		titleH := n.titleLabel.Measure(render.Constraints{MaxW: titleW}).H
		if titleH < render.UITextHeight {
			titleH = render.UITextHeight
		}
		n.titleLabel.Layout(render.Rect{X: textX, Y: y, W: titleW, H: titleH})
		if n.Meta != "" {
			metaW := render.MeasureUITextWidth(n.Meta)
			n.metaLabel.Layout(render.Rect{X: textX + textW - metaW, Y: y, W: metaW, H: render.UITextHeight})
		} else {
			n.metaLabel.Layout(render.Rect{X: r.X, Y: r.Y - render.UITextHeight, W: 0, H: 0})
		}
		y += titleH + n.lineGap()
	} else {
		n.metaLabel.Layout(render.Rect{X: r.X, Y: r.Y - render.UITextHeight, W: 0, H: 0})
	}
	if n.Body != "" {
		bh := n.bodyLabel.Measure(render.Constraints{MaxW: textW}).H
		if !titleLine {
			y = r.Y + (r.H-bh)/2
		}
		n.bodyLabel.Layout(render.Rect{X: textX, Y: y, W: textW, H: bh})
	} else {
		n.bodyLabel.Layout(render.Rect{X: r.X, Y: r.Y - render.UITextHeight, W: 0, H: 0})
	}

	trailX := r.X + r.W - pad
	if n.closeBtn != nil {
		sz := n.closeBtn.Measure(render.Constraints{})
		trailX -= sz.W
		n.closeBtn.Layout(render.Rect{X: trailX, Y: r.Y + (r.H-sz.H)/2, W: sz.W, H: sz.H})
		trailX -= n.gap()
	}
	if n.actionBtn != nil {
		sz := n.actionBtn.Measure(render.Constraints{})
		trailX -= sz.W
		n.actionBtn.Layout(render.Rect{X: trailX, Y: r.Y + (r.H-sz.H)/2, W: sz.W, H: sz.H})
	}
}

// snackbarElevation is the Material 3 snackbar's elevation: level 3, the
// same level a menu or dialog floats at. The Inverse (snackbar) surface takes
// it in the page, and every Notice floated as a toast takes it whatever its
// Surface.
const snackbarElevation = 3

// elevation is the drop-shadow level the Notice implies: snackbarElevation
// for a floating toast or for NoticeInverse, 0 (no shadow) for every in-page
// surface.
func (n *Notice) elevation() int {
	if n.floating || n.Surface == NoticeInverse {
		return snackbarElevation
	}
	return 0
}

// Draw paints only the frame — background fill and optional ring, and for
// the Inverse surface its level-3 drop shadow first — plus tints the
// icon/dot/text children to the resolved colours, then draws them. It
// calls no text painter: every glyph is painted by a child Label/Button.
func (n *Notice) Draw(s canvas.Surface) {
	accent, textFg, bgColor := n.paintColors()
	accent = n.Accent.Or(accent)
	textFg = n.TextColor.Or(textFg)
	bgColor = n.Fill.Or(bgColor)

	n.icon.IconName = n.defaultIconName()
	n.icon.TextColor = theme.ColorValueForColor(accent)
	n.dot.TextColor = theme.ColorValueForColor(accent)
	n.titleLabel.SetTextColor(textFg)
	n.bodyLabel.SetTextColor(textFg)
	n.metaLabel.SetTextColor(textFg)
	n.syncActionButton()
	n.syncCloseButton()
	if n.actionBtn != nil {
		n.actionBtn.SetFlatTint(accent)
	}
	if n.closeBtn != nil {
		n.closeBtn.SetFlatTint(accent)
	}

	// The shadow reaches outside the bounds, so it goes on s before the
	// cached (bounds-sized) frame layer, as DrawDropdownChrome does for a
	// menu paper, with the fill's own radius.
	if level := n.elevation(); level > 0 {
		nb := n.Bounds()
		render.DrawElevationShadowRounded(s, nb, theme.ShapeRadius(n.Shape(), nb.W, nb.H), level)
	}

	n.DrawCachedSelf(s, func(layer canvas.Surface) {
		b := render.Rect{X: 0, Y: 0, W: n.Bounds().W, H: n.Bounds().H}
		// The frame goes through the style painter: a zero fill (Outlined,
		// Row) paints nothing, so the parent shows through, and a ring is
		// stroked on whole pixels inside the bounds rather than filled
		// under the body.
		frame := &render.Style{BorderRadius: theme.ShapeRadius(n.Shape(), b.W, b.H)}
		bw := n.effectiveBorderWidth()
		if bgColor.A > 0 && (bw > 0 || n.Surface != NoticeRow) {
			frame.BackgroundColor = &bgColor
		}
		if bw > 0 {
			ring := n.BorderColor.Or(accent)
			frame.BorderColor = &ring
			frame.BorderWidth = bw
		}
		render.DrawBackgroundBorder(layer, frame, b)
	})

	n.icon.Draw(s)
	if n.Unread {
		n.dot.Draw(s)
	}
	n.titleLabel.Draw(s)
	n.bodyLabel.Draw(s)
	if n.Meta != "" {
		n.metaLabel.Draw(s)
	}
	if n.actionBtn != nil {
		n.actionBtn.Draw(s)
	}
	if n.closeBtn != nil {
		n.closeBtn.Draw(s)
	}
}
