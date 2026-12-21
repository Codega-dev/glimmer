package diagram

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/theme"
)

// ParseColor reads a CSS colour: a name, #rgb, #rgba, #rrggbb, #rrggbbaa,
// rgb()/rgba() and hsl()/hsla() in comma or space syntax (percentages
// allowed), or "transparent". The result is a literal [theme.ColorValue]: a
// diagram's own colour is content, not a theme token. ok is false for anything
// else, so the caller keeps its field unset.
func ParseColor(s string) (theme.ColorValue, bool) {
	c, ok := parseCSSColor(s)
	if !ok {
		return theme.ColorValue{}, false
	}
	return theme.ColorValue{Literal: c}, true
}

// noColor is the zero colour, the "no fill" sentinel; a variable keeps this
// package free of colour composite literals.
var noColor color.RGBA

func rgba(r, g, b, a uint8) color.RGBA {
	var c color.RGBA
	c.R, c.G, c.B, c.A = r, g, b, a
	return c
}

func parseCSSColor(s string) (color.RGBA, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case s == "":
		return noColor, false
	case s == "transparent":
		return noColor, true // the zero value is the "no fill" sentinel
	case s[0] == '#':
		return parseHex(s[1:])
	}
	if i := strings.IndexByte(s, '('); i > 0 && strings.HasSuffix(s, ")") {
		args := splitFuncArgs(s[i+1 : len(s)-1])
		switch s[:i] {
		case "rgb", "rgba":
			return parseRGBFunc(args)
		case "hsl", "hsla":
			return parseHSLFunc(args)
		}
		return noColor, false
	}
	if h, ok := cssNames[s]; ok {
		return theme.ParseHexColor(h)
	}
	return noColor, false
}

func parseHex(h string) (color.RGBA, bool) {
	switch len(h) {
	case 3, 4:
		// Short form: each digit doubles.
		var b strings.Builder
		for _, r := range h {
			b.WriteRune(r)
			b.WriteRune(r)
		}
		h = b.String()
	case 6, 8:
	default:
		return noColor, false
	}
	for _, r := range h {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return noColor, false
		}
	}
	return theme.ParseHexColor("#" + h)
}

// splitFuncArgs splits on commas, whitespace and a "/" alpha separator, which
// covers both the legacy and the space syntax.
func splitFuncArgs(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == '/' || r == ' ' || r == '\t' || r == '\n'
	})
}

// number parses a plain or percentage number; pct reports a trailing %.
func number(s string) (v float64, pct, ok bool) {
	if strings.HasSuffix(s, "%") {
		pct = true
		s = s[:len(s)-1]
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false, false
	}
	return v, pct, true
}

func clamp01(v float64) float64 { return math.Min(1, math.Max(0, v)) }

func channel(v float64) uint8 { return uint8(math.Round(clamp01(v) * 255)) }

func alphaArg(args []string) (float64, bool) {
	if len(args) == 3 {
		return 1, true
	}
	if len(args) != 4 {
		return 0, false
	}
	v, pct, ok := number(args[3])
	if !ok {
		return 0, false
	}
	if pct {
		v /= 100
	}
	return clamp01(v), true
}

func parseRGBFunc(args []string) (color.RGBA, bool) {
	a, ok := alphaArg(args)
	if !ok {
		return noColor, false
	}
	var ch [3]float64
	for i := 0; i < 3; i++ {
		v, pct, ok := number(args[i])
		if !ok {
			return noColor, false
		}
		if pct {
			v = v / 100
		} else {
			v = v / 255
		}
		ch[i] = v
	}
	return rgba(channel(ch[0]), channel(ch[1]), channel(ch[2]), channel(a)), true
}

func parseHSLFunc(args []string) (color.RGBA, bool) {
	a, ok := alphaArg(args)
	if !ok {
		return noColor, false
	}
	hs := strings.TrimSuffix(strings.TrimSuffix(args[0], "deg"), "°")
	h, _, ok := number(hs)
	if !ok {
		return noColor, false
	}
	s, _, ok1 := number(args[1])
	l, _, ok2 := number(args[2])
	if !ok1 || !ok2 {
		return noColor, false
	}
	h = math.Mod(math.Mod(h, 360)+360, 360) / 360
	s, l = clamp01(s/100), clamp01(l/100)
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	return rgba(
		channel(hueToChannel(p, q, h+1.0/3)),
		channel(hueToChannel(p, q, h)),
		channel(hueToChannel(p, q, h-1.0/3)),
		channel(a),
	), true
}

func hueToChannel(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6:
		return p + (q-p)*6*t
	case t < 0.5:
		return q
	case t < 2.0/3:
		return p + (q-p)*(2.0/3-t)*6
	}
	return p
}
