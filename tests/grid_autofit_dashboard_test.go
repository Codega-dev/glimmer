package tests

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// The auto-fit grid is a cross-component feature: its column count comes from
// the width a Container hands down through a stretching page, and its cards
// are laid out at spanned widths that their own wrapping depends on. These
// tests rebuild the responsive dashboard (a header, six KPI cards, a chart
// card and a table card spanning the row) and pin where the cards land.

type dashboard struct {
	root   *inputs.Container
	grid   *inputs.Container
	engine *layout.GridLayout
	kpis   []*inputs.Card
	chart  *inputs.Card
	table  *inputs.Card
}

func dashCard(id, headline string, v inputs.CardVariant) *inputs.Card {
	c := inputs.NewCard(id)
	c.SetCardVariant(v)
	c.SetHeadline(headline)
	return c
}

func buildDashboard() *dashboard {
	tk := theme.Active().Tokens
	d := &dashboard{}
	vl := layout.NewVerticalLayout(tk.Space(4))
	vl.InnerPadding = render.Box{Left: tk.Space(6), Right: tk.Space(6), Top: tk.Space(5), Bottom: tk.Space(6)}
	d.root = inputs.NewContainer("page")
	d.root.SetVariant(theme.ContainerPlain)
	d.root.SetLayout(vl)

	header := inputs.NewContainer("header")
	header.SetVariant(theme.ContainerPlain)
	header.SetLayout(layout.NewHorizontalLayout(tk.Space(4)))
	title := inputs.NewLabel("title", "Dashboard")
	title.Typography = theme.UITextStyleTitle
	header.AddChild(title)
	header.AddChild(inputs.NewButton("export", "Export"))
	d.root.AddChild(header)

	d.engine = layout.NewAutoGridLayout(tk.Space(55), tk.Space(4), tk.Space(4))
	d.grid = inputs.NewContainer("grid")
	d.grid.SetVariant(theme.ContainerPlain)
	d.grid.SetLayout(d.engine)
	for i := 0; i < 6; i++ {
		k := dashCard(fmt.Sprintf("kpi%d", i), fmt.Sprintf("KPI %d", i+1), inputs.CardFilled)
		k.SetSupporting("Compared with last month")
		d.kpis = append(d.kpis, k)
		d.grid.AddChild(k)
	}
	d.chart = dashCard("chart", "Revenue", inputs.CardFilled)
	plot := inputs.NewContainer("plot")
	plot.SetFixedSize(0, 200)
	d.chart.AddChild(plot)
	d.chart.SetGridSpan(core.SpanFull)
	d.grid.AddChild(d.chart)
	d.table = dashCard("table", "Recent orders", inputs.CardFilled)
	for i := 0; i < 5; i++ {
		d.table.AddChild(inputs.NewLabel(fmt.Sprintf("row%d", i), fmt.Sprintf("Order #%d  Shipped  $120.00", i+1)))
	}
	d.table.SetGridSpan(core.SpanFull)
	d.grid.AddChild(d.table)
	d.root.AddChild(d.grid)
	return d
}

// lay measures, lays out and measures again before the final layout, as a
// host does, and returns the height the page needs.
func (d *dashboard) lay(vw int) int {
	c := render.Constraints{MaxW: vw, MaxH: 4000}
	d.root.Measure(c)
	h := d.root.Measure(c).H
	d.root.Layout(render.Rect{W: vw, H: h})
	d.root.Measure(c)
	h = d.root.Measure(c).H
	d.root.Layout(render.Rect{W: vw, H: h})
	return h
}

func withTheme(t *testing.T, th *theme.Theme) {
	prev := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func distinct(vals func(yield func(int))) int {
	seen := map[int]bool{}
	vals(func(v int) { seen[v] = true })
	return len(seen)
}

func TestDashboardColumnsFollowWidth(t *testing.T) {
	withTheme(t, themes.Light())
	for _, tc := range []struct{ vw, cols, innerW int }{{1200, 4, 1152}, {760, 3, 712}, {420, 1, 372}} {
		d := buildDashboard()
		d.lay(tc.vw)
		if got := d.engine.Columns(); got != tc.cols {
			t.Errorf("viewport %d: Columns() = %d, want %d", tc.vw, got, tc.cols)
		}
		if n := distinct(func(y func(int)) {
			for _, k := range d.kpis {
				y(k.Bounds().X)
			}
		}); n != tc.cols {
			t.Errorf("viewport %d: %d distinct KPI x positions, want %d", tc.vw, n, tc.cols)
		}
		var widths []int
		for _, k := range d.kpis {
			widths = append(widths, k.Bounds().W)
		}
		t.Logf("viewport %d: %d columns, KPI widths %v", tc.vw, d.engine.Columns(), widths)
		switch tc.cols {
		case 4:
			b := d.kpis
			for i := 1; i < 4; i++ {
				if b[i].Bounds().Y != b[0].Bounds().Y {
					t.Errorf("1200: card %d not on row 1", i+1)
				}
			}
			if b[4].Bounds().Y <= b[0].Bounds().Y || b[5].Bounds().Y != b[4].Bounds().Y {
				t.Errorf("1200: cards 5-6 should share the second row")
			}
			if b[4].Bounds().X != b[0].Bounds().X || b[5].Bounds().X != b[1].Bounds().X {
				t.Errorf("1200: cards 5-6 should sit at tracks 0 and 1")
			}
		case 3:
			b := d.kpis
			if b[0].Bounds().Y != b[2].Bounds().Y || b[3].Bounds().Y != b[5].Bounds().Y || b[3].Bounds().Y <= b[0].Bounds().Y {
				t.Errorf("760: want 3 + 3")
			}
		case 1:
			for i, k := range d.kpis {
				if k.Bounds().W != tc.innerW {
					t.Errorf("420: card %d width %d, want %d", i+1, k.Bounds().W, tc.innerW)
				}
				if i > 0 && k.Bounds().Y <= d.kpis[i-1].Bounds().Y {
					t.Errorf("420: cards should stack")
				}
			}
		}
	}
}

func TestDashboardFullSpanTakesRow(t *testing.T) {
	withTheme(t, themes.Light())
	for _, tc := range []struct{ vw, innerW int }{{1200, 1152}, {760, 712}, {420, 372}} {
		d := buildDashboard()
		d.lay(tc.vw)
		for _, c := range []*inputs.Card{d.chart, d.table} {
			b := c.Bounds()
			if b.X != 24 || b.W != tc.innerW {
				t.Errorf("viewport %d: %s at x=%d w=%d, want x=24 w=%d", tc.vw, c.ID(), b.X, b.W, tc.innerW)
			}
			for _, o := range d.kpis {
				if o.Bounds().Bottom() > b.Y && o.Bounds().Y < b.Bottom() {
					t.Errorf("viewport %d: %s shares a row with %s", tc.vw, c.ID(), o.ID())
				}
			}
		}
		if d.table.Bounds().Y < d.chart.Bounds().Bottom() {
			t.Errorf("viewport %d: table overlaps chart", tc.vw)
		}
	}
}

func near(a, b color.RGBA) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= 2 && d(a.G, b.G) <= 2 && d(a.B, b.B) <= 2
}

func TestDashboardEmptyTracksStayEmpty(t *testing.T) {
	for name, th := range map[string]*theme.Theme{"light": themes.Light(), "dark": themes.Dark()} {
		t.Run(name, func(t *testing.T) {
			withTheme(t, th)
			d := buildDashboard()
			h := d.lay(1200)
			s := canvas.NewCPUSurface(1200, h)
			ground := theme.Active().Tokens.SurfaceDim
			s.FillRect(image.Rect(0, 0, 1200, h), ground)
			d.root.Draw(s)
			at := func(x, y int) color.RGBA { return color.RGBAModel.Convert(s.Image().At(x, y)).(color.RGBA) }

			k5, k6 := d.kpis[4].Bounds(), d.kpis[5].Bounds()
			cy := k5.Y + k5.H/2
			// Tracks 2 and 3 of row 2: where cards 7 and 8 would be. A Filled card
			// on a transparent page takes the tone two steps from the ground, so the
			// empty tracks read as the ground itself — the painted cards do not.
			for i := 2; i <= 3; i++ {
				cx := k5.X + i*(k6.X-k5.X) + k5.W/2
				if p := at(cx, cy); !near(p, ground) {
					t.Errorf("track %d of row 2 centre = %v, want ground %v", i, p, ground)
				}
			}
			for i, k := range d.kpis {
				b := k.Bounds()
				if p := at(b.X+2, b.Y+b.H/2); near(p, ground) {
					t.Errorf("KPI %d: pixel 2px inside its left edge is the ground colour %v", i+1, p)
				}
			}
		})
	}
}

func TestDashboardSpanClampsAtOneColumn(t *testing.T) {
	withTheme(t, themes.Light())
	for _, tc := range []struct{ vw, want int }{{420, 372}, {760, 712}, {1200, 3*276 + 2*16}} {
		d := buildDashboard()
		d.kpis[0].SetGridSpan(3)
		d.lay(tc.vw)
		if got := d.kpis[0].Bounds().W; got != tc.want {
			t.Errorf("viewport %d: span-3 card width %d, want %d", tc.vw, got, tc.want)
		}
	}
}
