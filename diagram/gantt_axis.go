package diagram

import (
	"strconv"
	"strings"
	"time"
)

// The time axis of a gantt chart is labelled with a d3 time format, as Mermaid
// draws it (`axisFormat %d/%m`). The reading of a format is d3-time-format's
// (version 4, locale en-US, local time): a `%` and a specifier letter, with the
// padding modifiers `-` (none), `_` (spaces) and `0`, and any other text copied.
// A `%` before a letter d3 has no specifier for gives the letter alone. Times
// are wall-clock times in UTC, as everywhere in the gantt model, so a label is
// the same on every machine.

var (
	d3Days   = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	d3Months = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
)

// d3Pad is d3's pad: the number in at least width digits with the fill,
// a minus sign in front of a negative one.
func d3Pad(v int, fill string, width int) string {
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	s := strconv.Itoa(v)
	if len(s) < width {
		s = strings.Repeat(fill, width-len(s)) + s
	}
	return sign + s
}

// FormatAxisTime writes t with a d3 time format.
func FormatAxisTime(t time.Time, spec string) string {
	r := []rune(spec)
	var b strings.Builder
	for i := 0; i < len(r); i++ {
		if r[i] != '%' {
			b.WriteRune(r[i])
			continue
		}
		i++
		c := ""
		if i < len(r) {
			c = string(r[i])
		}
		pad := "0"
		switch c {
		case "-":
			pad = ""
		case "_":
			pad = " "
		case "0":
			pad = "0"
		default:
			if c == "e" {
				pad = " "
			}
			b.WriteString(d3Format(t, c, pad))
			continue
		}
		i++
		c = ""
		if i < len(r) {
			c = string(r[i])
		}
		b.WriteString(d3Format(t, c, pad))
	}
	return b.String()
}

// d3Format is one specifier; an unknown one is itself.
func d3Format(t time.Time, c, pad string) string {
	yday := t.YearDay() - 1
	wday := int(t.Weekday())
	hour12 := t.Hour() % 12
	if hour12 == 0 {
		hour12 = 12
	}
	ms := t.Nanosecond() / 1e6
	switch c {
	case "a":
		return d3Days[wday][:3]
	case "A":
		return d3Days[wday]
	case "b":
		return d3Months[t.Month()-1][:3]
	case "B":
		return d3Months[t.Month()-1]
	case "c":
		return FormatAxisTime(t, "%x, %X")
	case "d", "e":
		return d3Pad(t.Day(), pad, 2)
	case "f":
		return d3Pad(ms, pad, 3) + "000"
	case "g":
		y, _ := t.ISOWeek()
		return d3Pad(y%100, pad, 2)
	case "G":
		y, _ := t.ISOWeek()
		return d3Pad(y%10000, pad, 4)
	case "H":
		return d3Pad(t.Hour(), pad, 2)
	case "I":
		return d3Pad(hour12, pad, 2)
	case "j":
		return d3Pad(yday+1, pad, 3)
	case "L":
		return d3Pad(ms, pad, 3)
	case "m":
		return d3Pad(int(t.Month()), pad, 2)
	case "M":
		return d3Pad(t.Minute(), pad, 2)
	case "p":
		if t.Hour() >= 12 {
			return "PM"
		}
		return "AM"
	case "q":
		return strconv.Itoa(1 + (int(t.Month())-1)/3)
	case "Q":
		return strconv.FormatInt(t.UnixMilli(), 10)
	case "s":
		ms := t.UnixMilli()
		sec := ms / 1000
		if ms < 0 && ms%1000 != 0 {
			sec--
		}
		return strconv.FormatInt(sec, 10)
	case "S":
		return d3Pad(t.Second(), pad, 2)
	case "u":
		if wday == 0 {
			return "7"
		}
		return strconv.Itoa(wday)
	case "U":
		return d3Pad((yday+7-wday)/7, pad, 2)
	case "V":
		_, w := t.ISOWeek()
		return d3Pad(w, pad, 2)
	case "w":
		return strconv.Itoa(wday)
	case "W":
		return d3Pad((yday+7-(wday+6)%7)/7, pad, 2)
	case "x":
		return FormatAxisTime(t, "%-m/%-d/%Y")
	case "X":
		return FormatAxisTime(t, "%-I:%M:%S %p")
	case "y":
		return d3Pad(t.Year()%100, pad, 2)
	case "Y":
		return d3Pad(t.Year()%10000, pad, 4)
	case "Z":
		return "+0000"
	case "%":
		return "%"
	}
	return c
}
