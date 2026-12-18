package mermaid

import (
	"strconv"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindXYChart, readXYChart) }

// readXYChart reads an `xychart` document per xychart.jison and xychartDb.ts at
// Mermaid 12.4.1. Both header words (`xychart` and `xychart-beta`) are read.
//
// The model keeps what the text wrote and leaves what the database derives to
// diagram.XYChart.Resolve:
//   - the word after the header is the orientation (`horizontal`; any other
//     word reads as vertical, as the database has it);
//   - an axis is its title and, when the text gave one, its categories (x
//     only) or its range, with how many series came before that statement;
//   - a `bar` or `line` is a series with a name and its values, each number
//     with the text it was written as and the quoted label after it, if any;
//   - `title`, `accTitle` and `accDescr` (a line, or a braced block) are the
//     document's.
//
// Mermaid's database has habits the reader keeps:
//   - bare words run together (`x-axis Revenue in USD` is `RevenueinUSD`);
//     only a quoted string keeps its spaces;
//   - when a title, an axis or a description is given twice the last wins, and
//     an axis' title and its range win separately (a `x-axis "T"` after
//     `x-axis [a, b]` renames the axis and keeps the categories); an earlier
//     statement is a statement with no facet;
//   - an axis statement that comes after a series does not change it;
//   - an empty `accDescr { }` is accepted and does nothing: a raw statement.
//
// A statement the grammar does not accept (a missing bracket, `line` with no
// data, a stray word) is a raw statement spanning its line; the rest still
// reads, where Mermaid would reject the whole text.
func readXYChart(f *frame, d *diagram.Doc) []core {
	d.XY = &diagram.XYChart{}
	p := newXYParser(f)
	hdr, ok := p.header()
	if !ok {
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	nodes := p.document()
	b := &xyBuild{d: d, xy: d.XY, refs: map[int][]diagram.Ref{}}
	b.run(hdr, nodes)
	for i := range p.cores {
		if rs := b.refs[i]; len(rs) > 0 && p.cores[i].kind != kindRaw {
			p.cores[i].refs = rs
		}
	}
	b.settings(f)
	return p.cores
}

type xyBuild struct {
	d    *diagram.Doc
	xy   *diagram.XYChart
	refs map[int][]diagram.Ref
}

func (b *xyBuild) ref(core int, elem, part string) {
	b.refs[core] = append(b.refs[core], diagram.Ref{Elem: elem, Part: part})
}

func xyText2(t xyText) diagram.Text { return diagram.Text{Raw: t.val} }

func (b *xyBuild) run(hdr *xyNode, nodes []*xyNode) {
	xy := b.xy
	xy.Orientation = diagram.XYOrientation(hdr.orient)
	b.ref(hdr.core, "doc", "orientation")
	last := map[string]int{} // the latest statement of each winner slot
	for _, n := range nodes {
		switch n.kind {
		case "title":
			b.d.Title = n.text.val
			last["title"] = n.core
		case "accTitle":
			b.d.AccTitle = n.val
			last["accTitle"] = n.core
		case "accDescr":
			b.d.AccDescr = n.val
			last["accDescr"] = n.core
		case "xaxis", "yaxis":
			ax, slot := &xy.XAxis, "x"
			if n.kind == "yaxis" {
				ax, slot = &xy.YAxis, "y"
			}
			ax.Title = diagram.Text{}
			if n.hasText {
				ax.Title = xyText2(n.text)
			}
			last[slot+".title"] = n.core
			if (n.hasBand || n.hasRange) && ax.Kind != diagram.XYAxisAuto {
				ax.Earlier = append(ax.Earlier, ax.XYAxisData)
			}
			switch {
			case n.hasBand:
				ax.XYAxisData = diagram.XYAxisData{}
				ax.Kind, ax.After = diagram.XYAxisBand, len(xy.Series)
				for _, c := range n.cats {
					ax.Categories = append(ax.Categories, xyText2(c))
				}
				last[slot+".data"] = n.core
			case n.hasRange:
				ax.XYAxisData = diagram.XYAxisData{}
				ax.Kind, ax.After = diagram.XYAxisRange, len(xy.Series)
				ax.Min, ax.Max, ax.MinText, ax.MaxText = n.lo.v, n.hi.v, n.lo.text, n.hi.text
				last[slot+".data"] = n.core
			}
		case "series":
			s := &diagram.XYSeries{Key: "s" + strconv.Itoa(len(xy.Series)), Kind: diagram.XYBar}
			if n.isLine {
				s.Kind = diagram.XYLine
			}
			if n.hasText {
				s.Name = xyText2(n.text)
			}
			for _, pt := range n.pts {
				s.Points = append(s.Points, diagram.XYPoint{Value: pt.num.v, Text: pt.num.text, Label: pt.label, HasLabel: pt.hasLabel})
			}
			xy.Series = append(xy.Series, s)
			for _, part := range []string{"kind", "name", "points"} {
				b.ref(n.core, "series:"+s.Key, part)
			}
		}
	}
	// The last of a repeated statement is the one that counts.
	for slot, core := range last {
		switch slot {
		case "title", "accTitle", "accDescr":
			b.ref(core, "doc", slot)
		default:
			b.ref(core, "axis:"+slot[:1], slot[2:])
		}
	}
}

// settings copies the options of the `xyChart` section of the document's
// configuration. Left out: sizes, fonts and paddings, which the page and the
// theme decide, the per-axis switches, and the theme colours.
func (b *xyBuild) settings(f *frame) {
	cfg := chartMap(chartConfig(f, "xychart"), "xyChart")
	b.xy.Settings = diagram.XYSettings{
		Orientation:             diagram.XYOrientation(chartStr(cfg, "chartOrientation")),
		ShowDataLabel:           chartBool(cfg, "showDataLabel"),
		ShowDataLabelOutsideBar: chartBool(cfg, "showDataLabelOutsideBar"),
		ShowLegend:              chartBool(cfg, "showLegend"),
		ShowTitle:               chartBool(cfg, "showTitle"),
	}
	switch b.xy.Settings.Orientation {
	case diagram.XYOrientationVertical, diagram.XYOrientationHorizontal:
	default:
		b.xy.Settings.Orientation = diagram.XYOrientationUnset
	}
}
