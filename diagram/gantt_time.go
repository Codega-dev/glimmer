package diagram

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// The date arithmetic of a gantt chart is dayjs's, as Mermaid 12.4.1 uses it
// (dayjs 1.11 with its customParseFormat, advancedFormat and isoWeek plugins),
// worked on wall-clock time: every time here is a [time.Time] in UTC that
// stands for the clock reading, never for an instant. A schedule is therefore
// the same on every machine and in every season. Mermaid itself works in the
// browser's zone, where a day can be 23 or 25 hours long; in UTC it never is.
//
// Strict parsing is dayjs's: the text is read loosely with the format's
// tokens, then written back with the same format, and the result must equal
// the text. That is why `2014-13-45` is no date and `2014-1-1` is none for
// `YYYY-MM-DD`.

const jsMaxMs = 8.64e15

// jsTimeFromMs is JavaScript's TimeClip: a millisecond count inside the range
// of a Date, with its fraction cut off.
func jsTimeFromMs(ms float64) (time.Time, bool) {
	if math.IsNaN(ms) || math.Abs(ms) > jsMaxMs {
		return time.Time{}, false
	}
	return time.UnixMilli(int64(math.Trunc(ms))).UTC(), true
}

func jsMs(t time.Time) float64 { return float64(t.UnixMilli()) }

// jsMakeDate is `new Date(y, mo, d, h, mi, s, ms)` (and Date.UTC, which in
// wall-clock time is the same): months, days and the rest roll over, and a
// year from 0 to 99 means 1900 to 1999.
func jsMakeDate(y, mo, d, h, mi, s, ms float64) (time.Time, bool) {
	y = math.Trunc(y)
	if y >= 0 && y <= 99 {
		y += 1900
	}
	return jsMakeDateRaw(y, mo, d, h, mi, s, ms)
}

// jsMakeDateRaw is jsMakeDate for a year that means what it says.
func jsMakeDateRaw(y, mo, d, h, mi, s, ms float64) (time.Time, bool) {
	for _, v := range []float64{y, mo, d, h, mi, s, ms} {
		if math.IsNaN(v) || math.Abs(v) > 1e9 {
			return time.Time{}, false
		}
	}
	y, mo, d = math.Trunc(y), math.Trunc(mo), math.Trunc(d)
	day := time.Date(int(y), time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, int(mo), int(d)-1)
	return jsTimeFromMs(jsMs(day) + math.Trunc(h)*3600000 + math.Trunc(mi)*60000 + math.Trunc(s)*1000 + math.Trunc(ms))
}

func jsLen(s string) int { return len(utf16.Encode([]rune(s))) }

// jsSlice is s.slice(from) with JavaScript's UTF-16 indices.
func jsSlice(s string, from int) string {
	u := utf16.Encode([]rune(s))
	if from >= len(u) {
		return ""
	}
	return string(utf16.Decode(u[from:]))
}

const jsSpaceClass = `\t\n\v\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

var (
	djTokenRe    = regexp.MustCompile(`(\[[^\[]*\])|([-_:/.,()` + jsSpaceClass + `]+)|(A|a|Q|YYYY|YY?|ww?|MM?M?M?|Do|DD?|hh?|HH?|mm?|ss?|S{1,3}|z|ZZ?)`)
	djLocaleRe   = regexp.MustCompile(`(\[[^\]]+\])|(LTS?|l{1,4}|L{1,4})`)
	djDigit      = regexp.MustCompile(`\d`)
	djDigit2     = regexp.MustCompile(`\d\d`)
	djDigits12   = regexp.MustCompile(`\d\d?`)
	djDigits3    = regexp.MustCompile(`\d{3}`)
	djDigitsY    = regexp.MustCompile(`[+-]?\d+`)
	djDigits4    = regexp.MustCompile(`\d{4}`)
	djWord       = regexp.MustCompile(`\d*[^-_:/,()` + jsSpaceClass + `\d]+`)
	djZoneRe     = regexp.MustCompile(`[+-]\d\d:?(\d\d)?|Z`)
	djZoneParts  = regexp.MustCompile(`[+-]|\d\d`)
	djAnyDigits  = regexp.MustCompile(`\d+`)
	djMonthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	djDayNames   = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
)

// djParts is what the tokens of a format read out of a text.
type djParts struct {
	year, month, day, hours, minutes, seconds, ms, week float64
	zone                                                bool
	offset                                              float64
	hoursSet                                            bool
	afternoon                                           int // 0 unset, 1 am, 2 pm
}

type djToken struct {
	literal string
	name    string // a token with a parser
}

// djTokens splits a format as dayjs's customParseFormat does. ok is false
// where dayjs throws: a locale token (`L`, `LT`, `l`...) outside brackets,
// which needs a locale table the default locale does not have, and an empty
// format.
func djTokens(format string) (toks []djToken, ok bool) {
	for _, m := range djLocaleRe.FindAllStringSubmatch(format, -1) {
		if m[2] != "" {
			return nil, false
		}
	}
	ms := djTokenRe.FindAllString(format, -1)
	if len(ms) == 0 {
		return nil, false
	}
	for _, m := range ms {
		switch m {
		case "A", "a", "Q", "S", "SS", "SSS", "s", "ss", "m", "mm", "H", "h", "HH", "hh", "D", "DD", "Do", "w", "ww",
			"M", "MM", "MMM", "MMMM", "Y", "YY", "YYYY", "Z", "ZZ":
			toks = append(toks, djToken{name: m})
		case "z":
			// A token with no parser: text that is skipped by its length.
			toks = append(toks, djToken{literal: m})
		default:
			// A separator, or a bracketed literal with its brackets off.
			if strings.HasPrefix(m, "[") {
				m = m[1 : len(m)-1]
			}
			toks = append(toks, djToken{literal: m})
		}
	}
	return toks, true
}

// djLoose is dayjs's loose reading of e with the tokens. ok is false where it
// throws.
func djLoose(e string, toks []djToken) (p djParts, ok bool) {
	r := 0
	atoi := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
	for _, tk := range toks {
		if tk.name == "" {
			r += jsLen(tk.literal)
			continue
		}
		h := jsSlice(e, r)
		var re *regexp.Regexp
		switch tk.name {
		case "A", "a", "Do", "MMM", "MMMM":
			re = djWord
		case "Q", "S":
			re = djDigit
		case "SS", "DD", "ww", "MM", "YY":
			re = djDigit2
		case "SSS":
			re = djDigits3
		case "s", "ss", "m", "mm", "H", "h", "HH", "hh", "D", "w", "M":
			re = djDigits12
		case "Y":
			re = djDigitsY
		case "YYYY":
			re = djDigits4
		case "Z", "ZZ":
			re = djZoneRe
		}
		loc := re.FindStringIndex(h)
		if loc == nil {
			return p, false
		}
		u := h[loc[0]:loc[1]]
		switch tk.name {
		case "A":
			p.afternoon = 1
			if u == "PM" {
				p.afternoon = 2
			}
		case "a":
			p.afternoon = 1
			if u == "pm" {
				p.afternoon = 2
			}
		case "Q":
			p.month = 3*(atoi(u)-1) + 1
		case "S":
			p.ms = 100 * atoi(u)
		case "SS":
			p.ms = 10 * atoi(u)
		case "SSS":
			p.ms = atoi(u)
		case "s", "ss":
			p.seconds = atoi(u)
		case "m", "mm":
			p.minutes = atoi(u)
		case "H", "h", "HH", "hh":
			p.hours, p.hoursSet = atoi(u), true
		case "D", "DD":
			p.day = atoi(u)
		case "Do":
			d := djAnyDigits.FindString(u)
			if d == "" {
				return p, false
			}
			p.day = atoi(d)
			for n := 1; n <= 31; n++ {
				if djOrdinal(n) == u {
					p.day = float64(n)
				}
			}
		case "w", "ww":
			p.week = atoi(u)
		case "M", "MM":
			p.month = atoi(u)
		case "MMM":
			n := 0
			for i, name := range djMonthNames {
				if name[:3] == u {
					n = i + 1
					break
				}
			}
			if n < 1 {
				return p, false
			}
			p.month = float64(n % 12)
			if n%12 == 0 {
				p.month = float64(n)
			}
		case "MMMM":
			n := 0
			for i, name := range djMonthNames {
				if name == u {
					n = i + 1
					break
				}
			}
			if n < 1 {
				return p, false
			}
			p.month = float64(n)
		case "Y":
			p.year = atoi(u)
		case "YY":
			v := atoi(u)
			if v > 68 {
				v += 1900
			} else {
				v += 2000
			}
			p.year = v
		case "YYYY":
			p.year = atoi(u)
		case "Z", "ZZ":
			p.zone = true
			p.offset = 0
			if u != "Z" {
				parts := djZoneParts.FindAllString(u, -1)
				n := 60 * atoi(parts[1])
				if len(parts) > 2 {
					n += atoi(parts[2])
				}
				switch {
				case n == 0:
					p.offset = 0
				case parts[0] == "+":
					p.offset = -n
				default:
					p.offset = n
				}
			}
		}
		e = strings.Replace(e, u, "", 1)
	}
	if p.afternoon != 0 && p.hoursSet {
		if p.afternoon == 2 {
			if p.hours < 12 {
				p.hours += 12
			}
		} else if p.hours == 12 {
			p.hours = 0
		}
	}
	return p, true
}

// djOrdinal is dayjs's English ordinal with its brackets taken off: 1st, 22nd.
func djOrdinal(n int) string {
	s := []string{"th", "st", "nd", "rd"}
	v := n % 100
	suffix := s[0]
	if i := (v - 20) % 10; i >= 0 && i < 4 {
		suffix = s[i]
	} else if v >= 0 && v < 4 {
		suffix = s[v]
	}
	return strconv.Itoa(n) + suffix
}

// dayjsParse is `dayjs(text, format, true)`. today supplies the date parts a
// format leaves out (dayjs takes them from the clock); usedToday says it did.
func dayjsParse(text, format string, today time.Time) (t time.Time, ok, usedToday bool) {
	if format == "x" || format == "X" {
		mult := 1.0
		if format == "X" {
			mult = 1000
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
		if text == "" || strings.TrimSpace(text) == "" {
			v, err = 0, nil
		}
		if err != nil {
			return time.Time{}, false, false
		}
		t, ok = jsTimeFromMs(v * mult)
		if !ok {
			return t, false, false
		}
		if s, fok := dayjsFormat(t, format); !fok || s != text {
			return time.Time{}, false, false
		}
		return t, true, false
	}
	toks, tokOK := djTokens(format)
	if !tokOK {
		return time.Time{}, false, false
	}
	p, ok := djLoose(text, toks)
	if !ok {
		return time.Time{}, false, false
	}
	ty, tm, td := today.Date()
	day := p.day
	if day == 0 {
		if p.year != 0 || p.month != 0 {
			day = 1
		} else {
			day = float64(td)
		}
	}
	year := p.year
	if year == 0 {
		year = float64(ty)
		usedToday = true
	}
	month := 0.0
	if !(p.year != 0 && p.month == 0) {
		if p.month > 0 {
			month = p.month - 1
		} else {
			month = float64(tm) - 1
		}
	}
	ms := p.ms
	if p.zone {
		ms += 60 * p.offset * 1e3
	}
	if p.week != 0 {
		// dayjs calls .week(), a method of a plugin Mermaid does not load.
		return time.Time{}, false, false
	}
	t, ok = jsMakeDate(year, month, day, p.hours, p.minutes, p.seconds, ms)
	if !ok {
		return time.Time{}, false, false
	}
	if s, fok := dayjsFormat(t, format); !fok || s != text {
		return time.Time{}, false, false
	}
	return t, true, usedToday
}

var (
	djAdvancedRe = regexp.MustCompile(`\[([^\]]+)\]|Q|wo|ww|w|WW|W|zzz|z|gggg|GGGG|Do|X|x|k{1,2}|S`)
	djFormatRe   = regexp.MustCompile(`\[([^\]]+)\]|YYYY|YY|M{1,4}|D{1,2}|d{1,4}|H{1,2}|h{1,2}|a|A|m{1,2}|s{1,2}|Z{1,2}|SSS`)
)

func djPad(v string, n int) string {
	if len(v) >= n {
		return v
	}
	return strings.Repeat("0", n-len(v)) + v
}

// dayjsFormat is `dayjs(t).format(format)` with the advancedFormat plugin. ok
// is false where dayjs would throw: week-of-year and zone-name tokens need
// plugins Mermaid does not load.
func dayjsFormat(t time.Time, format string) (string, bool) {
	if format == "" {
		format = "YYYY-MM-DDTHH:mm:ssZ"
	}
	ok := true
	pre := djAdvancedRe.ReplaceAllStringFunc(format, func(m string) string {
		if strings.HasPrefix(m, "[") {
			return m
		}
		switch m {
		case "Q":
			return strconv.Itoa((int(t.Month()) + 2) / 3)
		case "Do":
			return "[" + djOrdinal(t.Day()) + "]"
		case "gggg", "wo", "ww", "w", "zzz", "z":
			ok = false
			return m
		case "GGGG":
			y, _ := t.ISOWeek()
			return strconv.Itoa(y)
		case "W", "WW":
			_, w := t.ISOWeek()
			n := 1
			if m == "WW" {
				n = 2
			}
			return djPad(strconv.Itoa(w), n)
		case "k", "kk":
			h := t.Hour()
			if h == 0 {
				h = 24
			}
			n := 1
			if m == "kk" {
				n = 2
			}
			return djPad(strconv.Itoa(h), n)
		case "X":
			return strconv.FormatInt(int64(math.Floor(jsMs(t)/1000)), 10)
		case "x":
			return strconv.FormatInt(t.UnixMilli(), 10)
		}
		return m
	})
	if !ok {
		return "", false
	}
	mon := int(t.Month()) - 1
	h12 := t.Hour() % 12
	if h12 == 0 {
		h12 = 12
	}
	ampm := "AM"
	if t.Hour() >= 12 {
		ampm = "PM"
	}
	year := strconv.Itoa(t.Year())
	short := func(s string, n int) string {
		if len(s) > n {
			return s[:n]
		}
		return s
	}
	out := djFormatRe.ReplaceAllStringFunc(pre, func(m string) string {
		if strings.HasPrefix(m, "[") {
			return m[1 : len(m)-1]
		}
		switch m {
		case "YY":
			if len(year) > 2 {
				return year[len(year)-2:]
			}
			return year
		case "YYYY":
			return djPad(year, 4)
		case "M":
			return strconv.Itoa(mon + 1)
		case "MM":
			return djPad(strconv.Itoa(mon+1), 2)
		case "MMM":
			return short(djMonthNames[mon], 3)
		case "MMMM":
			return djMonthNames[mon]
		case "D":
			return strconv.Itoa(t.Day())
		case "DD":
			return djPad(strconv.Itoa(t.Day()), 2)
		case "d":
			return strconv.Itoa(int(t.Weekday()))
		case "dd":
			return short(djDayNames[t.Weekday()], 2)
		case "ddd":
			return short(djDayNames[t.Weekday()], 3)
		case "dddd":
			return djDayNames[t.Weekday()]
		case "H":
			return strconv.Itoa(t.Hour())
		case "HH":
			return djPad(strconv.Itoa(t.Hour()), 2)
		case "h":
			return strconv.Itoa(h12)
		case "hh":
			return djPad(strconv.Itoa(h12), 2)
		case "a":
			return strings.ToLower(ampm)
		case "A":
			return ampm
		case "m":
			return strconv.Itoa(t.Minute())
		case "mm":
			return djPad(strconv.Itoa(t.Minute()), 2)
		case "s":
			return strconv.Itoa(t.Second())
		case "ss":
			return djPad(strconv.Itoa(t.Second()), 2)
		case "SSS":
			return djPad(strconv.Itoa(t.Nanosecond()/1e6), 3)
		case "Z":
			return "+00:00"
		}
		// ZZ has no entry: dayjs falls back to the zone without its colon.
		return "+0000"
	})
	return out, true
}

// --- JavaScript's Date parser ------------------------------------------------------

var (
	isoDateRe = regexp.MustCompile(`^([+-]\d{6}|\d{4})(?:-(\d\d)(?:-(\d\d))?)?(?:T(\d\d):(\d\d)(?::(\d\d)(?:[.,](\d+))?)?(Z|[+-]\d\d:?\d\d)?)?$`)
	jsWordRe  = regexp.MustCompile(`[A-Za-z]+|\d+|[^\sA-Za-z\d]`)
	// jsGluedRe finds a word run into a number, which V8 does not read.
	jsGluedRe = regexp.MustCompile(`[A-Za-z]\d|\d[A-Za-z]`)
)

var jsMonthAbbr = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}

var jsZoneHours = map[string]int{"utc": 0, "gmt": 0, "ut": 0, "z": 0, "est": -5, "edt": -4, "cst": -6, "cdt": -5, "mst": -7, "mdt": -6, "pst": -8, "pdt": -7}

// jsDateParse is `new Date(text)`, for what a gantt chart meets: the ISO forms
// with their lenient days, a year, month and day in any of the usual
// spellings, month names, a time of day and a zone. What V8's legacy parser
// reads beyond that (a lone small number, two-digit years in odd places) is
// not read here and gives ok false.
func jsDateParse(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	if m := isoDateRe.FindStringSubmatch(s); m != nil {
		num := func(i int, def float64) float64 {
			if m[i] == "" {
				return def
			}
			v, _ := strconv.ParseFloat(m[i], 64)
			return v
		}
		if m[1] == "-000000" {
			return time.Time{}, false
		}
		year := num(1, 0)
		mon, day := num(2, 1), num(3, 1)
		h, mi, sec := num(4, 0), num(5, 0), num(6, 0)
		ms := 0.0
		if m[7] != "" {
			f := (m[7] + "000")[:3]
			ms, _ = strconv.ParseFloat(f, 64)
		}
		if mon < 1 || mon > 12 || day < 1 || day > 31 || h > 24 || mi > 59 || sec > 59 || (h == 24 && (mi != 0 || sec != 0 || ms != 0)) {
			return time.Time{}, false
		}
		if m[8] != "" && m[8] != "Z" {
			sign := 1.0
			if m[8][0] == '-' {
				sign = -1
			}
			digits := strings.ReplaceAll(m[8][1:], ":", "")
			oh, _ := strconv.ParseFloat(digits[:2], 64)
			om, _ := strconv.ParseFloat(digits[2:], 64)
			ms -= sign * (oh*60 + om) * 60 * 1000
		}
		return jsMakeDateRaw(year, mon-1, day, h, mi, sec, ms)
	}
	return jsLegacyParse(s)
}

// jsLegacyParse reads the non-ISO spellings.
func jsLegacyParse(s string) (time.Time, bool) {
	if jsGluedRe.MatchString(s) {
		return time.Time{}, false
	}
	toks := jsWordRe.FindAllString(s, -1)
	var nums []string // the date's numbers, in order
	month := -1
	h, mi, sec, ms := 0.0, 0.0, 0.0, 0.0
	pm, am := false, false
	offset := 0.0
	hasTime := false
	for i := 0; i < len(toks); i++ {
		tk := toks[i]
		c := tk[0]
		switch {
		case c >= '0' && c <= '9':
			if i+1 < len(toks) && toks[i+1] == ":" && !hasTime {
				// a time: h:mm[:ss[.fff]]
				hasTime = true
				h, _ = strconv.ParseFloat(tk, 64)
				if i+2 >= len(toks) || toks[i+2][0] < '0' || toks[i+2][0] > '9' {
					return time.Time{}, false
				}
				mi, _ = strconv.ParseFloat(toks[i+2], 64)
				i += 2
				if i+2 < len(toks) && toks[i+1] == ":" && toks[i+2][0] >= '0' && toks[i+2][0] <= '9' {
					sec, _ = strconv.ParseFloat(toks[i+2], 64)
					i += 2
					if i+2 < len(toks) && toks[i+1] == "." && toks[i+2][0] >= '0' && toks[i+2][0] <= '9' {
						ms, _ = strconv.ParseFloat((toks[i+2] + "000")[:3], 64)
						i += 2
					}
				}
				continue
			}
			nums = append(nums, tk)
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z':
			w := strings.ToLower(tk)
			switch {
			case w == "am" || w == "pm":
				if !hasTime {
					return time.Time{}, false
				}
				am, pm = w == "am", w == "pm"
			case w == "t" && len(nums) > 0:
			default:
				if hrs, ok := jsZoneHours[w]; ok {
					offset = float64(hrs) * 60
					continue
				}
				found := false
				if len(w) >= 3 {
					for k, name := range djMonthNames {
						if strings.HasPrefix(strings.ToLower(name), w) {
							month, found = k, true
							break
						}
					}
				}
				// Any other word is ignored before the first number and is an
				// error after it.
				if !found && (len(nums) > 0 || hasTime) {
					return time.Time{}, false
				}
			}
		case (c == '+' || c == '-') && hasTime && i+1 < len(toks) && toks[i+1][0] >= '0' && toks[i+1][0] <= '9':
			d := toks[i+1]
			var oh, om float64
			if len(d) == 4 {
				oh, _ = strconv.ParseFloat(d[:2], 64)
				om, _ = strconv.ParseFloat(d[2:], 64)
			} else {
				oh, _ = strconv.ParseFloat(d, 64)
			}
			sign := 1.0
			if c == '-' {
				sign = -1
			}
			offset = sign * (oh*60 + om)
			i++
		case c == '/' || c == '-' || c == '.' || c == ',' || c == '(' || c == ')':
		default:
			return time.Time{}, false
		}
	}
	var y, mo, d float64
	val := func(i int) float64 { v, _ := strconv.ParseFloat(nums[i], 64); return v }
	fullYear := func(i int) float64 {
		v := val(i)
		if len(nums[i]) <= 2 {
			if v < 50 {
				return 2000 + v
			}
			return 1900 + v
		}
		return v
	}
	switch {
	case month >= 0 && len(nums) == 2:
		mo = float64(month)
		if len(nums[0]) >= 3 || val(0) > 31 {
			y, d = val(0), val(1)
		} else {
			d, y = val(0), fullYear(1)
		}
	case month >= 0 && len(nums) == 1:
		mo = float64(month)
		if v := val(0); len(nums[0]) < 3 && v >= 1 && v <= 31 {
			d, y = v, 2001
		} else {
			y, d = val(0), 1
		}
	case month < 0 && len(nums) == 3:
		if len(nums[0]) >= 3 || val(0) > 31 {
			y, mo, d = val(0), val(1)-1, val(2)
		} else {
			mo, d, y = val(0)-1, val(1), fullYear(2)
		}
	case month < 0 && len(nums) == 2:
		// A month and a day, in the year V8 uses when there is none.
		mo, d, y = val(0)-1, val(1), 2001
	case month < 0 && len(nums) == 1:
		// A lone number is a month (1 to 12), a year (0 is 2000, 32 to 99 are
		// 2032 to 1999) or, from three digits, a year as it is.
		v := val(0)
		switch {
		case len(nums[0]) >= 4 || v >= 100:
			y, d = v, 1
		case v == 0:
			y, d = 2000, 1
		case v <= 12:
			mo, d, y = v-1, 1, 2001
		case v >= 32:
			y, d = fullYear(0), 1
		default:
			return time.Time{}, false
		}
	default:
		return time.Time{}, false
	}
	if mo < 0 || mo > 11 || d < 1 || d > 31 || h > 24 || mi > 59 || sec > 59 {
		return time.Time{}, false
	}
	if (pm || am) && h > 12 {
		return time.Time{}, false
	}
	if pm && h < 12 {
		h += 12
	} else if am && h == 12 {
		h = 0
	}
	return jsMakeDateRaw(y, mo, d, h, mi, sec, ms-offset*60*1000)
}

// --- durations ------------------------------------------------------------------

var durationRe = regexp.MustCompile(`^(\d+(?:\.\d+)?)([Mdhmswy]|ms)$`)

// ganttParseDuration is Mermaid's parseDuration: a number and one of the units
// y M w d h m s ms.
func ganttParseDuration(s string) (v float64, unit string, ok bool) {
	m := durationRe.FindStringSubmatch(strings.TrimFunc(s, isJSSpaceRune))
	if m == nil {
		return 0, "", false
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, "", false
	}
	return v, m[2], true
}

func isJSSpaceRune(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\v', '\f', '\r', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// jsRound is Math.round for the non-negative numbers a duration holds.
func jsRound(x float64) float64 { return math.Floor(x + 0.5) }

// dayjsAdd is `dayjs(t).add(v, unit)`: days and weeks are calendar days (a
// fraction is rounded), months and years move the calendar and keep the day
// of the month where it fits (a fraction is cut off), the rest are
// milliseconds. ok is false where the result is not a date.
func dayjsAdd(t time.Time, v float64, unit string) (time.Time, bool) {
	switch unit {
	case "d", "w":
		n := 1.0
		if unit == "w" {
			n = 7
		}
		days := jsRound(n * v)
		if math.IsNaN(days) || math.Abs(days) > 1e9 {
			return time.Time{}, false
		}
		return jsTimeFromMs(jsMs(t) + days*86400000)
	case "M", "y":
		whole := math.Trunc(v)
		if math.Abs(whole) > 1e7 {
			return time.Time{}, false
		}
		months := int(whole)
		if unit == "y" {
			months *= 12
		}
		first := time.Date(t.Year(), t.Month(), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC).AddDate(0, months, 0)
		day := t.Day()
		dim := time.Date(first.Year(), first.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		if day > dim {
			day = dim
		}
		out := time.Date(first.Year(), first.Month(), day, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
		return jsTimeFromMs(jsMs(out))
	}
	step := map[string]float64{"h": 3600000, "m": 60000, "s": 1000, "ms": 1}[unit]
	return jsTimeFromMs(jsMs(t) + v*step)
}

// addDays is dayjs's `.add(n, 'd')` for a whole number of days.
func addDays(t time.Time, n int) time.Time { return t.AddDate(0, 0, n) }
