package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestTimelineSetEventsBuildsRows(t *testing.T) {
	tl := NewTimeline("tl")
	tl.SetEvents([]TimelineEvent{
		{ID: "c1", Actor: "Ada Lovelace", Title: "Commented", Body: "Looking into it.", Kind: TimelineComment},
		{ID: "t1", Actor: "System", Title: "Open → In Progress", Kind: TimelineTransition},
	})
	if tl.Count() != 2 {
		t.Fatalf("Count() = %d, want 2", tl.Count())
	}
	if len(tl.Children()) != 2 {
		t.Fatalf("children = %d, want one row per event", len(tl.Children()))
	}
	got := tl.Events()
	if len(got) != 2 || got[0].ID != "c1" || got[1].ID != "t1" {
		t.Fatalf("Events() round-trip = %+v", got)
	}
}

func TestTimelineAppendAndClear(t *testing.T) {
	tl := NewTimeline("tl")
	tl.AppendEvent(TimelineEvent{ID: "a", Actor: "AK", Body: "hi"})
	if tl.Count() != 1 || len(tl.Children()) != 1 {
		t.Fatalf("after append: count=%d children=%d, want 1/1", tl.Count(), len(tl.Children()))
	}
	tl.Clear()
	if tl.Count() != 0 || len(tl.Children()) != 0 {
		t.Fatalf("after clear: count=%d children=%d, want 0/0", tl.Count(), len(tl.Children()))
	}
}
func TestTimelineInitials(t *testing.T) {
	if timelineInitials("Ada Lovelace") != "AL" {
		t.Errorf("initials = %q, want AL", timelineInitials("Ada Lovelace"))
	}
	if timelineInitials("madonna") != "m" {
		t.Errorf("initials = %q, want m", timelineInitials("madonna"))
	}
}

// TestTimelineSetEventsTwiceReplacesRows guards the live-slice rebuild:
// re-setting events must replace rows, never accumulate them.
func TestTimelineSetEventsTwiceReplacesRows(t *testing.T) {
	tl := NewTimeline("tl")
	evs := []TimelineEvent{
		{ID: "a", Actor: "Ada", Title: "One"},
		{ID: "b", Actor: "Bob", Title: "Two"},
	}
	tl.SetEvents(evs)
	tl.SetEvents(evs)
	if tl.Count() != 2 || len(tl.Children()) != 2 {
		t.Fatalf("after re-set: count=%d children=%d, want 2/2", tl.Count(), len(tl.Children()))
	}
}

// TestTimelineDotKeepsItsDiameterInATallRow pins the cross-axis fix: an event
// row is a horizontal layout, whose default AlignStretch used to stretch the
// dot Avatar to the row's full height whenever the body column was taller.
// The row now sets AlignStart, so the dot keeps its measured diameter.
func TestTimelineDotKeepsItsDiameterInATallRow(t *testing.T) {
	body := "A wrapped body long enough to fold across several lines when the timeline column is quite narrow."
	for _, tc := range []struct {
		name string
		dot  theme.DimValue
		want int
	}{{
		name: "default",
		want: 24,
	}, {
		name: "40px",
		dot:  theme.DimValue{Literal: 40},
		want: 40,
	}} {
		t.Run(tc.name, func(t *testing.T) {
			tl := NewTimeline("tl")
			tl.SetEvents([]TimelineEvent{
				{ID: "c1", Actor: "Priya Raman", Title: "Commented", Body: body, Kind: TimelineComment},
			})
			if !tc.dot.IsZero() {
				tl.SetDotSize(tc.dot)
			}
			sz := tl.Measure(render.Constraints{MaxW: 300, MaxH: 1000})
			tl.Layout(render.Rect{X: 0, Y: 0, W: 300, H: sz.H})
			row := tl.Children()[0].(*Container)
			dot := row.Children()[0].(*Avatar)
			db := dot.Bounds()
			if db.W != tc.want || db.H != tc.want {
				t.Fatalf("dot bounds = %+v, want %dx%d (diameter %d)", db, tc.want, tc.want, tl.effDotSize())
			}
			if db.W != tl.effDotSize() || db.H != tl.effDotSize() {
				t.Fatalf("dot bounds = %+v, want W == H == effDotSize() = %d", db, tl.effDotSize())
			}
			if row.Bounds().H <= db.H {
				t.Fatalf("row height %d must exceed the dot's %d to exercise a tall row", row.Bounds().H, db.H)
			}
		})
	}
}

// TestTimelineDotTopAlignsWithFirstTextLine pins the AlignStart position: the
// dot sits at the top of the row, level with the first text line, instead of
// centred against the wrapped body.
func TestTimelineDotTopAlignsWithFirstTextLine(t *testing.T) {
	body := "A wrapped body long enough to fold across several lines when the timeline column is quite narrow."
	tl := NewTimeline("tl")
	tl.SetEvents([]TimelineEvent{
		{ID: "c1", Actor: "Priya Raman", Title: "Commented", Body: body, Kind: TimelineComment},
	})
	sz := tl.Measure(render.Constraints{MaxW: 300, MaxH: 1000})
	tl.Layout(render.Rect{X: 0, Y: 0, W: 300, H: sz.H})
	row := tl.Children()[0].(*Container)
	dot := row.Children()[0].(*Avatar)
	bodyCol := row.Children()[1].(*Container)
	if dot.Bounds().Y != bodyCol.Bounds().Y {
		t.Fatalf("dot Y = %d, want the body Y = %d", dot.Bounds().Y, bodyCol.Bounds().Y)
	}
}

// installTimelineTheme installs the minimal tokens the timeline rows read.
// The themes package blank-imports inputs for catalog registration, so an
// internal inputs test can't import themes; SpacingBase 4 matches Light's grid.
func installTimelineTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestTimelineRowsHugContent verifies that plain row containers measure
// exactly their content height (no stretch padding) and that consecutive
// row pitch equals the previous row's content height plus the variant gap.
func TestTimelineRowsHugContent(t *testing.T) {
	installTimelineTheme(t)

	tok := theme.Active().Tokens
	gapPx := tok.Space(theme.GapUnitTight)

	// three events: 3-line (Actor+Title+Body), 2-line, 2-line. The body text
	// is short enough to hold on a single line at the test width.
	evs := []TimelineEvent{
		{ID: "a", Actor: "Alice", Title: "Created", Body: "One short body."},
		{ID: "b", Actor: "Bob", Title: "Commented"},
		{ID: "c", Actor: "Carol", Title: "Closed"},
	}
	tl := NewTimeline("tl")
	tl.SetVariant(TimelineCompact)
	tl.SetEvents(evs)
	sz := tl.Measure(render.Constraints{MaxW: 300, MaxH: 1000})
	tl.Layout(render.Rect{X: 0, Y: 0, W: 300, H: sz.H})

	// Each non-empty field is one 16px text line in the body column.
	const bodyLineH = 16
	wantBodyH := make([]int, len(evs))
	for i, ev := range evs {
		lines := 0
		if ev.Actor != "" {
			lines++
		}
		if ev.Title != "" {
			lines++
		}
		if ev.Body != "" {
			lines++
		}
		wantBodyH[i] = lines * bodyLineH
	}

	for i := range evs {
		row := tl.Children()[i].(*Container)
		body := row.Children()[1].(*Container)
		wantRowH := wantBodyH[i] // the body column is the tall child in every event here
		if row.Bounds().H != wantRowH {
			t.Errorf("row[%d].H = %d, want %d", i, row.Bounds().H, wantRowH)
		}
		if body.Bounds().H != wantBodyH[i] {
			t.Errorf("body[%d].H = %d, want %d", i, body.Bounds().H, wantBodyH[i])
		}
		// The first body Label starts at the row's top (AlignStart, no padding).
		firstLabel := body.Children()[0].(*Label)
		if firstLabel.Bounds().Y != row.Bounds().Y {
			t.Errorf("row[%d] first label Y = %d, want the row's top Y = %d",
				i, firstLabel.Bounds().Y, row.Bounds().Y)
		}
		if i > 0 {
			prevRow := tl.Children()[i-1].(*Container)
			pitch := row.Bounds().Y - prevRow.Bounds().Y
			wantPitch := wantBodyH[i-1] + gapPx
			if pitch != wantPitch {
				t.Errorf("row[%d] pitch = %d, want %d (prev rowH %d + gap %d)",
					i, pitch, wantPitch, wantBodyH[i-1], gapPx)
			}
		}
	}
}

// TestTimelineComfortableGap verifies the exact height difference between
// Compact and Comfortable for the same two 2-line events.
func TestTimelineComfortableGap(t *testing.T) {
	installTimelineTheme(t)

	tok := theme.Active().Tokens
	compactGap := tok.Space(theme.GapUnitTight)
	comfortableGap := tok.Space(theme.GapUnitDefault)

	evs := []TimelineEvent{
		{ID: "a", Actor: "A", Body: "a"},
		{ID: "b", Actor: "B", Body: "b"},
	}

	// Compact: 2 × 32 + 4 = 68
	tlC := NewTimeline("tlC")
	tlC.SetVariant(TimelineCompact)
	tlC.SetEvents(evs)
	szC := tlC.Measure(render.Constraints{MaxW: 300, MaxH: 1000})
	tlC.Layout(render.Rect{X: 0, Y: 0, W: 300, H: szC.H})
	wantC := 2*16*2 + compactGap // 68
	if szC.H != wantC {
		t.Fatalf("Compact height = %d, want %d", szC.H, wantC)
	}

	// Comfortable: 2 × 32 + 8 = 72
	tlF := NewTimeline("tlF")
	tlF.SetVariant(TimelineComfortable)
	tlF.SetEvents(evs)
	szF := tlF.Measure(render.Constraints{MaxW: 300, MaxH: 1000})
	tlF.Layout(render.Rect{X: 0, Y: 0, W: 300, H: szF.H})
	wantF := 2*16*2 + comfortableGap // 72
	if szF.H != wantF {
		t.Fatalf("Comfortable height = %d, want %d", szF.H, wantF)
	}
}

// TestTimelineRowsPaintNoFill verifies that plain row containers have zero
// fill and zero padding, and the same for body containers.
func TestTimelineRowsPaintNoFill(t *testing.T) {
	installTimelineTheme(t)

	tl := NewTimeline("tl")
	tl.SetVariant(TimelineComfortable)
	tl.SetEvents([]TimelineEvent{
		{ID: "x", Actor: "X", Title: "X"},
	})
	sz := tl.Measure(render.Constraints{MaxW: 300, MaxH: 1000})
	tl.Layout(render.Rect{X: 0, Y: 0, W: 300, H: sz.H})
	row := tl.Children()[0].(*Container)

	// Plain containers should return zero-alpha fill.
	fill := row.EffectiveFill()
	if fill.A != 0 {
		t.Fatalf("plain row fill alpha = %d, want 0", fill.A)
	}

	// Plain containers should return zero padding.
	pad := row.EffectivePadding()
	if pad.Left != 0 || pad.Top != 0 || pad.Right != 0 || pad.Bottom != 0 {
		t.Fatalf("plain row padding = %+v, want zero", pad)
	}

	// Body container also Plain — same checks.
	body := row.Children()[1].(*Container)
	bfill := body.EffectiveFill()
	if bfill.A != 0 {
		t.Fatalf("plain body fill alpha = %d, want 0", bfill.A)
	}
	bpad := body.EffectivePadding()
	if bpad.Left != 0 || bpad.Top != 0 || bpad.Right != 0 || bpad.Bottom != 0 {
		t.Fatalf("plain body padding = %+v, want zero", bpad)
	}
}

// TestTimelineRowPitchMatchesVariantGap is the regression guard for the plain
// row fix: a Compact feed of two 2-line events measures exactly
// 2×32 + Space(GapUnitTight) = 68 — 196 before rows became Plain containers
// (the Filled default padding inflated every row). Row pitch is the previous
// row's content height plus the Compact gap.
func TestTimelineRowPitchMatchesVariantGap(t *testing.T) {
	installTimelineTheme(t)

	tok := theme.Active().Tokens
	gap := tok.Space(theme.GapUnitTight)

	tl := NewTimeline("tl")
	tl.SetVariant(TimelineCompact)
	tl.SetEvents([]TimelineEvent{
		{ID: "a", Actor: "A", Body: "a"},
		{ID: "b", Actor: "B", Body: "b"},
	})
	sz := tl.Measure(render.Constraints{MaxW: 300, MaxH: 1000})
	tl.Layout(render.Rect{X: 0, Y: 0, W: 300, H: sz.H})

	children := tl.Children()
	if len(children) < 2 {
		t.Fatalf("need at least 2 rows, got %d", len(children))
	}
	row0 := children[0].(*Container)
	row1 := children[1].(*Container)

	// Both rows have 2 lines → content height 2 × 16 = 32, rowH = max(32, 24) = 32.
	const rowH = 32
	pitch := row1.Bounds().Y - row0.Bounds().Y
	if pitch != rowH+gap {
		t.Fatalf("row pitch = %d, want %d (rowH 32 + gap %d)", pitch, rowH+gap, gap)
	}

	wantTotal := 2*rowH + gap // 2×32 + 4 = 68
	if sz.H != wantTotal {
		t.Fatalf("timeline height = %d, want %d (2×32 + Space(GapUnitTight))", sz.H, wantTotal)
	}
}
