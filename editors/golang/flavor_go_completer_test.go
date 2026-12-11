package golang

import (
	"context"
	"github.com/ricochet2200/glimmer/editors"
	"testing"
)

func TestGoCompleter_LocalVarVisibleAfterDefine(t *testing.T) {
	src := "package main\n\nfunc main() {\n\tmyInt := 5\n\tm\n}\n"
	doc := GoFlavor{}.Parse(src)
	leaves := editors.LeavesInOrder(doc)
	// Caret at end of line "\tm" — line index 4 (0-based).
	caret := editors.Position{NodeID: leaves[4].NodeID(), Offset: leaves[4].RuneCount()}
	got := GoFlavor{}.Complete(context.Background(), doc, caret)
	if !containsCompletion(got, "myInt") {
		t.Fatalf("expected `myInt` in completions; got %v", labels(got))
	}
}

func TestGoCompleter_BuiltinAtFileScope(t *testing.T) {
	src := "le"
	doc := GoFlavor{}.Parse(src)
	leaf := editors.LeavesInOrder(doc)[0]
	caret := editors.Position{NodeID: leaf.NodeID(), Offset: 2}
	got := GoFlavor{}.Complete(context.Background(), doc, caret)
	if !containsCompletion(got, "len") {
		t.Fatalf("expected `len` builtin; got %v", labels(got))
	}
}

func TestGoCompleter_ImportPackageSurfaced(t *testing.T) {
	src := "package main\nimport \"fmt\"\n\nfunc main() { fm }\n"
	doc := GoFlavor{}.Parse(src)
	leaves := editors.LeavesInOrder(doc)
	// Position right after "fm" on the function body line (line index 3).
	leaf := leaves[3]
	off := indexOfRuneSubstring(leaf.Text(), "fm") + len("fm")
	caret := editors.Position{NodeID: leaf.NodeID(), Offset: off}
	got := GoFlavor{}.Complete(context.Background(), doc, caret)
	if !containsCompletion(got, "fmt") {
		t.Fatalf("expected `fmt` import in completions; got %v", labels(got))
	}
}

func TestGoCompleter_PackageDeclVisibleEverywhere(t *testing.T) {
	src := "package main\n\nfunc helper() int { return 1 }\n\nfunc main() {\n\th\n}\n"
	doc := GoFlavor{}.Parse(src)
	leaves := editors.LeavesInOrder(doc)
	leaf := leaves[5] // "\th"
	caret := editors.Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()}
	got := GoFlavor{}.Complete(context.Background(), doc, caret)
	if !containsCompletion(got, "helper") {
		t.Fatalf("expected package-level `helper` in completions; got %v", labels(got))
	}
}

func TestGoCompleter_DotTriggerReturnsNothingOffline(t *testing.T) {
	// v1.1 offline can't list `pkg.` members. Confirms the dot path
	// declines rather than producing misleading suggestions.
	src := "package main\nimport \"fmt\"\n\nfunc main() { fmt. }\n"
	doc := GoFlavor{}.Parse(src)
	leaves := editors.LeavesInOrder(doc)
	leaf := leaves[3]
	off := indexOfRuneSubstring(leaf.Text(), "fmt.") + len("fmt.")
	caret := editors.Position{NodeID: leaf.NodeID(), Offset: off}
	got := GoFlavor{}.Complete(context.Background(), doc, caret)
	if len(got) != 0 {
		t.Fatalf("dot completion should return empty offline; got %v", labels(got))
	}
}

func TestGoCompleter_PrefixFilters(t *testing.T) {
	// `iota` and `int` both start with `i`; prefix `int` should drop `iota`.
	src := "int"
	doc := GoFlavor{}.Parse(src)
	leaf := editors.LeavesInOrder(doc)[0]
	caret := editors.Position{NodeID: leaf.NodeID(), Offset: 3}
	got := GoFlavor{}.Complete(context.Background(), doc, caret)
	if containsCompletion(got, "iota") {
		t.Fatalf("prefix `int` should exclude `iota`; got %v", labels(got))
	}
	if !containsCompletion(got, "int") {
		t.Fatalf("prefix `int` should include `int`; got %v", labels(got))
	}
}

func TestGoCompleter_LocalsBeatBuiltinsInOrder(t *testing.T) {
	src := "package main\n\nfunc f() {\n\tlen := 1\n\tle\n}\n"
	doc := GoFlavor{}.Parse(src)
	leaves := editors.LeavesInOrder(doc)
	leaf := leaves[4] // "\tle"
	caret := editors.Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()}
	got := GoFlavor{}.Complete(context.Background(), doc, caret)
	if len(got) == 0 {
		t.Fatal("expected at least one completion")
	}
	// Two `len` entries are possible (local shadows builtin); the local
	// should appear first by SortPriority.
	first := got[0]
	if first.Label != "len" || first.Kind != editors.CompletionVar {
		t.Fatalf("expected first entry to be the local `len` (var), got %+v", first)
	}
}

func TestGoCompleter_CtxCancellationBails(t *testing.T) {
	src := "package main\n"
	doc := GoFlavor{}.Parse(src)
	leaf := editors.LeavesInOrder(doc)[0]
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got := GoFlavor{}.Complete(ctx, doc, editors.Position{NodeID: leaf.NodeID(), Offset: 0})
	if len(got) != 0 {
		t.Fatalf("cancelled ctx should yield no completions; got %d", len(got))
	}
}

func containsCompletion(items []editors.CompletionItem, label string) bool {
	for _, c := range items {
		if c.Label == label {
			return true
		}
	}
	return false
}

func labels(items []editors.CompletionItem) []string {
	out := make([]string, len(items))
	for i, c := range items {
		out[i] = c.Label
	}
	return out
}

// indexOfRuneSubstring returns the rune offset of needle's first
// occurrence in haystack, or -1 when missing. Plain text only — fine
// for ASCII tests.
func indexOfRuneSubstring(haystack, needle string) int {
	if needle == "" {
		return 0
	}
	hr := []rune(haystack)
	nr := []rune(needle)
	for i := 0; i+len(nr) <= len(hr); i++ {
		match := true
		for j, r := range nr {
			if hr[i+j] != r {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
