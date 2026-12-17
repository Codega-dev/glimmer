package editors

import (
	"strings"
	"testing"
)

func linkEditor(src string) *Editor {
	return NewEditorFromSource("e", src, MarkdownFlavor{})
}

func TestRemoveLinks_InlineKeepsTheTextAndItsMarks(t *testing.T) {
	e := linkEditor("See [the **guide**](/a) and [other](/b \"T\").")
	defer e.Close()
	n := e.RemoveLinks(func(h string) bool { return h == "/a" })
	if n != 1 {
		t.Fatalf("removed %d, want 1", n)
	}
	want := "See the **guide** and [other](/b \"T\")."
	if got := strings.TrimSpace(e.Source()); got != want {
		t.Fatalf("source %q\nwant   %q", got, want)
	}
}

func TestRemoveLinks_ReferenceAndAutolinks(t *testing.T) {
	e := linkEditor("A [ref link][r], <https://x.test/p> and <me@x.test>.\n\n[r]: /target\n")
	defer e.Close()
	var seen []string
	n := e.RemoveLinks(func(h string) bool { seen = append(seen, h); return true })
	if n != 3 {
		t.Fatalf("removed %d (saw %v), want 3", n, seen)
	}
	if strings.Join(seen, " ") != "/target https://x.test/p mailto:me@x.test" {
		t.Errorf("match saw %v, want each link once in document order", seen)
	}
	got := e.Source()
	for _, gone := range []string{"](", "<https", "<me@"} {
		if strings.Contains(got, gone) {
			t.Errorf("link syntax %q left in %q", gone, got)
		}
	}
	for _, kept := range []string{"ref link", "https://x.test/p", "me@x.test"} {
		if !strings.Contains(got, kept) {
			t.Errorf("text %q lost from %q", kept, got)
		}
	}
}

func TestRemoveLinks_ChooseOneOccurrenceByClosure(t *testing.T) {
	e := linkEditor("[one](/same) [two](/same) [three](/same)")
	defer e.Close()
	i := 0
	n := e.RemoveLinks(func(h string) bool { i++; return i == 1 || i == 3 })
	if n != 2 {
		t.Fatalf("removed %d, want 2", n)
	}
	if got := strings.TrimSpace(e.Source()); got != "one [two](/same) three" {
		t.Fatalf("source %q", got)
	}
	if !e.Undo() {
		t.Fatal("nothing to undo")
	}
	if got := strings.TrimSpace(e.Source()); got != "[one](/same) [two](/same) [three](/same)" {
		t.Fatalf("one undo must restore both links, got %q", got)
	}
	if e.Undo() && strings.TrimSpace(e.Source()) == "" {
		t.Fatal("second undo went past the removal")
	}
}

func TestRemoveLinks_ASplitLinkCountsOnce(t *testing.T) {
	e := linkEditor("[a **b** c](/x)")
	defer e.Close()
	calls := 0
	n := e.RemoveLinks(func(string) bool { calls++; return true })
	if n != 1 || calls != 1 {
		t.Fatalf("removed %d with %d match calls, want 1 and 1", n, calls)
	}
	if got := strings.TrimSpace(e.Source()); got != "a **b** c" {
		t.Fatalf("source %q", got)
	}
}

func TestRemoveLinks_TableCells(t *testing.T) {
	src := "| Page | Note |\n| --- | --- |\n| [Home](/home) | plain |\n| ![img](/home) | [code `[x](/home)`](/keep) <https://y.test/> |\n"
	e := linkEditor(src)
	defer e.Close()
	n := e.RemoveLinks(func(h string) bool { return h == "/home" || h == "https://y.test/" })
	if n != 2 {
		t.Fatalf("removed %d, want 2 (the image and code span are not links)", n)
	}
	got := e.Source()
	if !strings.Contains(got, "| Home | plain |") {
		t.Errorf("cell link not removed: %q", got)
	}
	if !strings.Contains(got, "![img](/home)") || !strings.Contains(got, "[code `[x](/home)`](/keep)") {
		t.Errorf("image or kept link damaged: %q", got)
	}
	if !strings.Contains(got, "https://y.test/") || strings.Contains(got, "<https://y.test/>") {
		t.Errorf("autolink in a cell: %q", got)
	}
	if !e.Undo() {
		t.Fatal("nothing to undo")
	}
	if got := e.Source(); strings.TrimSpace(got) != strings.TrimSpace(src) {
		t.Fatalf("one undo must restore the table\n got %q\nwant %q", got, src)
	}
}

func TestRemoveLinks_NoMatchNoUndoEntryAndReadOnly(t *testing.T) {
	e := linkEditor("[a](/x) para")
	defer e.Close()
	if n := e.RemoveLinks(func(string) bool { return false }); n != 0 || e.IsDirty() || e.Undo() {
		t.Fatalf("no match must change nothing (n=%d dirty=%v)", n, e.IsDirty())
	}
	if n := e.RemoveLinks(nil); n != 0 {
		t.Fatal("nil match removes nothing")
	}
	e.SetEditable(false)
	if n := e.RemoveLinks(func(string) bool { return true }); n != 0 {
		t.Fatal("a read-only editor must not change")
	}
}
