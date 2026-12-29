package slidescript

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// MaxCropInset is the largest inset accepted on one side; a larger one is
// clamped to it.
const MaxCropInset = 0.9

// The sides a crop can name, in the order they are written.
var cropSides = [...]string{"top", "right", "bottom", "left"}

// Crop is the fraction of a background image trimmed off each edge; what is left
// is zoomed to fill the slide. The image file is never changed.
//
// It is written as "crop: top=9% bottom=4%". The deck's crop is the default and
// a slide's overrides it side by side; "crop: none" drops it. Opposite insets
// of a resolved crop sum to less than 1. A nil Crop is uncropped, and every
// method accepts it.
//
// Two coordinate spaces meet here: image space (fractions of the background as
// displayed, which regions and spotlights are written in) and slide space
// (fractions of the slide, where they are drawn).
type Crop struct {
	Top, Right, Bottom, Left float64
}

// Rect is a box in fractions of the slide or image.
type Rect struct {
	X, Y, W, H float64
}

// ParseCropSpec reads "top=9% bottom=4%" into the sides it names; the "%" is
// optional. clear is true for "none". Unknown, negative and unreadable
// attributes are ignored.
func ParseCropSpec(spec string) (sides map[string]float64, clear bool) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, false
	}
	if strings.EqualFold(spec, "none") {
		return nil, true
	}
	sides = map[string]float64{}
	attrs := parseAttrs(spec)
	for _, side := range cropSides {
		raw, ok := attrs[side]
		if !ok {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSuffix(raw, "%"), 64)
		if err != nil || v < 0 {
			continue
		}
		sides[side] = math.Min(v/100, MaxCropInset)
	}
	if len(sides) == 0 {
		return nil, false
	}
	return sides, false
}

// ResolveCrop merges a slide's crop over the deck's. It returns nil when the
// slide says "none", when nothing is trimmed, or when nothing would be left.
func ResolveCrop(deck, slide string) *Crop {
	base, _ := ParseCropSpec(deck)
	over, clear := ParseCropSpec(slide)
	if clear {
		return nil
	}
	if base == nil {
		base = map[string]float64{}
	}
	for k, v := range over {
		base[k] = v
	}
	c := Crop{Top: base["top"], Right: base["right"], Bottom: base["bottom"], Left: base["left"]}
	if c == (Crop{}) || c.Top+c.Bottom >= 1 || c.Left+c.Right >= 1 {
		return nil
	}
	return &c
}

func (c *Crop) sides() [4]float64 {
	if c == nil {
		return [4]float64{}
	}
	return [4]float64{c.Top, c.Right, c.Bottom, c.Left}
}

// percent is an inset as a percentage with one decimal.
func percent(v float64) float64 { return math.Round(v*1000) / 10 }

func formatSide(i int, v float64) string {
	return cropSides[i] + "=" + strconv.FormatFloat(percent(v), 'f', -1, 64) + "%"
}

// FormatCrop writes a crop as a spec naming the sides that trim something, ""
// when none does.
func FormatCrop(c *Crop) string {
	var parts []string
	for i, v := range c.sides() {
		if v > 0 {
			parts = append(parts, formatSide(i, v))
		}
	}
	return strings.Join(parts, " ")
}

// FormatCropOverride writes a slide's crop as an override of the deck's: only
// the sides that differ, with an explicit zero where the slide does not trim a
// side the deck does. It is "" when they match and "none" when crop is nil but
// the deck crops.
func FormatCropOverride(crop, deck *Crop) string {
	if crop == nil {
		if deck != nil {
			return "none"
		}
		return ""
	}
	base := deck.sides()
	var parts []string
	for i, v := range crop.sides() {
		if percent(v) != percent(base[i]) {
			parts = append(parts, formatSide(i, v))
		}
	}
	return strings.Join(parts, " ")
}

// With returns the crop with one side ("top", "right", "bottom" or "left") set
// to inset, clamped to [0, MaxCropInset]; nil when no side is left trimming.
// The receiver is not changed.
func (c *Crop) With(side string, inset float64) *Crop {
	v := c.sides()
	for i, name := range cropSides {
		if name == side {
			v[i] = math.Max(0, math.Min(inset, MaxCropInset))
		}
	}
	if v == ([4]float64{}) {
		return nil
	}
	return &Crop{Top: v[0], Right: v[1], Bottom: v[2], Left: v[3]}
}

// Rect is what the crop leaves, in image space.
func (c *Crop) Rect() Rect {
	if c == nil {
		return Rect{W: 1, H: 1}
	}
	return Rect{X: c.Left, Y: c.Top, W: 1 - c.Left - c.Right, H: 1 - c.Top - c.Bottom}
}

// Scale is the uniform zoom that makes what is left cover the slide.
func (c *Crop) Scale() float64 {
	r := c.Rect()
	return math.Max(1/r.W, 1/r.H)
}

// Transform maps image space to slide space: slide = image*scale + (dx, dy).
// The axis that overflows is centred.
func (c *Crop) Transform() (scale, dx, dy float64) {
	r := c.Rect()
	scale = c.Scale()
	return scale, (1-r.W*scale)/2 - r.X*scale, (1-r.H*scale)/2 - r.Y*scale
}

// Map takes a box from image space to slide space. The result can lie outside
// the slide.
func (c *Crop) Map(r Rect) Rect {
	if c == nil {
		return r
	}
	s, dx, dy := c.Transform()
	return Rect{X: r.X*s + dx, Y: r.Y*s + dy, W: r.W * s, H: r.H * s}
}

// Unmap is the inverse of Map.
func (c *Crop) Unmap(r Rect) Rect {
	if c == nil {
		return r
	}
	s, dx, dy := c.Transform()
	return Rect{X: (r.X - dx) / s, Y: (r.Y - dy) / s, W: r.W / s, H: r.H / s}
}

var leadingNumber = regexp.MustCompile(`^\s*[-+]?(\d+(\.\d*)?|\.\d+)([eE][-+]?\d+)?`)

// PercentFraction reads "62%" (or "62") as 0.62, from the number the value
// starts with; 0 when it starts with none.
func PercentFraction(v string) float64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(leadingNumber.FindString(v)), 64)
	if err != nil {
		return 0
	}
	return n / 100
}
