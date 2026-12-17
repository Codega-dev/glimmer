package diagram

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/theme"
)

// Decl is one `prop:value` declaration exactly as written (trimmed), kept
// whether or not the view draws it.
type Decl struct{ Prop, Value string }

// Style is a parsed style list. Decls is the lossless record; the other
// fields are the drawn properties parsed out of it, nil or empty when unset.
// Properties not drawn (font-size, font-family, rx, opacity, ...) stay only
// in Decls: glimmer text reads a role, never a size.
type Style struct {
	Decls                 []Decl
	Fill, Stroke, Color   *theme.ColorValue
	StrokeWidth           *float64
	Dash                  []float64 // from stroke-dasharray; nil = solid
	FontWeight, FontStyle string    // "" = not set
}

// IsZero reports whether nothing at all is set.
func (s Style) IsZero() bool {
	return len(s.Decls) == 0 && s.Fill == nil && s.Stroke == nil && s.Color == nil &&
		s.StrokeWidth == nil && s.Dash == nil && s.FontWeight == "" && s.FontStyle == ""
}

// ParseStyle reads a style list as the formats write it: declarations
// separated by commas (Mermaid's style/classDef) or semicolons (CSS), the
// separator ignored inside parentheses so `rgb(1,2,3)` stays whole. A later
// declaration of a property wins, as in CSS; a `!important` suffix is dropped
// from the parsed field and kept in Decls. A value that does not parse leaves
// its field unset.
func ParseStyle(raw string) Style {
	var s Style
	for _, part := range splitDecls(raw) {
		i := strings.IndexByte(part, ':')
		if i < 0 {
			continue
		}
		d := Decl{Prop: strings.TrimSpace(part[:i]), Value: strings.TrimSpace(part[i+1:])}
		if d.Prop == "" {
			continue
		}
		s.Decls = append(s.Decls, d)
		s.apply(d)
	}
	return s
}

func splitDecls(raw string) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',', ';':
			if depth == 0 {
				out = append(out, raw[start:i])
				start = i + 1
			}
		}
	}
	return append(out, raw[start:])
}

func (s *Style) apply(d Decl) {
	v := strings.TrimSpace(strings.TrimSuffix(strings.ToLower(d.Value), "!important"))
	switch strings.ToLower(d.Prop) {
	case "fill":
		s.Fill = colorField(v)
	case "stroke":
		s.Stroke = colorField(v)
	case "color":
		s.Color = colorField(v)
	case "stroke-width":
		if w, ok := px(v); ok {
			s.StrokeWidth = &w
		} else {
			s.StrokeWidth = nil
		}
	case "stroke-dasharray":
		s.Dash = dashes(v)
	case "font-weight":
		s.FontWeight = v
	case "font-style":
		s.FontStyle = v
	}
}

// colorField turns "none" into transparent: `fill:none` is the usual way to
// ask for no fill, and leaving it unset would draw the theme fill instead.
func colorField(v string) *theme.ColorValue {
	if v == "none" {
		v = "transparent"
	}
	c, ok := ParseColor(v)
	if !ok {
		return nil
	}
	return &c
}

// px reads a number with an optional px suffix; other units are not drawable.
func px(v string) (float64, bool) {
	f, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64)
	if err != nil || f < 0 {
		return 0, false
	}
	return f, true
}

func dashes(v string) []float64 {
	if v == "" || v == "none" {
		return nil
	}
	var out []float64
	for _, f := range strings.Fields(strings.ReplaceAll(v, ",", " ")) {
		n, ok := px(f)
		if !ok {
			return nil
		}
		out = append(out, n)
	}
	return out
}

// Over layers s on top of base: every field s sets wins, everything else
// shows through. Decls concatenate, base first, so the lossless record of the
// layering stays in cascade order. Neither argument is modified.
func (s Style) Over(base Style) Style {
	out := base.clone()
	out.Decls = append(out.Decls, s.Decls...)
	if s.Fill != nil {
		v := *s.Fill
		out.Fill = &v
	}
	if s.Stroke != nil {
		v := *s.Stroke
		out.Stroke = &v
	}
	if s.Color != nil {
		v := *s.Color
		out.Color = &v
	}
	if s.StrokeWidth != nil {
		v := *s.StrokeWidth
		out.StrokeWidth = &v
	}
	if s.Dash != nil {
		out.Dash = append([]float64{}, s.Dash...)
	}
	if s.FontWeight != "" {
		out.FontWeight = s.FontWeight
	}
	if s.FontStyle != "" {
		out.FontStyle = s.FontStyle
	}
	return out
}

func (s Style) clone() Style {
	c := s
	if s.Decls != nil {
		c.Decls = append([]Decl{}, s.Decls...)
	}
	if s.Fill != nil {
		v := *s.Fill
		c.Fill = &v
	}
	if s.Stroke != nil {
		v := *s.Stroke
		c.Stroke = &v
	}
	if s.Color != nil {
		v := *s.Color
		c.Color = &v
	}
	if s.StrokeWidth != nil {
		v := *s.StrokeWidth
		c.StrokeWidth = &v
	}
	if s.Dash != nil {
		c.Dash = append([]float64{}, s.Dash...)
	}
	return c
}
