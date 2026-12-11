package datetime

import (
	"time"

	"github.com/ricochet2200/glimmer/timefmt"
)

// PickerShortcut is one entry in a range picker's shortcut rail. Click
// the chip and the picker's value is replaced with Range().
type PickerShortcut struct {
	Label string
	// Range computes the shortcut range relative to now. now is passed
	// in (instead of being called inside) so tests can fix a reference
	// time deterministically.
	Range func(now time.Time) Range
}

// DefaultShortcuts returns the built-in MUI shortcut presets in their
// usual rail order. Mirrors the upstream "shortcuts" demo:
// https://mui.com/x/react-date-pickers/shortcuts/.
func DefaultShortcuts() []PickerShortcut {
	return []PickerShortcut{
		ShortcutToday(),
		ShortcutYesterday(),
		ShortcutLast7Days(),
		ShortcutLast30Days(),
		ShortcutThisWeek(),
		ShortcutLastWeek(),
		ShortcutThisMonth(),
		ShortcutLastMonth(),
		ShortcutThisQuarter(),
		ShortcutReset(),
		ShortcutCustom(),
	}
}

// ToolbarShortcuts returns the compact preset rail of the DateRangePicker's
// Toolbar mode: Today, Last 7 days, Last 30 days, This quarter, Custom range….
func ToolbarShortcuts() []PickerShortcut {
	return []PickerShortcut{
		ShortcutToday(),
		ShortcutLast7Days(),
		ShortcutLast30Days(),
		ShortcutThisQuarter(),
		ShortcutCustom(),
	}
}

// ShortcutToday returns a single-day range covering today.
func ShortcutToday() PickerShortcut {
	return PickerShortcut{
		Label: "Today",
		Range: func(now time.Time) Range {
			d := DateOnly(now)
			return Range{Start: d, End: d}
		},
	}
}

// ShortcutYesterday returns a single-day range covering yesterday.
func ShortcutYesterday() PickerShortcut {
	return PickerShortcut{
		Label: "Yesterday",
		Range: func(now time.Time) Range {
			d := DateOnly(now.AddDate(0, 0, -1))
			return Range{Start: d, End: d}
		},
	}
}

// ShortcutLast7Days returns the rolling 7-day window ending today.
func ShortcutLast7Days() PickerShortcut {
	return PickerShortcut{
		Label: "Last 7 days",
		Range: func(now time.Time) Range {
			end := DateOnly(now)
			return Range{Start: end.AddDate(0, 0, -6), End: end}
		},
	}
}

// ShortcutLast30Days returns the rolling 30-day window ending today.
func ShortcutLast30Days() PickerShortcut {
	return PickerShortcut{
		Label: "Last 30 days",
		Range: func(now time.Time) Range {
			end := DateOnly(now)
			return Range{Start: end.AddDate(0, 0, -29), End: end}
		},
	}
}

// ShortcutThisWeek returns the current week — FirstDayOfWeek through
// FirstDayOfWeek + 6 days. Uses the active locale's FirstDayOfWeek.
func ShortcutThisWeek() PickerShortcut {
	return PickerShortcut{
		Label: "This week",
		Range: func(now time.Time) Range {
			d := DateOnly(now)
			first := timefmt.ActiveLocale().FirstDayOfWeek
			off := int(d.Weekday()-first+7) % 7
			start := d.AddDate(0, 0, -off)
			return Range{Start: start, End: start.AddDate(0, 0, 6)}
		},
	}
}

// ShortcutLastWeek returns the previous calendar week.
func ShortcutLastWeek() PickerShortcut {
	return PickerShortcut{
		Label: "Last week",
		Range: func(now time.Time) Range {
			d := DateOnly(now)
			first := timefmt.ActiveLocale().FirstDayOfWeek
			off := int(d.Weekday()-first+7) % 7
			thisWeekStart := d.AddDate(0, 0, -off)
			lastStart := thisWeekStart.AddDate(0, 0, -7)
			return Range{Start: lastStart, End: lastStart.AddDate(0, 0, 6)}
		},
	}
}

// ShortcutThisMonth returns the current calendar month.
func ShortcutThisMonth() PickerShortcut {
	return PickerShortcut{
		Label: "This month",
		Range: func(now time.Time) Range {
			d := DateOnly(now)
			start := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location())
			end := start.AddDate(0, 1, -1)
			return Range{Start: start, End: end}
		},
	}
}

// ShortcutLastMonth returns the previous calendar month.
func ShortcutLastMonth() PickerShortcut {
	return PickerShortcut{
		Label: "Last month",
		Range: func(now time.Time) Range {
			d := DateOnly(now)
			start := time.Date(d.Year(), d.Month()-1, 1, 0, 0, 0, 0, d.Location())
			end := start.AddDate(0, 1, -1)
			return Range{Start: start, End: end}
		},
	}
}

// ShortcutReset returns an empty range — wires the "clear" chip.
func ShortcutReset() PickerShortcut {
	return PickerShortcut{
		Label: "Reset",
		Range: func(time.Time) Range {
			return Range{}
		},
	}
}

// ShortcutThisQuarter returns the calendar quarter containing now, from its
// first to its last day.
func ShortcutThisQuarter() PickerShortcut {
	return PickerShortcut{
		Label: "This quarter",
		Range: func(now time.Time) Range {
			d := DateOnly(now)
			first := time.Month((int(d.Month())-1)/3*3 + 1)
			start := time.Date(d.Year(), first, 1, 0, 0, 0, 0, d.Location())
			return Range{Start: start, End: start.AddDate(0, 3, -1)}
		},
	}
}

// ShortcutCustom is the "Custom range…" entry: a nil Range selects nothing
// and hands focus to the calendars, where the user picks the dates.
func ShortcutCustom() PickerShortcut {
	return PickerShortcut{Label: "Custom range…"}
}
