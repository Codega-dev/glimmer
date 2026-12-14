package inputs_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// Hug, then scroll: in a vertical, horizontal or grid layout only a stretch
// child gives up space when the area is short; every other child keeps its
// natural size and the overflow is the container's to clip or scroll. These
// tests drive real widgets through a Container, the cross-component path the
// layout package's fake-leaf tests cannot see: before the rule a form column
// laid out short crushed its heading and caption to a few pixels and its
// Accordion to a third of its height.

// hugArea is the area the layout sheet lays its form columns out at.
var hugArea = render.Rect{W: 300, H: 260}

// hugTheme installs the light theme for one test and restores whatever theme
// was active before it.
func hugTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// hugGap is the form column's gap, Space(GapUnitDefault).
func hugGap() int { return theme.Active().Tokens.Space(theme.GapUnitDefault) }

// hugColumn builds the layout sheet's form column (after the sheet harness's
// buildForm): a Title heading, a Caption, three TextInputs, the middle
// widgets, and a Back / Continue row, in a Plain Container whose
// VerticalLayout stacks them Space(GapUnitDefault) apart. No child stretches
// vertically unless a middle widget does.
func hugColumn(middle ...core.Widget) *inputs.Container {
	heading := inputs.NewLabel("heading", "Create your workspace")
	heading.Typography = theme.UITextStyleTitle
	caption := inputs.NewLabel("caption", "You can change these later.")
	caption.Typography = theme.UITextStyleCaption

	back := inputs.NewButton("back", "Back")
	back.SetVariant(theme.ButtonOutlined)
	cont := inputs.NewButton("continue", "Continue")
	cont.SetVariant(theme.ButtonFilled)
	row := inputs.NewContainer("actions")
	row.SetVariant(theme.ContainerPlain)
	row.SetLayout(layout.NewHorizontalLayout(hugGap()))
	row.AddChild(back)
	row.AddChild(inputs.NewSpacer("actions.spacer"))
	row.AddChild(cont)

	col := inputs.NewContainer("form")
	col.SetVariant(theme.ContainerPlain)
	col.SetLayout(layout.NewVerticalLayout(hugGap()))
	kids := []core.Widget{heading, caption, hugField("name", "Name"), hugField("email", "Email"), hugField("workspace", "Workspace")}
	kids = append(kids, middle...)
	kids = append(kids, row)
	for _, ch := range kids {
		col.AddChild(ch)
	}
	return col
}

func hugField(id, label string) *inputs.TextInput {
	in := inputs.NewTextInput(id)
	in.SetLabel(label)
	return in
}

// hugAccordion is the sheet's expanded "Advanced options" Accordion.
func hugAccordion() core.Widget {
	acc := inputs.NewAccordion("advanced", "Advanced options")
	acc.AddChild(inputs.NewLabel("region", "Region: Europe"))
	acc.AddChild(inputs.NewLabel("backups", "Backups: daily"))
	return acc
}

// hugCard is the sheet's "Advanced options" Card.
func hugCard() core.Widget {
	card := inputs.NewCard("advanced")
	card.SetHeadline("Advanced options")
	card.SetSupporting("Region, backups and telemetry.")
	return card
}

// hugStretchBlock is a Plain Container that stretches vertically, holding n
// Labels a tight gap apart. Its Hints.Min.H is left to the floor its content
// publishes.
func hugStretchBlock(id string, n int) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetVariant(theme.ContainerPlain)
	c.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	c.SetStretch(0, 1)
	for i := 0; i < n; i++ {
		c.AddChild(inputs.NewLabel(id+".line", "A line of detail"))
	}
	return c
}

// hugLayout measures and lays col out at area twice, as a host's frames do.
func hugLayout(col core.Widget, area render.Rect) {
	for i := 0; i < 2; i++ {
		col.Measure(render.Constraints{MaxW: area.W, MaxH: area.H})
		col.Layout(area)
	}
}

// hugNaturals is each child's natural height at width w: its Measure there,
// unbounded in height.
func hugNaturals(kids []core.Widget, w int) []int {
	out := make([]int, len(kids))
	for i, ch := range kids {
		out[i] = ch.Measure(render.Constraints{MaxW: w}).H
	}
	return out
}

func hugSum(xs []int) int {
	s := 0
	for _, x := range xs {
		s += x
	}
	return s
}

// hugCheckStacked asserts every child sits at its natural height, stacked
// from top with gap between neighbours.
func hugCheckStacked(t *testing.T, kids []core.Widget, nat []int, top, gap int) {
	t.Helper()
	y := top
	for i, ch := range kids {
		b := ch.Base().Bounds()
		if b.H != nat[i] {
			t.Errorf("%s H = %d, want its natural %d (a non-stretch child is never squeezed)", ch.Base().ID(), b.H, nat[i])
		}
		if b.Y != y {
			t.Errorf("%s Y = %d, want %d (stacked at natural heights, %dpx apart)", ch.Base().ID(), b.Y, y, gap)
		}
		y = b.Bottom() + gap
	}
}

// hugScrolls lays the column around middle out at hugArea with OverflowY Auto
// and checks the hug-then-scroll result: every child at its natural height,
// the scroll range the summed naturals plus gaps less the viewport, and a
// scrollbar painted in the gutter.
func hugScrolls(t *testing.T, middle core.Widget) {
	hugTheme(t)
	col := hugColumn(middle)
	col.OverflowY = inputs.OverflowAuto
	hugLayout(col, hugArea)
	col.Draw(canvas.NewCPUSurface(hugArea.W, hugArea.H))

	tok := theme.Active().Tokens
	barW := tok.Space(theme.ScrollbarUnits)
	gutter := tok.ScrollbarGutter(barW)
	gap := hugGap()
	kids := col.Children()
	nat := hugNaturals(kids, hugArea.W-gutter)
	extent := hugSum(nat) + gap*(len(kids)-1)
	t.Logf("natural heights %v, extent %d, viewport %d", nat, extent, hugArea.H)
	if extent <= hugArea.H {
		t.Fatalf("precondition: the column's extent %d must exceed the %dpx viewport", extent, hugArea.H)
	}
	hugCheckStacked(t, kids, nat, hugArea.Y, gap)
	if !col.ScrollsY() {
		t.Fatal("the column must scroll vertically")
	}

	col.ScrollTo(0, 1<<20)
	if _, off := col.ScrollOffset(); off != extent-hugArea.H {
		t.Errorf("max scroll offset = %d, want extent %d - viewport %d = %d", off, extent, hugArea.H, extent-hugArea.H)
	}
	// Scrolled to the end, the thumb ends at the viewport's bottom; a pixel in
	// the middle of the gutter just above that is the thumb.
	s := canvas.NewCPUSurface(hugArea.W, hugArea.H)
	col.Draw(s)
	x, y := hugArea.Right()-barW/2, hugArea.Bottom()-3
	if got := s.Image().RGBAAt(x, y); got == col.EffectiveFill() {
		t.Errorf("scrollbar pixel (%d,%d) = %v, the container's own fill: no scrollbar painted", x, y, got)
	}
}

// The Accordion column, taller than 260, keeps every child at its natural
// height and scrolls; the Accordion is not squeezed to a third of itself.
func TestColumnHugsAccordion(t *testing.T) { hugScrolls(t, hugAccordion()) }

// The Card column likewise: the Card keeps its natural height instead of
// falling to its own floor, and the column scrolls.
func TestColumnHugsCard(t *testing.T) { hugScrolls(t, hugCard()) }

// Without OverflowY the same column still keeps every child at its natural
// height; the overflow runs past the column's bottom edge and the Container
// clips it there, so nothing paints below the column.
func TestColumnClipsWithoutScroll(t *testing.T) {
	hugTheme(t)
	col := hugColumn(hugAccordion())
	hugLayout(col, hugArea)

	kids := col.Children()
	nat := hugNaturals(kids, hugArea.W)
	hugCheckStacked(t, kids, nat, hugArea.Y, hugGap())
	row := kids[len(kids)-1].Base().Bounds()
	if row.Bottom() <= hugArea.Bottom() {
		t.Fatalf("precondition: the button row (bottom %d) must overflow the column's bottom %d", row.Bottom(), hugArea.Bottom())
	}

	// Room below the column so a draw past its edge would show.
	s := canvas.NewCPUSurface(hugArea.W, row.Bottom()+hugGap())
	bg := theme.Active().Tokens.SurfaceDim
	s.FillRect(image.Rect(0, 0, s.Image().Bounds().Dx(), s.Image().Bounds().Dy()), bg)
	col.Draw(s)
	img := s.Image()
	want := img.RGBAAt(0, img.Bounds().Dy()-1)
	for x := 0; x < hugArea.W; x++ {
		if got := img.RGBAAt(x, hugArea.Bottom()); got != want {
			t.Fatalf("pixel (%d,%d) just below the column = %v, want the canvas background %v (overflow clipped)", x, hugArea.Bottom(), got, want)
		}
	}
	cont := core.FindByID(col, "continue").Base().Bounds()
	if cont.Y < hugArea.Bottom() {
		t.Fatalf("precondition: Continue %v must lie wholly below the column's bottom %d", cont, hugArea.Bottom())
	}
	if got := img.RGBAAt(cont.X+cont.W/2, cont.Y+cont.H/2); got != want {
		t.Errorf("Continue's centre = %v, want the canvas background %v: the overflowing button painted past the column", got, want)
	}
}

// The regression test for the rule: the shortfall comes out of the stretch
// child alone, never out of the heading, caption, fields or buttons, and the
// column then fits its area. Two stretch children split the shortfall by
// natural size, each floored at its Min.
func TestStretchChildAbsorbsShortfall(t *testing.T) {
	hugTheme(t)
	gap := hugGap()
	const mid = 5 // index of the first middle widget in hugColumn

	t.Run("one stretch child", func(t *testing.T) {
		block := hugStretchBlock("block", 3)
		col := hugColumn(block)
		kids := col.Children()
		nat := hugNaturals(kids, hugArea.W)
		fixed := hugSum(nat) - nat[mid] + gap*(len(kids)-1)
		// Short by half the stretch child's natural height. (The sheet laid
		// this column out at 260, which no longer leaves the stretch child
		// any room once the six non-stretch children and gaps are counted;
		// the area here keeps the same shortfall shape.)
		area := render.Rect{W: hugArea.W, H: fixed + nat[mid] - nat[mid]/2}
		hugLayout(col, area)
		t.Logf("naturals %v, non-stretch + gaps %d, area %d", nat, fixed, area.H)

		for i, ch := range kids {
			if i == mid {
				continue
			}
			if got := ch.Base().Bounds().H; got != nat[i] {
				t.Errorf("%s H = %d, want its natural %d", ch.Base().ID(), got, nat[i])
			}
		}
		if got, want := block.Bounds().H, area.H-fixed; got != want {
			t.Errorf("stretch child H = %d, want area %d - (others + gaps) %d = %d", got, area.H, fixed, want)
		}
		if mn := block.Hints.Min.H; block.Bounds().H < mn {
			t.Errorf("stretch child H = %d is below its Min %d", block.Bounds().H, mn)
		}
		if b := kids[len(kids)-1].Base().Bounds().Bottom(); b != area.Bottom() {
			t.Errorf("last child ends at %d, want the area's bottom %d (no overflow)", b, area.Bottom())
		}
	})

	t.Run("two stretch children", func(t *testing.T) {
		a := hugStretchBlock("a", 2)
		b := hugStretchBlock("b", 3)
		col := hugColumn(a, b)
		kids := col.Children()
		nat := hugNaturals(kids, hugArea.W)
		na, nb := nat[mid], nat[mid+1]
		fixed := hugSum(nat) - na - nb + gap*(len(kids)-1)
		short := (na + nb) / 2
		area := render.Rect{W: hugArea.W, H: fixed + na + nb - short}
		hugLayout(col, area)

		// Split by natural size: each gives up its share of the shortfall
		// (rounding moves at most a pixel between them).
		shareA := short * na / (na + nb)
		if lost := na - a.Bounds().H; lost < shareA-1 || lost > shareA+1 {
			t.Errorf("a gave up %d of %d, want its natural-size share %d", lost, na, shareA)
		}
		if got, want := a.Bounds().H+b.Bounds().H, na+nb-short; got != want {
			t.Errorf("a + b = %d, want %d (the shortfall comes out of them alone)", got, want)
		}

		// Floored at Min: a's floor sits above its share, so a stops there
		// and b absorbs the rest.
		floorA := na - shareA/2
		a.SetMinSize(0, floorA)
		hugLayout(col, area)
		if got := a.Bounds().H; got != floorA {
			t.Errorf("a H = %d, want its Min %d", got, floorA)
		}
		if got, want := b.Bounds().H, na+nb-short-floorA; got != want {
			t.Errorf("b H = %d, want %d (the rest of the shortfall)", got, want)
		}
		if b.Bounds().H < b.Hints.Min.H {
			t.Errorf("b H = %d is below its Min %d", b.Bounds().H, b.Hints.Min.H)
		}
		for i, ch := range kids {
			if i == mid || i == mid+1 {
				continue
			}
			if got := ch.Base().Bounds().H; got != nat[i] {
				t.Errorf("%s H = %d, want its natural %d", ch.Base().ID(), got, nat[i])
			}
		}
		if end := kids[len(kids)-1].Base().Bounds().Bottom(); end != area.Bottom() {
			t.Errorf("last child ends at %d, want the area's bottom %d (no overflow)", end, area.Bottom())
		}
	})
}

// A row too narrow for its children takes the shortfall from its stretch
// TextInput alone: the buttons either side keep their natural width, and the
// field takes what is left, down to its Min.W.
func TestRowKeepsNonStretchWidths(t *testing.T) {
	hugTheme(t)
	gap := hugGap()
	back := inputs.NewButton("back", "Back")
	back.SetVariant(theme.ButtonOutlined)
	field := hugField("query", "Search")
	field.SetStretch(1, 0)
	next := inputs.NewButton("next", "Next")
	next.SetVariant(theme.ButtonFilled)
	row := inputs.NewContainer("row")
	row.SetVariant(theme.ContainerPlain)
	row.SetLayout(layout.NewHorizontalLayout(gap))
	row.AddChild(back)
	row.AddChild(field)
	row.AddChild(next)

	const w = 200
	backW := back.Measure(render.Constraints{}).W
	nextW := next.Measure(render.Constraints{}).W
	fieldW := field.Measure(render.Constraints{}).W
	if backW+fieldW+nextW+2*gap <= w {
		t.Fatalf("precondition: the row's natural width %d must exceed %d", backW+fieldW+nextW+2*gap, w)
	}
	area := render.Rect{W: w, H: row.Measure(render.Constraints{MaxW: w}).H}
	hugLayout(row, area)

	if got := back.Bounds().W; got != backW {
		t.Errorf("Back W = %d, want its natural %d", got, backW)
	}
	if got := next.Bounds().W; got != nextW {
		t.Errorf("Next W = %d, want its natural %d", got, nextW)
	}
	want := max(w-backW-nextW-2*gap, field.Hints.Min.W)
	if got := field.Bounds().W; got != want {
		t.Errorf("field W = %d, want the rest of the row %d (natural %d, Min.W %d)", got, want, fieldW, field.Hints.Min.W)
	}
	if got := next.Bounds().X; got != field.Bounds().Right()+gap {
		t.Errorf("Next X = %d, want right after the field at %d", got, field.Bounds().Right()+gap)
	}
}
