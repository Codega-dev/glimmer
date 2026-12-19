package uml

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// CardAccent picks the header colour scheme. Default uses the surface
// container token; Primary uses the primary brand token (used for the
// "source" card in the SignalConnector wiring panel).
type CardAccent int

const (
	CardDefault CardAccent = iota
	CardPrimary
)

// Section is a titled block of rows in a Card. Title may be empty for an
// untitled block (just a separator above the rows). When Collapsed is true
// the body is wrapped in an Accordion so the user can hide it; the title
// becomes the accordion's header text and is required.
type Section struct {
	Title     string
	Rows      []core.Widget
	Collapsed bool
}

// Card is the canonical UML-card chrome: a coloured header strip followed
// by ordered Sections, separated by horizontal rules. The card itself
// knows nothing about the domain — Rows are caller-built widgets so this
// primitive serves both the read-only ClassNode rendering and the
// editable Table/Document/File cards in the host.
//
// **invariant:** Build shows the header delete control iff Deletable, and an
// editable header iff SubscribeHeaderCommit has a subscriber; subscriptions
// made after Build (or on another copy of the Card) never reach the built tree.
type Card struct {
	NodeID string
	Header string
	// Stereotype, when non-empty, is a small line above Header in the header
	// strip, such as "<<interface>>". Label is one line, so it is a line of its
	// own rather than part of Header. A Flat card stacks one line per "\n".
	Stereotype string
	IconName   string // semantic icon name resolved from theme; rendered left of Header when non-empty
	Tooltip    string // hover-tooltip text attached to the leading icon (or header label when no icon)
	Accent     CardAccent

	// Badge, when non-empty, renders as a small Chip pill in the header
	// row immediately after the title — useful to flag a card as
	// "Required", "System", "Read-only", etc. without consuming extra
	// vertical space.
	Badge string

	// Deletable renders a trailing close icon in the header band. Click
	// publishes to SubscribeDeleted; the subscriber is expected to surface a
	// confirmation and remove the node. Set it only when something
	// subscribes — see CLAUDE.md "no dead controls": affordances must
	// function or not appear.
	Deletable bool

	Sections []Section

	// Flat draws the card as a node of a diagram instead of a panel: the fill
	// and hairline outline a flowchart or state node has, no header strip, and
	// the stereotype and name centred over the sections, which keep their rows
	// left-aligned. The padding is the same on every side. A flat card has no
	// header controls: Badge, IconName, Deletable and SubscribeHeaderCommit
	// are ignored.
	Flat bool

	// HeaderContent, on a Flat card, replaces the centred Header text, for a
	// name that needs more than one plain string (a name with bold or italic
	// words). Stereotype still draws above it. Ignored by a card that is not
	// Flat.
	HeaderContent core.Widget

	// headerCommit and deleted are copied with the Card by value, so
	// subscribe before calling Build.
	headerCommit core.Publisher[string]
	deleted      core.Publisher[struct{}]
}

// SubscribeHeaderCommit registers fn for header edits and makes the header
// text editable: Build swaps the label for an EditableLabel that publishes the
// new text on commit (Enter or focus loss). The caller persists and rebuilds.
// Subscribe before Build; Build works from a copy of the Card.
func (c *Card) SubscribeHeaderCommit(fn func(string)) func() {
	return c.headerCommit.Subscribe(fn)
}

// SubscribeDeleted registers fn for clicks on the header's delete control
// (shown when Deletable is set). Subscribe before Build.
func (c *Card) SubscribeDeleted(fn func()) func() {
	return c.deleted.Subscribe(func(struct{}) { fn() })
}

// Build returns the widget tree for the card. Pure function — calling
// Build twice on equivalent Cards produces equivalent widget trees.
func (c Card) Build() core.Widget {
	box := inputs.NewContainer("uml_card_" + c.NodeID)
	box.SetLayout(layout.NewVerticalLayout(0))
	// Small floor so an empty card (no fields, no body content) still
	// shows enough header surface to be clickable. The card otherwise
	// shrinks to its content's measured width — ColumnContent columns on the
	// inner Tree drive the natural width to fit the actual cells.
	box.SetMinSize(uiPx(140), 0)
	if c.Flat {
		tok := theme.Active().Tokens
		box.Fill = theme.ColorValueForColor(tok.SurfaceHigh)
		box.BorderColor = theme.ColorValueForColor(tok.Outline)
		box.BorderWidth = theme.DimValue{Literal: uiPx(1)}
		box.AddChild(c.buildFlatHeader())
	} else {
		box.AddChild(c.buildHeader())
	}

	for i, sec := range c.Sections {
		box.AddChild(inputs.NewSeparator(fmt.Sprintf("uml_card_%s_sep%d", c.NodeID, i)))
		body := c.buildSectionBody(i, sec)
		if sec.Collapsed && sec.Title != "" {
			col := inputs.NewAccordion(
				fmt.Sprintf("uml_card_%s_col%d", c.NodeID, i),
				sec.Title,
			)
			col.SetBody(body)
			box.AddChild(col)
		} else {
			if sec.Title != "" {
				lbl := inputs.NewLabel(
					fmt.Sprintf("uml_card_%s_title%d", c.NodeID, i),
					sec.Title,
				)
				lbl.SetStyle(c.titleStyle())
				box.AddChild(lbl)
			}
			box.AddChild(body)
		}
	}

	return box
}

// buildFlatHeader is the centred stereotype and name of a Flat card.
func (c Card) buildFlatHeader() core.Widget {
	tok := theme.Active().Tokens
	col := core.NewBaseWidget("uml_card_" + c.NodeID + "_hdr")
	col.SetLayout(layout.NewVerticalLayout(0))
	add := func(id, text string, gap int) {
		l := inputs.NewLabel(id, text)
		l.Align = inputs.TextAlignCenter
		l.SetPaddingBottom(float64(gap))
		col.AddChild(l)
	}
	if c.Stereotype != "" {
		// A line each, so a class with several annotations stacks them.
		for i, line := range strings.Split(c.Stereotype, "\n") {
			id := "uml_card_" + c.NodeID + "_hdr_text_stereotype"
			if i > 0 {
				id += fmt.Sprint(i)
			}
			add(id, line, 0)
		}
	}
	if c.HeaderContent != nil {
		col.AddChild(c.HeaderContent)
	} else {
		add("uml_card_"+c.NodeID+"_hdr_text", c.Header, tok.Space(1))
	}
	return col
}

func (c Card) buildHeader() core.Widget {
	tok := theme.Active().Tokens
	bg := tok.Surface
	fg := tok.OnSurface
	if c.Accent == CardPrimary {
		bg = tok.Primary
		fg = tok.OnPrimary
	}
	pad := render.Box{
		Left:   tok.Space(2),
		Top:    tok.Space(1),
		Right:  tok.Space(2),
		Bottom: tok.Space(1),
	}

	var iconImg image.Image
	if c.IconName != "" {
		iconImg = theme.Active().ResolveIcon(c.IconName, uiPx(16))
	}

	// Empty IconName, non-editable, no-delete, no-badge case keeps the
	// legacy single-Label header so existing tests that look up
	// "uml_card_<id>_hdr" still work. An unknown IconName takes the icon
	// header path below (it shows the missing-icon placeholder).
	if c.IconName == "" && !c.headerCommit.HasSubscribers() && !c.Deletable && c.Badge == "" && c.Stereotype == "" {
		lbl := inputs.NewLabel("uml_card_"+c.NodeID+"_hdr", c.Header)
		lbl.SetStyle(&render.Style{
			BackgroundColor: &bg,
			TextColor:       &fg,
			Padding:         pad,
		})
		if c.Tooltip != "" {
			attachCardTooltip(lbl, c.Tooltip)
		}
		return lbl
	}

	// Build the text element: editable label when a header-commit subscriber exists,
	// plain Label otherwise.
	textID := "uml_card_" + c.NodeID + "_hdr_text"
	var textWidget core.Widget
	if c.headerCommit.HasSubscribers() {
		ed := NewEditableLabel(textID, c.Header)
		ed.SetStyle(&render.Style{TextColor: &fg})
		commit := c.headerCommit
		ed.SubscribeCommitted(commit.Publish)
		textWidget = ed
	} else {
		lbl := inputs.NewLabel(textID, c.Header)
		lbl.SetStyle(&render.Style{TextColor: &fg})
		textWidget = lbl
	}
	if c.Stereotype != "" {
		textWidget = c.stack(textID, textWidget, fg)
	}
	// Stretch the text element so the trailing delete button (when present)
	// is pushed to the right edge of the header band.
	textWidget.Base().Hints.StretchH = 1

	row := inputs.NewContainer("uml_card_" + c.NodeID + "_hdr")
	row.SetLayout(layout.NewHorizontalLayout(tok.Space(2)))
	row.SetStyle(&render.Style{
		BackgroundColor: &bg,
		Padding:         pad,
	})

	if iconImg != nil {
		icon := inputs.NewImage("uml_card_"+c.NodeID+"_hdr_icon", iconImg)
		row.AddChild(icon)
		if c.Tooltip != "" {
			attachCardTooltip(icon, c.Tooltip)
		}
	} else if c.Tooltip != "" {
		attachCardTooltip(textWidget, c.Tooltip)
	}
	row.AddChild(textWidget)

	if c.Badge != "" {
		chip := inputs.NewChip("uml_card_"+c.NodeID+"_hdr_badge", c.Badge)
		chip.ChipSize = inputs.ChipSizeSmall
		row.AddChild(chip)
	}

	if c.Deletable {
		btn := inputs.NewButton("uml_card_"+c.NodeID+"_hdr_del", "")
		btn.SetVariant(theme.ButtonIcon)
		btn.SetStartIcon(theme.IconClose)
		btn.SetIconSize(uiPx(16))
		deleted := c.deleted
		btn.SubscribeClicked(func() { deleted.Publish(struct{}{}) })
		btn.SetTooltip("Delete")
		row.AddChild(btn)
	}

	return row
}

// stack puts the stereotype line above the header text, as one element of the
// header row.
func (c Card) stack(textID string, text core.Widget, fg color.RGBA) core.Widget {
	st := inputs.NewLabel(textID+"_stereotype", c.Stereotype)
	st.SetStyle(&render.Style{TextColor: &fg})
	col := core.NewBaseWidget(textID + "_stack")
	col.SetLayout(layout.NewVerticalLayout(0))
	col.AddChild(st)
	col.AddChild(text)
	return col
}

// attachCardTooltip wires a tooltip on anchor and adds the tooltip widget
// to anchor's parent so it's part of the tree (Update/Draw run normally,
// the tooltip itself paints on the overlay layer when visible).
func attachCardTooltip(anchor core.Widget, text string) {
	tt := inputs.AttachToolTip(anchor, text)
	if base, ok := anchor.(interface{ AddChild(core.Widget) }); ok {
		base.AddChild(tt)
		return
	}
	// Fallback: parent it via SetParent + the parent's AddChild.
	anchor.Base().AddChild(tt)
}

func (c Card) buildSectionBody(index int, sec Section) core.Widget {
	// Layout-only wrapper: a Container would paint its own tonal +
	// outlined surface around every section, doubling the card chrome
	// already supplied by the outer card box. MUI's Card pattern keeps
	// the surface at the card level and lays sections out flat inside.
	body := core.NewBaseWidget(fmt.Sprintf("uml_card_%s_body%d", c.NodeID, index))
	body.SetLayout(layout.NewVerticalLayout(0))
	for _, row := range sec.Rows {
		body.AddChild(row)
	}
	return body
}

func (c Card) titleStyle() *render.Style {
	tok := theme.Active().Tokens
	return &render.Style{
		TextColor: &tok.OnSurfaceVariant,
		Padding: render.Box{
			Left:   tok.Space(2),
			Top:    tok.Space(1),
			Right:  tok.Space(2),
			Bottom: 0,
		},
	}
}
