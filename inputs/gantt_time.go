package inputs

import (
	"fmt"
	"strings"
	"time"
)

// GanttHasTime reports whether t carries a time of day: anything but 00:00:00
// on its own clock.
func GanttHasTime(t time.Time) bool {
	h, m, s := t.Clock()
	return h != 0 || m != 0 || s != 0 || t.Nanosecond() != 0
}

// GanttTaskHasTime reports whether a task is scheduled to the hour and minute
// rather than the day: either end carries a time of day. Labels, tooltips and
// grid cells show times only for such tasks, so a whole-day chart reads as it
// always did.
func GanttTaskHasTime(start, end time.Time) bool {
	return GanttHasTime(start) || GanttHasTime(end)
}

// GanttDurationText renders how long a task runs, on the chart's clock:
// "10 days", "1 day", "3 hours", "1 day 6 hours", "45 minutes", "0 days" for a
// milestone. Seconds are dropped; under a minute reads "0 minutes".
func GanttDurationText(start, end time.Time) string {
	d := ganttWall(end).Sub(ganttWall(start))
	if d < 0 {
		d = 0
	}
	if !GanttTaskHasTime(start, end) {
		if days := int(d.Hours() / 24); days == 1 {
			return "1 day"
		} else {
			return fmt.Sprintf("%d days", days)
		}
	}
	mins := int(d / time.Minute)
	days, hours, minutes := mins/1440, mins%1440/60, mins%60
	var parts []string
	unit := func(n int, one, many string) {
		if n == 1 {
			parts = append(parts, "1 "+one)
		} else if n > 1 {
			parts = append(parts, fmt.Sprintf("%d %s", n, many))
		}
	}
	unit(days, "day", "days")
	unit(hours, "hour", "hours")
	unit(minutes, "minute", "minutes")
	if len(parts) == 0 {
		return "0 minutes"
	}
	return strings.Join(parts, " ")
}

// GanttSpanText renders a task's dates for a tooltip or label: "Jun 3, 2024 –
// Jun 10, 2024" for whole days, "Jun 3, 2024 09:00 – 11:30" inside one day, and
// "Jun 3, 2024 22:00 – Jun 4, 2024 06:00" across days. A milestone shows one
// date. The time of day appears only when a task has one.
func GanttSpanText(start, end time.Time) string {
	const day = "Jan 2, 2006"
	if !GanttTaskHasTime(start, end) {
		if sameClockMoment(start, end) {
			return start.Format(day)
		}
		return start.Format(day) + " – " + end.Format(day)
	}
	const full = "Jan 2, 2006 15:04"
	if sameClockMoment(start, end) {
		return start.Format(full)
	}
	sy, sm, sd := start.Date()
	if ey, em, ed := end.Date(); sy == ey && sm == em && sd == ed {
		return start.Format(full) + " – " + end.Format("15:04")
	}
	return start.Format(full) + " – " + end.Format(full)
}

func sameClockMoment(a, b time.Time) bool { return ganttWall(a).Equal(ganttWall(b)) }

// GanttTipText is the tooltip for a task: its name, then its dates, with the
// time of day only when the task has one.
func GanttTipText(name string, start, end time.Time) string {
	if name == "" {
		return GanttSpanText(start, end)
	}
	return name + ": " + GanttSpanText(start, end)
}
