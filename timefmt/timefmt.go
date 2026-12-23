package timefmt

import (
	"strings"
	"time"
)

// timeLayout is one wire format a server realistically emits for a
// timestamp column, tagged with whether it carries its own zone.
type timeLayout struct {
	layout string
	// zoned is false for the zone-less forms, which read in the loc
	// passed to ParseTimeIn (UTC for ParseTime).
	zoned bool
}

// timeLayouts are the wire formats a server realistically emits for a
// timestamp column, most specific first.
var timeLayouts = []timeLayout{
	{time.RFC3339Nano, true},
	{time.RFC3339, true},
	{"2006-01-02T15:04:05", false},
	{"2006-01-02 15:04:05.999999-07:00", true},
	{"2006-01-02 15:04:05", false},
	{"2006-01-02", false},
}

// ParseTimeIn parses s against the layouts above. Shared by data's
// row/column inference and by predicate's before/after comparisons,
// so a timestamp string parses the same way — and reads as the same
// instant — wherever it is compared. Zoned layouts keep their zone;
// zone-less layouts and the date-only layout are read in loc. A nil
// loc means UTC.
func ParseTimeIn(s string, loc *time.Location) (time.Time, bool) {
	if loc == nil {
		loc = time.UTC
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, l := range timeLayouts {
		if l.zoned {
			if t, err := time.Parse(l.layout, s); err == nil {
				return t, true
			}
		} else {
			if t, err := time.ParseInLocation(l.layout, s, loc); err == nil {
				return t, true
			}
		}
	}
	return time.Time{}, false
}

// ParseTime parses s in UTC. It is ParseTimeIn(s, time.UTC).
func ParseTime(s string) (time.Time, bool) {
	return ParseTimeIn(s, time.UTC)
}
