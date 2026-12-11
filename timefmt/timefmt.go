package timefmt

import (
	"strings"
	"time"
)

// timeLayouts are the wire formats a server realistically emits for a
// timestamp column, most specific first.
var timeLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05.999999-07:00",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

// ParseTime parses s against the layouts above. Shared by data's
// row/column inference and by predicate's before/after comparisons,
// so a timestamp string parses the same way — and reads as the same
// instant — wherever it is compared.
func ParseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, l := range timeLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
