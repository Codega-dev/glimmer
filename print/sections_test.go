package print_test

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// place is a label that names the spot it lands on.
type place struct {
	*inputs.Label
	name string
}

func (p place) PrintAnchors() []string { return []string{p.name} }
func (p place) PrintHint() print.BreakHint {
	return print.BreakHint{BreakBefore: true, KeepTogether: true}
}

// TestSectionsGiveEarlierPagesTheNumbersOfLaterOnes is the contents list's
// contract: it is built before the pages it lists, with their real numbers.
func TestSectionsGiveEarlierPagesTheNumbersOfLaterOnes(t *testing.T) {
	theme.SetTheme(themes.Light())
	pages := make([]core.Widget, 3)
	for i := range pages {
		id := "chapter" + strconv.Itoa(i+1)
		pages[i] = place{Label: inputs.NewLabel(id, id), name: id}
	}
	doc, err := print.RenderSections([]print.Section{
		{Build: func(page print.PageOf) []core.Widget {
			return []core.Widget{inputs.NewLabel("toc", "third on "+strconv.Itoa(page("chapter3"))+", none on "+strconv.Itoa(page("nowhere")))}
		}},
		{Blocks: pages},
	}, print.A4(), print.Options{Footer: func(c print.PageContext) core.Widget {
		return inputs.NewLabel("foot", strconv.Itoa(c.Page)+" of "+strconv.Itoa(c.Total))
	}})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := print.WriteVectorPDF(&buf, doc); err != nil {
		t.Fatal(err)
	}
	got := vectorText(t, buf.Bytes())
	for _, want := range []string{"third on 4, none on 0", "1 of 4", "4 of 4"} {
		if !strings.Contains(got, want) {
			t.Errorf("text %q lacks %q", got, want)
		}
	}
}

// TestPaginateDropsTheGapAtTheTopOfASheet pins SpaceBefore and KeepWithNext.
func TestPaginateDropsTheGapAtTheTopOfASheet(t *testing.T) {
	blocks := leaves(40, 40, 10, 40)
	hint := func(w core.Widget) print.BreakHint {
		return print.BreakHint{KeepTogether: true, SpaceBefore: 5, KeepWithNext: w == blocks[2]}
	}
	pages := print.Paginate(blocks, hint, 100, 100)
	if len(pages) != 2 || len(pages[0].Items) != 2 || len(pages[1].Items) != 2 {
		t.Fatalf("sheets = %+v, want the short block carried over with the one after it", pages)
	}
	if a, b := pages[0].Items[1].Bounds.Y, pages[1].Items[0].Bounds.Y; a != 45 || b != 0 {
		t.Errorf("second block at %d and next sheet's first at %d, want 45 and 0", a, b)
	}
}
