package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestSegmentedFieldsDeclareValueOutput requires DateField, TimeField and
// DateTimeField to declare the bindable `value` output (time.Time) with a
// Changed signal, and proves the promoted Value / SubscribeChanged methods
// behind it exist and round-trip.
func TestSegmentedFieldsDeclareValueOutput(t *testing.T) {
	for _, name := range []string{"DateField", "TimeField", "DateTimeField"} {
		t.Run(name, func(t *testing.T) {
			w, ok := catalog.Get(name)
			if !ok {
				t.Fatalf("catalog has no widget %q", name)
			}
			foundSignal := false
			for _, s := range w.Signals {
				if s.Name == "Changed" && s.ParamType == "time.Time" {
					foundSignal = true
				}
			}
			if !foundSignal {
				t.Fatalf("%s should declare the Changed signal (time.Time), got %+v", name, w.Signals)
			}
			foundOutput := false
			for _, o := range w.Outputs {
				if o.Field == "value" {
					if o.Type != "time.Time" || o.Accessor != "Value" || o.Subscribe != "SubscribeChanged" || o.EventArg != "time.Time" {
						t.Fatalf("%s value output = %+v, want {value time.Time Value SubscribeChanged time.Time}", name, o)
					}
					foundOutput = true
				}
			}
			if !foundOutput {
				t.Fatalf("%s should declare the {value time.Time Value SubscribeChanged time.Time} output, got %+v", name, w.Outputs)
			}

			// The accessor and subscription behind the output must be real
			// and round-trip a value. SetValue writes the value; Clear
			// exercises the publish path user edits take.
			inst := w.New("x")
			valued, ok := inst.(interface {
				Value() time.Time
				SubscribeChanged(func(time.Time)) func()
			})
			if !ok {
				t.Fatalf("%s instance should promote Value() time.Time and SubscribeChanged(func(time.Time))", name)
			}
			var fired time.Time
			var hadFire bool
			unsub := valued.SubscribeChanged(func(v time.Time) { fired = v; hadFire = true })
			defer unsub()
			setter, ok := inst.(interface{ SetValue(time.Time) })
			if !ok {
				t.Fatalf("%s instance should promote SetValue(time.Time)", name)
			}
			when := time.Date(2026, 11, 27, 10, 30, 0, 0, time.UTC)
			setter.SetValue(when)
			if got := valued.Value(); !got.Equal(when) {
				t.Fatalf("%s Value() = %v after SetValue, want %v", name, got, when)
			}
			clearer, ok := inst.(interface{ Clear() })
			if !ok {
				t.Fatalf("%s instance should promote Clear()", name)
			}
			clearer.Clear()
			if !hadFire || !fired.IsZero() {
				t.Fatalf("%s SubscribeChanged should fire zero time on Clear, fired %v (hadFire=%v)", name, fired, hadFire)
			}
		})
	}
}
