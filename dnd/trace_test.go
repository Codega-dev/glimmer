package dnd

import "testing"

func TestTracefFormatsNilWidgetOnlyWhenTracing(t *testing.T) {
	old := Trace
	defer func() { Trace = old }()
	Trace = nil
	tracef("x %s", any(nil)) // must not panic or format
	var got string
	Trace = func(m string) { got = m }
	tracef("x %s", any(nil))
	if got != "x <none>" {
		t.Errorf("got %q", got)
	}
}
