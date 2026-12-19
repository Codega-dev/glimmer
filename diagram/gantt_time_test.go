package diagram

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

// The date arithmetic is checked against the libraries Mermaid 12.4.1 uses:
// testdata/gantt_dayjs.json and gantt_axis_d3.json are written by
// diagram/mermaid/testdata/conformance/gen/units.mjs (TZ=UTC, the clock at
// 2030-06-15).

var unitsToday = time.Date(2030, 6, 15, 9, 30, 0, 0, time.UTC)

func isoOf(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

// jsISO is the way JavaScript writes a date: a year outside 0..9999 is a sign
// and six digits.
func jsISO(t time.Time) string {
	y := t.Year()
	if y >= 0 && y <= 9999 {
		return isoOf(t)
	}
	sign := "+"
	if y < 0 {
		sign, y = "-", -y
	}
	return sign + pad6(y) + t.Format("-01-02T15:04:05.000Z")
}

func pad6(y int) string {
	s := "000000" + itoa(y)
	return s[len(s)-6:]
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

func parseISO(t *testing.T, s string) time.Time {
	t.Helper()
	text := s
	years := 0
	if len(text) > 7 && (text[0] == '+' || text[0] == '-') {
		y := 0
		for _, c := range text[1:7] {
			y = y*10 + int(c-'0')
		}
		if text[0] == '-' {
			y = -y
		}
		years = y - 2000
		text = "2000" + text[7:]
	}
	v, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		t.Fatalf("%q: %v", s, err)
	}
	return v.UTC().AddDate(years, 0, 0)
}

type unitsFile struct {
	Parses  [][]*string `json:"parses"`
	Formats [][]*string `json:"formats"`
	Dates   [][]*string `json:"dates"`
	Adds    [][]any     `json:"adds"`
}

func loadUnits(t *testing.T) unitsFile {
	b, err := os.ReadFile("testdata/gantt_dayjs.json")
	if err != nil {
		t.Fatal(err)
	}
	var u unitsFile
	if err := json.Unmarshal(b, &u); err != nil {
		t.Fatal(err)
	}
	return u
}

func str(p *string) string {
	if p == nil {
		return "<invalid>"
	}
	return *p
}

func TestDayjsParse_AgainstDayjs(t *testing.T) {
	u := loadUnits(t)
	bad := 0
	for _, c := range u.Parses {
		format, text := *c[0], *c[1]
		got, ok, _ := dayjsParse(text, format, unitsToday)
		want := str(c[2])
		have := "<invalid>"
		if ok {
			have = jsISO(got)
		}
		if have != want {
			bad++
			t.Errorf("dayjs(%q, %q, true): got %s, want %s", text, format, have, want)
		}
	}
	t.Logf("%d parses, %d differ", len(u.Parses), bad)
}

func TestDayjsFormat_AgainstDayjs(t *testing.T) {
	u := loadUnits(t)
	for _, c := range u.Formats {
		d, spec := parseISO(t, *c[0]), *c[1]
		got, ok := dayjsFormat(d, spec)
		want := str(c[2])
		if !ok {
			got = "<invalid>"
		}
		// A format dayjs throws on has no text; one that has no week-year plugin
		// gives "<invalid>" here and a thrown error there, which the fixture
		// records as null.
		if got != want {
			t.Errorf("dayjs(%s).format(%q): got %q, want %q", *c[0], spec, got, want)
		}
	}
}

func TestJSDateParse_AgainstTheEngine(t *testing.T) {
	u := loadUnits(t)
	bad := 0
	for _, c := range u.Dates {
		text := *c[0]
		got, ok := jsDateParse(text)
		have := "<invalid>"
		if ok {
			have = jsISO(got)
		}
		if want := str(c[1]); have != want {
			bad++
			t.Errorf("new Date(%q): got %s, want %s", text, have, want)
		}
	}
	t.Logf("%d texts, %d differ", len(u.Dates), bad)
}

func TestDayjsAdd_AgainstDayjs(t *testing.T) {
	u := loadUnits(t)
	for _, c := range u.Adds {
		start := parseISO(t, c[0].(string))
		v, unit := c[1].(float64), c[2].(string)
		got, ok := dayjsAdd(start, v, unit)
		have := "<invalid>"
		if ok {
			have = jsISO(got)
		}
		want := "<invalid>"
		if s, isStr := c[3].(string); isStr {
			want = s
		}
		if have != want {
			t.Errorf("dayjs(%s).add(%v, %q): got %s, want %s", c[0], v, unit, have, want)
		}
	}
}

func TestFormatAxisTime_AgainstD3(t *testing.T) {
	b, err := os.ReadFile("testdata/gantt_axis_d3.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]any
	if err := json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		ms, spec, want := int64(r[0].(float64)), r[1].(string), r[2].(string)
		if got := FormatAxisTime(time.UnixMilli(ms).UTC(), spec); got != want {
			t.Errorf("d3.timeFormat(%q)(%d): got %q, want %q", spec, ms, got, want)
		}
	}
	if len(rows) < 200 {
		t.Errorf("%d axis cases", len(rows))
	}
}

func TestParseDuration(t *testing.T) {
	for in, want := range map[string]string{"1d": "1 d", "2w": "2 w", "1ms": "1 ms", "0.1s": "0.1 s", "1f": "", "1.5M": "1.5 M", " 3m ": "3 m", ".5d": "", "5": "", "1e3d": "", "-1d": ""} {
		v, unit, ok := ganttParseDuration(in)
		got := ""
		if ok {
			got = jsNumberText(v) + " " + unit
		}
		if got != want {
			t.Errorf("parseDuration(%q) = %q, want %q", in, got, want)
		}
	}
}

func jsNumberText(v float64) string { return JSNumber(v) }
