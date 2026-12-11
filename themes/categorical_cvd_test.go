package themes_test

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// The colour-vision simulation below exists for this test only: glimmer has
// no runtime colour-vision code. It checks that the categorical palette's
// order keeps neighbouring slots apart for the readers most likely to
// confuse them.

// cvdNeighbourMin is the smallest OKLab distance two consecutive palette
// slots may sit apart under any simulated condition. The shipped order's
// worst neighbour measures 0.046 (lime → red, light, deuteranopia).
const cvdNeighbourMin = 0.045

// cvdCondition is one simulated colour vision: a 3x3 matrix applied to
// linear-light sRGB (nil is normal vision).
type cvdCondition struct {
	name string
	m    *[3][3]float64
}

// The Machado, Oliveira and Fernandes (2009) simulation matrices at
// severity 1.0, applied to linear-light sRGB.
var (
	machadoProtan = [3][3]float64{
		{0.152286, 1.052583, -0.204868},
		{0.114503, 0.786281, 0.099216},
		{-0.003882, -0.048116, 1.051998},
	}
	machadoDeutan = [3][3]float64{
		{0.367322, 0.860646, -0.227968},
		{0.280085, 0.672501, 0.047413},
		{-0.011820, 0.042940, 0.968881},
	}
)

var cvdConditions = []cvdCondition{
	{"normal", nil},
	{"protanopia", &machadoProtan},
	{"deuteranopia", &machadoDeutan},
}

// srgbToLinear decodes one 8-bit sRGB channel to linear light.
func srgbToLinear(v uint8) float64 {
	c := float64(v) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// simulatedOKLab returns c's OKLab coordinates as seen under the condition:
// decode to linear light, apply the simulation matrix (clamped to the
// displayable range), then convert linear sRGB to OKLab (Ottosson 2020).
func simulatedOKLab(c color.RGBA, m *[3][3]float64) [3]float64 {
	lin := [3]float64{srgbToLinear(c.R), srgbToLinear(c.G), srgbToLinear(c.B)}
	if m != nil {
		var out [3]float64
		for i := 0; i < 3; i++ {
			v := m[i][0]*lin[0] + m[i][1]*lin[1] + m[i][2]*lin[2]
			out[i] = math.Min(1, math.Max(0, v))
		}
		lin = out
	}
	r, g, b := lin[0], lin[1], lin[2]
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	mm := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return [3]float64{
		0.2104542553*l + 0.7936177850*mm - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*mm + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*mm - 0.8086757660*s,
	}
}

// okLabDistance is the Euclidean distance of two colours in OKLab under the
// condition.
func okLabDistance(a, b color.RGBA, m *[3][3]float64) float64 {
	pa, pb := simulatedOKLab(a, m), simulatedOKLab(b, m)
	dl, da, db := pa[0]-pb[0], pa[1]-pb[1], pa[2]-pb[2]
	return math.Sqrt(dl*dl + da*da + db*db)
}

// TestCategoricalNeighboursSeparateUnderCVD requires consecutive palette
// slots (1→2 … 9→10) of the Strong tones to sit at least cvdNeighbourMin
// apart in OKLab under normal vision, simulated protanopia and simulated
// deuteranopia, in both built themes. It logs the full neighbour table and
// the worst neighbour per condition and theme (go test -v -run
// TestCategoricalNeighboursSeparateUnderCVD ./themes/), which the
// categorical-palette kb page quotes.
func TestCategoricalNeighboursSeparateUnderCVD(t *testing.T) {
	var table strings.Builder
	var worst strings.Builder
	table.WriteString("\n| Neighbours | Light normal | Light protan | Light deutan | Dark normal | Dark protan | Dark deutan |\n")
	table.WriteString("|---|---|---|---|---|---|---|\n")
	worst.WriteString("\n| Theme | Condition | Worst neighbour | OKLab distance |\n|---|---|---|---|\n")
	var dist [2][3][theme.CategoricalCount - 1]float64
	for ti, tc := range builtCategoricalThemes() {
		strong := theme.SeriesRampFor(tc.th.Tokens)
		for ci, cond := range cvdConditions {
			worstAt, worstD := 0, math.Inf(1)
			for i := 0; i+1 < len(strong); i++ {
				d := okLabDistance(strong[i], strong[i+1], cond.m)
				dist[ti][ci][i] = d
				if d < worstD {
					worstAt, worstD = i, d
				}
				if d < cvdNeighbourMin {
					t.Errorf("%s %s: %s → %s are %.3f apart in OKLab, want >= %.3f",
						tc.name, cond.name, theme.CategoricalNames[i], theme.CategoricalNames[i+1], d, cvdNeighbourMin)
				}
			}
			fmt.Fprintf(&worst, "| %s | %s | %s → %s | %.3f |\n", tc.name, cond.name,
				theme.CategoricalNames[worstAt], theme.CategoricalNames[worstAt+1], worstD)
		}
	}
	for i := 0; i+1 < theme.CategoricalCount; i++ {
		fmt.Fprintf(&table, "| %s → %s |", theme.CategoricalNames[i], theme.CategoricalNames[i+1])
		for ti := range dist {
			for ci := range cvdConditions {
				fmt.Fprintf(&table, " %.3f |", dist[ti][ci][i])
			}
		}
		table.WriteString("\n")
	}
	t.Log(table.String())
	t.Log(worst.String())
}
