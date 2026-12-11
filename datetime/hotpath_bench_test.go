package datetime

import "testing"

// BenchmarkTickLabels is one hours-face and one minutes-face label lookup, as
// AnalogClock's draw makes them every frame.
func BenchmarkTickLabels(b *testing.B) {
	c := NewAnalogClock("c")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.view = ClockHours
		c.tickLabels()
		c.view = ClockMinutes
		c.tickLabels()
	}
}
