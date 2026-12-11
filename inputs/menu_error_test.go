package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func errorMenu(errText string) (*Menu, core.Widget) {
	m := NewMenu("m", []menus.MenuItem{
		{Label: "One", OnClick: func() {}},
		{Label: "Two", OnClick: func() {}},
		{Label: "Three", OnClick: func() {}},
	})
	m.SetErrorText(errText)
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	return m, anchor
}

func TestMenu_ErrorLineIsNotARow(t *testing.T) {
	installPopupLayer(t)
	m, anchor := errorMenu("boom")
	m.ShowAnchored(anchor)

	vis := m.content.list.VisibleNodes()
	if len(vis) != 3 {
		t.Fatalf("VisibleNodes = %d, want 3", len(vis))
	}
	for _, n := range vis {
		if n.Disabled {
			t.Errorf("node %q is Disabled", n.Label)
		}
	}
	body, ok := m.pop.Content().(*menuBody)
	if !ok {
		t.Fatalf("popover content is %T, want *menuBody", m.pop.Content())
	}
	if got := body.line.text(); got != "boom" {
		t.Errorf("error text = %q", got)
	}
	tok := theme.Active().Tokens
	if !body.line.msg.Wrap || body.line.msg.Typography != theme.UITextStyleCaption {
		t.Error("error text must be a wrapping caption")
	}
	if c := body.line.msg.ResolvedTextColor(); c != tok.Error {
		t.Errorf("text colour = %v, want Error %v", c, tok.Error)
	}
	if body.line.icon.IconName != theme.IconError {
		t.Errorf("icon = %q", body.line.icon.IconName)
	}
}

func TestMenu_ErrorLineAlignsWithRowCellPad(t *testing.T) {
	installPopupLayer(t)
	for _, size := range []MenuSize{MenuRegular, MenuDense} {
		m, anchor := errorMenu("boom")
		m.SetSize(size)
		m.ShowAnchored(anchor)
		body := m.pop.Content().(*menuBody)
		want := m.content.list.cellPad()
		if got := body.line.icon.Bounds().X - body.line.Bounds().X; got != want {
			t.Errorf("size %d: left inset = %d, want the list cell pad %d", size, got, want)
		}
		if got := body.line.Bounds().X + body.line.Bounds().W - body.line.msg.Bounds().X - body.line.msg.Bounds().W; got != want {
			t.Errorf("size %d: right inset = %d, want the list cell pad %d", size, got, want)
		}
		m.Hide()
	}
}

func TestMenu_ErrorLineWrapsAndGrowsThePaper(t *testing.T) {
	installPopupLayer(t)
	long := strings.Repeat("graphql error ", 9)[:120]
	plain, anchor := errorMenu("")
	plain.ShowAnchored(anchor)
	plainH := plain.pop.Measure(render.Constraints{}).H

	m, anchor2 := errorMenu(long)
	m.ShowAnchored(anchor2)
	if w := m.measuredWidth(); w != popupMenuMaxWidth() {
		t.Errorf("measuredWidth = %d, want %d", w, popupMenuMaxWidth())
	}
	if h := m.pop.Measure(render.Constraints{}).H; h <= plainH {
		t.Errorf("paper height %d not taller than plain %d", h, plainH)
	}
	body := m.pop.Content().(*menuBody)
	if got, want := body.line.icon.Bounds().W, body.line.icon.Measure(render.Constraints{}).W; got < want {
		t.Errorf("icon width %d squeezed below its natural %d", got, want)
	}
	lineH := body.lineH(m.measuredWidth())
	one := NewLabel("probe", "Ag")
	one.Typography = theme.UITextStyleCaption
	capH := one.Measure(render.Constraints{MaxW: 4096, MaxH: 4096}).H
	if lineH < 2*capH {
		t.Errorf("line height %d < two caption lines (%d): did not wrap", lineH, 2*capH)
	}
}

func TestMenu_ErrorLineClearsOnNextOpen(t *testing.T) {
	installPopupLayer(t)
	m, anchor := errorMenu("boom")
	m.ShowAnchored(anchor)
	m.Hide()
	m.SetErrorText("")
	m.ShowAnchored(anchor)
	if m.pop.Content() != core.Widget(m.content) {
		t.Fatalf("content = %T, want the plain dropdownList", m.pop.Content())
	}
	plain, a2 := errorMenu("")
	plain.ShowAnchored(a2)
	if got, want := m.pop.Measure(render.Constraints{}).H, plain.pop.Measure(render.Constraints{}).H; got != want {
		t.Errorf("height %d, want original %d", got, want)
	}
}

func TestMenu_ErrorLineTakesNoHover(t *testing.T) {
	installPopupLayer(t)
	m, anchor := errorMenu("boom")
	m.ShowAnchored(anchor)
	body := m.pop.Content().(*menuBody)
	lb := body.line.Bounds()
	p := render.Point{X: lb.X + lb.W/2, Y: lb.Y + lb.H/2}
	hit := dispatch.HitTest(m.pop, p)
	if hit == nil {
		t.Fatal("hit-test at the error line found nothing")
	}
	for w := hit; w != nil; w = w.Base().Parent() {
		if w == core.Widget(m.content.list) {
			t.Fatalf("hit %T resolves inside the List", hit)
		}
	}
	m.content.list.handleMouseMove(&core.MouseMoveEvent{Pos: p})
	if m.content.list.hot != nil {
		t.Error("list.hot set by hovering the error line")
	}
}

// sceneStoreError is the store error the tree-saved-menu-error scene shows.
const sceneStoreError = `graphql: mutation saveFilter failed: [{"message":"Variable $input of type SavedFilterInput! was provided invalid value for query.filters.0.value (Expected type String, found null)","extensions":{"code":"BAD_USER_INPUT"}}]`

// openSceneErrorMenu opens errorMenu carrying the scene's store error.
func openSceneErrorMenu(t *testing.T) (*Menu, *menuBody) {
	t.Helper()
	installPopupLayer(t)
	m, anchor := errorMenu(sceneStoreError)
	m.ShowAnchored(anchor)
	body, ok := m.pop.Content().(*menuBody)
	if !ok {
		t.Fatalf("popover content is %T, want *menuBody", m.pop.Content())
	}
	return m, body
}

func TestMenu_ErrorLinePaperMeasuresToRowsPlusWrappedLine(t *testing.T) {
	m, body := openSceneErrorMenu(t)
	bodyH := body.Measure(render.Constraints{}).H
	lineH := body.lineH(m.measuredWidth())
	if want := m.content.contentHeight() + lineH; bodyH != want {
		t.Errorf("body height = %d, want rows + line = %d", bodyH, want)
	}
	one := NewLabel("probe", "Ag")
	one.Typography = theme.UITextStyleCaption
	capH := one.Measure(render.Constraints{MaxW: 4096, MaxH: 4096}).H
	tok := theme.Active().Tokens
	inset := tok.Space(theme.InsetUnitSm)
	if lo, hi := 2*capH+inset, 10*capH+inset; lineH < lo || lineH > hi {
		t.Errorf("line height = %d, want within [%d, %d]", lineH, lo, hi)
	}
	if got, want := m.pop.Measure(render.Constraints{}).H, bodyH+2*DropdownPaperPadY(); got != want {
		t.Errorf("paper height = %d, want %d", got, want)
	}
}

func TestMenu_ErrorLinePaperIgnoresSpareScreenHeight(t *testing.T) {
	m, body := openSceneErrorMenu(t)
	natural := body.Measure(render.Constraints{}).H + 2*DropdownPaperPadY()
	for _, screenH := range []int{2000, 4000} {
		m.pop.screenH = screenH
		m.pop.Layout(render.Rect{})
		if got := m.pop.Bounds().H; got != natural {
			t.Errorf("screenH %d: paper height = %d, want %d", screenH, got, natural)
		}
		if got := m.content.maxScroll(); got != 0 {
			t.Errorf("screenH %d: maxScroll = %d, want 0", screenH, got)
		}
		if got, want := body.line.Bounds().Bottom(), body.Bounds().Bottom(); got != want {
			t.Errorf("screenH %d: line bottom = %d, want the body bottom %d", screenH, got, want)
		}
	}
}

func TestMenu_ErrorLineCappedPaperScrollsRowsKeepsLine(t *testing.T) {
	m, body := openSceneErrorMenu(t)
	natural := body.Measure(render.Constraints{}).H + 2*DropdownPaperPadY()
	lineH := body.lineH(m.measuredWidth())
	// errorMenu's anchor ends at y=30; leave less room below it than the
	// paper wants, by less than the rows' height so the line still fits.
	const anchorBottom = 30
	screenH := anchorBottom + 4 + natural - m.content.contentHeight()/2
	m.pop.screenH = screenH
	m.pop.Layout(render.Rect{})
	if got, want := m.pop.Bounds().Bottom(), screenH-4; got != want {
		t.Errorf("paper bottom = %d, want %d", got, want)
	}
	if got := body.line.Bounds().H; got != lineH {
		t.Errorf("line height = %d, want its full %d", got, lineH)
	}
	if got := m.content.maxScroll(); got <= 0 {
		t.Errorf("maxScroll = %d, want the rows to scroll", got)
	}
}
