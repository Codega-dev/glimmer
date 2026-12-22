package editors

import (
	"context"
	"sync/atomic"
	"testing"
)

// panicTestFlavor is a flavor whose Validate behavior is supplied by the
// test. calls counts every Validate invocation and done counts every return
// (including a panic unwinding through the defer).
type panicTestFlavor struct {
	PlainTextFlavor
	name     string
	validate func(call int32, root Node) []Diagnostic
	calls    atomic.Int32
	done     atomic.Int32
}

func (f *panicTestFlavor) Name() string { return f.name }

func (f *panicTestFlavor) Validate(ctx context.Context, root Node) (out []Diagnostic) {
	n := f.calls.Add(1)
	defer f.done.Add(1)
	return f.validate(n, root)
}

type validatorErrorReport struct {
	name      string
	recovered any
}

func TestFlavorValidatorPanicIsReported(t *testing.T) {
	const (
		flavorName = "exploding-flavor"
		panicValue = "flavor boom"
	)
	flavor := &panicTestFlavor{
		name: flavorName,
		validate: func(call int32, root Node) []Diagnostic {
			if call == 1 {
				panic(panicValue)
			}
			return []Diagnostic{{Severity: SeverityError, Message: "second run", WholeFile: true}}
		},
	}
	e := NewEditorFromSource("e", "hello", flavor)
	defer e.Close()

	reports := make(chan validatorErrorReport, 8)
	e.OnValidatorError = func(name string, recovered any) {
		reports <- validatorErrorReport{name: name, recovered: recovered}
	}
	results := make(chan []Diagnostic, 8)
	e.SubscribeDiagnosticsChanged(func(d []Diagnostic) { results <- d })

	// First edit: the flavor's Validate panics. The worker catches it,
	// reports it through OnValidatorError, and produces no diagnostics.
	typeAtEnd(e, "a")
	for i := 0; i < debounceFrames+1; i++ {
		e.Update()
	}
	pump(t, e, func() bool {
		return flavor.done.Load() >= 1 && len(reports) >= 1 && len(results) >= 1
	})
	if got := len(reports); got != 1 {
		t.Fatalf("OnValidatorError called %d times, want 1", got)
	}
	got := <-reports
	if got.name != flavorName {
		t.Errorf("reported name = %q, want %q", got.name, flavorName)
	}
	if got.recovered != panicValue {
		t.Errorf("recovered = %v, want %q", got.recovered, panicValue)
	}
	if diags := <-results; len(diags) != 0 {
		t.Fatalf("panicking flavor produced Diagnostics = %+v, want none", diags)
	}

	// The worker is still alive: the next edit is validated.
	typeAtEnd(e, "b")
	for i := 0; i < debounceFrames+1; i++ {
		e.Update()
	}
	pump(t, e, func() bool { return flavor.done.Load() >= 2 && len(e.Diagnostics) == 1 })
	if e.Diagnostics[0].Message != "second run" || !e.Diagnostics[0].WholeFile {
		t.Fatalf("after next edit, Diagnostics = %+v", e.Diagnostics)
	}
	if got := len(reports); got != 0 {
		t.Fatalf("a non-panicking run reported %d extra errors", got)
	}

	// A flavor that does not panic reports nothing.
	healthy := &panicTestFlavor{
		name: "healthy-flavor",
		validate: func(call int32, root Node) []Diagnostic {
			return []Diagnostic{{Severity: SeverityInfo, Message: "ok", WholeFile: true}}
		},
	}
	e2 := NewEditorFromSource("e2", "hello", healthy)
	defer e2.Close()
	healthyReports := make(chan validatorErrorReport, 8)
	e2.OnValidatorError = func(name string, recovered any) {
		healthyReports <- validatorErrorReport{name: name, recovered: recovered}
	}
	typeAtEnd(e2, "c")
	for i := 0; i < debounceFrames+1; i++ {
		e2.Update()
	}
	pump(t, e2, func() bool { return healthy.done.Load() >= 1 && len(e2.Diagnostics) == 1 })
	if len(healthyReports) != 0 {
		t.Fatalf("healthy flavor reported %d errors, want 0", len(healthyReports))
	}
}
