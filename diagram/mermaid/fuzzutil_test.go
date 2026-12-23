package mermaid

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/diagram"
)

// addFuzzCorpus seeds a fuzz target with the corpus files of the given
// folders: the inputs the kind's ordinary tests read.
func addFuzzCorpus(f *testing.F, dirs ...string) {
	f.Helper()
	for _, dir := range dirs {
		files, err := filepath.Glob(filepath.Join("testdata", "corpus", dir, "*.mmd"))
		if err != nil {
			f.Fatalf("corpus %s: %v", dir, err)
		}
		for _, name := range files {
			b, err := os.ReadFile(name)
			if err != nil {
				f.Fatalf("corpus %s: %v", name, err)
			}
			f.Add(string(b))
		}
	}
}

// fuzzBudget is how long one fuzz input may take. It grows with the input so
// a parser that scans the text a bounded number of times always fits, while a
// parser that loops on some input fails instead of stalling the fuzzer.
func fuzzBudget(src string) time.Duration {
	return 2*time.Second + time.Duration(len(src))*time.Microsecond
}

// clipInput shortens an input for an error message.
func clipInput(src string) string {
	const limit = 200
	if len(src) > limit {
		return fmt.Sprintf("%q... (%d bytes)", src[:limit], len(src))
	}
	return fmt.Sprintf("%q", src)
}

// fuzzParseRoundTrip is the property every kind's fuzz target asserts: Parse
// must return (not panic, not hang) within a deadline bounded by the input's
// size, its source map covers the text, and for a document the parser accepts
// writing it, parsing that text and writing it again is byte-identical (the
// write is canonical).
func fuzzParseRoundTrip(t *testing.T, kind diagram.Kind, src string) {
	t.Helper()
	type outcome struct {
		err   error
		panic any
	}
	ch := make(chan outcome, 1)
	go func() {
		var out outcome
		defer func() {
			if p := recover(); p != nil {
				out = outcome{panic: p}
			}
			ch <- out
		}()
		out.err = checkParseRoundTrip(kind, src)
	}()
	select {
	case out := <-ch:
		if out.panic != nil {
			t.Fatalf("%s parser panicked on %s: %v", kind, clipInput(src), out.panic)
		}
		if out.err != nil {
			t.Fatal(out.err)
		}
	case <-time.After(fuzzBudget(src)):
		t.Fatalf("%s parser did not terminate within %v on %s", kind, fuzzBudget(src), clipInput(src))
	}
}

func checkParseRoundTrip(kind diagram.Kind, src string) error {
	d := Parse(src)
	if err := d.Source.Check(); err != nil {
		return fmt.Errorf("%s source map: %v on %s", kind, err, clipInput(src))
	}
	if d.Kind != kind {
		return nil
	}
	if err := d.Validate(); err != nil {
		return fmt.Errorf("%s Validate: %v on %s", kind, err, clipInput(src))
	}
	once := (codec{}).Write(d)
	if once != src {
		return fmt.Errorf("%s Write(Parse(src)) differs on %s: %s", kind, clipInput(src), clipInput(once))
	}
	again := (codec{}).Write(Parse(once))
	if again != once {
		return fmt.Errorf("%s write is not canonical on %s: %s vs %s", kind, clipInput(src), clipInput(once), clipInput(again))
	}
	return nil
}
