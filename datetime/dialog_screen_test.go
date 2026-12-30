package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// checkOpensOnScreen shows w in a dialog on a screen of 1400x900 and checks that
// each of open puts its own dialog on that screen, not in the card of the first.
func checkOpensOnScreen(t *testing.T, w core.Widget, open map[string]func()) {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachOverlayLayer(overlay.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	host := dialogs.NewDialog("host")
	host.SetContent(w)
	host.Show(1400, 900)
	for name, fn := range open {
		fn()
		shown := overlay.Widgets()
		top, ok := shown[len(shown)-1].(interface {
			ScreenSize() (w, h int)
			Close()
		})
		if !ok || len(shown) != 2 {
			t.Errorf("%s: %d dialogs are shown, want 2", name, len(shown))
			continue
		}
		if w, h := top.ScreenSize(); w != 1400 || h != 900 {
			t.Errorf("%s: opened on a screen of %dx%d", name, w, h)
		}
		top.Close()
	}
}

func TestMobilePickers_OpenOnTheScreen(t *testing.T) {
	date, clock := NewDatePickerMobile("d"), NewTimePickerMobile("t")
	both, dates := NewDateTimePickerMobile("dt"), NewDateRangePickerMobile("r")
	for name, c := range map[string]struct {
		picker core.Widget
		face   *core.BaseWidget
	}{
		"date":          {date, date.Field.Base()},
		"time":          {clock, clock.Field.Base()},
		"date and time": {both, both.Field.Base()},
		"date range":    {dates, dates.Field.Base()},
	} {
		checkOpensOnScreen(t, c.picker, map[string]func(){
			name: func() { c.face.OnMouseDown(&core.MouseEvent{}) },
		})
	}
}

// On a page the picker's dialog has the page's screen, and room for its body.
func TestMobilePicker_FitsAPhone(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	page := core.NewBaseWidget("page")
	p := NewDatePickerMobile("p")
	page.AddChild(p)
	page.SetBounds(render.Rect{W: 390, H: 844})
	p.Field.OnMouseDown(&core.MouseEvent{})
	b := p.dlg.Bounds()
	if !p.shell.Bounds().Contains(p.cal.Bounds().X, p.cal.Bounds().Y) || p.cal.Bounds().H < 200 || b.Intersect(page.Bounds()) != b {
		t.Errorf("the dialog is at %+v on a screen of 390x844", b)
	}
}

// Each opening of a mobile picker's dialog starts from the picker's value: OK
// without a pick keeps it, and a pick that was cancelled is gone.
func TestMobilePickers_DialogStartsFromTheValue(t *testing.T) {
	at := time.Date(2026, 3, 4, 15, 30, 0, 0, time.UTC)
	other := at.AddDate(0, 0, 9).Add(time.Hour)
	date, clock, both := NewDatePickerMobile("d"), NewTimePickerMobile("t"), NewDateTimePickerMobile("dt")
	for name, c := range map[string]struct {
		s     *pickerShell[time.Time]
		field *segmentedField
		body  func() time.Time
	}{
		"date": {date.pickerShell, date.Field.segmentedField, func() time.Time {
			if d := date.cal.Selected(); len(d) > 0 {
				return d[0]
			}
			return time.Time{}
		}},
		"time":          {clock.pickerShell, clock.Field.segmentedField, clock.clock.Value},
		"date and time": {both.pickerShell, both.Field.segmentedField, func() time.Time { return both.body.clock.Value() }},
	} {
		for _, v := range []time.Time{at, {}} {
			c.s.SetValue(v)
			want := c.s.Value()
			c.field.OnMouseDown(&core.MouseEvent{})
			c.s.shell.ActionHandlers[ActionOK]()
			if got := c.s.Value(); !got.Equal(want) {
				t.Errorf("%s: OK without a pick turned %v into %v", name, want, got)
			}
			unpicked := c.body()
			c.field.OnMouseDown(&core.MouseEvent{})
			c.s.toBody(other)
			c.s.onBody(other)
			c.s.shell.ActionHandlers[ActionCancel]()
			c.field.OnMouseDown(&core.MouseEvent{})
			if got := c.body(); !got.Equal(unpicked) {
				t.Errorf("%s: the dialog opens on the cancelled %v, want %v", name, got, unpicked)
			}
			c.s.shell.ActionHandlers[ActionOK]()
			if got := c.s.Value(); !got.Equal(want) {
				t.Errorf("%s: a cancelled pick turned %v into %v", name, want, got)
			}
		}
	}
	dates := NewDateRangePickerMobile("r")
	want := Range{Start: DateOnly(at), End: DateOnly(other)}
	dates.SetValue(want)
	dates.Field.OnMouseDown(&core.MouseEvent{})
	dates.shell.ActionHandlers[ActionOK]()
	if got := dates.Value(); got != want {
		t.Errorf("range: OK without a pick turned %v into %v", want, got)
	}
}
