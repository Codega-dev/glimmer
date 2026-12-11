// Package datetime provides MUI-X-style date / time / duration editing
// widgets: Calendar primitives, clocks (analog + digital), segmented
// fields (DateField / TimeField / DateTimeField), and composite pickers
// (DatePicker / TimePicker / DateTimePicker, range variants, and
// DurationPicker), each in Desktop / Mobile / Static flavors.
//
// The public API speaks native Go types — `time.Time` and
// `time.Duration` — so callers never convert. Each widget family
// documents how it interprets a `time.Time`:
//
//   - Date widgets (DateField, Calendar, DatePicker*, DateRangePicker*)
//     treat the clock + sub-second parts as irrelevant. Comparisons
//     normalise to Y/M/D in the caller's Location via [DateOnly]; commit
//     emits `time.Date(y, m, d, 0, 0, 0, 0, caller.Location())` so
//     `.Year()/.Month()/.Day()` round-trip without zone drift. When the
//     widget is seeded empty, the emit Location falls back to
//     `time.Local`.
//
//   - Time-only widgets (TimeField, AnalogClock, DigitalClock,
//     MultiSectionDigitalClock, TimePicker*, TimeRangePicker*) treat
//     the date parts as irrelevant. Comparisons use H/M/S only via
//     [TimeOnly]; commit emits `time.Date(2, 1, 1, h, m, s, 0,
//     time.UTC)` — the **year-2 UTC sentinel**. Year 2 (not 1) is
//     chosen deliberately: year-1 January 1 midnight UTC *is*
//     `time.Time{}`, so a 00:00:00 commit with year-1 would silently
//     satisfy `IsZero()` and read as "no selection". Use [IsSet] to
//     distinguish "selected" from `time.Time{}` instead of `IsZero()`.
//
//   - DateTime widgets (DateTimeField, DateTimePicker*,
//     DateTimeRangePicker*) treat the value as the full moment-in-time,
//     preserving the caller's Location.
//
//   - Duration widgets (DurationField, DurationPicker*) consume and
//     emit `time.Duration` natively.
//
// Range pickers emit a [Range] struct (`Start, End time.Time`) — or a
// [DurationRange] for durations — as their Publisher payload. Callers
// receive it; the widget builds it.
//
// **invariant:** every widget in this package internally normalises
// inputs through one of [DateOnly], [TimeOnly], or [IsSet] before
// comparing values against `Constraints.Min/Max` or hashing into
// [DayDecorationMap]. Callers that read back through `OnChange` may
// rely on the caller-Location convention above without further
// normalisation.
//
// # TinyGo / WASM caveat
//
// TinyGo's `time` package compiles, but its WASM build strips the
// tzdata blob — `time.LoadLocation("America/New_York")` returns UTC
// (silently). Date-only and time-only widgets are immune (every
// comparison flows through the normaliser helpers in `dates.go`). The
// DST-sensitive path is `DateTimePicker*` with a non-UTC Location;
// callers compiling to WASM should pre-resolve any TZ requirements on
// the platform before passing values in.
//
// # Material 3 alignment
//
// Every widget mirrors its MUI counterpart at
// https://mui.com/x/react-date-pickers/. Visual tokens
// (`CalendarCellSize`, `ClockFaceSize`, `PickerToolbarHeight`, …) live
// in [theme.Tokens] and are populated in `themes/build.go`. Each widget
// derives its chrome from tokens and exposes the slots as its own style
// fields (`theme.ColorValue` / `theme.DimValue`); variants restyle through
// those fields, never through a shared table.
package datetime
