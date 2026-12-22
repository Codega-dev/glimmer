package datetime

import (
	"testing"
	"time"
)

func setSegmentByKind(f *segmentedField, kind segmentKind, v int) {
	for i, s := range f.segments {
		if s.kind == kind {
			f.val[i] = v
		}
	}
}

func TestSegmentedFieldRejectsImpossibleDate(t *testing.T) {
	impossible := []struct{ mo, d, y int }{
		{2, 31, 2026},
		{4, 31, 2026},
		{2, 29, 2025},
	}
	for _, c := range impossible {
		f := NewDateField("df")
		setSegmentByKind(f.segmentedField, segMonth, c.mo)
		setSegmentByKind(f.segmentedField, segDay, c.d)
		setSegmentByKind(f.segmentedField, segYear, c.y)
		got, err := f.compose()
		if err != ErrNoSuchDate {
			t.Errorf("date %d/%d/%d: err = %v, want ErrNoSuchDate", c.mo, c.d, c.y, err)
		}
		if !got.IsZero() {
			t.Errorf("date %d/%d/%d: composed = %v, want zero", c.mo, c.d, c.y, got)
		}
		f.composeAndPublish()
		if !f.Error() {
			t.Errorf("date %d/%d/%d: frame should show error state", c.mo, c.d, c.y)
		}
		if !f.Value().IsZero() {
			t.Errorf("date %d/%d/%d: published = %v, want zero", c.mo, c.d, c.y, f.Value())
		}
		if f.Validate() {
			t.Errorf("date %d/%d/%d: Validate should fail", c.mo, c.d, c.y)
		}
		wantMsg := f.temporalDefaultMessage(ErrNoSuchDate)
		if f.ErrorText() != wantMsg {
			t.Errorf("date %d/%d/%d: ErrorText = %q, want %q", c.mo, c.d, c.y, f.ErrorText(), wantMsg)
		}
	}

	// A field holding 28/02/2026 whose day is changed to 31 publishes zero.
	f := NewDateField("df")
	setSegmentByKind(f.segmentedField, segMonth, 2)
	setSegmentByKind(f.segmentedField, segDay, 28)
	setSegmentByKind(f.segmentedField, segYear, 2026)
	f.composeAndPublish()
	if f.Value().IsZero() {
		t.Fatal("precondition: 28/02/2026 should publish a value")
	}
	setSegmentByKind(f.segmentedField, segDay, 31)
	f.composeAndPublish()
	if !f.Value().IsZero() {
		t.Errorf("after changing day to 31: published = %v, want zero", f.Value())
	}

	// Accepted dates.
	accepted := []struct{ mo, d, y int }{
		{2, 29, 2024},
		{2, 28, 2025},
	}
	for _, c := range accepted {
		f := NewDateField("df")
		setSegmentByKind(f.segmentedField, segMonth, c.mo)
		setSegmentByKind(f.segmentedField, segDay, c.d)
		setSegmentByKind(f.segmentedField, segYear, c.y)
		got, err := f.compose()
		if err != ErrNone {
			t.Errorf("date %d/%d/%d: err = %v, want ErrNone", c.mo, c.d, c.y, err)
		}
		want := time.Date(c.y, time.Month(c.mo), c.d, 0, 0, 0, 0, time.Local)
		if !got.Equal(want) {
			t.Errorf("date %d/%d/%d: composed = %v, want %v", c.mo, c.d, c.y, got, want)
		}
	}

	// datetime kind behaves the same.
	fdt := NewDateTimeField("dtf")
	setSegmentByKind(fdt.segmentedField, segMonth, 2)
	setSegmentByKind(fdt.segmentedField, segDay, 31)
	setSegmentByKind(fdt.segmentedField, segYear, 2026)
	setSegmentByKind(fdt.segmentedField, segHour12, 3)
	setSegmentByKind(fdt.segmentedField, segMinute, 30)
	setSegmentByKind(fdt.segmentedField, segAMPM, 1)
	got, err := fdt.compose()
	if err != ErrNoSuchDate {
		t.Errorf("datetime impossible: err = %v, want ErrNoSuchDate", err)
	}
	if !got.IsZero() {
		t.Errorf("datetime impossible: composed = %v, want zero", got)
	}
	fdt.composeAndPublish()
	if !fdt.Error() {
		t.Error("datetime impossible: frame should show error state")
	}
	if !fdt.Value().IsZero() {
		t.Errorf("datetime impossible: published = %v, want zero", fdt.Value())
	}
	if fdt.Validate() {
		t.Error("datetime impossible: Validate should fail")
	}
	if fdt.ErrorText() != fdt.temporalDefaultMessage(ErrNoSuchDate) {
		t.Errorf("datetime impossible: ErrorText = %q, want %q", fdt.ErrorText(), fdt.temporalDefaultMessage(ErrNoSuchDate))
	}

	// accepted datetime
	fdt2 := NewDateTimeField("dtf2")
	setSegmentByKind(fdt2.segmentedField, segMonth, 2)
	setSegmentByKind(fdt2.segmentedField, segDay, 29)
	setSegmentByKind(fdt2.segmentedField, segYear, 2024)
	setSegmentByKind(fdt2.segmentedField, segHour12, 3)
	setSegmentByKind(fdt2.segmentedField, segMinute, 30)
	setSegmentByKind(fdt2.segmentedField, segAMPM, 1)
	got, err = fdt2.compose()
	if err != ErrNone {
		t.Errorf("datetime accepted: err = %v, want ErrNone", err)
	}
	want := time.Date(2024, 2, 29, 15, 30, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Errorf("datetime accepted: composed = %v, want %v", got, want)
	}
}

func TestSegmentedFieldRequiresMeridiem(t *testing.T) {
	f := NewTimeField("tf")
	setSegmentByKind(f.segmentedField, segHour12, 3)
	setSegmentByKind(f.segmentedField, segMinute, 30)
	_, err := f.compose()
	if err != ErrInvalid {
		t.Errorf("12-hour without AM/PM: err = %v, want ErrInvalid", err)
	}
	f.composeAndPublish()
	if !f.Value().IsZero() {
		t.Errorf("12-hour without AM/PM: published = %v, want zero", f.Value())
	}

	// choosing PM yields expected time
	setSegmentByKind(f.segmentedField, segAMPM, 1)
	got, err := f.compose()
	if err != ErrNone {
		t.Fatalf("12-hour with PM: err = %v, want ErrNone", err)
	}
	if got.Hour() != 15 || got.Minute() != 30 {
		t.Errorf("12-hour with PM: = %v, want 15:30", got)
	}

	// 24-hour field unaffected
	f2 := newSegmentedField("tf2", LayoutTime24, kindTime)
	setSegmentByKind(f2, segHour24, 15)
	setSegmentByKind(f2, segMinute, 30)
	got2, err2 := f2.compose()
	if err2 != ErrNone {
		t.Errorf("24-hour: err = %v, want ErrNone", err2)
	}
	if got2.Hour() != 15 || got2.Minute() != 30 {
		t.Errorf("24-hour: = %v, want 15:30", got2)
	}
}
