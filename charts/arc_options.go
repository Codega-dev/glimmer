package charts

// ArcOptions are how a MarkArc layer reads and draws its sectors beyond the
// plain pie and donut. Every field's zero value is that plain chart, so a
// layer that sets none draws what it always did.
type ArcOptions struct {
	// SectorLabels writes each sector's share, as a rounded percent, on the
	// sector. A label that would sit on a neighbour's is left out, the
	// smaller sector's first.
	SectorLabels bool
	// LabelAt is how far out the labels sit, as a fraction of the outer
	// radius; 0 is the default, 0.75.
	LabelAt float64
	// MinShare leaves out any sector whose share of the total is below it
	// (0.01 is one percent); 0 draws every sector. The sectors left share the
	// turn between them, while the shown percents are shares of the whole.
	MinShare float64
	// RoundEach rounds each percent on its own, as a spreadsheet does, instead
	// of by largest remainder so the shown percents sum to 100.
	RoundEach bool
	// Legend picks the columns of the legend.
	Legend ArcLegend
	// Side is where the legend sits against the ring.
	Side LegendSide
	// KeepParts lists every part in the legend, in the order it was given,
	// including one that draws no sector (a zero, or one under MinShare), and
	// colours a part by its position among all the parts, not among those
	// drawn. A chart with parts and no sector draws its outline and legend
	// rather than the empty state.
	KeepParts bool
	// Outline strokes the ring's outer edge, whether or not any sector fills
	// it.
	Outline bool
	// NameRepeats writes a sector's name before its percent on the sector when its
	// colour repeats an earlier one's (past two cycles of the palette, the second
	// cycle being deeper shades of the first), where the name fits.
	NameRepeats bool
	// HideTotal leaves the donut's hole empty, with no total or caption in it.
	HideTotal bool
	// Highlight is the label of a sector drawn pulled out, as a hovered one
	// is; "" pulls none.
	Highlight string
}

// ArcLegend is the columns of an arc chart's legend.
type ArcLegend int

const (
	// ArcLegendValuePercent shows the value and the percent: the default.
	ArcLegendValuePercent ArcLegend = iota
	// ArcLegendValue shows the value and no percent.
	ArcLegendValue
	// ArcLegendNames shows only the names.
	ArcLegendNames
)

// LegendSide is where an arc chart's legend sits against its ring.
type LegendSide int

const (
	// LegendRight puts the legend right of the ring, below it when the room is
	// too narrow for both: the default.
	LegendRight LegendSide = iota
	// LegendLeft puts it left of the ring, below it when the room is too narrow.
	LegendLeft
	// LegendTop puts it above the ring.
	LegendTop
	// LegendBottom puts it below the ring.
	LegendBottom
	// LegendCenter puts it over the middle of the ring, on a panel.
	LegendCenter
)

// ValueLabels says whether and where a layer writes its values on its marks.
type ValueLabels int

const (
	// ValuesNone writes none: the default.
	ValuesNone ValueLabels = iota
	// ValuesInside writes a bar's value inside the end of the bar (over a line
	// or dot it is the same as ValuesOutside).
	ValuesInside
	// ValuesOutside writes a bar's value just beyond the end of the bar, and a
	// point's value above it (right of it on a horizontal chart).
	ValuesOutside
)
