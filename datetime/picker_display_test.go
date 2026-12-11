package datetime

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

func TestDateRangePickerStatic_SetValueShowsTheRangeMonths(t *testing.T) {
	p := NewDateRangePickerStaticN("r", 2)
	p.SetValue(Range{
		Start: time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, time.June, 12, 0, 0, 0, 0, time.UTC),
	})
	want0 := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	want1 := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	if got := p.cals[0].Display(); !got.Equal(want0) {
		t.Errorf("cals[0].Display() = %v; want %v", got, want0)
	}
	if got := p.cals[1].Display(); !got.Equal(want1) {
		t.Errorf("cals[1].Display() = %v; want %v", got, want1)
	}
}

func TestDateRangePickerStatic_OneCalendarShowsStartMonth(t *testing.T) {
	p := NewDateRangePickerStaticN("r1", 1)
	p.SetValue(Range{
		Start: time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, time.May, 20, 0, 0, 0, 0, time.UTC),
	})
	want := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	if got := p.cals[0].Display(); !got.Equal(want) {
		t.Errorf("cals[0].Display() = %v; want %v", got, want)
	}
}

func TestDateRangePickerStatic_UserPickDoesNotMoveTheView(t *testing.T) {
	p := NewDateRangePickerStaticN("r", 2)
	p.SetValue(Range{
		Start: time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, time.June, 12, 0, 0, 0, 0, time.UTC),
	})
	before0 := p.cals[0].Display()
	before1 := p.cals[1].Display()
	p.cals[0].advanceRange(time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC))
	p.cals[0].advanceRange(time.Date(2026, time.June, 3, 0, 0, 0, 0, time.UTC))
	if got := p.cals[0].Display(); !got.Equal(before0) {
		t.Errorf("cals[0].Display() moved to %v; want %v", got, before0)
	}
	if got := p.cals[1].Display(); !got.Equal(before1) {
		t.Errorf("cals[1].Display() moved to %v; want %v", got, before1)
	}
}

func TestDateRangePickerStatic_EmptyValueKeepsStaggeredMonths(t *testing.T) {
	p := NewDateRangePickerStaticN("r", 2)
	p.SetValue(Range{})
	d0, d1 := p.cals[0].Display(), p.cals[1].Display()
	want1 := time.Date(d0.Year(), d0.Month(), 1, 0, 0, 0, 0, d0.Location()).AddDate(0, 1, 0)
	if !d1.Equal(want1) {
		t.Errorf("cals[1].Display() = %v; want one month after cals[0] (%v)", d1, want1)
	}
}

func TestDateTimePickerStatic_HeaderIsReadable(t *testing.T) {
	p := NewDateTimePickerStatic("dt")
	p.SetValue(time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC))
	want := "Thu, May 28, 2:30 PM"
	if p.Title != want {
		t.Errorf("Title = %q; want %q", p.Title, want)
	}
	if strings.Contains(p.Title, "2026-05-28") {
		t.Errorf("Title = %q; must not contain ISO date", p.Title)
	}
}

func TestDateTimePickerStatic_HeaderFollowsLocale(t *testing.T) {
	saved := timefmt.ActiveLocale()
	t.Cleanup(func() { timefmt.SetActiveLocale(saved) })

	loc := timefmt.LocaleEnglishUS
	loc.DateTimeHeaderLayout = "Mon 2 Jan 15:04"
	loc.WeekdayNamesShort = [7]string{
		"Di", "Lu", "Ma", "Me", "Je", "Ve", "Sa",
	}
	loc.MonthNamesShort = [12]string{
		"Janv", "Fév", "Mar", "Avr", "Mai", "Jui",
		"Jul", "Aoû", "Sep", "Oct", "Nov", "Déc",
	}
	timefmt.SetActiveLocale(loc)

	p := NewDateTimePickerStatic("dt-loc")
	v := time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC)
	p.SetValue(v)
	want := timefmt.Render(v, timefmt.DateTimeHeaderLayout())
	if want != "Je 28 Mai 14:30" {
		t.Fatalf("Render with custom header layout = %q; want %q", want, "Je 28 Mai 14:30")
	}
	if p.Title != want {
		t.Errorf("Title = %q; want locale layout %q", p.Title, want)
	}
}

func TestDateTimePickerStatic_ToolbarSpansBounds(t *testing.T) {
	p := NewDateTimePickerStatic("dt-span")
	p.SetValue(time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC))
	nat := p.Measure(render.Constraints{})
	tok := theme.Active().Tokens
	// No token uses magenta; anything left magenta after Draw is unpainted.
	sentinel := color.RGBA{R: 0xFF, G: 0x00, B: 0xFF, A: 0xFF}
	for _, w := range []int{nat.W, nat.W + 64} {
		p.Layout(render.Rect{W: w, H: nat.H})
		surf := canvas.NewCPUSurface(w, nat.H)
		surf.FillRect(image.Rect(0, 0, w, nat.H), sentinel)
		p.Draw(surf)
		img := surf.Image()
		if got := img.RGBAAt(w-1, tok.PickerToolbarHeight/2); got != tok.Primary {
			t.Errorf("width %d: band pixel at (%d, %d) = %v; want Primary %v",
				w, w-1, tok.PickerToolbarHeight/2, got, tok.Primary)
		}
		// Near-bottom body row: the card rounds the extreme corner, so
		// sample just above it; the surface must still reach the edge.
		y := nat.H - 1 - 16
		rightmost := -1
		for x := w - 1; x >= 0; x-- {
			if img.RGBAAt(x, y) != sentinel {
				rightmost = x
				break
			}
		}
		if rightmost != w-1 {
			t.Errorf("width %d: body row y=%d reaches x=%d; want %d",
				w, y, rightmost, w-1)
		}
	}
}
