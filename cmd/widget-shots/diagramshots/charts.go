package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// chartShot is one pie or XY chart scene: a Mermaid source drawn by view.Build.
type chartShot struct {
	Name, Desc, Source string
	W, H               int
}

// The chart sources are invented. Between them they cover each element the pie
// and XY views draw and the edge cases a chart has.
const (
	// srcPieBasic: a title and four slices, the legend at the right.
	srcPieBasic = `pie title Pets adopted by volunteers
    "Dogs" : 386
    "Cats" : 85
    "Rats" : 15
    "Rabbits" : 40
`
	// srcPieData: showData puts each value beside its legend name.
	srcPieData = `pie showData title Key elements in Product X
    "Calcium" : 42.96
    "Potassium" : 50.05
    "Magnesium" : 10.01
    "Iron" : 5
`
	// srcPieDonut: a hole, labels nearer the rim, the legend below, one slice
	// pulled out.
	srcPieDonut = `---
config:
  pie:
    donutHole: 0.5
    textPosition: 0.8
    legendPosition: bottom
    highlightSlice: Search
---
pie title Visits by channel
    "Direct" : 420
    "Search" : 315
    "Social" : 268
    "Email" : 190
    "Other" : 96
`
	// srcPieMany: twelve slices, more than the palette has colours for, in
	// the order of the text, from the top clockwise.
	srcPieMany = `pie title Twelve months
    "Jan" : 31
    "Feb" : 28
    "Mar" : 31
    "Apr" : 30
    "May" : 31
    "Jun" : 30
    "Jul" : 31
    "Aug" : 31
    "Sep" : 30
    "Oct" : 31
    "Nov" : 30
    "Dec" : 31
`
	// srcPieTiny: slices under one percent (no slice, the legend keeps the
	// name), a zero, and two small ones whose labels would meet.
	srcPieTiny = `pie showData title Small slices
    "Large" : 900
    "Medium" : 90
    "Two percent" : 20
    "Another two" : 22
    "Under one" : 4
    "Nothing" : 0
`
	// srcPieLong: names longer than the room, and the legend on the left.
	srcPieLong = `---
config:
  pie:
    legendPosition: left
---
pie title Long names
    "A name that goes on and on and on, well past the width the legend has" : 40
    "Another long name that has to be cut to fit the room it is given" : 35
    "Short" : 25
`
	// srcPieNarrow: the first chart in a room too narrow for the legend beside it.
	srcPieNarrow = srcPieBasic

	// srcXYVertical: a title, categories, an axis range and a title on each
	// axis, one bar series and one line series.
	srcXYVertical = `xychart
    title "Sales revenue"
    x-axis "Month" [jan, feb, mar, apr, may, jun, jul, aug, sep, oct, nov, dec]
    y-axis "Revenue (in $)" 4000 --> 11000
    bar "Revenue" [5000, 6000, 7500, 8200, 9500, 10500, 11000, 10200, 9200, 8500, 7000, 6000]
    line "Trend" [5000, 6000, 7500, 8200, 9500, 10500, 11000, 10200, 9200, 8500, 7000, 6000]
`
	// srcXYHorizontal: the same chart turned, categories down the left.
	srcXYHorizontal = `xychart horizontal
    title "Sales revenue"
    x-axis "Quarter" [q1, q2, q3, q4]
    y-axis "Revenue (in $)" 0 --> 12000
    bar "2025" [5000, 8200, 11000, 7000]
    bar "2026" [6500, 9000, 10500, 8000]
`
	// srcXYMixed: bars and lines interleaved; every line is over every bar.
	srcXYMixed = `xychart
    title "Bars and lines together"
    x-axis [a, b, c, d, e]
    bar "Large" [10, 20, 30, 25, 15]
    line "Rising" [5, 12, 18, 28, 33]
    bar "Small" [6, 9, 12, 9, 6]
    line "Flat" [20, 20, 20, 20, 20]
`
	// srcXYNegative: values below zero, with the bars growing from zero.
	srcXYNegative = `xychart
    title "Profit and loss"
    x-axis "Quarter" [q1, q2, q3, q4, q5]
    y-axis "Result"
    bar "Profit" [12, -5, 8, -14, 6]
    line "Cash" [4, 2, -3, -8, 1]
`
	// srcXYLabels: a value on each bar, point labels on a line, a legend and no title.
	srcXYLabels = `---
config:
  xyChart:
    showDataLabel: true
    showTitle: false
---
xychart
    title "Hidden title"
    x-axis [alpha, beta, gamma, delta]
    y-axis "Score" 0 --> 100
    bar "Score" [30, 55, 80, 45]
    line "Mark" [40 "low", 60 "ok", 90 "high", 50 "ok"]
`
	// srcXYRange: a numeric x axis and a derived y range, two lines of
	// different length.
	srcXYRange = `xychart
    title "Growth"
    x-axis "Year" 2020 --> 2030
    line "Fast" [3, 5, 9, 17, 33, 65]
    line "Slow" [2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12]
`
	// srcXYOutside: data labels beyond the bar ends, and a single point.
	srcXYOutside = `---
config:
  xyChart:
    showDataLabel: true
    showDataLabelOutsideBar: true
---
xychart horizontal
    x-axis [one, two, three]
    bar [3, 7, 5]
`
	// srcXYNarrow: the first chart in a narrow room.
	srcXYNarrow = srcXYVertical
)

// chartShots lists the scenes, in stable order.
func chartShots() []chartShot {
	return []chartShot{
		{"pie-basic", "A titled pie of four slices: percents on the slices as Mermaid rounds them, a legend of names, clockwise from the top.", srcPieBasic, 700, 440},
		{"pie-data", "showData: the value beside each legend name; decimals as written.", srcPieData, 700, 440},
		{"pie-donut", "donutHole, textPosition, legendPosition bottom and highlightSlice: the pulled-out slice is Search.", srcPieDonut, 700, 640},
		{"pie-many", "Twelve slices: the eleventh and twelfth take the theme's soft tones, so no two slices share a colour; no two labels meet.", srcPieMany, 700, 440},
		{"pie-tiny", "Slices under one percent are not drawn but stay in the legend; a zero keeps its row; labels that would meet are left out.", srcPieTiny, 700, 440},
		{"pie-long", "Names longer than the room are cut with an ellipsis; legend on the left.", srcPieLong, 700, 440},
		{"pie-narrow", "A pie in a narrow room: the legend goes below the ring.", srcPieNarrow, 232, 520},
		{"xychart-vertical", "Vertical bars and a line over twelve categories, axis titles and a written y range.", srcXYVertical, 724, 580},
		{"xychart-horizontal", "horizontal: categories down the left, two bar series side by side in each category, in text order.", srcXYHorizontal, 724, 580},
		{"xychart-mixed", "Bars and lines together: bars side by side in text order, lines drawn over them with a thin ring in the panel colour, whatever the statement order.", srcXYMixed, 724, 580},
		{"xychart-negative", "Negative values: bars grow from zero, the line crosses them with a ring that keeps it visible.", srcXYNegative, 724, 580},
		{"xychart-labels", "showDataLabel on bars, point labels on a line, showTitle off.", srcXYLabels, 724, 580},
		{"xychart-range", "A numeric x axis, a derived y range, and two series of different length.", srcXYRange, 724, 580},
		{"xychart-outside", "showDataLabelOutsideBar on a horizontal chart with no legend names.", srcXYOutside, 724, 400},
		{"xychart-narrow", "The vertical chart in a narrow room: the plot gives way, the text stays.", srcXYNarrow, 360, 400},
	}
}

func init() {
	for _, s := range chartShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
