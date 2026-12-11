package charts

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// chartPalette is the chrome a plot paints around and behind its data, derived
// from live tokens. Series colours are deliberately absent — those come from
// the categorical ramp (SeriesColor), because a series colour is an encoding
// that must stay distinguishable, not a themed surface role.
//
// The panel the plot sits on is the widget's own surface and is a style FIELD
// on Chart. Everything here is plot ENCODING: a grid, an axis rule, a
// confidence band's alpha. It stays a derivation rather than becoming a dozen
// per-instance fields, because the granularity that makes sense for a chart's
// vocabulary is the theme's — editing the tokens moves every plot at once.
type chartPalette struct {
	// GridLine is the in-plot reference grid. It sits behind the data and
	// must lose to it: a grid the eye stops on is too strong.
	GridLine color.RGBA
	// AxisLine and TickLabel are the axis rule and its value labels.
	AxisLine  color.RGBA
	TickLabel color.RGBA
	// AxisTitle labels an axis as a whole ("Latency (ms)").
	AxisTitle color.RGBA
	// Crosshair is the cursor-tracking rule on a time chart.
	Crosshair color.RGBA
	// TooltipCard / TooltipText style the floating hover card.
	TooltipCard *render.Style
	TooltipText color.RGBA
	// BandAlpha scales a series colour into its uncertainty band fill, so a
	// confidence ribbon reads as "the same series, less certain".
	BandAlpha uint8
	// AreaAlpha does the same for a filled area mark.
	AreaAlpha uint8
	// ThresholdLine and AnnotationLine mark configured limits and events.
	ThresholdLine  color.RGBA
	AnnotationLine color.RGBA
	// SelectionFill / SelectionBorder paint the drag-to-zoom and brush
	// rectangles.
	SelectionFill   color.RGBA
	SelectionBorder color.RGBA
	// LegendText labels a series in the legend.
	LegendText color.RGBA
}

// atOpacity returns c with its alpha REPLACED, which is what the theme builder
// did. The package's own withAlpha scales the existing alpha instead, treating
// it as a ceiling; for an opaque token the two agree, but the derivation has to
// reproduce the builder rather than nearly reproduce it.
func atOpacity(c color.RGBA, a uint8) color.RGBA {
	c.A = a
	return c
}

// chartPaletteFor reproduces what the ChartStyles table carried.
func chartPaletteFor(t theme.Tokens) chartPalette {
	card := t.InverseSurface
	return chartPalette{
		// The grid is a reading aid, not a feature: at 0x30 it guides the
		// eye across the plot without competing with a 2px series line.
		GridLine:  atOpacity(t.OutlineVariant, 0x30),
		AxisLine:  t.Outline,
		TickLabel: t.OnSurfaceVariant,
		AxisTitle: t.OnSurfaceVariant,
		// The crosshair must be findable the instant the cursor moves, so
		// unlike the grid it reads at full outline strength.
		Crosshair:   atOpacity(t.OnSurfaceVariant, 0xB0),
		TooltipCard: &render.Style{BackgroundColor: &card},
		TooltipText: t.InverseOnSurface,
		// A confidence band is the same series with less certainty, so it
		// is the series colour at low alpha rather than a separate hue.
		// An area fill sits a little stronger — it is the primary mark.
		BandAlpha:       0x38,
		AreaAlpha:       0x50,
		ThresholdLine:   t.Error,
		AnnotationLine:  atOpacity(t.Primary, 0xC0),
		SelectionFill:   atOpacity(t.Primary, 0x28),
		SelectionBorder: t.Primary,
		LegendText:      t.OnSurface,
	}
}

// chartSurfaceFill is the panel the plot sits on.
func chartSurfaceFill(t theme.Tokens) color.RGBA { return t.SurfaceDim }

// effFill reports the panel colour the property panel should show: the override when
// set, else the derived default recovered to its theme token.
func (c *Chart) effFill() theme.ColorValue {
	if !c.Fill.IsZero() {
		return c.Fill
	}
	return theme.ColorValueForColor(chartSurfaceFill(theme.Active().Tokens))
}
