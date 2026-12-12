// Package datetimeshots provides MUI X date-picker family shot
// factories shared by the widget-shots binary and the datetime
// state-assertion tests. Covers Calendar (day / month / year views,
// decorations, week numbers, constraints, range mode), AnalogClock,
// DigitalClock, MultiSectionDigitalClock, the segmented fields
// (DateField / TimeField / DateTimeField) and the static composite
// pickers.
package datetimeshots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"image/color"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/datetime"
)

// Shot describes one datetime widget variant. Mirrors the shape used
// by alertshots / textinputshots / treeshots etc.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget exposes the factory as a plain core.Widget — kept for
// parity with the other shot packages even though Make already
// returns core.Widget directly.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every datetime shot in stable order:
//   - Calendar variants
//   - Clock variants (analog, digital, multi-section)
//   - Field variants
//   - Static composite picker variants
func All() []Shot {
	return []Shot{
		// ── Calendar ──────────────────────────────────────────────
		shotCalendarDay(),
		shotCalendarDaySelected(),
		shotCalendarWeekNumbers(),
		shotCalendarDecorations(),
		shotCalendarConstrained(),
		shotCalendarRange(),

		// ── Clocks ────────────────────────────────────────────────
		shotAnalogClockHours12(),
		shotAnalogClockHoursPM(),
		shotAnalogClockMinutes(),
		shotAnalogClockDragging(),
		shotDigitalClock30Min(),
		shotDigitalClock15Min(),
		shotDigitalClockBusinessHours(),
		shotMultiSectionDefault(),
		shotMultiSectionAMPM(),
		shotMultiSectionWithSeconds(),

		// ── Fields ────────────────────────────────────────────────
		shotDateFieldEmpty(),
		shotDateFieldValued(),
		shotDateFieldISO(),
		shotDateFieldLongDate(),
		shotDateFieldError(),
		shotTimeField12h(),
		shotTimeField24h(),
		shotDateTimeField(),

		// ── Static composite pickers ─────────────────────────────
		shotDatePickerStatic(),
		shotTimePickerStaticAnalog(),
		shotTimePickerStaticDigital(),
		shotDateTimePickerStatic(),

		// ── Range + duration ─────────────────────────────────────
		shotDateRangeStatic2(),
		shotDateRangeStatic1(),
		shotDateRangeToolbar(),
		shotDateRangeToolbarOpen(),
		shotDateRangeToolbarCustom(),
		shotDurationField(),
	}
}

// Canvas sizes for the static composite picker families. One constant per
// family (shared by every scene of the catalog widget) so the next bump is
// one line and TestCanvasUniformPerWidget keeps passing: heights are the
// six-week-month natural height plus the 8px inset on each side, rounded up
// to a multiple of 20.
const (
	dateTimePickerCanvasW = 600
	dateTimePickerCanvasH = 440

	dateRangePickerCanvasW = 800
	dateRangePickerCanvasH = 500
)

// fixedReference is the date the shots pin to so today-highlight,
// month-display and locale-aware rendering all read deterministically
// across runs. The day is "Friday May 28 2026", well-clear of any
// year-end / month-end edge.
var fixedReference = time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)

// ── Calendar shots ─────────────────────────────────────────────────

func shotCalendarDay() Shot {
	return Shot{
		Name: "calendar-day", W: 360, H: 340,
		Desc:   "Default Calendar showing the day grid for May 2026 with no selection. Header strip shows 'May 2026' between < > chevrons; day-of-week row reads 'S M T W T F S' (LocaleEnglishUS, Sunday first); 6 fixed week rows so the grid height is stable across months.",
		Expect: "Rounded surface paper with the header strip on top, a faint day-of-week row, and a 7×6 day grid. May 1 sits in the Friday column (6th from left). No cell is selected; the today cell (May 28 — Thursday of week 5) has a Primary-toned outline ring but no fill.",
		Make: func() core.Widget {
			c := datetime.NewCalendar("cal-day")
			c.SetDisplay(fixedReference)
			return c
		},
	}
}

func shotCalendarDaySelected() Shot {
	return Shot{
		Name: "calendar-day-selected", W: 360, H: 340,
		Desc:   "Calendar with May 15 2026 selected — exercises the DaySelected style (Primary fill, OnPrimary text, circular cell).",
		Expect: "Same grid as calendar-day with one cell — Friday May 15 — painted solid Primary purple with white '15' text. The today ring on May 28 still shows alongside.",
		Make: func() core.Widget {
			c := datetime.NewCalendar("cal-sel")
			c.SetDisplay(fixedReference)
			c.SetSelected(time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC))
			return c
		},
	}
}

func shotCalendarWeekNumbers() Shot {
	return Shot{
		Name: "calendar-week-numbers", W: 360, H: 340,
		Desc:   "Calendar with DisplayWeekNumber=true — adds an ISO week-number column ('Wk') on the left. Width grows by one CalendarCellSize to make room.",
		Expect: "Same May 2026 grid plus an 8th left column reading 'Wk' above the rows. Row labels start near 18 and climb week by week through 22-23.",
		Make: func() core.Widget {
			c := datetime.NewCalendar("cal-wk")
			c.DisplayWeekNumber = true
			c.SetDisplay(fixedReference)
			return c
		},
	}
}

func shotCalendarDecorations() Shot {
	return Shot{
		Name: "calendar-decorations", W: 360, H: 340,
		Desc:   "Calendar with sparse DayDecorationMap. Day numbers are LEFT-aligned inside each cell (8dp padding); decoration badges are RIGHT-aligned (8dp from the right edge), so the badge sits at the cell's top-right corner with no overlap. Dots stay bottom-centred.",
		Expect: "May 2026 grid where every day number reads at the cell's left edge. May 14 has a Tertiary badge in its top-right corner containing the number '3'; May 21 has a small Primary dot just above the bottom of the cell.",
		Make: func() core.Widget {
			c := datetime.NewCalendar("cal-dec")
			c.SetDisplay(fixedReference)
			c.Decorations = datetime.DayDecorationMap{
				datetime.DayKey(time.Date(2026, time.May, 14, 0, 0, 0, 0, time.UTC)): {Badge: 3},
				datetime.DayKey(time.Date(2026, time.May, 21, 0, 0, 0, 0, time.UTC)): {DotColor: color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff}},
			}
			return c
		},
	}
}

func shotCalendarConstrained() Shot {
	return Shot{
		Name: "calendar-constrained", W: 360, H: 340,
		Desc:   "Calendar with Constraints.Min = May 15 2026 — every day strictly before the 15th paints with the disabled tone and ignores clicks.",
		Expect: "May 2026 grid where May 1..14 read in the faded DayDisabled tone (low-opacity OnSurface). May 15 onwards render normally; the today ring (May 28) still appears.",
		Make: func() core.Widget {
			c := datetime.NewCalendar("cal-min")
			c.SetDisplay(fixedReference)
			c.Constraints = datetime.Constraints{
				Min: time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC),
			}
			return c
		},
	}
}

func shotCalendarRange() Shot {
	return Shot{
		Name: "calendar-range", W: 360, H: 340,
		Desc:   "Calendar in RangeMode with rangeStart = May 5, rangeEnd = May 22 — exercises the DaySelected (endpoints) + DayInRange (mid) styles. Two clicks built this state through the public advanceRange path; the snapshot shows the resting tint.",
		Expect: "May 2026 grid where May 5 and May 22 paint solid Primary (endpoints) and the days between them paint a faint Primary wash with no rounded corners (DayInRange — contiguous fill across the range). Today (May 28) still shows its ring outside the range.",
		Make: func() core.Widget {
			c := datetime.NewCalendar("cal-range")
			c.SetDisplay(fixedReference)
			c.RangeMode = true
			c.SetRange(
				time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC),
				time.Date(2026, time.May, 22, 0, 0, 0, 0, time.UTC),
			)
			return c
		},
	}
}

// ── Clock shots ────────────────────────────────────────────────────

func shotAnalogClockHours12() Shot {
	return Shot{
		Name: "analog-clock-hours-12", W: 280, H: 320,
		Desc:   "AnalogClock in ViewHours with AMPM=true (12-hour face). value = 03:00 — hand points at the 3 o'clock tick.",
		Expect: "A circular SurfaceHighest face with 12 hour numerals laid out clockwise from 12 at top. A Primary hand reaches from the centre hub to the '3' tick on the right; a centre dot and a 14px disc at the hand tip both paint Primary. Below the face, the locale's AM text 'AM' appears centred.",
		Make: func() core.Widget {
			c := datetime.NewAnalogClock("ac-12")
			c.AMPM = true
			c.SetValue(time.Date(2026, 1, 1, 3, 0, 0, 0, time.UTC))
			return c
		},
	}
}

func shotAnalogClockHoursPM() Shot {
	return Shot{
		Name: "analog-clock-hours-pm", W: 280, H: 320,
		Desc:   "AnalogClock at 15:00 (3 PM). The 12-hour face stays the same — the AM/PM toggle below the face flips meridiem. With value 15:00 the PM pill is selected (filled Primary).",
		Expect: "Same 12-hour face as analog-clock-hours-12 with the hand at the '3' tick. Below the face: two pill buttons reading 'AM' and 'PM' — the PM pill is filled Primary with OnPrimary text; AM sits inert in OnSurfaceVariant.",
		Make: func() core.Widget {
			c := datetime.NewAnalogClock("ac-pm")
			c.SetValue(time.Date(2026, 1, 1, 15, 0, 0, 0, time.UTC))
			return c
		},
	}
}

func shotAnalogClockDragging() Shot {
	return Shot{
		Name: "analog-clock-dragging", W: 280, H: 320,
		Desc:   "AnalogClock with Dragging=true and value=02:00 — exercises the dragged-state affordance. The selected-tick disc grows slightly and gains a translucent state-layer halo around it.",
		Expect: "Same face as analog-clock-hours-12 but the selected-tick disc (over the '2') is visibly bigger and surrounded by a soft Primary halo at M3 StateDraggedOpacity (~16%). The number inside the disc still reads OnPrimary.",
		Make: func() core.Widget {
			c := datetime.NewAnalogClock("ac-drag")
			c.SetValue(time.Date(2026, 1, 1, 2, 0, 0, 0, time.UTC))
			c.SetDragging(true)
			return c
		},
	}
}

func shotAnalogClockMinutes() Shot {
	return Shot{
		Name: "analog-clock-minutes", W: 280, H: 320,
		Desc:   "AnalogClock in ViewMinutes. value = 12:30 — the minute hand points at the 30 tick (6 o'clock position).",
		Expect: "Circular face with 12 minute labels reading 00, 05, 10, …, 55 around the rim. Hand drops straight down to the '30' tick. AM text 'AM' below since AMPM remains true (default).",
		Make: func() core.Widget {
			c := datetime.NewAnalogClock("ac-min")
			c.SetView(datetime.ClockMinutes)
			c.SetValue(time.Date(2026, 1, 1, 12, 30, 0, 0, time.UTC))
			return c
		},
	}
}

func shotDigitalClock30Min() Shot {
	return Shot{
		Name: "digital-clock-30min", W: 140, H: 320,
		Desc:   "DigitalClock at its default 30-minute Step with AMPM inputs. value = 09:30 — that row is selected. Capped to PickerSurfaceMaxHeight; visible rows scroll.",
		Expect: "A narrow column listing entries '12:00 AM, 12:30 AM, 1:00 AM, …' down the visible body. The '9:30 AM' row paints with the Primary-tinted ItemActive style.",
		Make: func() core.Widget {
			c := datetime.NewDigitalClock("dc-30")
			c.SetValue(time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC))
			return c
		},
	}
}

func shotDigitalClock15Min() Shot {
	return Shot{
		Name: "digital-clock-15min", W: 140, H: 320,
		Desc:   "DigitalClock with Step = 15 minutes. value = 14:45 (2:45 PM).",
		Expect: "Same column shape, twice as many entries. The '2:45 PM' row is the active row.",
		Make: func() core.Widget {
			c := datetime.NewDigitalClock("dc-15")
			c.Step = 15 * time.Minute
			c.Rebuild()
			c.SetValue(time.Date(2026, 1, 1, 14, 45, 0, 0, time.UTC))
			return c
		},
	}
}

func shotDigitalClockBusinessHours() Shot {
	return Shot{
		Name: "digital-clock-business-hours", W: 140, H: 320,
		Desc:   "DigitalClock with Constraints.Min = 09:00 and Max = 17:00 — narrows the column to business hours. value = 12:00.",
		Expect: "Column lists '9:00 AM, 9:30 AM, …, 5:00 PM' and nothing else. The '12:00 PM' row is selected.",
		Make: func() core.Widget {
			c := datetime.NewDigitalClock("dc-biz")
			c.Constraints = datetime.Constraints{
				Min: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
				Max: time.Date(2026, 1, 1, 17, 0, 0, 0, time.UTC),
			}
			c.Rebuild()
			c.SetValue(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
			return c
		},
	}
}

func shotMultiSectionDefault() Shot {
	return Shot{
		Name: "multisection-default", W: 280, H: 320,
		Desc:   "MultiSectionDigitalClock with default 24h + 5-minute Steps, AMPM=false, WithSeconds=false. value = 14:30. Two side-by-side columns (hours / minutes).",
		Expect: "Two narrow scroll columns. Hours column lists 00..23 with '14' active; minutes column lists 00..55 (step 5) with '30' active.",
		Make: func() core.Widget {
			c := datetime.NewMultiSectionDigitalClock("ms-def")
			c.SetValue(time.Date(2026, 1, 1, 14, 30, 0, 0, time.UTC))
			return c
		},
	}
}

func shotMultiSectionAMPM() Shot {
	return Shot{
		Name: "multisection-ampm", W: 280, H: 320,
		Desc:   "MultiSectionDigitalClock with AMPM=true — adds a third column for AM/PM. value = 03:30 PM (15:30).",
		Expect: "Three columns: hours (12-hour values), minutes, AM/PM. '03' active in hours, '30' active in minutes, 'PM' active in the meridiem column.",
		Make: func() core.Widget {
			c := datetime.NewMultiSectionDigitalClock("ms-ampm")
			c.AMPM = true
			c.Rebuild()
			c.SetValue(time.Date(2026, 1, 1, 15, 30, 0, 0, time.UTC))
			return c
		},
	}
}

func shotMultiSectionWithSeconds() Shot {
	return Shot{
		Name: "multisection-with-seconds", W: 280, H: 320,
		Desc:   "MultiSectionDigitalClock with WithSeconds=true — three columns (hours, minutes, seconds). value = 14:30:45.",
		Expect: "Three scroll columns showing 14 / 30 / 45 as the active rows.",
		Make: func() core.Widget {
			c := datetime.NewMultiSectionDigitalClock("ms-sec")
			c.WithSeconds = true
			c.Rebuild()
			c.SetValue(time.Date(2026, 1, 1, 14, 30, 45, 0, time.UTC))
			return c
		},
	}
}

// ── Field shots ────────────────────────────────────────────────────

func shotDateFieldEmpty() Shot {
	return Shot{
		Name: "datefield-empty", W: 360, H: 100,
		Desc:   "DateField with no value, Label='Birthday'. Each segment shows its placeholder ('MM', 'DD', 'YYYY') in the OnSurfaceVariant tone; the literal '/' separators paint between them. The notched-outline border + floated label sit at rest.",
		Expect: "An outlined-field rectangle with 'Birthday' floated into the top edge and 'MM / DD / YYYY' placeholder text inside.",
		Make: func() core.Widget {
			f := datetime.NewDateField("df-empty")
			f.SetLabel("Birthday")
			return f
		},
	}
}

func shotDateFieldValued() Shot {
	return Shot{
		Name: "datefield-valued", W: 360, H: 100,
		Desc:   "DateField with value = 2026-05-28, Label='Birthday'. Segments fill with the year, month, day numbers.",
		Expect: "Outlined field reading '5 / 28 / 2026' (short-date layout — 1/2/2006). The 'Birthday' label sits notched into the top border.",
		Make: func() core.Widget {
			f := datetime.NewDateField("df-val")
			f.SetLabel("Birthday")
			f.SetValue(fixedReference)
			return f
		},
	}
}

func shotDateFieldISO() Shot {
	return Shot{
		Name: "datefield-iso", W: 360, H: 100,
		Desc:   "DateField with Format=LayoutISODate ('2006-01-02'). value = 2026-05-28. Exercises a zero-padded layout to confirm the segment parser handles 4-digit year first.",
		Expect: "Outlined field reading '2026 - 05 - 28' (with embedded hyphens as literal separators).",
		Make: func() core.Widget {
			f := datetime.NewDateField("df-iso")
			f.SetLabel("Date")
			f.SetFormat(datetime.LayoutISODate)
			f.SetValue(fixedReference)
			return f
		},
	}
}

func shotDateFieldLongDate() Shot {
	return Shot{
		Name: "datefield-long", W: 360, H: 100,
		Desc:   "DateField with Format=LayoutLongDate ('Monday, January 2, 2006'). Exercises the weekday + long month name segments. Names route through the active locale's MonthNames / WeekdayNames.",
		Expect: "Outlined field reading 'Thursday, May 28, 2026' (Friday in the US — 2026-05-28). Wider canvas accommodates the long label.",
		Make: func() core.Widget {
			f := datetime.NewDateField("df-long")
			f.SetLabel("Date")
			f.SetFormat(datetime.LayoutLongDate)
			f.SetValue(fixedReference)
			return f
		},
	}
}

func shotDateFieldError() Shot {
	return Shot{
		Name: "datefield-error", W: 360, H: 100,
		Desc:   "DateField in error state (Error=true) with Label='Birthday' and ErrorText='Must be after 2026-06-01'. value = 2026-05-28 is invalid for the constraint. Canvas H=100 to fit the helper row below the field.",
		Expect: "Outlined field with a red border (2px), red floated label 'Birthday', red value text '5/28/2026' and a red supporting-text line BELOW the bottom border (not overlapping it), reading 'Must be after 2026-06-01'.",
		Make: func() core.Widget {
			f := datetime.NewDateField("df-err")
			f.SetLabel("Birthday")
			f.SetValue(fixedReference)
			f.SetError(true)
			f.SetErrorText("Must be after 2026-06-01")
			return f
		},
	}
}

func shotTimeField12h() Shot {
	return Shot{
		Name: "timefield-12h", W: 220, H: 80,
		Desc:   "TimeField with default 12-hour layout ('3:04 PM') and value = 14:30 (2:30 PM).",
		Expect: "Outlined field reading '2 : 30 PM' with 'Time' label notched into the top border.",
		Make: func() core.Widget {
			f := datetime.NewTimeField("tf-12")
			f.SetLabel("Time")
			f.SetValue(time.Date(2026, 1, 1, 14, 30, 0, 0, time.UTC))
			return f
		},
	}
}

func shotTimeField24h() Shot {
	return Shot{
		Name: "timefield-24h", W: 220, H: 80,
		Desc:   "TimeField with 24-hour layout (LayoutTime24='15:04'). value = 14:30.",
		Expect: "Outlined field reading '14 : 30' with no AM/PM segment.",
		Make: func() core.Widget {
			f := datetime.NewTimeField("tf-24")
			f.SetLabel("Time")
			f.SetFormat(datetime.LayoutTime24)
			f.SetValue(time.Date(2026, 1, 1, 14, 30, 0, 0, time.UTC))
			return f
		},
	}
}

func shotDateTimeField() Shot {
	return Shot{
		Name: "datetimefield", W: 320, H: 80,
		Desc:   "DateTimeField with default layout ('1/2/2006 3:04 PM') and value = 2026-05-28 14:30.",
		Expect: "Outlined field reading '5/28/2026 2:30 PM'.",
		Make: func() core.Widget {
			f := datetime.NewDateTimeField("dtf")
			f.SetLabel("When")
			f.SetValue(time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC))
			return f
		},
	}
}

// ── Static composite picker shots ─────────────────────────────────

func shotDatePickerStatic() Shot {
	return Shot{
		Name: "datepicker-static", W: 320, H: 420,
		Desc:   "DatePickerStatic — Calendar + pickerShell toolbar. value = May 28 2026. Toolbar reads the formatted title; below, the Calendar shows May with the 28th selected.",
		Expect: "Primary-toned toolbar bar at top displaying 'Thursday, May 28, 2026' in bold. Below it sits the Calendar with May 2026 visible and the 28th painted Primary.",
		Make: func() core.Widget {
			p := datetime.NewDatePickerStatic("dps")
			p.SetValue(fixedReference)
			return p
		},
	}
}

func shotTimePickerStaticAnalog() Shot {
	return Shot{
		Name: "timepicker-static-analog", W: 320, H: 420,
		Desc:   "TimePickerStatic with default ClockAnalog body. value = 14:30 (2:30 PM).",
		Expect: "Primary toolbar at top reading '2:30 PM' in bold, taking the top corners of a rounded card; inside the card below, the analog clock face sits one inset from the edges, hand pointing roughly toward '2' (hours view) and AM/PM label 'PM' under the face.",
		Make: func() core.Widget {
			p := datetime.NewTimePickerStatic("tps-a")
			p.SetValue(time.Date(2026, 1, 1, 14, 30, 0, 0, time.UTC))
			return p
		},
	}
}

func shotTimePickerStaticDigital() Shot {
	return Shot{
		Name: "timepicker-static-digital", W: 320, H: 420,
		Desc:   "TimePickerStaticKind(ClockDigital) — single-column digital body. value = 09:30 AM.",
		Expect: "Primary toolbar reading '9:30 AM', taking the top corners of a rounded card; inside the card below, a tall narrow scroll column sits one inset from the edges with the '9:30 AM' row selected.",
		Make: func() core.Widget {
			p := datetime.NewTimePickerStaticKind("tps-d", datetime.ClockDigital)
			p.SetValue(time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC))
			return p
		},
	}
}

func shotDateTimePickerStatic() Shot {
	return Shot{
		Name: "datetimepicker-static", W: dateTimePickerCanvasW, H: dateTimePickerCanvasH,
		Desc:   "DateTimePickerStatic with default analog clock — Calendar + AnalogClock side-by-side under the shared toolbar. value = May 28 2026 14:30.",
		Expect: "Wide toolbar showing '2026-05-28 14:30' in bold, taking the top corners of a rounded card; inside the card below, the Calendar+clock row sits flush as a Plain container: Calendar on the left (May 2026 with the 28th selected) and analog clock on the right (hand pointing at 2).",
		Make: func() core.Widget {
			p := datetime.NewDateTimePickerStatic("dtps")
			p.SetValue(time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC))
			return p
		},
	}
}

// ── Range + duration shots ────────────────────────────────────────

func shotDateRangeStatic2() Shot {
	return Shot{
		Name: "daterange-static-2cals", W: dateRangePickerCanvasW, H: dateRangePickerCanvasH,
		Desc:   "DateRangePickerStatic with default 2 calendars side-by-side. value = May 5 .. Jun 12 2026. Endpoint cells paint as DaySelected; the days between paint as DayInRange.",
		Expect: "Two calendars laid horizontally: May 2026 on the left (5th painted Primary, days 6..31 a faint Primary wash), June 2026 on the right (days 1..11 a faint Primary wash, 12th painted Primary).",
		Make: func() core.Widget {
			p := datetime.NewDateRangePickerStatic("drps")
			p.SetValue(datetime.Range{
				Start: time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2026, time.June, 12, 0, 0, 0, 0, time.UTC),
			})
			return p
		},
	}
}

func shotDateRangeStatic1() Shot {
	return Shot{
		Name: "daterange-static-1cal", W: dateRangePickerCanvasW, H: dateRangePickerCanvasH,
		Desc:   "DateRangePickerStaticN(1) — one-calendar range picker (mobile-friendly). value = May 5 .. May 22 2026, both endpoints in the same month.",
		Expect: "Single May 2026 calendar with the 5th and 22nd painted Primary (endpoints) and 6..21 a faint Primary wash (in-range).",
		Make: func() core.Widget {
			p := datetime.NewDateRangePickerStaticN("drps1", 1)
			p.SetValue(datetime.Range{
				Start: time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2026, time.May, 22, 0, 0, 0, 0, time.UTC),
			})
			return p
		},
	}
}

func shotDurationField() Shot {
	return Shot{
		Name: "durationfield", W: 520, H: 100,
		Desc:   "DurationField with Units=[Hour, Minute, Second] and value = 1h 30m 15s. Three NumberInputs side-by-side labelled 'h', 'm', 's'. Wider canvas (520×100) so each NumberInput has room for its label and value without crowding.",
		Expect: "Row of three filled (tinted) NumberInputs with an underline showing '1', '30', '15' with their unit labels 'h', 'm', 's' floated above. The inputs use the plain numeric style with no spinner steppers.",
		Make: func() core.Widget {
			f := datetime.NewDurationField("durf", datetime.UnitHour, datetime.UnitMinute, datetime.UnitSecond)
			f.SetValue(1*time.Hour + 30*time.Minute + 15*time.Second)
			return f
		},
	}
}

// ── DateRangePicker Toolbar shots ─────────────────────────────────

// toolbarNow is the reference time the toolbar shots pin: Friday Nov 27 2026.
var toolbarNow = time.Date(2026, time.November, 27, 0, 0, 0, 0, time.UTC)

// toolbarScene hosts a Toolbar DateRangePicker near the canvas's top-left and,
// when open, shows its popover: the popover lives on the popup layer, which the
// scene paints in DrawOverlay (the headless harness calls it after the tree).
type toolbarScene struct {
	*core.BaseWidget
	p      *datetime.DateRangePicker
	open   bool
	opened bool
	w, h   int
}

func (s *toolbarScene) Measure(render.Constraints) render.Size { return render.Size{W: s.w, H: s.h} }

func (s *toolbarScene) Layout(r render.Rect) {
	s.SetBounds(r)
	const inset = 16
	sz := s.p.Measure(render.Constraints{MaxW: r.W - 2*inset, MaxH: r.H - 2*inset})
	s.p.Layout(render.Rect{X: r.X + inset, Y: r.Y + inset, W: sz.W, H: sz.H})
	if s.open && !s.opened {
		s.opened = true
		s.p.Open()
	}
}

func (s *toolbarScene) Draw(screen canvas.Surface) { s.p.Draw(screen) }

func (s *toolbarScene) DrawOverlay(screen canvas.Surface) {
	if s.open {
		dispatch.ActiveDispatcher().PopupLayer().Draw(screen)
	}
}

func newToolbarScene(id string, v datetime.Range, open bool) core.Widget {
	// The popover opens on the popup layer, which needs a dispatcher.
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	dispatch.SetActiveDispatcher(d)
	p := datetime.NewDateRangePicker(id).WithMode(datetime.Toolbar)
	p.SetValue(v)
	s := &toolbarScene{BaseWidget: core.NewBaseWidget(id + "-scene"), p: p, open: open,
		w: dateRangePickerCanvasW, h: dateRangePickerCanvasH}
	s.SetSelf(s)
	s.AddChild(p) // the scene's one child, so a test can reach the picker
	return s
}

func shotDateRangeToolbar() Shot {
	return Shot{
		Name: "daterange-toolbar", W: dateRangePickerCanvasW, H: dateRangePickerCanvasH,
		Desc:   "DateRangePicker in Toolbar mode, closed. value = Last 30 days at a fixed now of Nov 27 2026.",
		Expect: "An Outlined Small button: a calendar icon, the label \"Oct 29 – Nov 27, 2026\" (no preset matches the pinned clock, so the trigger falls back to the range's dates) and a trailing expand chevron.",
		Make: func() core.Widget {
			return newToolbarScene("drtb", datetime.ShortcutLast30Days().Range(toolbarNow), false)
		},
	}
}

func shotDateRangeToolbarOpen() Shot {
	return Shot{
		Name: "daterange-toolbar-open", W: dateRangePickerCanvasW, H: dateRangePickerCanvasH,
		Desc:   "DateRangePicker in Toolbar mode with its popover open on Last 30 days (Oct 29 – Nov 27 2026).",
		Expect: "The trigger with a popover a Space(1) below it: a vertical preset rail (Custom range… active — no preset matches the pinned clock), a divider, two calendars with the range washed, a full-width divider, then the muted summary \"Oct 29 – Nov 27, 2026 · 30 days\" with Cancel (text) and Apply (filled) at the trailing side.",
		Make: func() core.Widget {
			return newToolbarScene("drtbo", datetime.ShortcutLast30Days().Range(toolbarNow), true)
		},
	}
}

func shotDateRangeToolbarCustom() Shot {
	return Shot{
		Name: "daterange-toolbar-custom", W: dateRangePickerCanvasW, H: dateRangePickerCanvasH,
		Desc:   "DateRangePicker in Toolbar mode, popover open on a range no preset matches (Oct 29 – Nov 20 2026).",
		Expect: "The trigger shows the dates \"Oct 29 – Nov 20, 2026\"; the rail highlights Custom range…; the summary reads \"Oct 29 – Nov 20, 2026 · 23 days\".",
		Make: func() core.Widget {
			return newToolbarScene("drtbc", datetime.Range{
				Start: time.Date(2026, time.October, 29, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2026, time.November, 20, 0, 0, 0, 0, time.UTC),
			}, true)
		},
	}
}
