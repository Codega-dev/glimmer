// Copyright 2017 The oksvg Authors. All rights reserved.

package oksvg

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"golang.org/x/image/math/fixed"
)

// compilePath compiles an SVG path string and returns the resulting
// rasterx.Path, as the fixed.Int26_6 slice it is.
func compilePath(t *testing.T, svgPath string) []fixed.Int26_6 {
	t.Helper()
	var c PathCursor
	if err := c.CompilePath(svgPath); err != nil {
		t.Fatalf("CompilePath(%q): %v", svgPath, err)
	}
	return []fixed.Int26_6(c.Path)
}

// assertSamePath fails unless a and b hold the identical command sequence.
func assertSamePath(t *testing.T, what string, a, b []fixed.Int26_6) {
	t.Helper()
	if !slices.Equal(a, b) {
		t.Errorf("%s:\n got  %v (%s)\nwant %v (%s)", what, a, pathToString(a), b, pathToString(b))
	}
}

// pathToString renders a compiled path for test failure messages. The
// command codes below are rasterx's PathMoveTo, PathLineTo, PathQuadTo,
// PathCubicTo and PathClose.
func pathToString(p []fixed.Int26_6) string {
	const k = 1 << 16 // 1.0 in 26.6 fixed point
	f := func(v fixed.Int26_6) string { return fmt.Sprintf("%.3f", math.Round(float64(v)/k*1000)/1000) }
	out := ""
	for i := 0; i < len(p); {
		if len(out) > 0 {
			out += " "
		}
		switch cmd := p[i]; cmd {
		case 0:
			out += "M" + f(p[i+1]) + "," + f(p[i+2])
			i += 3
		case 1:
			out += "L" + f(p[i+1]) + "," + f(p[i+2])
			i += 3
		case 2:
			out += "Q" + f(p[i+1]) + "," + f(p[i+2]) + "," + f(p[i+3]) + "," + f(p[i+4])
			i += 5
		case 3:
			out += "C" + f(p[i+1]) + "," + f(p[i+2]) + "," + f(p[i+3]) + "," + f(p[i+4]) +
				"," + f(p[i+5]) + "," + f(p[i+6])
			i += 7
		case 4:
			out += "Z"
			i++
		default:
			out += "?"
			i++
		}
	}
	return out
}

// TestPathMultiArcUsesEachArcsParameters checks that one arc command holding
// several arcs draws each arc with its own parameters. The SVG grammar lets
// `A rx ry x-axis-rotation large-arc-flag sweep-flag x y` repeat within a
// single command, and icon sets exported from design tools use the compact
// form. Each case compiles the same geometry twice — once as separate A
// commands, once as one A command with all its values — and requires
// identical paths.
func TestPathMultiArcUsesEachArcsParameters(t *testing.T) {
	for _, tc := range []struct {
		name              string
		separate, compact string
	}{
		{
			name:     "absolute two arcs",
			separate: `M10 80 A 45 45 0 0 0 125 125 A 20 60 30 1 1 200 80`,
			compact:  `M10 80 A 45 45 0 0 0 125 125 20 60 30 1 1 200 80`,
		},
		{
			// Relative arcs: offsets from (10, 80) to (115, 125), then by
			// (85, -45) to (200, 80).
			name:     "relative two arcs",
			separate: `m10 80 a 45 45 0 0 0 115 45 a 20 60 30 1 1 85 -45`,
			compact:  `m10 80 a 45 45 0 0 0 115 45 20 60 30 1 1 85 -45`,
		},
		{
			name:     "absolute three arcs",
			separate: `M10 80 A 45 45 0 0 0 125 125 A 20 60 30 1 1 200 80 A 30 30 0 1 0 10 80 Z`,
			compact:  `M10 80 A 45 45 0 0 0 125 125 20 60 30 1 1 200 80 30 30 0 1 0 10 80 Z`,
		},
		{
			name:     "relative three arcs",
			separate: `m10 80 a 45 45 0 0 0 115 45 a 20 60 30 1 1 85 -45 a 30 30 0 1 0 -115 -45`,
			compact:  `m10 80 a 45 45 0 0 0 115 45 20 60 30 1 1 85 -45 30 30 0 1 0 -115 -45`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := compilePath(t, tc.separate)
			got := compilePath(t, tc.compact)
			assertSamePath(t, "one compact arc command vs separate A commands", got, want)
		})
	}
}
