package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// DividerVariant mirrors MUI's `variant` prop on Divider. FullWidth runs
// edge-to-edge; Middle insets both ends by SpacingLg (the inset is part
// of the line, not part of bounds, so the parent's column alignment
// stays clean); Inset matches MUI's `inset` — leading inset only,
// commonly used to align with a leading-icon list-item rule.
type DividerVariant int

const (
	DividerFullWidth DividerVariant = iota
	DividerMiddle
	DividerInset
)

// Separator is a thin horizontal rule used to divide rows. Mirrors MUI's
// Divider: optional embedded Text with TextAlign Left / Center / Right,
// FullWidth / Middle / Inset variants, and a thickness override.
//
// Thickness defaults to 1.
//
// **invariant:** a zero Color or TextColor delegates to the active theme, so a
// separator nobody has restyled follows a theme switch automatically; a set one
// is resolved against the same tokens, so an override bound to a token follows
// it too and only a literal stays put.
type Separator struct {
	*core.BaseWidget
	Thickness int

	// Color and TextColor are the line and the label, each zero for "follow
	// the theme": the line takes OutlineVariant (falling back to Outline where
	// a theme leaves the variant unset), the label OnSurfaceVariant.
	//
	// Color replaces a *color.RGBA that meant the same by nil-ness. A pointer
	// override is invisible to a variant's FieldOverrides and carries no token
	// binding, so a colour set through it survived a theme change unchanged.
	Color     theme.ColorValue
	TextColor theme.ColorValue

	// Text, when non-empty, paints a label centred on the line. The line
	// breaks around the text label with TextAlign-controlled offset.
	Text string
	// TextAlign positions Text within the line (Left = inset 16px from
	// the leading edge; Center = centre; Right = inset from the trailing
	// edge). Has no effect when Text is empty.
	TextAlign TextAlign
	// Variant controls the line's leading / trailing inset; see
	// DividerVariant.
	Variant DividerVariant
}

// NewSeparator constructs a 1-pixel separator. Set Thickness or Color after
// construction if needed.
func NewSeparator(id string) *Separator {
	s := &Separator{
		BaseWidget: core.NewBaseWidget(id),
		Thickness:  1,
	}
	s.SetStretch(1, 0)
	return s
}

// dividerInset returns the (left, right) inset in pixels that the line
// should respect for the current Variant. Material 3 calls for SpacingLg (16dp)
// at each end of Middle and a single SpacingLg leading inset for Inset.
func (s *Separator) dividerInset() (left, right int) {
	tk := theme.Active().Tokens
	pad := tk.Space(4)
	switch s.Variant {
	case DividerMiddle:
		return pad, pad
	case DividerInset:
		return pad, 0
	default:
		return 0, 0
	}
}

func (s *Separator) Measure(c render.Constraints) render.Size {
	t := s.Thickness
	if t <= 0 {
		t = 1
	}
	if s.Text != "" {
		// Text labels expand to the UI text height + a couple of px so the
		// glyph doesn't clip; the line still runs through vertical centre.
		if h := render.UITextHeight + 4; h > t {
			t = h
		}
	}
	// Natural width is just the text label's width, or 1px for a line-only
	// separator. StretchH=1 is set in NewSeparator, so any parent layout
	// that distributes leftover space along its main axis still stretches
	// the rule edge-to-edge — without this, returning c.MaxW here was
	// poisoning shrink-to-fit measurement chains (every ancestor saw the
	// separator claiming MaxW as its natural and reported that as their
	// own). 1px (rather than 0) keeps existing "non-zero natural size"
	// smoke assertions valid.
	w := 1
	if s.Text != "" {
		w = render.MeasureUITextWidth(s.Text)
	}
	return s.ClampToHints(render.Size{W: w, H: t}, c)
}

func (s *Separator) Draw(surf canvas.Surface) {
	if s.Bounds().W <= 0 || s.Bounds().H <= 0 {
		return
	}
	tk := theme.Active().Tokens
	thickness := s.Thickness
	if thickness <= 0 {
		thickness = 1
	}
	col := s.Color.Or(separatorLine(tk))

	left, right := s.dividerInset()
	lineY := s.Bounds().Y + (s.Bounds().H-thickness)/2
	lineX := s.Bounds().X + left
	lineW := s.Bounds().W - left - right

	if s.Text == "" {
		surf.FillRect(image.Rect(lineX, lineY, lineX+lineW, lineY+thickness), col)
		return
	}

	// With a text label: paint the line in two segments around the label.
	labelPad := tk.Space(theme.GapUnitDefault) // Material 3 / MUI: 8dp gap between line and text
	textCol := s.TextColor.Or(separatorText(tk, col))
	tr := s.textRect()
	textX, textW := tr.X, tr.W
	leftSegEnd := textX - labelPad
	rightSegStart := textX + textW + labelPad
	if leftSegEnd > lineX {
		surf.FillRect(image.Rect(lineX, lineY, leftSegEnd, lineY+thickness), col)
	}
	if rightSegStart < lineX+lineW {
		surf.FillRect(image.Rect(rightSegStart, lineY, lineX+lineW, lineY+thickness), col)
	}
	textY := tr.Y + (tr.H-render.UITextHeight)/2 + render.UITextBaseline
	render.DrawUIText(surf, s.Text, textX, textY, textCol)
}

// textRect is the rect the label paints in: its measured width, placed on the
// line by TextAlign (Left / Right inset 16px from the line's ends, Center
// centred) and kept within the line's span, over the full height. Shared by
// Draw and PaintedText.
func (s *Separator) textRect() render.Rect {
	left, right := s.dividerInset()
	lineX := s.Bounds().X + left
	lineW := s.Bounds().W - left - right
	textW := render.MeasureUITextWidth(s.Text)
	var textX int
	switch s.TextAlign {
	case TextAlignLeft:
		textX = lineX + 16
	case TextAlignRight:
		textX = lineX + lineW - 16 - textW
	default: // TextAlignCenter
		textX = lineX + (lineW-textW)/2
	}
	if textX < lineX {
		textX = lineX
	}
	if textX+textW > lineX+lineW {
		textX = lineX + lineW - textW
	}
	return render.Rect{X: textX, Y: s.Bounds().Y, W: textW, H: s.Bounds().H}
}

// separatorLine is the resting line colour: OutlineVariant, falling back to
// Outline where a theme leaves the variant unset rather than painting nothing.
func separatorLine(t theme.Tokens) color.RGBA {
	col := t.OutlineVariant
	if col.A == 0 {
		col = t.Outline
	}
	return col
}

// separatorText is the resting label colour. It takes the resolved line colour
// as its fallback so a divider whose line was overridden keeps a label that
// still reads against it.
func separatorText(t theme.Tokens, line color.RGBA) color.RGBA {
	if t.OnSurfaceVariant.A == 0 {
		return line
	}
	return t.OnSurfaceVariant
}

// effColor and effTextColor report the override when set and otherwise recover
// the derived colour as a token, so the property panel shows a concrete slot before
// anything is overridden.
func (s *Separator) effColor() theme.ColorValue {
	if !s.Color.IsZero() {
		return s.Color
	}
	return theme.ColorValueForColor(separatorLine(theme.Active().Tokens))
}

func (s *Separator) effTextColor() theme.ColorValue {
	if !s.TextColor.IsZero() {
		return s.TextColor
	}
	tk := theme.Active().Tokens
	return theme.ColorValueForColor(separatorText(tk, s.Color.Or(separatorLine(tk))))
}
