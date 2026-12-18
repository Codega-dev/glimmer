package diagram

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// The chart kinds hold what the document wrote, not what a drawing derives
// from it. A pie chart's slices are the slices as written; an XY chart's axes
// are the ranges and categories the text gave, with [XYChart.Resolve] working
// out the rest the way a renderer needs it; a sankey diagram is its rows. A
// number keeps both its value and the text it was written as, so a chart
// written back keeps every digit the author typed.
//
// Settings that a document carries in front matter or an init directive (a
// pie's text position, a sankey's link colour) are read into the model so a
// view can honour them. They are read-only here: a codec never writes them
// back, and changing one in the model changes nothing in the text.

// PieSlice is one slice of a pie chart.
type PieSlice struct {
	// Key is the identity the parser gave the slice ("p0", "p1", ...), empty
	// for a slice made in code.
	Key string
	// Label is the slice's name, unique within the chart (the first of two
	// slices with one label is the slice; the second is not read).
	Label string
	// Value is the slice's size, never negative.
	Value float64
	// Text is the number as written ("60.670"); "" for a slice made in code.
	Text string
}

// PieSettings are the pie options a document may set in front matter or an
// init directive. A nil or empty field is unset: the renderer's default.
type PieSettings struct {
	// TextPosition is where a slice's label sits, from 0 at the centre to 1
	// at the rim.
	TextPosition *float64
	// DonutHole is the size of the hole, 0 to 0.9.
	DonutHole *float64
	// LegendPosition is "top", "bottom", "left", "right" or "center".
	LegendPosition string
	// HighlightSlice is the label of a slice to pull out, or "hover".
	HighlightSlice string
}

// Pie is the pie-chart payload.
type Pie struct {
	// ShowData asks for each slice's value beside its legend entry.
	ShowData bool
	// Slices are in the order the text gave them, which is clockwise.
	Slices   []*PieSlice
	Settings PieSettings
}

// XYOrientation is the direction of an XY chart's bars: "" when the text does
// not say.
type XYOrientation string

// XY chart orientations.
const (
	XYOrientationUnset      XYOrientation = ""
	XYOrientationVertical   XYOrientation = "vertical"
	XYOrientationHorizontal XYOrientation = "horizontal"
)

// XYAxisKind says what the text wrote for an axis.
type XYAxisKind int

// What an axis was given. The zero value is nothing: the range comes from
// the data.
const (
	XYAxisAuto XYAxisKind = iota
	XYAxisBand
	XYAxisRange
)

// XYAxisData is what one statement gave an axis: categories or a range.
type XYAxisData struct {
	Kind XYAxisKind
	// Categories are the labels of a band axis (x only).
	Categories []Text
	// Min and Max are a range's ends, MinText and MaxText the numbers as
	// written ("" for an axis made in code).
	Min, Max         float64
	MinText, MaxText string
	// After is how many series the text had given before the statement: an
	// axis that comes after a series does not change that series.
	After int
}

// XYAxis is an axis as the text wrote it. What a drawing needs (the range the
// data implies, the x values of a series) is in [XYChart.Resolve], so the
// model never mixes a derived value with a written one.
//
// **invariant:** the embedded data is the last statement that gave the axis
// categories or a range (Kind is XYAxisAuto when none did), and Earlier holds
// the statements it replaced, oldest first, so Resolve can give a series the
// axis it saw.
type XYAxis struct {
	// Title is the axis title; empty when none was given.
	Title Text
	// The embedded data is the last statement that gave the axis categories or
	// a range, the one that counts.
	XYAxisData
	// Earlier are the statements it replaced, in order. They matter only to a
	// series that came between them and the last, which keeps the axis it saw.
	Earlier []XYAxisData
}

// XYSeriesKind is bar or line.
type XYSeriesKind int

// The series kinds.
const (
	XYBar XYSeriesKind = iota
	XYLine
)

// XYPoint is one value of a series.
type XYPoint struct {
	Value float64
	// Text is the number as written; "" for a point made in code.
	Text string
	// Label is the point's quoted label (`10 "Peak"`), HasLabel whether the
	// text gave one, so an empty label is told from none.
	Label    string
	HasLabel bool
}

// XYSeries is a `bar` or `line` statement.
type XYSeries struct {
	// Key is the identity the parser gave the series ("s0", "s1", ...), empty
	// for a series made in code.
	Key  string
	Kind XYSeriesKind
	// Name is the series' legend name; empty when it has none.
	Name   Text
	Points []XYPoint
}

// XYSettings are the XY chart options a document may set in front matter or
// an init directive. A nil or empty field is unset: the renderer's default.
type XYSettings struct {
	// Orientation is the chart's orientation when the header does not say.
	Orientation             XYOrientation
	ShowDataLabel           *bool
	ShowDataLabelOutsideBar *bool
	ShowLegend              *bool
	ShowTitle               *bool
}

// XYChart is the xychart payload.
type XYChart struct {
	// Orientation is the word after the header, "" when there is none.
	Orientation  XYOrientation
	XAxis, YAxis XYAxis
	// Series are in the order of their statements.
	Series   []*XYSeries
	Settings XYSettings
}

// Horizontal reports whether the chart is drawn with horizontal bars: the
// header's word, else the setting, else vertical.
func (x *XYChart) Horizontal() bool {
	if x.Orientation != XYOrientationUnset {
		return x.Orientation == XYOrientationHorizontal
	}
	return x.Settings.Orientation == XYOrientationHorizontal
}

// SankeyLink is one row of a sankey diagram.
type SankeyLink struct {
	// Key is the identity the parser gave the row ("l0", "l1", ...), empty for
	// a link made in code.
	Key            string
	Source, Target string
	// Value is what the renderer reads, from the text the way JavaScript's
	// parseFloat reads it (`12abc` is 12).
	Value float64
	// ValueText is the third field as written, trimmed; "" for a link made in
	// code.
	ValueText string
}

// SankeySettings are the sankey options a document may set in front matter or
// an init directive. A nil or empty field is unset: the renderer's default.
type SankeySettings struct {
	// ShowValues says whether a node's value is written under its name
	// (default true).
	ShowValues *bool
	// LinkColor is "source", "target", "gradient" (the default) or a colour.
	LinkColor string
	// NodeAlignment is "justify" (the default), "center", "left" or "right".
	NodeAlignment string
	// Prefix and Suffix surround a value.
	Prefix, Suffix string
	// LabelStyle is "legacy" (the default) or "outlined".
	LabelStyle string
	// NodeColors maps a node's name to its colour.
	NodeColors map[string]string
}

// Sankey is the sankey payload: the rows of the diagram. A node exists
// because a row names it, so there is no node list to keep in step.
type Sankey struct {
	// Links are in the order of the rows; a pair of nodes can have several,
	// and a row can join a node to itself or close a cycle.
	Links    []*SankeyLink
	Settings SankeySettings
}

// Nodes lists the names the rows use, in the order a renderer meets them: a
// row's source, then its target, row by row.
func (s *Sankey) Nodes() []string {
	var out []string
	seen := map[string]bool{}
	add := func(n string) {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for _, l := range s.Links {
		add(l.Source)
		add(l.Target)
	}
	return out
}

// --- XY resolution -------------------------------------------------------------

// XYAxisResolved is an axis after the text's statements have been applied the
// way Mermaid's database applies them.
type XYAxisResolved struct {
	Title string
	// Band says the axis has Categories; otherwise it is linear from Min to
	// Max.
	Band       bool
	Categories []string
	Min, Max   float64
	// Derived says the range came from the data, not from the text.
	Derived bool
}

// XYDatum is one plotted point: the x category (a band's label, or the x
// value as JavaScript prints it) and the value, which is absent where the
// series is shorter than the axis.
type XYDatum struct {
	X     string
	Value float64
	Has   bool
}

// XYPlot is a series as plotted.
type XYPlot struct {
	Kind XYSeriesKind
	Name string
	Data []XYDatum
	// PointLabels holds one label per datum when any point has one, else nil.
	PointLabels []string
}

// XYResolved is what a renderer draws from an [XYChart].
type XYResolved struct {
	X, Y  XYAxisResolved
	Plots []XYPlot
}

// Resolve applies the chart the way Mermaid's database does: statements in
// order, a series seen before an axis keeping the axis it saw, and ranges the
// text left out taken from the data (the x range from the length of the
// first series, the y range from the values of every series, those a band
// axis shows). It never fails; an empty chart resolves to empty axes.
func (x *XYChart) Resolve() XYResolved {
	r := XYResolved{
		Y: XYAxisResolved{Min: math.Inf(1), Max: math.Inf(-1), Derived: true},
		X: XYAxisResolved{Band: true, Derived: true},
	}
	r.X.Title, r.Y.Title = x.XAxis.Title.Raw, x.YAxis.Title.Raw
	hasX, hasY := false, false
	applyX := func(a XYAxisData) {
		switch a.Kind {
		case XYAxisBand:
			cats := make([]string, len(a.Categories))
			for i, c := range a.Categories {
				cats[i] = c.Raw
			}
			r.X = XYAxisResolved{Title: r.X.Title, Band: true, Categories: cats}
			hasX = true
		case XYAxisRange:
			r.X = XYAxisResolved{Title: r.X.Title, Min: a.Min, Max: a.Max}
			hasX = true
		}
	}
	applyY := func(a XYAxisData) {
		if a.Kind == XYAxisRange {
			r.Y = XYAxisResolved{Title: r.Y.Title, Min: a.Min, Max: a.Max}
			hasY = true
		}
	}
	xs := append(append([]XYAxisData(nil), x.XAxis.Earlier...), x.XAxis.XYAxisData)
	ys := append(append([]XYAxisData(nil), x.YAxis.Earlier...), x.YAxis.XYAxisData)
	for i := 0; i <= len(x.Series); i++ {
		for _, a := range xs {
			if a.After == i {
				applyX(a)
			}
		}
		for _, a := range ys {
			if a.After == i {
				applyY(a)
			}
		}
		if i == len(x.Series) {
			break
		}
		s := x.Series[i]
		vals := make([]float64, len(s.Points))
		for k, p := range s.Points {
			vals[k] = p.Value
		}
		if len(vals) == 0 {
			r.Plots = append(r.Plots, XYPlot{Kind: s.Kind, Name: s.Name.Raw})
			continue
		}
		if !hasX {
			// Only a chart whose x axis is still the empty band gets here, so the
			// range is 1 to the length of this, the first, series.
			r.X = XYAxisResolved{Title: r.X.Title, Min: 1, Max: float64(len(vals)), Derived: true}
			hasX = true
		}
		if r.X.Band && len(vals) > len(r.X.Categories) {
			vals = vals[:len(r.X.Categories)]
		}
		if !hasY {
			// An unwritten y range grows with every series (it starts at +Inf
			// to -Inf, so the first series sets it).
			for _, v := range vals {
				r.Y.Min, r.Y.Max = math.Min(r.Y.Min, v), math.Max(r.Y.Max, v)
			}
		}
		plot := XYPlot{Kind: s.Kind, Name: s.Name.Raw}
		if r.X.Band {
			for k, c := range r.X.Categories {
				d := XYDatum{X: c}
				if k < len(vals) {
					d.Value, d.Has = vals[k], true
				}
				plot.Data = append(plot.Data, d)
			}
		} else if len(vals) == 1 {
			plot.Data = []XYDatum{{X: JSNumber(r.X.Min), Value: vals[0], Has: true}}
		} else {
			step := (r.X.Max - r.X.Min) / float64(len(vals)-1)
			for k, v := range vals {
				plot.Data = append(plot.Data, XYDatum{X: JSNumber(r.X.Min + float64(float64(k)*step)), Value: v, Has: true})
			}
		}
		for _, p := range s.Points {
			if s.Kind == XYLine && p.HasLabel && p.Label != "" {
				labels := make([]string, len(s.Points))
				for k, q := range s.Points {
					labels[k] = q.Label
				}
				plot.PointLabels = labels
				break
			}
		}
		r.Plots = append(r.Plots, plot)
	}
	return r
}

// JSNumber formats f the way JavaScript's Number.prototype.toString does, so a
// value derived here matches the text a JavaScript renderer would build from
// it: no exponent between 1e-6 and 1e21, a plain "1e+21" or "1e-7" outside.
func JSNumber(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		return "0"
	}
	a := math.Abs(f)
	if a >= 1e-6 && a < 1e21 {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	s := strconv.FormatFloat(f, 'e', -1, 64) // 1e+21, 1.5e-07
	mant, exp, _ := strings.Cut(s, "e")
	sign := exp[0]
	digits := strings.TrimLeft(exp[1:], "0")
	return mant + "e" + string(sign) + digits
}

// --- clone and validate ---------------------------------------------------------

func (p *Pie) clone() *Pie {
	c := *p
	c.Slices = make([]*PieSlice, len(p.Slices))
	for i, s := range p.Slices {
		v := *s
		c.Slices[i] = &v
	}
	c.Settings = p.Settings.clone()
	return &c
}

func (s PieSettings) clone() PieSettings {
	s.TextPosition = cloneFloat(s.TextPosition)
	s.DonutHole = cloneFloat(s.DonutHole)
	return s
}

func (x *XYChart) clone() *XYChart {
	c := *x
	c.XAxis, c.YAxis = x.XAxis.clone(), x.YAxis.clone()
	c.Series = make([]*XYSeries, len(x.Series))
	for i, s := range x.Series {
		v := *s
		v.Points = append([]XYPoint(nil), s.Points...)
		c.Series[i] = &v
	}
	c.Settings.ShowDataLabel = cloneBool(x.Settings.ShowDataLabel)
	c.Settings.ShowDataLabelOutsideBar = cloneBool(x.Settings.ShowDataLabelOutsideBar)
	c.Settings.ShowLegend = cloneBool(x.Settings.ShowLegend)
	c.Settings.ShowTitle = cloneBool(x.Settings.ShowTitle)
	return &c
}

func (a XYAxis) clone() XYAxis {
	a.Categories = append([]Text(nil), a.Categories...)
	if a.Earlier != nil {
		old := a.Earlier
		a.Earlier = make([]XYAxisData, len(old))
		for i, e := range old {
			e.Categories = append([]Text(nil), e.Categories...)
			a.Earlier[i] = e
		}
	}
	return a
}

func (s *Sankey) clone() *Sankey {
	c := *s
	c.Links = make([]*SankeyLink, len(s.Links))
	for i, l := range s.Links {
		v := *l
		c.Links[i] = &v
	}
	c.Settings.ShowValues = cloneBool(s.Settings.ShowValues)
	if s.Settings.NodeColors != nil {
		c.Settings.NodeColors = make(map[string]string, len(s.Settings.NodeColors))
		for k, v := range s.Settings.NodeColors {
			c.Settings.NodeColors[k] = v
		}
	}
	return &c
}

func cloneFloat(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneBool(p *bool) *bool {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func finite(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) }

func (p *Pie) validate() []error {
	var errs []error
	seen, keys := map[string]bool{}, map[string]bool{}
	for _, s := range p.Slices {
		switch {
		case s == nil:
			errs = append(errs, errors.New("diagram: pie has a nil slice"))
			continue
		case s.Key != "" && keys[s.Key]:
			errs = append(errs, fmt.Errorf("diagram: pie slice key %q repeats", s.Key))
		case seen[s.Label]:
			errs = append(errs, fmt.Errorf("diagram: pie slice %q repeats", s.Label))
		case !finite(s.Value) || s.Value < 0:
			errs = append(errs, fmt.Errorf("diagram: pie slice %q has value %v", s.Label, s.Value))
		}
		seen[s.Label], keys[s.Key] = true, true
	}
	return errs
}

func (x *XYChart) validate() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf("diagram: "+format, a...)) }
	for name, ax := range map[string]XYAxis{"x": x.XAxis, "y": x.YAxis} {
		for _, a := range append(append([]XYAxisData(nil), ax.Earlier...), ax.XYAxisData) {
			switch a.Kind {
			case XYAxisRange:
				if !finite(a.Min) || !finite(a.Max) {
					add("xychart %s axis range %v to %v is not finite", name, a.Min, a.Max)
				}
			case XYAxisBand:
				if name == "y" {
					add("xychart y axis has categories")
				}
			}
			if a.After < 0 || a.After > len(x.Series) {
				add("xychart %s axis follows %d series of %d", name, a.After, len(x.Series))
			}
		}
	}
	keys := map[string]bool{}
	for i, s := range x.Series {
		if s == nil {
			add("xychart has a nil series")
			continue
		}
		if s.Key != "" {
			if keys[s.Key] {
				add("xychart series key %q repeats", s.Key)
			}
			keys[s.Key] = true
		}
		for k, p := range s.Points {
			if !finite(p.Value) {
				add("xychart series %d point %d has value %v", i, k, p.Value)
			}
		}
	}
	return errs
}

func (s *Sankey) validate() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf("diagram: "+format, a...)) }
	keys := map[string]bool{}
	for i, l := range s.Links {
		switch {
		case l == nil:
			add("sankey has a nil link")
			continue
		case !finite(l.Value):
			add("sankey link %d has value %v", i, l.Value)
		}
		if l.Key != "" {
			if keys[l.Key] {
				add("sankey link key %q repeats", l.Key)
			}
			keys[l.Key] = true
		}
	}
	return errs
}
