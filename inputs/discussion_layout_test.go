package inputs

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

var discLongBody = strings.Repeat("The renewal clause still reads as auto-renewing every year, which is not what we agreed on the call last week. ", 4)

// newLongDiscussion is the owner's reported case: six long comments behind
// the thread bar, a Note / Email composer with Email unavailable.
func newLongDiscussion(t *testing.T) (*Discussion, *CommentSliceSource) {
	t.Helper()
	var cs []Comment
	for i := 0; i < 6; i++ {
		cs = append(cs, cm(fmt.Sprintf("l%d", i), "", discLongBody))
	}
	d, src := newTestDiscussion(t, cs...)
	d.SetModes([]DiscussionMode{
		{Key: "note", Label: "Note", Placeholder: "Write a note…", SubmitLabel: "Add note", Tinted: true, WithAudience: true},
		{Key: "email", Label: "Email", Placeholder: "Write an email…", SubmitLabel: "Send email", WithRecipients: true, Unavailable: "no sender is configured"},
	})
	d.SetFilters([]ComboOption{{Value: "", Label: "All"}, {Value: "notes", Label: "Notes"}, {Value: "email", Label: "Email"}})
	return d, src
}

func layoutDiscussion(d *Discussion, w, h int) {
	d.Measure(render.Constraints{MaxW: w, MaxH: h})
	d.Layout(render.Rect{W: w, H: h})
}

// squeezed reports the first visible widget under (and including) root laid
// out shorter than its own Measure at the width it was given.
func squeezed(root core.Widget) string {
	var bad string
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if bad != "" || !w.Base().IsVisible() {
			return
		}
		b := w.Bounds()
		if need := w.Measure(render.Constraints{MaxW: b.W}).H; b.H < need {
			bad = fmt.Sprintf("%s laid out %d tall, measures %d at width %d", w.Base().ID(), b.H, need, b.W)
			return
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(root)
	return bad
}

func visibleKids(w core.Widget) []core.Widget { return core.VisibleChildren(w.Children()) }

// The reported squeeze: at 758 x 419 main laid the composer out at 131 (its
// mode toggle 12px, its caption 6px). Only the timeline may give up height.
func TestDiscussionPinnedComposerKeepsNaturalHeightAt758x419(t *testing.T) {
	d, _ := newLongDiscussion(t)
	layoutDiscussion(d, 758, 419)
	natural := d.composer.Measure(render.Constraints{MaxW: 758}).H
	t.Logf("composer natural %d, laid out %v", natural, d.composer.Bounds())
	if got := d.composer.Bounds().H; got != natural {
		t.Errorf("composer laid out %d tall, natural %d", got, natural)
	}
	if bad := squeezed(d.composer); bad != "" {
		t.Error(bad)
	}
	if mg := d.modeGroup.Bounds().H; mg < d.modeGroup.Measure(render.Constraints{MaxW: d.modeGroup.Bounds().W}).H {
		t.Errorf("mode toggle squeezed to %d", mg)
	}
}

// Every width 320..900 at stepped heights that always include both ends of
// the range, and every height of the range at the narrow, reported and wide
// widths. (Every width at every height is ~320k layouts, minutes of CI; the
// pins depend on the width alone, so the two sweeps cover the same cases.)
// Under -short the trailing every-height sweep at 900 steps by 7 (sweep
// always checks both minH and 900); the full run keeps every height at 320,
// 758 and 900.
func TestDiscussionAbsorbingTimelineGivesUpHeightAtEverySize(t *testing.T) {
	d, _ := newLongDiscussion(t)
	gap := d.timeline.LayoutEngine().(*layout.VerticalLayout).Spacing // the stack shares the row gap
	wStep, hStep := 1, 48
	if testing.Short() {
		wStep, hStep = 29, 97
	}
	check := func(w, h, barH, compH int) {
		t.Helper()
		layoutDiscussion(d, w, h)
		cb, tb, db := d.composer.Bounds(), d.timeline.Bounds(), d.Bounds()
		if bad := squeezed(d.composer); bad != "" {
			t.Fatalf("%dx%d: %s", w, h, bad)
		}
		if cb.Bottom() != db.Bottom() {
			t.Fatalf("%dx%d: composer bottom %d, discussion bottom %d", w, h, cb.Bottom(), db.Bottom())
		}
		if want := h - barH - compH - 2*gap; tb.H != want {
			t.Fatalf("%dx%d: timeline %d tall, want the remaining %d", w, h, tb.H, want)
		}
		if !d.timeline.ScrollsY() || d.timeline.scroll.maxOffY() <= 0 {
			t.Fatalf("%dx%d: timeline does not scroll (max offset %d)", w, h, d.timeline.scroll.maxOffY())
		}
	}
	sweep := func(w, step int) {
		barH := d.bar.Measure(render.Constraints{MaxW: w}).H
		compH := d.composer.Measure(render.Constraints{MaxW: w}).H
		// The bar and composer at natural height with the two gaps the stack
		// keeps around a zero-height timeline.
		minH := barH + compH + 2*gap
		for h := minH; h < 900; h += step {
			check(w, h, barH, compH)
		}
		check(w, 900, barH, compH)
	}
	for w := 320; w <= 900; w += wStep {
		sweep(w, hStep)
	}
	if testing.Short() {
		sweep(900, 7)
	} else {
		sweep(900, 1)
		sweep(320, 1)
		sweep(758, 1)
	}
}

func TestDiscussionDefaultsToAbsorbingOverflow(t *testing.T) {
	d := NewDiscussion("d")
	if d.OverflowY != OverflowAuto {
		t.Errorf("OverflowY = %v, want OverflowAuto", d.OverflowY)
	}
}

func TestDiscussionOverflowYIsACatalogFieldThatRoundTrips(t *testing.T) {
	fs, ok := catalog.FieldSpecFor("Discussion", "OverflowY")
	if !ok {
		t.Fatal("Discussion registers no OverflowY field")
	}
	// Discussion offers the CSS-style modes, not Container's Default.
	if fs.Type != catalog.FieldEnum || fs.Default != OverflowAuto || !reflect.DeepEqual(fs.Options, overflowOptions) {
		t.Errorf("OverflowY spec = %+v, want an enum over overflowOptions defaulting to Auto", fs)
	}
	installChatTheme(t)
	d := NewDiscussion("d")
	s, ok := catalog.EncodeFieldValue(fs, OverflowVisible)
	if !ok || s != "Visible" {
		t.Fatalf("encode = %q %v", s, ok)
	}
	v, err := catalog.DecodeFieldValue(fs, s)
	if err != nil {
		t.Fatal(err)
	}
	fs.Set(d, v)
	if d.OverflowY != OverflowVisible || fs.Get(d) != OverflowVisible {
		t.Errorf("after Set: field %v, Get %v", d.OverflowY, fs.Get(d))
	}
}

// visibleHeight is the Visible content height computed part by part.
func visibleHeight(d *Discussion, w int) int {
	gap := d.LayoutEngine().(*layout.VerticalLayout).Spacing
	rowGap := d.timeline.LayoutEngine().(*layout.VerticalLayout).Spacing
	h := 0
	for i, ch := range visibleKids(d) {
		if i > 0 {
			h += gap
		}
		if ch == core.Widget(d.timeline) {
			for j, row := range visibleKids(d.timeline) {
				if j > 0 {
					h += rowGap
				}
				h += row.Measure(render.Constraints{MaxW: w}).H
			}
			continue
		}
		h += ch.Measure(render.Constraints{MaxW: w}).H
	}
	return h
}

func TestDiscussionVisibleTakesItsContentHeight(t *testing.T) {
	d, _ := newLongDiscussion(t)
	d.OverflowY = OverflowVisible
	for _, w := range []int{320, 500, 758, 900} {
		sz := d.Measure(render.Constraints{MaxW: w, MaxH: 300})
		want := visibleHeight(d, w)
		if sz.H != want {
			t.Fatalf("width %d: Measure H %d, want content %d", w, sz.H, want)
		}
		d.Layout(render.Rect{W: w, H: sz.H})
		if d.timeline.ScrollsY() {
			t.Errorf("width %d: timeline scrolls", w)
		}
		db := d.Bounds()
		for _, row := range visibleKids(d.timeline) {
			if rb := row.Bounds(); rb.Y < db.Y || rb.Bottom() > db.Bottom() {
				t.Errorf("width %d: row %s %v outside %v", w, row.Base().ID(), rb, db)
			}
		}
		kids := visibleKids(d)
		if last := kids[len(kids)-1]; last != core.Widget(d.composer) {
			t.Errorf("width %d: last part is %s", w, last.Base().ID())
		}
		if cb := d.composer.Bounds(); cb.Bottom() != db.Bottom() {
			t.Errorf("width %d: composer bottom %d, discussion bottom %d", w, cb.Bottom(), db.Bottom())
		}
		if bad := squeezed(d); bad != "" {
			t.Errorf("width %d: %s", w, bad)
		}
	}
}

// newScrollHost mounts d in a scrolling Container on a page, as a host
// page column does.
func newScrollHost(d *Discussion) *Container {
	host := NewContainer("host")
	host.SetLayout(layout.NewVerticalLayout(0))
	host.OverflowY = OverflowAuto
	host.AddChild(d)
	page := core.NewBaseWidget("page")
	page.AddChild(host)
	return host
}

func TestDiscussionVisibleInAScrollingHostLeavesTheScrollToTheHost(t *testing.T) {
	d, _ := newLongDiscussion(t)
	d.OverflowY = OverflowVisible
	host := newScrollHost(d)
	host.Layout(render.Rect{W: 600, H: 400})
	if host.scroll.maxOffY() <= 0 {
		t.Fatal("host has no scroll range")
	}
	rowGap := d.timeline.LayoutEngine().(*layout.VerticalLayout).Spacing
	rows := 0
	for i, row := range visibleKids(d.timeline) {
		if i > 0 {
			rows += rowGap
		}
		rows += row.Bounds().H
	}
	if got := d.timeline.Bounds().H; got != rows {
		t.Errorf("timeline %d tall, rows %d", got, rows)
	}
	if d.timeline.ScrollsY() {
		t.Error("timeline scrolls inside a scrolling host")
	}
}

func TestDiscussionComposerGapMatchesTheRowGap(t *testing.T) {
	for _, ov := range []Overflow{OverflowAuto, OverflowVisible} {
		d, _ := newLongDiscussion(t)
		d.OverflowY = ov
		layoutDiscussion(d, 600, 500)
		d.timeline.ScrollTo(0, 1<<30)
		rows := visibleKids(d.timeline)
		between := rows[1].Bounds().Y - rows[0].Bounds().Bottom()
		last := rows[len(rows)-1].Bounds()
		if got := d.composer.Bounds().Y - last.Bottom(); got != between {
			t.Errorf("overflow %v: composer gap %d, row gap %d", ov, got, between)
		}
		if between != theme.Active().Tokens.Space(3) {
			t.Errorf("row gap %d, want Space(3)", between)
		}
		parts := visibleKids(d.composer)
		for i := 1; i < len(parts); i++ {
			if g := parts[i].Bounds().Y - parts[i-1].Bounds().Bottom(); g != theme.Active().Tokens.Space(2) {
				t.Errorf("composer gap %s→%s = %d, want Space(2)", parts[i-1].Base().ID(), parts[i].Base().ID(), g)
			}
		}
	}
}

func TestDiscussionComposerPartsKeepTheirIDsAndOrder(t *testing.T) {
	d, _ := newLongDiscussion(t)
	wantIDs(t, "discussion", d, "disc.thread-bar", "disc.timeline", "disc.empty", "disc.loading", "disc.error", "disc.comment-composer")
	wantIDs(t, "composer", d.composer, "disc.composer-mode", "disc.composer-mode-note", "disc.composer-audience",
		"disc.composer-recipients", "disc.composer-recipients-cc", "disc.composer-text", "disc.composer-staged", "disc.composer-actions")
}

func TestDiscussionInlineReplyIsNotSqueezed(t *testing.T) {
	for _, ov := range []Overflow{OverflowAuto, OverflowVisible} {
		d, _ := newLongDiscussion(t)
		d.OverflowY = ov
		click(d.find("l5", "row-reply"))
		layoutDiscussion(d, 600, 500)
		inline := core.FindByID(d, d.rowPart("l5", "inline"))
		if inline == nil {
			t.Fatal("no inline reply box")
		}
		if bad := squeezed(inline); bad != "" {
			t.Errorf("overflow %v: %s", ov, bad)
		}
	}
}

func inViewport(c *Container, b render.Rect) bool {
	vp := c.scroll.viewport
	return b.Y >= vp.Y && b.Bottom() <= vp.Bottom()
}

func TestDiscussionSetTargetRevealsThroughEveryScrollingAncestor(t *testing.T) {
	for _, ov := range []Overflow{OverflowAuto, OverflowVisible} {
		d, _ := newTestDiscussion(t, manyComments(14)...)
		d.OverflowY = ov
		if ov.absorbs() {
			d.SetFixedSize(0, 400)
		}
		host := NewContainer("host")
		host.SetLayout(layout.NewVerticalLayout(0))
		host.OverflowY = OverflowAuto
		above := core.NewBaseWidget("above")
		above.SetFixedSize(0, 900)
		host.AddChild(above)
		host.AddChild(d)
		core.NewBaseWidget("page").AddChild(host)
		r := render.Rect{W: 500, H: 300}
		host.Layout(r)
		d.SetTarget("c12")
		host.Layout(r)
		row := d.find("c12", "comment-row")
		if ov.absorbs() && !inViewport(d.timeline, row.Bounds()) {
			t.Errorf("overflow %v: row %v outside the timeline viewport %v", ov, row.Bounds(), d.timeline.scroll.viewport)
		}
		if !inViewport(host, row.Bounds()) {
			t.Errorf("overflow %v: row %v outside the host viewport %v", ov, row.Bounds(), host.scroll.viewport)
		}
	}
}

func TestDiscussionSetTargetWaitsForTheRow(t *testing.T) {
	d, src := newTestDiscussion(t, manyComments(14)...)
	d.OverflowY = OverflowVisible
	host := newScrollHost(d)
	r := render.Rect{W: 500, H: 300}
	host.Layout(r)
	d.SetTarget("late")
	host.Layout(r)
	if _, y := host.ScrollOffset(); y != 0 {
		t.Fatalf("host scrolled to a missing row: %d", y)
	}
	src.Append(cm("late", "", "arrives after the deep link"))
	host.Layout(r)
	if !inViewport(host, d.find("late", "comment-row").Bounds()) {
		t.Error("the row that arrived later was not revealed")
	}
}

func TestDiscussionVisibleFollowsNewestThroughTheHost(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	d := NewDiscussion("disc")
	d.OverflowY = OverflowVisible
	host := newScrollHost(d)
	r := render.Rect{W: 500, H: 300}
	host.Layout(r)
	src := &CommentSliceSource{Items: manyComments(12)}
	d.SetSource(src)
	host.Layout(r)
	if _, y := host.ScrollOffset(); y != 0 {
		t.Fatalf("first load moved the host to %d", y)
	}

	// At the top the composer is out of view: an append leaves the offset.
	src.Append(cm("new1", "", "x"))
	host.Layout(r)
	if _, y := host.ScrollOffset(); y != 0 {
		t.Errorf("append at the top moved the host to %d", y)
	}

	// Composer in view: an append keeps it in view.
	host.ScrollTo(0, 1<<30)
	if !inViewport(host, d.composer.Bounds()) {
		t.Fatal("composer not in view at the host's end")
	}
	src.Append(cm("new2", "", "line one\nline two\nline three"))
	host.Layout(r)
	if !inViewport(host, d.composer.Bounds()) {
		t.Errorf("composer %v left the host viewport %v", d.composer.Bounds(), host.scroll.viewport)
	}
}

// The count beside the filters is read in full: it wraps where the bar has no room
// for it, and its middle is the filters' middle.
func TestDiscussionCountFitsBesideTheFilters(t *testing.T) {
	d, _ := newLongDiscussion(t)
	for _, w := range []int{260, 300, 380, 800} {
		layoutDiscussion(d, w, 900)
		bar, count, filter := d.count.Parent().Bounds(), d.count.Bounds(), d.filterBtn.Bounds()
		if count.X+count.W > bar.X+bar.W {
			t.Errorf("at %d the count %+v leaves its bar %+v", w, count, bar)
		}
		if need := d.count.Measure(render.Constraints{MaxW: count.W}); need.H > count.H || need.W > count.W {
			t.Errorf("at %d the count needs %+v and has %+v", w, need, count)
		}
		if off := (2*count.Y + count.H) - (2*filter.Y + filter.H); off < -2 || off > 2 {
			t.Errorf("at %d the count %+v is not level with the filters %+v", w, count, filter)
		}
	}
}
