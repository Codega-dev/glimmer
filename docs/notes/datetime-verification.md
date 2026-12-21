# Datetime widgets — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://mui.com/x/react-date-pickers/.

Shots are taken with a fixed reference date (2026-05-28) so today-highlighting
and locale-aware rendering read deterministically across runs.

## calendar-day

![calendar-day](../shots/calendar-day.png)

**Config:** Default Calendar showing the day grid for May 2026 with no selection. Header strip shows 'May 2026' between < > chevrons; day-of-week row reads 'S M T W T F S' (LocaleEnglishUS, Sunday first); 6 fixed week rows so the grid height is stable across months.

**Expect:** Rounded surface paper with the header strip on top, a faint day-of-week row, and a 7×6 day grid. May 1 sits in the Friday column (6th from left). No cell is selected; the today cell (May 28 — Thursday of week 5) has a Primary-toned outline ring but no fill.

## calendar-day-selected

![calendar-day-selected](../shots/calendar-day-selected.png)

**Config:** Calendar with May 15 2026 selected — exercises the DaySelected style (Primary fill, OnPrimary text, circular cell).

**Expect:** Same grid as calendar-day with one cell — Friday May 15 — painted solid Primary purple with white '15' text. The today ring on May 28 still shows alongside.

## calendar-week-numbers

![calendar-week-numbers](../shots/calendar-week-numbers.png)

**Config:** Calendar with DisplayWeekNumber=true — adds an ISO week-number column ('Wk') on the left. Width grows by one CalendarCellSize to make room.

**Expect:** Same May 2026 grid plus an 8th left column reading 'Wk' above the rows. Row labels start near 18 and climb week by week through 22-23.

## calendar-decorations

![calendar-decorations](../shots/calendar-decorations.png)

**Config:** Calendar with sparse DayDecorationMap. Day numbers are LEFT-aligned inside each cell (8dp padding); decoration badges are RIGHT-aligned (8dp from the right edge), so the badge sits at the cell's top-right corner with no overlap. Dots stay bottom-centred.

**Expect:** May 2026 grid where every day number reads at the cell's left edge. May 14 has a Tertiary badge in its top-right corner containing the number '3'; May 21 has a small Primary dot just above the bottom of the cell.

## calendar-constrained

![calendar-constrained](../shots/calendar-constrained.png)

**Config:** Calendar with Constraints.Min = May 15 2026 — every day strictly before the 15th paints with the disabled tone and ignores clicks.

**Expect:** May 2026 grid where May 1..14 read in the faded DayDisabled tone (low-opacity OnSurface). May 15 onwards render normally; the today ring (May 28) still appears.

## calendar-range

![calendar-range](../shots/calendar-range.png)

**Config:** Calendar in RangeMode with rangeStart = May 5, rangeEnd = May 22 — exercises the DaySelected (endpoints) + DayInRange (mid) styles. Two clicks built this state through the public advanceRange path; the snapshot shows the resting tint.

**Expect:** May 2026 grid where May 5 and May 22 paint solid Primary (endpoints) and the days between them paint a faint Primary wash with no rounded corners (DayInRange — contiguous fill across the range). Today (May 28) still shows its ring outside the range.

## analog-clock-hours-12

![analog-clock-hours-12](../shots/analog-clock-hours-12.png)

**Config:** AnalogClock in ViewHours with AMPM=true (12-hour face). value = 03:00 — hand points at the 3 o'clock tick.

**Expect:** A circular SurfaceHighest face with 12 hour numerals laid out clockwise from 12 at top. A Primary hand reaches from the centre hub to the '3' tick on the right; a centre dot and a 14px disc at the hand tip both paint Primary. Below the face, the locale's AM text 'AM' appears centred.

## analog-clock-hours-pm

![analog-clock-hours-pm](../shots/analog-clock-hours-pm.png)

**Config:** AnalogClock at 15:00 (3 PM). The 12-hour face stays the same — the AM/PM toggle below the face flips meridiem. With value 15:00 the PM pill is selected (filled Primary).

**Expect:** Same 12-hour face as analog-clock-hours-12 with the hand at the '3' tick. Below the face: two pill buttons reading 'AM' and 'PM' — the PM pill is filled Primary with OnPrimary text; AM sits inert in OnSurfaceVariant.

## analog-clock-minutes

![analog-clock-minutes](../shots/analog-clock-minutes.png)

**Config:** AnalogClock in ViewMinutes. value = 12:30 — the minute hand points at the 30 tick (6 o'clock position).

**Expect:** Circular face with 12 minute labels reading 00, 05, 10, …, 55 around the rim. Hand drops straight down to the '30' tick. AM text 'AM' below since AMPM remains true (default).

## analog-clock-dragging

![analog-clock-dragging](../shots/analog-clock-dragging.png)

**Config:** AnalogClock with Dragging=true and value=02:00 — exercises the dragged-state affordance. The selected-tick disc grows slightly and gains a translucent state-layer halo around it.

**Expect:** Same face as analog-clock-hours-12 but the selected-tick disc (over the '2') is visibly bigger and surrounded by a soft Primary halo at M3 StateDraggedOpacity (~16%). The number inside the disc still reads OnPrimary.

## digital-clock-30min

![digital-clock-30min](../shots/digital-clock-30min.png)

**Config:** DigitalClock at its default 30-minute Step with AMPM inputs. value = 09:30 — that row is selected. Capped to PickerSurfaceMaxHeight; visible rows scroll.

**Expect:** A narrow column listing entries '12:00 AM, 12:30 AM, 1:00 AM, …' down the visible body. The '9:30 AM' row paints with the Primary-tinted ItemActive style.

## digital-clock-15min

![digital-clock-15min](../shots/digital-clock-15min.png)

**Config:** DigitalClock with Step = 15 minutes. value = 14:45 (2:45 PM).

**Expect:** Same column shape, twice as many entries. The '2:45 PM' row is the active row.

## digital-clock-business-hours

![digital-clock-business-hours](../shots/digital-clock-business-hours.png)

**Config:** DigitalClock with Constraints.Min = 09:00 and Max = 17:00 — narrows the column to business hours. value = 12:00.

**Expect:** Column lists '9:00 AM, 9:30 AM, …, 5:00 PM' and nothing else. The '12:00 PM' row is selected.

## multisection-default

![multisection-default](../shots/multisection-default.png)

**Config:** MultiSectionDigitalClock with default 24h + 5-minute Steps, AMPM=false, WithSeconds=false. value = 14:30. Two side-by-side columns (hours / minutes).

**Expect:** Two narrow scroll columns. Hours column lists 00..23 with '14' active; minutes column lists 00..55 (step 5) with '30' active.

## multisection-ampm

![multisection-ampm](../shots/multisection-ampm.png)

**Config:** MultiSectionDigitalClock with AMPM=true — adds a third column for AM/PM. value = 03:30 PM (15:30).

**Expect:** Three columns: hours (12-hour values), minutes, AM/PM. '03' active in hours, '30' active in minutes, 'PM' active in the meridiem column.

## multisection-with-seconds

![multisection-with-seconds](../shots/multisection-with-seconds.png)

**Config:** MultiSectionDigitalClock with WithSeconds=true — three columns (hours, minutes, seconds). value = 14:30:45.

**Expect:** Three scroll columns showing 14 / 30 / 45 as the active rows.

## datefield-empty

![datefield-empty](../shots/datefield-empty.png)

**Config:** DateField with no value, Label='Birthday'. Each segment shows its placeholder ('MM', 'DD', 'YYYY') in the OnSurfaceVariant tone; the literal '/' separators paint between them. The notched-outline border + floated label sit at rest.

**Expect:** An outlined-field rectangle with 'Birthday' floated into the top edge and 'MM / DD / YYYY' placeholder text inside.

## datefield-valued

![datefield-valued](../shots/datefield-valued.png)

**Config:** DateField with value = 2026-05-28, Label='Birthday'. Segments fill with the year, month, day numbers.

**Expect:** Outlined field reading '5 / 28 / 2026' (short-date layout — 1/2/2006). The 'Birthday' label sits notched into the top border.

## datefield-iso

![datefield-iso](../shots/datefield-iso.png)

**Config:** DateField with Format=LayoutISODate ('2006-01-02'). value = 2026-05-28. Exercises a zero-padded layout to confirm the segment parser handles 4-digit year first.

**Expect:** Outlined field reading '2026 - 05 - 28' (with embedded hyphens as literal separators).

## datefield-long

![datefield-long](../shots/datefield-long.png)

**Config:** DateField with Format=LayoutLongDate ('Monday, January 2, 2006'). Exercises the weekday + long month name segments. Names route through the active locale's MonthNames / WeekdayNames.

**Expect:** Outlined field reading 'Thursday, May 28, 2026' (Friday in the US — 2026-05-28). Wider canvas accommodates the long label.

## datefield-error

![datefield-error](../shots/datefield-error.png)

**Config:** DateField in error state (Error=true) with Label='Birthday' and ErrorText='Must be after 2026-06-01'. value = 2026-05-28 is invalid for the constraint. Canvas H=100 to fit the helper row below the field.

**Expect:** Outlined field with a red border (2px), red floated label 'Birthday', red value text '5/28/2026' and a red supporting-text line BELOW the bottom border (not overlapping it), reading 'Must be after 2026-06-01'.

## timefield-12h

![timefield-12h](../shots/timefield-12h.png)

**Config:** TimeField with default 12-hour layout ('3:04 PM') and value = 14:30 (2:30 PM).

**Expect:** Outlined field reading '2 : 30 PM' with 'Time' label notched into the top border.

## timefield-24h

![timefield-24h](../shots/timefield-24h.png)

**Config:** TimeField with 24-hour layout (LayoutTime24='15:04'). value = 14:30.

**Expect:** Outlined field reading '14 : 30' with no AM/PM segment.

## datetimefield

![datetimefield](../shots/datetimefield.png)

**Config:** DateTimeField with default layout ('1/2/2006 3:04 PM') and value = 2026-05-28 14:30.

**Expect:** Outlined field reading '5/28/2026 2:30 PM'.

## datepicker-static

![datepicker-static](../shots/datepicker-static.png)

**Config:** DatePickerStatic — Calendar + pickerShell toolbar. value = May 28 2026. Toolbar reads the formatted title; below, the Calendar shows May with the 28th selected.

**Expect:** Primary-toned toolbar bar at top displaying 'Thursday, May 28, 2026' in bold. Below it sits the Calendar with May 2026 visible and the 28th painted Primary.

## timepicker-static-analog

![timepicker-static-analog](../shots/timepicker-static-analog.png)

**Config:** TimePickerStatic with default ClockAnalog body. value = 14:30 (2:30 PM).

**Expect:** Primary toolbar at top reading '2:30 PM' in bold, taking the top corners of a rounded card; inside the card below, the analog clock face sits one inset from the edges, hand pointing roughly toward '2' (hours view) and AM/PM label 'PM' under the face.

## timepicker-static-digital

![timepicker-static-digital](../shots/timepicker-static-digital.png)

**Config:** TimePickerStaticKind(ClockDigital) — single-column digital body. value = 09:30 AM.

**Expect:** Primary toolbar reading '9:30 AM', taking the top corners of a rounded card; inside the card below, a tall narrow scroll column sits one inset from the edges with the '9:30 AM' row selected.

## datetimepicker-static

![datetimepicker-static](../shots/datetimepicker-static.png)

**Config:** DateTimePickerStatic with default analog clock — Calendar + AnalogClock side-by-side under the shared toolbar. value = May 28 2026 14:30.

**Expect:** Wide toolbar showing '2026-05-28 14:30' in bold, taking the top corners of a rounded card; inside the card below, the Calendar+clock row sits flush as a Plain container: Calendar on the left (May 2026 with the 28th selected) and analog clock on the right (hand pointing at 2).

## daterange-static-2cals

![daterange-static-2cals](../shots/daterange-static-2cals.png)

**Config:** DateRangePickerStatic with default 2 calendars side-by-side. value = May 5 .. Jun 12 2026. Endpoint cells paint as DaySelected; the days between paint as DayInRange.

**Expect:** Two calendars laid horizontally: May 2026 on the left (5th painted Primary, days 6..31 a faint Primary wash), June 2026 on the right (days 1..11 a faint Primary wash, 12th painted Primary).

## daterange-static-1cal

![daterange-static-1cal](../shots/daterange-static-1cal.png)

**Config:** DateRangePickerStaticN(1) — one-calendar range picker (mobile-friendly). value = May 5 .. May 22 2026, both endpoints in the same month.

**Expect:** Single May 2026 calendar with the 5th and 22nd painted Primary (endpoints) and 6..21 a faint Primary wash (in-range).

## daterange-toolbar

![daterange-toolbar](../shots/daterange-toolbar.png)

**Config:** DateRangePicker in Toolbar mode, closed. value = Last 30 days at a fixed now of Nov 27 2026.

**Expect:** An Outlined Small button: a calendar icon, the label "Oct 29 – Nov 27, 2026" (no preset matches the pinned clock, so the trigger falls back to the range's dates) and a trailing expand chevron.

## daterange-toolbar-open

![daterange-toolbar-open](../shots/daterange-toolbar-open.png)

**Config:** DateRangePicker in Toolbar mode with its popover open on Last 30 days (Oct 29 – Nov 27 2026).

**Expect:** The trigger with a popover a Space(1) below it: a vertical preset rail (Custom range… active — no preset matches the pinned clock), a divider, two calendars with the range washed, a full-width divider, then the muted summary "Oct 29 – Nov 27, 2026 · 30 days" with Cancel (text) and Apply (filled) at the trailing side.

## daterange-toolbar-custom

![daterange-toolbar-custom](../shots/daterange-toolbar-custom.png)

**Config:** DateRangePicker in Toolbar mode, popover open on a range no preset matches (Oct 29 – Nov 20 2026).

**Expect:** The trigger shows the dates "Oct 29 – Nov 20, 2026"; the rail highlights Custom range…; the summary reads "Oct 29 – Nov 20, 2026 · 23 days".

## durationfield

![durationfield](../shots/durationfield.png)

**Config:** DurationField with Units=[Hour, Minute, Second] and value = 1h 30m 15s. Three NumberInputs side-by-side labelled 'h', 'm', 's'. Wider canvas (520×100) so each NumberInput has room for its label and value without crowding.

**Expect:** Row of three filled (tinted) NumberInputs with an underline showing '1', '30', '15' with their unit labels 'h', 'm', 's' floated above. The inputs use the plain numeric style with no spinner steppers.

