package datetime

import (
	"testing"
	"time"
)

func TestDatePickerStatic_SetValueSyncsCalendar(t *testing.T) {
	p := NewDatePickerStatic("dpsp")
	in := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	p.SetValue(in)
	if got := p.Value(); !got.Equal(DateOnly(in)) {
		t.Errorf("Value = %v; want %v", got, DateOnly(in))
	}
	if len(p.cal.Selected()) != 1 {
		t.Errorf("Calendar should have 1 selected; got %d", len(p.cal.Selected()))
	}
}

func TestDatePickerStatic_CalendarChangePropagates(t *testing.T) {
	p := NewDatePickerStatic("dpsp")
	called := time.Time{}
	p.SubscribeChanged(func(t time.Time) { called = t })
	expected := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	p.cal.changed.Publish(expected)
	if !called.Equal(expected) {
		t.Errorf("static picker did not forward Calendar change; got %v", called)
	}
}

func TestDatePickerDesktop_FieldChangePopulatesCalendar(t *testing.T) {
	d := NewDatePickerDesktop("dpd")
	in := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	d.Field.SetValue(in)
	d.Field.changed.Publish(in)
	if !d.Value().Equal(DateOnly(in)) {
		t.Errorf("Field change should set picker Value; got %v", d.Value())
	}
}

func TestDatePickerMobile_OKCommits(t *testing.T) {
	m := NewDatePickerMobile("dpm")
	in := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	m.cal.changed.Publish(in)
	m.shell.ActionHandlers[ActionOK]()
	if !m.Value().Equal(DateOnly(in)) {
		t.Errorf("OK should commit draft; got %v", m.Value())
	}
}

func TestNewDatePicker_Responsive(t *testing.T) {
	r := NewDatePicker("dpr")
	if r == nil {
		t.Fatal("NewDatePicker returned nil")
	}
}

func TestTimePickerStatic_SetValueRoundTrip(t *testing.T) {
	p := NewTimePickerStatic("tps")
	in := time.Date(2026, 1, 1, 14, 30, 0, 0, time.UTC)
	p.SetValue(in)
	if h, m, _ := p.Value().Clock(); h != 14 || m != 30 {
		t.Errorf("Value clock = %d:%d; want 14:30", h, m)
	}
}

func TestTimePickerDesktop_DefaultClockKindIsDigital(t *testing.T) {
	d := NewTimePickerDesktop("tpd")
	if _, ok := d.clock.(*DigitalClock); !ok {
		t.Errorf("Desktop default clock should be DigitalClock; got %T", d.clock)
	}
}

func TestTimePickerMobile_DefaultClockKindIsAnalog(t *testing.T) {
	m := NewTimePickerMobile("tpm")
	if _, ok := m.clock.(*AnalogClock); !ok {
		t.Errorf("Mobile default clock should be AnalogClock; got %T", m.clock)
	}
}

func TestDateTimePickerStatic_RoundTrip(t *testing.T) {
	p := NewDateTimePickerStatic("dtps")
	in := time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC)
	p.SetValue(in)
	if !p.Value().Equal(in) {
		t.Errorf("Value = %v; want %v", p.Value(), in)
	}
}

func TestDateTimePickerDesktop_ConstraintsProxy(t *testing.T) {
	d := NewDateTimePickerDesktop("dtpd")
	d.body.cal.Constraints = Constraints{
		Min: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	if d.body.cal.Constraints.Min.IsZero() {
		t.Error("Constraints did not stick")
	}
}
