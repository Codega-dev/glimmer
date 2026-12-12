package datetime

import (
	"fmt"
	"github.com/ricochet2200/glimmer/clock"
	"image"
	"image/color"
	"strconv"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// CalendarView selects which sub-view the Calendar is showing. The
// header label toggles between them when Views contains more than one.
type CalendarView int

const (
	ViewDay   CalendarView = iota // 7x6 day grid
	ViewMonth                     // 4x3 month grid
	ViewYear                      // scrolling year grid
)

// CalendarVariant is an alias for CalendarView, kept so the Calendar family
// has its own Variant vocabulary while sharing the single sub-view scale
// (Day / Month / Year). Same pattern as CheckboxSize = SelectableSize: an
// identical type, so View* names keep compiling wherever they are used
// today. Fronted by the Variant()/SetVariant() pair below, which delegate
// to the long-standing View()/SetView() pair — a Variant *field* would
// collide with the method and duplicate the live view state.
type CalendarVariant = CalendarView

// Calendar is the MUI X DateCalendar / MonthCalendar / YearCalendar
// equivalent — a single composable widget that swaps between day /
// month / year views via its header label or via Views + OpenTo.
//
// Variants supported (mirrors https://mui.com/x/react-date-pickers/date-calendar/):
//   - Views — any subset of {ViewDay, ViewMonth, ViewYear}; default
//     [ViewDay, ViewMonth, ViewYear].
//   - OpenTo — which view to render on first show; default ViewDay.
//   - Variant()/SetVariant() — the View()/SetView() pair under the
//     framework's Variant name (CalendarVariant = CalendarView).
//   - DisplayWeekNumber — adds an ISO-week-number column on the left.
//   - FixedWeekRows — pad short months to a fixed row count (6 by
//     default) so the grid never reflows between months.
//   - Embedded [Constraints] — Min, Max, DisablePast, DisableFuture,
//     ShouldDisableDay/Month/Year.
//   - Decorations — DayDecorationMap keyed by [DayKey].
//
// **invariant:** selected is the authoritative selection. Each entry
// is normalised through [DateOnly] before being stored; comparisons
// against the displayed grid happen through [DateEqual] so two values
// representing the same calendar day collapse to one cell highlight.
//
// **invariant:** the displayed month / year is held in display and
// always stays within [year-9999, year+9999] regardless of how many
// prev/next clicks fire. The bound is wide enough that no realistic
// app sees the clamp; it exists so time.Date arithmetic doesn't
// overflow on a pathological hold-the-chevron-down test.
type Calendar struct {
	*core.BaseWidget

	// Views controls which sub-views are reachable via the header
	// toggle. Order is significant: the toggle cycles through Views in
	// the listed order. Empty Views falls back to [ViewDay, ViewMonth,
	// ViewYear].
	Views []CalendarView

	// OpenTo picks the initial view. Defaults to ViewDay; clamped to
	// ViewDay when not present in Views.
	OpenTo CalendarView

	// DisplayWeekNumber adds an ISO-week-number column to the left of
	// the day grid. Header column shows "Wk".
	DisplayWeekNumber bool

	// FixedWeekRows is the minimum number of week rows in the day grid.
	// Default 6 — keeps the grid height stable across months. Set to 0
	// to let short months collapse (5 rows for February in non-leap
	// non-aligned years).
	FixedWeekRows int

	// Constraints embeds the typed validation rules. Disabled days
	// render with the Material 3 disabled tone and ignore clicks.
	Constraints

	// Decorations supplies per-day badges / dots / tooltips. Keys must
	// come from [DayKey]. Nil is fine.
	Decorations DayDecorationMap

	// Selected holds the picked dates. Internally normalised through
	// [DateOnly]. Cleared on Today click; appended-to on day click.
	// Range pickers populate two entries.
	selected []time.Time

	// RangeMode turns the calendar into a range picker. First click
	// sets rangeStart; second click sets rangeEnd; third click starts
	// over with a new rangeStart. The cell-highlight reads
	// [rangeStart, rangeEnd] inclusive once both are set, with a
	// lighter tint for in-range cells.
	RangeMode bool

	rangeStart, rangeEnd time.Time
	rangeChanged         core.Publisher[Range]

	// changed publishes the just-clicked date. Single-pick widgets
	// listen and overwrite the previous value; multi-pick / range
	// widgets keep their own selection list and decide what to do.
	changed core.Publisher[time.Time]

	// display is the month being shown (year + month matter; day is
	// always 1).
	display time.Time

	// view tracks the currently rendered sub-view. Initialised from
	// OpenTo on first Layout.
	view       CalendarView
	viewSynced bool

	// View-switch animation. animFrac eases from 0 → 1 over
	// MotionDurationMedium when view changes; the previous view fades
	// out while the new one fades in.
	animFrac     float64
	animFromView CalendarView
	animActive   bool

	// Hover / hot state for the day grid. -1 when nothing is hovered.
	hoverIndex int

	// hoverHeaderToggle / hoverPrev / hoverNext track header chrome
	// hover for state-layer overlays.
	hoverPrev, hoverNext, hoverHeader bool

	// hosted, when set by the pickerShell that hosts this calendar as its body,
	// overrides the surface's uniform corner rounding with independent top /
	// bottom radii — so the calendar squares the edge meeting the toolbar and
	// rounds only the composite's outer edge, fusing into one card. Zero value =
	// standalone: the surface rounds all four corners from Shape.
	hosted             bool
	hostTopR, hostBotR int
}

// NewCalendar constructs a Calendar with Views = [ViewDay] only,
// OpenTo Day, FixedWeekRows 6, displaying the current month in
// time.Local. Month and Year sub-views are still supported — opt in by
// setting Views explicitly (Views = []CalendarView{ViewDay, ViewMonth,
// ViewYear}) for a MUI-style date-of-birth picker. They're off by
// default because the day grid is the only view most apps need and the
// header-label cycle adds confusing UX when there's only one
// destination.
func NewCalendar(id string) *Calendar {
	c := &Calendar{
		BaseWidget:    core.NewBaseWidget(id),
		Views:         []CalendarView{ViewDay},
		OpenTo:        ViewDay,
		FixedWeekRows: 6,
		display:       firstOfMonth(clock.Now()),
		hoverIndex:    -1,
	}
	c.SetSelf(c)
	c.Focusable = true
	c.OnMouseDown = c.handleMouseDown
	c.OnMouseMove = c.handleMouseMove
	c.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered {
			c.hoverIndex = -1
			c.hoverPrev, c.hoverNext, c.hoverHeader = false, false, false
			c.RepaintSelf()
		}
	}
	c.OnKeyDown = c.handleKeyDown
	return c
}

// SetDisplay jumps the calendar to the month containing t (day part
// ignored). Triggers a repaint.
func (c *Calendar) SetDisplay(t time.Time) {
	c.display = firstOfMonth(t)
	c.RepaintSelf()
}

// Display reports the first-day-of-the-displayed-month for the
// current grid.
func (c *Calendar) Display() time.Time { return c.display }

// SetView changes the current sub-view and starts the cross-fade
// animation. Has no effect when v is already current.
func (c *Calendar) SetView(v CalendarView) {
	if v == c.view {
		return
	}
	c.animFromView = c.view
	c.view = v
	c.animActive = true
	c.animFrac = 0
	c.RepaintSelf()
}

// View reports the current sub-view.
func (c *Calendar) View() CalendarView { return c.view }

// Variant returns the current sub-view (Day / Month / Year) under the
// framework's Variant name. Delegates to View — the single source of truth,
// which Layout initialises from OpenTo and the header toggle drives after.
func (c *Calendar) Variant() CalendarVariant { return c.View() }

// SetVariant switches the sub-view under the framework's Variant name.
// Delegates to SetView, so the cross-fade animation and header state follow
// exactly as they do for View callers.
func (c *Calendar) SetVariant(v CalendarVariant) { c.SetView(v) }

// SetSelected replaces the selection set with the supplied dates (each
// stripped to DateOnly before storage).
func (c *Calendar) SetSelected(dates ...time.Time) {
	c.selected = c.selected[:0]
	for _, d := range dates {
		if !d.IsZero() {
			c.selected = append(c.selected, DateOnly(d))
		}
	}
	c.RepaintSelf()
}

// Selected returns the current selection set (defensive copy).
func (c *Calendar) Selected() []time.Time {
	out := make([]time.Time, len(c.selected))
	copy(out, c.selected)
	return out
}

// SubscribeChanged registers fn to be called whenever a day click
// commits a date. Returns an unsubscribe handle.
func (c *Calendar) SubscribeChanged(fn func(time.Time)) func() {
	return c.changed.Subscribe(fn)
}

// SubscribeRangeChanged registers fn for range updates. Fires after
// every endpoint click (half-set ranges are emitted with rangeEnd
// zero), so listeners can paint hover previews if they want.
func (c *Calendar) SubscribeRangeChanged(fn func(Range)) func() {
	return c.rangeChanged.Subscribe(fn)
}

// SetRange replaces the current range. Pass two zero values to clear.
func (c *Calendar) SetRange(start, end time.Time) {
	c.rangeStart, c.rangeEnd = DateOnly(start), DateOnly(end)
	c.RepaintSelf()
}

// Range returns the current range value.
func (c *Calendar) Range() Range {
	return Range{Start: c.rangeStart, End: c.rangeEnd}
}

// ── Layout / measurement ───────────────────────────────────────────────

// Measure returns the calendar's natural size. The day grid is 7
// columns of CalendarCellSize plus the optional Wk column; height is
// the header + day-of-week row + grid rows.
func (c *Calendar) Measure(cs render.Constraints) render.Size {
	t := theme.Active().Tokens
	cell := t.CalendarCellSize
	cols := 7
	if c.DisplayWeekNumber {
		cols++
	}
	rows := c.FixedWeekRows
	if rows <= 0 {
		rows = 6
	}
	w := cell * cols
	h := t.CalendarHeaderHeight + cell + cell*rows
	return c.ClampToHints(render.Size{W: w, H: h}, cs)
}

// Layout assigns bounds and snaps the initial view from OpenTo.
func (c *Calendar) Layout(r render.Rect) {
	c.SetBounds(r)
	if !c.viewSynced {
		c.view = c.OpenTo
		if !c.viewEnabled(c.view) && len(c.Views) > 0 {
			c.view = c.Views[0]
		}
		c.viewSynced = true
	}
}

// Update eases the view-switch animation toward 1.
func (c *Calendar) Update() {
	if !c.animActive {
		return
	}
	dur := theme.Active().Tokens.MotionDurationMedium
	if dur <= 0 {
		dur = 15
	}
	c.animFrac += 1.0 / float64(dur)
	if c.animFrac >= 1.0 {
		c.animFrac = 1.0
		c.animActive = false
	}
	c.RepaintSelf()
}

// setHostedCorners is called by the pickerShell hosting this calendar as its
// body: it pins the surface's top and bottom corner radii so the calendar fuses
// with the toolbar (top edge squared) and the composite's outer edge (bottom
// rounded) into a single card. Package-internal — only the shell coordinates it.
func (c *Calendar) setHostedCorners(topR, botR int) {
	if c.hosted && c.hostTopR == topR && c.hostBotR == botR {
		return
	}
	c.hosted = true
	c.hostTopR, c.hostBotR = topR, botR
	c.RepaintSelf()
}

// ── Drawing ────────────────────────────────────────────────────────────

func (c *Calendar) Draw(s canvas.Surface) {
	c.DrawCachedSelf(s, func(layer canvas.Surface) {
		st := theme.Active().Calendar
		bounds := c.Bounds()
		// Surface paint underneath everything. When hosted in a picker shell the
		// shell pins per-edge radii so the calendar fuses with the toolbar into
		// one card; standalone it rounds all four corners from its Shape.
		if st.Surface != nil {
			if c.hosted {
				fill := color.RGBA{}
				if st.Surface.BackgroundColor != nil {
					fill = *st.Surface.BackgroundColor
				}
				render.DrawRoundedFilledCornersAA(layer, render.Rect{W: bounds.W, H: bounds.H},
					c.hostTopR, c.hostTopR, c.hostBotR, c.hostBotR, fill)
			} else {
				surf := *st.Surface
				surf.BorderRadius = theme.ShapeRadius(c.Shape(), bounds.W, bounds.H)
				render.DrawBackgroundBorder(layer, &surf, render.Rect{W: bounds.W, H: bounds.H})
			}
		}
		c.drawHeader(layer)
		switch c.view {
		case ViewMonth:
			c.drawMonthGrid(layer, c.viewAlpha(ViewMonth))
			if c.animActive {
				c.drawFadingFromView(layer)
			}
		case ViewYear:
			c.drawYearGrid(layer, c.viewAlpha(ViewYear))
			if c.animActive {
				c.drawFadingFromView(layer)
			}
		default:
			c.drawDayOfWeekRow(layer)
			c.drawDayGrid(layer, c.viewAlpha(ViewDay))
			if c.animActive {
				c.drawFadingFromView(layer)
			}
		}
	})
}

// viewAlpha returns the opacity at which v should render given the
// current cross-fade. When the animation is inactive, the current
// view is fully opaque (1.0); during the fade, the destination view
// scales from 0 → 1 as animFrac ramps.
func (c *Calendar) viewAlpha(v CalendarView) float64 {
	if !c.animActive {
		return 1.0
	}
	if v == c.view {
		return c.animFrac
	}
	if v == c.animFromView {
		return 1.0 - c.animFrac
	}
	return 0
}

// drawFadingFromView paints the outgoing view at (1 - animFrac)
// opacity during the cross-fade.
func (c *Calendar) drawFadingFromView(layer canvas.Surface) {
	alpha := 1.0 - c.animFrac
	if alpha <= 0 {
		return
	}
	switch c.animFromView {
	case ViewMonth:
		c.drawMonthGrid(layer, alpha)
	case ViewYear:
		c.drawYearGrid(layer, alpha)
	default:
		c.drawDayOfWeekRow(layer)
		c.drawDayGrid(layer, alpha)
	}
}

func (c *Calendar) drawHeader(layer canvas.Surface) {
	t := theme.Active().Tokens
	headerH := t.CalendarHeaderHeight
	bounds := c.Bounds()
	prevRect, nextRect, labelRect := c.headerRects(bounds.W, headerH)

	// State-layer overlays.
	if c.hoverPrev {
		inputs.DrawHoverOverlay(layer, prevRect)
	}
	if c.hoverNext {
		inputs.DrawHoverOverlay(layer, nextRect)
	}
	if c.hoverHeader {
		inputs.DrawHoverOverlay(layer, labelRect)
	}

	// Label text — month + year, or year-only in year view.
	loc := timefmt.ActiveLocale()
	var label string
	switch c.view {
	case ViewYear:
		label = strconv.Itoa(c.display.Year())
	default:
		label = fmt.Sprintf("%s %d", loc.MonthNames[c.display.Month()-1], c.display.Year())
	}
	fg := t.OnSurface
	// Centered label.
	w := render.MeasureUITextWidth(label)
	x := labelRect.X + (labelRect.W-w)/2
	y := labelRect.Y + (labelRect.H-render.UITextHeight)/2 + render.UITextBaseline
	render.DrawUIText(layer, label, x, y, fg)

	// Chevrons.
	// Full-strength OnSurface so the month-nav chevrons read as tappable
	// controls, not faint decoration.
	chevColor := t.OnSurface
	drawChevronLeft(layer, prevRect, chevColor)
	drawChevronRight(layer, nextRect, chevColor)
}

func (c *Calendar) headerRects(boundsW, headerH int) (prev, next, label render.Rect) {
	t := theme.Active().Tokens
	chev := t.CalendarHeaderHeight // square chevron hit-target
	prev = render.Rect{X: 0, Y: 0, W: chev, H: headerH}
	next = render.Rect{X: boundsW - chev, Y: 0, W: chev, H: headerH}
	label = render.Rect{X: chev, Y: 0, W: boundsW - 2*chev, H: headerH}
	return
}

func (c *Calendar) drawDayOfWeekRow(layer canvas.Surface) {
	t := theme.Active().Tokens
	cell := t.CalendarCellSize
	headerH := t.CalendarHeaderHeight
	loc := timefmt.ActiveLocale()
	fg := t.OnSurfaceVariant
	startCol := 0
	baseY := headerH + (cell-render.UITextHeight)/2 + render.UITextBaseline
	if c.DisplayWeekNumber {
		startCol = 1
		// "Wk" header.
		wk := "Wk"
		w := render.MeasureUITextWidth(wk)
		render.DrawUIText(layer, wk, (cell-w)/2, baseY, fg)
	}
	first := int(loc.FirstDayOfWeek)
	for i := 0; i < 7; i++ {
		wd := (first + i) % 7
		name := loc.WeekdayNamesNarrow[wd]
		w := render.MeasureUITextWidth(name)
		col := startCol + i
		x := col*cell + (cell-w)/2
		render.DrawUIText(layer, name, x, baseY, fg)
	}
}

// drawDayGrid paints the 7-column day grid with selection / today /
// disabled / out-of-month styling. alpha multiplies through every
// painted overlay so the cross-fade reads cleanly.
func (c *Calendar) drawDayGrid(layer canvas.Surface, alpha float64) {
	if alpha <= 0 {
		return
	}
	t := theme.Active()
	tok := t.Tokens
	cell := tok.CalendarCellSize
	headerH := tok.CalendarHeaderHeight
	startCol := 0
	if c.DisplayWeekNumber {
		startCol = 1
	}
	// Layout the grid.
	cells := c.gridCells()
	now := c.todayFor()
	for i, gc := range cells {
		col := startCol + (i % 7)
		row := i / 7
		x := col * cell
		y := headerH + cell + row*cell // skip header + DoW row
		r := render.Rect{X: x, Y: y, W: cell, H: cell}

		// State machine — distinguishes range-start / range-end /
		// range-mid so the in-range strip can flow continuously under the
		// endpoint circles in MUI's pattern.
		//
		// cellPad keeps the endpoint circle inside its cell: one grid unit
		// (a 4px inset has no role name, so it stays Space(1)).
		cellPad := tok.Space(1)
		rangeFull := c.RangeMode && !c.rangeStart.IsZero() && !c.rangeEnd.IsZero()
		isRangeStart := c.RangeMode && rangeFull && DateEqual(gc.date, c.rangeStart) && !DateEqual(c.rangeStart, c.rangeEnd)
		isRangeEnd := c.RangeMode && rangeFull && DateEqual(gc.date, c.rangeEnd) && !DateEqual(c.rangeStart, c.rangeEnd)
		isRangeMid := rangeFull && DateLess(c.rangeStart, gc.date) && DateLess(gc.date, c.rangeEnd)
		isRangeEndpoint := c.RangeMode && (DateEqual(gc.date, c.rangeStart) || DateEqual(gc.date, c.rangeEnd))
		isSelected := isRangeEndpoint || c.isSelected(gc.date)
		isToday := DateEqual(gc.date, now)

		// In-range strip: flows under the endpoint circles. For mid
		// cells the strip spans the full cell width so adjacent
		// stripes touch; for start/end cells it covers only the half
		// adjacent to the rest of the range so the cell's other half
		// stays bare (the circle, painted next, covers the centre).
		if isRangeMid || isRangeStart || isRangeEnd {
			stripX := r.X
			stripW := r.W
			switch {
			case isRangeStart:
				stripX = r.X + r.W/2
				stripW = r.W - r.W/2
			case isRangeEnd:
				stripW = r.W / 2
			}
			// Full cell height (not the cellPad inset) so the range track on
			// adjacent week rows abuts into one continuous ribbon; the endpoint
			// circle below still insets by cellPad and sits inside it like a
			// knob on a rail.
			strip := render.Rect{X: stripX, Y: r.Y, W: stripW, H: r.H}
			if st := t.Calendar.DayInRange; st != nil {
				render.DrawBackgroundBorder(layer, st, strip)
			}
		}

		// Circle highlight at the cell centre for selected and
		// range-endpoint cells. The Pill role resolves to min(W,H)/2,
		// yielding a true circle when the hl rect is square.
		hl := render.Rect{X: r.X + cellPad, Y: r.Y + cellPad, W: r.W - 2*cellPad, H: r.H - 2*cellPad}
		if !gc.disabled && isSelected {
			if st := t.Calendar.DaySelected; st != nil {
				sel := *st
				sel.BorderRadius = theme.ShapeRadius(render.Pill, hl.W, hl.H)
				render.DrawBackgroundBorder(layer, &sel, hl)
			}
		}

		// Today ring — AA circle outline at the cell center, drawn
		// AFTER any selected fill (so the ring sits over the fill when
		// the selected date is also today, matching MUI). Inset 6dp,
		// stroke 2dp for a confident affordance that reads at all
		// densities.
		if isToday && !isSelected {
			ringR := float64(cell)/2 - 6
			ringCx := float64(r.X) + float64(cell)/2
			ringCy := float64(r.Y) + float64(cell)/2
			ringCol := tok.Primary
			if st := t.Calendar.DayToday; st != nil && st.BorderColor != nil {
				ringCol = *st.BorderColor
			}
			render.DrawCircleOutline(layer, ringCx, ringCy, ringR, 2, ringCol)
		}

		// Hover state-layer.
		if c.hoverIndex == i && !isSelected && !gc.disabled {
			inputs.DrawHoverOverlay(layer, hl)
		}

		// Foreground tone for the day number.
		fg := tok.OnSurface
		switch {
		case gc.disabled:
			fg = inputs.WithOpacity(tok.OnSurface, inputs.DisabledContentOpacity)
		case gc.outOfMonth:
			// Readable muted tone, not the fainter disabled tone, so the grid
			// rectangle stays intact and the two states read differently.
			fg = tok.OnSurfaceVariant
			if st := t.Calendar.DayOutOfMonth; st != nil && st.TextColor != nil {
				fg = *st.TextColor
			}
		case isSelected:
			fg = tok.OnPrimary
			if st := t.Calendar.DaySelected; st != nil && st.TextColor != nil {
				fg = *st.TextColor
			}
		case isToday:
			fg = tok.Primary
		}

		// Day number — centered both axes (MUI day-cell convention).
		// DrawUIText takes a baseline Y, so the visual midline of the
		// glyph lands at the cell centre via the standard top-Y +
		// UITextBaseline math.
		txt := smallInt(gc.date.Day())
		w := render.MeasureUITextWidth(txt)
		tx := r.X + (cell-w)/2
		ty := r.Y + (cell-render.UITextHeight)/2 + render.UITextBaseline
		render.DrawUIText(layer, txt, tx, ty, fg)

		// Decoration overlays. Dot and badge share the same top-right
		// anchor so cells with a binary "has events" dot read the same
		// spatial position as cells with a numeric count — the eye
		// learns to scan one column. The badge dimensions and right
		// padding are factored into shared locals so the two
		// decorations stay in lock-step.
		if dec, ok := c.Decorations[DayKey(gc.date)]; ok {
			const (
				badgeW = 16
				badgeH = 14
			)
			// badgePadR is the right inset of the badge from the cell
			// edge: half a grid unit (2px has no role name).
			badgePadR := tok.Space(0.5)
			bx := r.X + cell - badgeW - badgePadR
			by := r.Y + cellPad
			if dec.DotColor.A > 0 {
				dotR := 3
				dx := bx + badgeW/2 - dotR
				dy := by + badgeH/2 - dotR
				render.DrawRoundedFilled(layer, render.Rect{X: dx, Y: dy, W: dotR * 2, H: dotR * 2}, dotR, dec.DotColor)
			}
			if dec.Badge > 0 {
				render.DrawRoundedFilled(layer, render.Rect{X: bx, Y: by, W: badgeW, H: badgeH}, badgeH/2, tok.Primary)
				bt := smallInt(dec.Badge)
				if dec.Badge > 9 {
					bt = "9+"
				}
				bw := render.MeasureUITextWidthSmall(bt)
				render.DrawUITextSmall(layer, bt,
					bx+(badgeW-bw)/2,
					by+(badgeH-render.UITextHeightSmall)/2+render.UITextBaselineSmall,
					tok.OnPrimary)
			}
		}

		// Week-number column on the row's first cell — centred in the
		// Wk column for consistency with the centred day numbers.
		if c.DisplayWeekNumber && i%7 == 0 {
			_, wk := gc.date.ISOWeek()
			s := smallInt(wk)
			// Small UI variant so the week column reads as subordinate metadata
			// against the full-size day grid, sharing the day baseline.
			ww := render.MeasureUITextWidthSmall(s)
			render.DrawUITextSmall(layer, s, (cell-ww)/2, ty, tok.OnSurfaceVariant)
		}
	}
}

// gridCell carries one grid position's date plus its style flags.
type gridCell struct {
	date       time.Time
	outOfMonth bool
	disabled   bool
}

func (c *Calendar) gridCells() []gridCell {
	rows := c.FixedWeekRows
	if rows <= 0 {
		rows = 6
	}
	loc := timefmt.ActiveLocale()
	first := firstOfMonth(c.display)
	// Find the column for the 1st: ((wd of 1st) - locale.FirstDayOfWeek + 7) mod 7
	offset := int(first.Weekday()-loc.FirstDayOfWeek+7) % 7
	gridStart := first.AddDate(0, 0, -offset)

	total := 7 * rows
	out := make([]gridCell, total)
	for i := 0; i < total; i++ {
		d := gridStart.AddDate(0, 0, i)
		gc := gridCell{date: d, outOfMonth: d.Month() != first.Month()}
		gc.disabled = ValidateDate(d, c.Constraints) != ErrNone
		out[i] = gc
	}
	return out
}

func (c *Calendar) drawMonthGrid(layer canvas.Surface, alpha float64) {
	if alpha <= 0 {
		return
	}
	t := theme.Active()
	tok := t.Tokens
	bounds := c.Bounds()
	headerH := tok.CalendarHeaderHeight
	loc := timefmt.ActiveLocale()
	cols, rows := 3, 4
	gridY := headerH
	gridH := bounds.H - headerH
	cellW := bounds.W / cols
	cellH := gridH / rows
	for m := 0; m < 12; m++ {
		col := m % cols
		row := m / cols
		x := col * cellW
		y := gridY + row*cellH
		r := render.Rect{X: x, Y: y, W: cellW, H: cellH}
		disabled := c.Constraints.ShouldDisableMonth != nil &&
			c.Constraints.ShouldDisableMonth(time.Month(m+1), c.display.Year())
		var style *render.Style = t.Calendar.DayCell
		if disabled {
			style = t.Calendar.DayDisabled
		} else if int(c.display.Month()) == m+1 {
			style = t.Calendar.DaySelected
		}
		if style != nil {
			inset := r
			inset.X += 8
			inset.Y += 8
			inset.W -= 16
			inset.H -= 16
			render.DrawBackgroundBorder(layer, style, inset)
		}
		name := loc.MonthNamesShort[m]
		w := render.MeasureUITextWidth(name)
		fg := tok.OnSurface
		if style != nil && style.TextColor != nil {
			fg = *style.TextColor
		}
		render.DrawUIText(layer, name, x+(cellW-w)/2, y+(cellH-render.UITextHeight)/2+render.UITextBaseline, fg)
	}
}

// yearGridFirst returns the leftmost year shown when the year view
// pages, picked so the displayed year is near the middle of the grid.
func (c *Calendar) yearGridFirst() int {
	return c.display.Year() - 8
}

func (c *Calendar) drawYearGrid(layer canvas.Surface, alpha float64) {
	if alpha <= 0 {
		return
	}
	t := theme.Active()
	tok := t.Tokens
	bounds := c.Bounds()
	headerH := tok.CalendarHeaderHeight
	cols := 4
	rows := 5 // 20 years per page
	gridY := headerH
	gridH := bounds.H - headerH
	cellW := bounds.W / cols
	cellH := gridH / rows
	startYear := c.yearGridFirst()
	for i := 0; i < cols*rows; i++ {
		col := i % cols
		row := i / cols
		x := col * cellW
		y := gridY + row*cellH
		r := render.Rect{X: x, Y: y, W: cellW, H: cellH}
		year := startYear + i
		disabled := c.Constraints.ShouldDisableYear != nil &&
			c.Constraints.ShouldDisableYear(year)
		var style *render.Style = t.Calendar.DayCell
		if disabled {
			style = t.Calendar.DayDisabled
		} else if year == c.display.Year() {
			style = t.Calendar.DaySelected
		}
		if style != nil {
			inset := r
			inset.X += 8
			inset.Y += 4
			inset.W -= 16
			inset.H -= 8
			render.DrawBackgroundBorder(layer, style, inset)
		}
		txt := strconv.Itoa(year)
		w := render.MeasureUITextWidth(txt)
		fg := tok.OnSurface
		if style != nil && style.TextColor != nil {
			fg = *style.TextColor
		}
		render.DrawUIText(layer, txt, x+(cellW-w)/2, y+(cellH-render.UITextHeight)/2+render.UITextBaseline, fg)
	}
}

// ── Input handling ─────────────────────────────────────────────────────

func (c *Calendar) handleMouseDown(ev *core.MouseEvent) {
	if ev.Button != core.MouseButtonLeft {
		return
	}
	bounds := c.Bounds()
	t := theme.Active().Tokens
	headerH := t.CalendarHeaderHeight
	p := render.Point{X: ev.Pos.X - bounds.X, Y: ev.Pos.Y - bounds.Y}
	prevRect, nextRect, labelRect := c.headerRects(bounds.W, headerH)
	switch {
	case prevRect.ContainsPoint(p):
		c.steppedPrev()
		ev.Handled = true
		return
	case nextRect.ContainsPoint(p):
		c.steppedNext()
		ev.Handled = true
		return
	case labelRect.ContainsPoint(p):
		c.cycleView()
		ev.Handled = true
		return
	}

	switch c.view {
	case ViewMonth:
		if m := c.hitMonth(p); m > 0 {
			disabled := c.Constraints.ShouldDisableMonth != nil &&
				c.Constraints.ShouldDisableMonth(time.Month(m), c.display.Year())
			if !disabled {
				c.display = time.Date(c.display.Year(), time.Month(m), 1, 0, 0, 0, 0, c.display.Location())
				if c.viewEnabled(ViewDay) {
					c.SetView(ViewDay)
				}
				ev.Handled = true
			}
		}
	case ViewYear:
		if y := c.hitYear(p); y != 0 {
			disabled := c.Constraints.ShouldDisableYear != nil &&
				c.Constraints.ShouldDisableYear(y)
			if !disabled {
				c.display = time.Date(y, c.display.Month(), 1, 0, 0, 0, 0, c.display.Location())
				switch {
				case c.viewEnabled(ViewMonth):
					c.SetView(ViewMonth)
				case c.viewEnabled(ViewDay):
					c.SetView(ViewDay)
				}
				ev.Handled = true
			}
		}
	default:
		if i := c.hitDay(p); i >= 0 {
			cells := c.gridCells()
			if i < len(cells) && !cells[i].disabled {
				d := DateOnly(cells[i].date)
				if c.RangeMode {
					c.advanceRange(d)
				} else {
					c.selected = []time.Time{d}
				}
				// If the click landed on an out-of-month day, follow
				// it into that month.
				if cells[i].outOfMonth {
					c.display = firstOfMonth(d)
				}
				c.changed.Publish(d)
				c.RepaintSelf()
				ev.Handled = true
			}
		}
	}
}

// advanceRange progresses the rangeStart / rangeEnd state machine
// driven by a click on day d.
//
//   - rangeStart unset → set Start.
//   - rangeStart set, rangeEnd unset, d < Start → swap (Start = d).
//   - rangeStart set, rangeEnd unset, d >= Start → set End.
//   - both set → reset, Start = d.
func (c *Calendar) advanceRange(d time.Time) {
	switch {
	case c.rangeStart.IsZero():
		c.rangeStart = d
	case c.rangeEnd.IsZero():
		if DateLess(d, c.rangeStart) {
			c.rangeStart = d
		} else {
			c.rangeEnd = d
		}
	default:
		c.rangeStart, c.rangeEnd = d, time.Time{}
	}
	c.rangeChanged.Publish(Range{Start: c.rangeStart, End: c.rangeEnd})
}

func (c *Calendar) handleMouseMove(ev *core.MouseMoveEvent) {
	bounds := c.Bounds()
	t := theme.Active().Tokens
	headerH := t.CalendarHeaderHeight
	p := render.Point{X: ev.Pos.X - bounds.X, Y: ev.Pos.Y - bounds.Y}
	prevRect, nextRect, labelRect := c.headerRects(bounds.W, headerH)
	prev := c.hoverPrev || c.hoverNext || c.hoverHeader || c.hoverIndex >= 0
	c.hoverPrev = prevRect.ContainsPoint(p)
	c.hoverNext = nextRect.ContainsPoint(p)
	c.hoverHeader = labelRect.ContainsPoint(p)
	c.hoverIndex = -1
	if c.view == ViewDay && !c.hoverPrev && !c.hoverNext && !c.hoverHeader {
		c.hoverIndex = c.hitDay(p)
	}
	curr := c.hoverPrev || c.hoverNext || c.hoverHeader || c.hoverIndex >= 0
	if prev != curr || c.hoverIndex >= 0 {
		c.RepaintSelf()
	}
}

func (c *Calendar) handleKeyDown(ev *core.KeyEvent) {
	switch ev.Key {
	case core.KeyArrowLeft:
		c.shiftSelection(-1, 0)
		ev.Handled = true
	case core.KeyArrowRight:
		c.shiftSelection(1, 0)
		ev.Handled = true
	case core.KeyArrowUp:
		c.shiftSelection(0, -1)
		ev.Handled = true
	case core.KeyArrowDown:
		c.shiftSelection(0, 1)
		ev.Handled = true
	case core.KeyHome:
		c.steppedPrev()
		ev.Handled = true
	case core.KeyEnd:
		c.steppedNext()
		ev.Handled = true
	case core.KeyEnter, core.KeySpace:
		if len(c.selected) > 0 {
			c.changed.Publish(c.selected[0])
			ev.Handled = true
		}
	}
}

func (c *Calendar) shiftSelection(dx, dy int) {
	if c.view != ViewDay {
		return
	}
	var base time.Time
	if len(c.selected) > 0 {
		base = c.selected[0]
	} else {
		base = DateOnly(c.display)
	}
	next := base.AddDate(0, 0, dx+7*dy)
	if ValidateDate(next, c.Constraints) != ErrNone {
		return
	}
	c.selected = []time.Time{next}
	if next.Month() != c.display.Month() || next.Year() != c.display.Year() {
		c.display = firstOfMonth(next)
	}
	c.RepaintSelf()
}

func (c *Calendar) hitDay(p render.Point) int {
	t := theme.Active().Tokens
	cell := t.CalendarCellSize
	headerH := t.CalendarHeaderHeight
	startCol := 0
	if c.DisplayWeekNumber {
		startCol = 1
	}
	bounds := c.Bounds()
	gridX := startCol * cell
	gridY := headerH + cell
	rows := c.FixedWeekRows
	if rows <= 0 {
		rows = 6
	}
	if p.X < gridX || p.X >= gridX+7*cell {
		return -1
	}
	if p.Y < gridY || p.Y >= gridY+rows*cell {
		return -1
	}
	_ = bounds
	col := (p.X - gridX) / cell
	row := (p.Y - gridY) / cell
	return row*7 + col
}

// hitMonth returns the 1-based month number under p, or 0 when no
// month cell contains p.
func (c *Calendar) hitMonth(p render.Point) int {
	t := theme.Active().Tokens
	bounds := c.Bounds()
	headerH := t.CalendarHeaderHeight
	cols, rows := 3, 4
	cellW := bounds.W / cols
	cellH := (bounds.H - headerH) / rows
	if p.Y < headerH {
		return 0
	}
	col := p.X / cellW
	row := (p.Y - headerH) / cellH
	if col < 0 || col >= cols || row < 0 || row >= rows {
		return 0
	}
	return row*cols + col + 1
}

func (c *Calendar) hitYear(p render.Point) int {
	t := theme.Active().Tokens
	bounds := c.Bounds()
	headerH := t.CalendarHeaderHeight
	cols, rows := 4, 5
	cellW := bounds.W / cols
	cellH := (bounds.H - headerH) / rows
	if p.Y < headerH {
		return 0
	}
	col := p.X / cellW
	row := (p.Y - headerH) / cellH
	if col < 0 || col >= cols || row < 0 || row >= rows {
		return 0
	}
	return c.yearGridFirst() + row*cols + col
}

func (c *Calendar) steppedPrev() {
	switch c.view {
	case ViewYear:
		c.display = c.display.AddDate(-20, 0, 0)
	case ViewMonth:
		c.display = c.display.AddDate(-1, 0, 0)
	default:
		c.display = c.display.AddDate(0, -1, 0)
	}
	c.RepaintSelf()
}

func (c *Calendar) steppedNext() {
	switch c.view {
	case ViewYear:
		c.display = c.display.AddDate(20, 0, 0)
	case ViewMonth:
		c.display = c.display.AddDate(1, 0, 0)
	default:
		c.display = c.display.AddDate(0, 1, 0)
	}
	c.RepaintSelf()
}

func (c *Calendar) cycleView() {
	views := c.Views
	if len(views) <= 1 {
		return
	}
	for i, v := range views {
		if v == c.view {
			next := views[(i+1)%len(views)]
			c.SetView(next)
			return
		}
	}
}

func (c *Calendar) viewEnabled(v CalendarView) bool {
	if len(c.Views) == 0 {
		return true
	}
	for _, x := range c.Views {
		if x == v {
			return true
		}
	}
	return false
}

func (c *Calendar) isSelected(d time.Time) bool {
	for _, s := range c.selected {
		if DateEqual(s, d) {
			return true
		}
	}
	return false
}

// ── Internal helpers ───────────────────────────────────────────────────

// todayFor is the day the today ring marks: the clock's day in the
// displayed month's location.
func (c *Calendar) todayFor() time.Time {
	return DateOnly(clock.Now().In(c.display.Location()))
}

func firstOfMonth(t time.Time) time.Time {
	loc := t.Location()
	if loc == nil {
		loc = time.Local
	}
	if t.IsZero() {
		t = clock.Now()
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc)
}

// drawChevronLeft / drawChevronRight stamp the keyboard-arrow glyph
// (Material `chevron_left` / `chevron_right`) from the active icon
// set, centred inside r and tinted to col. The Calendar's header
// strip uses these for the prev/next month affordance.
func drawChevronLeft(layer canvas.Surface, r render.Rect, c color.RGBA) {
	render.DrawIcon(layer, chevronIcon("chevron_left"), r.X+r.W/2, r.Y+r.H/2, c)
}

func drawChevronRight(layer canvas.Surface, r render.Rect, c color.RGBA) {
	render.DrawIcon(layer, chevronIcon("chevron_right"), r.X+r.W/2, r.Y+r.H/2, c)
}

// chevronIcon resolves the named icon through the theme seam, returning
// nil when no set is registered (in which case DrawIcon no-ops).
func chevronIcon(name string) image.Image {
	return theme.Active().ResolveIcon(name, 20)
}

// smallInts holds the decimal text of 0..99, so per-cell day numbers, week
// numbers and badges draw without an Itoa allocation each frame.
var smallInts = func() [100]string {
	var t [100]string
	for i := range t {
		t[i] = strconv.Itoa(i)
	}
	return t
}()

// smallInt is strconv.Itoa with a table hit for 0..99.
func smallInt(n int) string {
	if n >= 0 && n < len(smallInts) {
		return smallInts[n]
	}
	return strconv.Itoa(n)
}
