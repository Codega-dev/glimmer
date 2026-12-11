package datetime

import (
	"testing"
	"time"
)

func TestParseLayout_ShortDate(t *testing.T) {
	segs := parseLayout(LayoutShortDate) // "1/2/2006"
	// Expect: M, /, D, /, YYYY
	want := []segmentKind{segMonth, segLiteral, segDay, segLiteral, segYear}
	if len(segs) != len(want) {
		t.Fatalf("segments len = %d; want %d", len(segs), len(want))
	}
	for i, w := range want {
		if segs[i].kind != w {
			t.Errorf("seg[%d].kind = %v; want %v", i, segs[i].kind, w)
		}
	}
}

func TestParseLayout_ISO(t *testing.T) {
	segs := parseLayout(LayoutISODate) // "2006-01-02"
	want := []segmentKind{segYear, segLiteral, segMonth, segLiteral, segDay}
	if len(segs) != len(want) {
		t.Fatalf("ISO segments len = %d; want %d", len(segs), len(want))
	}
	for i, w := range want {
		if segs[i].kind != w {
			t.Errorf("seg[%d].kind = %v; want %v", i, segs[i].kind, w)
		}
	}
}

func TestParseLayout_Time12(t *testing.T) {
	segs := parseLayout(LayoutTime12) // "3:04 PM"
	want := []segmentKind{segHour12, segLiteral, segMinute, segLiteral, segAMPM}
	if len(segs) != len(want) {
		t.Fatalf("Time12 segments len = %d; want %d", len(segs), len(want))
	}
	for i, w := range want {
		if segs[i].kind != w {
			t.Errorf("Time12 seg[%d].kind = %v; want %v", i, segs[i].kind, w)
		}
	}
}

func TestParseLayout_Time24Sec(t *testing.T) {
	segs := parseLayout(LayoutTime24Sec) // "15:04:05"
	want := []segmentKind{segHour24, segLiteral, segMinute, segLiteral, segSecond}
	if len(segs) != len(want) {
		t.Fatalf("Time24Sec segments len = %d; want %d", len(segs), len(want))
	}
	for i, w := range want {
		if segs[i].kind != w {
			t.Errorf("seg[%d].kind = %v; want %v", i, segs[i].kind, w)
		}
	}
}

func TestDateField_SetValue_PopulatesSegments(t *testing.T) {
	f := NewDateField("df")
	f.SetValue(time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC))
	// LayoutShortDate is "1/2/2006": segments [month, /, day, /, year].
	if f.val[0] != 5 || f.val[2] != 28 || f.val[4] != 2026 {
		t.Errorf("SetValue did not populate segments correctly; got %v", f.val)
	}
}

func TestDateField_CycleUpFromUnset(t *testing.T) {
	f := NewDateField("df")
	f.focused = 0 // month
	f.cycle(1)
	// Cycle from unset starts at 1, +1 = 2.
	if f.val[0] != 2 {
		t.Errorf("cycle(+1) from unset month = %d; want 2", f.val[0])
	}
}

func TestDateField_TypedDigits_CommitMonthAt2(t *testing.T) {
	f := NewDateField("df")
	f.focused = 0
	f.handleTextInput('5')
	if f.val[0] != 5 {
		t.Errorf("single-digit '5' should commit to 5; got val=%d, buf=%q", f.val[0], f.buf[0])
	}
}

func TestDateField_TypedDigits_TwoDigitMonth(t *testing.T) {
	f := NewDateField("df")
	f.focused = 0
	f.handleTextInput('1') // tentative
	f.handleTextInput('2') // commit at 12
	if f.val[0] != 12 {
		t.Errorf("'12' typed → val=%d; want 12", f.val[0])
	}
}

func TestDateField_ArrowsMoveFocus(t *testing.T) {
	f := NewDateField("df")
	f.focused = 0
	f.moveFocus(1)
	if f.focused != 2 { // skip literal at 1
		t.Errorf("moveFocus(+1) from 0 should land on 2 (skipping literal); got %d", f.focused)
	}
}

func TestDateField_ComposeWhenComplete(t *testing.T) {
	f := NewDateField("df")
	f.val[0] = 5 // month
	f.val[2] = 28
	f.val[4] = 2026
	got, err := f.compose()
	if err != ErrNone {
		t.Fatalf("compose error: %v", err)
	}
	if got.Year() != 2026 || got.Month() != time.May || got.Day() != 28 {
		t.Errorf("compose = %v; want 2026-05-28", got)
	}
}

func TestDateField_ComposeMissingSegmentReturnsErrInvalid(t *testing.T) {
	f := NewDateField("df")
	f.val[0] = 5 // month only
	_, err := f.compose()
	if err != ErrInvalid {
		t.Errorf("compose with missing segments should be ErrInvalid; got %v", err)
	}
}

func TestTimeField_AMPMSegment_TogglesPM(t *testing.T) {
	f := NewTimeField("tf")
	// "3:04 PM" → segments: [Hour12, :, Minute, ' ', AMPM]
	apIdx := -1
	for i, s := range f.segments {
		if s.kind == segAMPM {
			apIdx = i
			break
		}
	}
	if apIdx == -1 {
		t.Fatal("AMPM segment not found in TimeField")
	}
	f.focused = apIdx
	f.handleTextInput('p')
	if f.val[apIdx] != 1 {
		t.Errorf("'p' typed → val=%d; want 1 (PM)", f.val[apIdx])
	}
	f.handleTextInput('a')
	if f.val[apIdx] != 0 {
		t.Errorf("'a' typed → val=%d; want 0 (AM)", f.val[apIdx])
	}
}

func TestTimeField_SetValueRoundTrip(t *testing.T) {
	f := NewTimeField("tf")
	in := time.Date(2026, 1, 1, 14, 30, 0, 0, time.UTC)
	f.SetValue(in)
	got, err := f.compose()
	if err != ErrNone {
		t.Fatalf("compose error: %v", err)
	}
	if got.Hour() != 14 || got.Minute() != 30 {
		t.Errorf("round-trip = %v; want 14:30", got)
	}
}

func TestDateTimeField_LayoutHasAllSegments(t *testing.T) {
	f := NewDateTimeField("dtf")
	// LayoutDateTime = "1/2/2006 3:04 PM"
	wantKinds := []segmentKind{segMonth, segDay, segYear, segHour12, segMinute, segAMPM}
	have := map[segmentKind]bool{}
	for _, s := range f.segments {
		have[s.kind] = true
	}
	for _, k := range wantKinds {
		if !have[k] {
			t.Errorf("DateTimeField missing segment kind %v", k)
		}
	}
}

// TestDateTimeFieldDefaultJoinsDateAndTimeDefaults pins the default: the
// layout is DateField's short date and TimeField's 12-hour time joined, and
// the field's value segments are the two defaults' segment kinds in order.
func TestDateTimeFieldDefaultJoinsDateAndTimeDefaults(t *testing.T) {
	if got, want := LayoutDateTime, LayoutShortDate+" "+LayoutTime12; got != want {
		t.Errorf("LayoutDateTime = %q, want %q", got, want)
	}
	when := time.Date(2026, 5, 28, 14, 30, 0, 0, time.UTC)
	f := NewDateTimeField("f")
	f.SetValue(when)
	if got := f.Value(); !got.Equal(when) {
		t.Errorf("Value() = %v, want %v", got, when)
	}
	valueKinds := func(segs []segment) []segmentKind {
		var kinds []segmentKind
		for _, s := range segs {
			if s.kind != segLiteral {
				kinds = append(kinds, s.kind)
			}
		}
		return kinds
	}
	want := append(valueKinds(NewDateField("d").segments), valueKinds(NewTimeField("t").segments)...)
	got := valueKinds(f.segments)
	if len(got) != len(want) {
		t.Fatalf("value segments = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("value segment %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestDateField_Clear(t *testing.T) {
	f := NewDateField("df")
	f.SetValue(time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC))
	f.Clear()
	for i, v := range f.val {
		if v != -1 {
			t.Errorf("seg[%d].val = %d after Clear; want -1", i, v)
		}
	}
}

func TestDateField_ConstraintsViolation_FlipsError(t *testing.T) {
	f := NewDateField("df")
	f.SetConstraints(Constraints{
		Min: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
	})
	f.val[0] = 5
	f.val[2] = 28
	f.val[4] = 2026
	f.composeAndPublish()
	if !f.Error() {
		t.Error("date before Min should flip Error true")
	}
}

func TestSegmentedField_FocusedSelectableOnly(t *testing.T) {
	f := newSegmentedField("sf", LayoutShortDate, kindDate)
	first := f.firstSelectable()
	if first != 0 { // month is the first segment for "1/2/2006"
		t.Errorf("first selectable = %d; want 0", first)
	}
}

func TestSegmentedField_RenderValue_MonthShortLocalized(t *testing.T) {
	f := newSegmentedField("sf", LayoutLongDate, kindDate)
	f.SetValue(time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC))
	for _, s := range f.segments {
		if s.kind == segMonthNm {
			got := f.renderValue(s, 5)
			if got != "May" {
				t.Errorf("month-long render = %q; want May", got)
			}
			return
		}
	}
}
