package timefmt

import (
	"strings"
	"testing"
	"time"
)

func TestRender_LayoutPresets(t *testing.T) {
	in := time.Date(2026, time.May, 28, 14, 30, 15, 0, time.UTC)
	tests := []struct {
		layout string
		want   string
	}{
		{"1/2/2006", "5/28/2026"},
		{"Monday, January 2, 2006", "Thursday, May 28, 2026"},
		{"2006-01-02", "2026-05-28"},
		{"3:04 PM", "2:30 PM"},
		{"15:04", "14:30"},
		{"15:04:05", "14:30:15"},
		{"2006-01-02 15:04", "2026-05-28 14:30"},
	}
	for _, tc := range tests {
		if got := Render(in, tc.layout); got != tc.want {
			t.Errorf("Render(%q) = %q; want %q", tc.layout, got, tc.want)
		}
	}
}

func TestRender_ZeroEmpty(t *testing.T) {
	if got := Render(time.Time{}, "2006-01-02"); got != "" {
		t.Errorf("Render(zero) should be empty; got %q", got)
	}
}

func TestLocalizeMonth_FrenchLong(t *testing.T) {
	fr := Locale{
		MonthNames: [12]string{
			"janvier", "février", "mars", "avril", "mai", "juin",
			"juillet", "août", "septembre", "octobre", "novembre", "décembre",
		},
	}
	in := "Friday, May 28, 2026"
	got := LocalizeMonth(in, fr)
	if !strings.Contains(got, "mai") {
		t.Errorf("LocalizeMonth should swap 'May' for 'mai'; got %q", got)
	}
}

func TestLocalizeMonth_ShortNames(t *testing.T) {
	jp := Locale{
		MonthNamesShort: [12]string{
			"1月", "2月", "3月", "4月", "5月", "6月",
			"7月", "8月", "9月", "10月", "11月", "12月",
		},
	}
	got := LocalizeMonth("2026 Jan 5", jp)
	if !strings.Contains(got, "1月") {
		t.Errorf("LocalizeMonth should swap 'Jan' for '1月'; got %q", got)
	}
}

func TestLocalizeWeekday(t *testing.T) {
	de := Locale{
		WeekdayNames: [7]string{
			"Sonntag", "Montag", "Dienstag", "Mittwoch",
			"Donnerstag", "Freitag", "Samstag",
		},
		WeekdayNamesShort: [7]string{
			"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa",
		},
	}
	got := LocalizeWeekday("Thursday Mon", de)
	if !strings.Contains(got, "Donnerstag") {
		t.Errorf("LocalizeWeekday should swap 'Thursday' for 'Donnerstag'; got %q", got)
	}
	if !strings.Contains(got, "Mo") {
		t.Errorf("LocalizeWeekday should swap 'Mon' for 'Mo'; got %q", got)
	}
}

func TestRender_AppliesActiveLocale(t *testing.T) {
	saved := ActiveLocale()
	defer SetActiveLocale(saved)

	custom := Locale{
		MonthNames: [12]string{
			"Januar", "Februar", "März", "April", "Mai", "Juni",
			"Juli", "August", "September", "Oktober", "November", "Dezember",
		},
		WeekdayNames: [7]string{
			"Sonntag", "Montag", "Dienstag", "Mittwoch",
			"Donnerstag", "Freitag", "Samstag",
		},
	}
	SetActiveLocale(custom)

	in := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC) // Thursday
	got := Render(in, "Monday, January 2, 2006")
	if !strings.Contains(got, "Mai") {
		t.Errorf("Render should apply active locale; got %q", got)
	}
	if !strings.Contains(got, "Donnerstag") {
		t.Errorf("Render should localise weekday; got %q", got)
	}
}

func TestRender_NumericLayoutSkipsLocale(t *testing.T) {
	saved := ActiveLocale()
	defer SetActiveLocale(saved)

	// Set a locale whose substitution would clash with numeric output if
	// it ever fired.
	SetActiveLocale(Locale{MonthNames: [12]string{
		"01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12",
	}})
	got := Render(time.Date(2026, 5, 28, 0, 0, 0, 0, time.UTC), "2006-01-02")
	if got != "2026-05-28" {
		t.Errorf("numeric layout should bypass localiser; got %q", got)
	}
}

func TestDateTimeHeaderLayoutDefault(t *testing.T) {
	saved := ActiveLocale()
	t.Cleanup(func() { SetActiveLocale(saved) })
	SetActiveLocale(LocaleEnglishUS)

	if got := DateTimeHeaderLayout(); got != "Mon, Jan 2, 3:04 PM" {
		t.Fatalf("DateTimeHeaderLayout() = %q; want US-English default", got)
	}
	in := time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC) // Thursday
	if got, want := Render(in, DateTimeHeaderLayout()), "Thu, May 28, 2:30 PM"; got != want {
		t.Errorf("Render with DateTimeHeaderLayout = %q; want %q", got, want)
	}
}

func TestDateTimeHeaderLayoutFallsBackWhenEmpty(t *testing.T) {
	saved := ActiveLocale()
	t.Cleanup(func() { SetActiveLocale(saved) })

	custom := LocaleEnglishUS
	custom.DateTimeHeaderLayout = ""
	SetActiveLocale(custom)

	if got, want := DateTimeHeaderLayout(), LocaleEnglishUS.DateTimeHeaderLayout; got != want {
		t.Errorf("DateTimeHeaderLayout() with empty field = %q; want fallback %q", got, want)
	}

	custom.DateTimeHeaderLayout = "Mon 2 Jan 15:04"
	custom.WeekdayNamesShort = [7]string{
		"Di", "Lu", "Ma", "Me", "Je", "Ve", "Sa",
	}
	custom.MonthNamesShort = [12]string{
		"Janv", "Fév", "Mar", "Avr", "Mai", "Jui",
		"Jul", "Aoû", "Sep", "Oct", "Nov", "Déc",
	}
	SetActiveLocale(custom)

	in := time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC) // Thursday
	if got, want := Render(in, DateTimeHeaderLayout()), "Je 28 Mai 14:30"; got != want {
		t.Errorf("Render with custom DateTimeHeaderLayout = %q; want %q", got, want)
	}
}
