package editors

import (
	"strings"
	"testing"
)

func TestMerge3_OnlyTheirsChanged(t *testing.T) {
	got, cl := Merge3("a\nb\nc\n", "a\nb\nc\n", "a\nB\nc\n")
	if got != "a\nB\nc\n" || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
}

func TestMerge3_OnlyMineChanged(t *testing.T) {
	got, cl := Merge3("a\nb\nc\n", "a\nb\nC\n", "a\nb\nc\n")
	if got != "a\nb\nC\n" || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
}

func TestMerge3_DisjointEditsBothApply(t *testing.T) {
	base := "one\ntwo\nthree\nfour\nfive\n"
	got, cl := Merge3(base, "ONE\ntwo\nthree\nfour\nfive\n", "one\ntwo\nthree\nfour\nFIVE\n")
	if got != "ONE\ntwo\nthree\nfour\nFIVE\n" || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
}

func TestMerge3_SameEditOnBothSidesIsNoClash(t *testing.T) {
	base := "a\nb\nc\n"
	both := "a\nX\nc\n"
	got, cl := Merge3(base, both, both)
	if got != both || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
	// Same edit among other, different edits.
	got, cl = Merge3("a\nb\nc\nd\ne\nf\n", "A\nb\nc\nX\ne\nf\n", "a\nb\nc\nX\ne\nF\n")
	if got != "A\nb\nc\nX\ne\nF\n" || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
}

func TestMerge3_OverlapIsAClashAndKeepsMine(t *testing.T) {
	got, cl := Merge3("a\nb\nc\n", "a\nmine\nc\n", "a\ntheirs\nc\n")
	if got != "a\nmine\nc\n" {
		t.Fatalf("merged %q", got)
	}
	if len(cl) != 1 {
		t.Fatalf("clashes %v", cl)
	}
	c := cl[0]
	if c.Mine != "mine\n" || c.Theirs != "theirs\n" || c.Base != "b\n" || c.Line != 1 || c.Front {
		t.Fatalf("clash %+v", c)
	}
}

func TestMerge3_ClashRegionIsTrimmedToTheDispute(t *testing.T) {
	// Mine edits lines 1 and 3, theirs line 2: the region spans all three, but
	// only the middle line is in dispute.
	base := "a\nb\nc\nd\n"
	got, cl := Merge3(base, "A\nb\nC\nd\n", "a\nB\nc\nd\n")
	if len(cl) != 1 {
		t.Fatalf("got %q %v", got, cl)
	}
	if cl[0].Mine != "A\nb\nC\n" || cl[0].Theirs != "a\nB\nc\n" {
		t.Fatalf("clash %+v", cl[0])
	}
}

func TestMerge3_DeleteAgainstEdit(t *testing.T) {
	base := "a\nb\nc\n"
	// Mine deleted b, theirs edited it.
	got, cl := Merge3(base, "a\nc\n", "a\nB\nc\n")
	if got != "a\nc\n" || len(cl) != 1 || cl[0].Mine != "" || cl[0].Theirs != "B\n" {
		t.Fatalf("got %q %+v", got, cl)
	}
	// Mine edited b, theirs deleted it.
	got, cl = Merge3(base, "a\nB\nc\n", "a\nc\n")
	if got != "a\nB\nc\n" || len(cl) != 1 || cl[0].Mine != "B\n" || cl[0].Theirs != "" {
		t.Fatalf("got %q %+v", got, cl)
	}
	// Both deleted it.
	got, cl = Merge3(base, "a\nc\n", "a\nc\n")
	if got != "a\nc\n" || len(cl) != 0 {
		t.Fatalf("got %q %+v", got, cl)
	}
	// Theirs deleted a line mine left alone.
	got, cl = Merge3(base, "a\nb\nC\n", "a\nc\n")
	if len(cl) != 1 {
		// b deleted by theirs, c edited by mine: they touch, so one clash.
		t.Fatalf("got %q %+v", got, cl)
	}
	got, cl = Merge3("a\nb\nc\nd\n", "a\nb\nc\nD\n", "a\nc\nd\n")
	if got != "a\nc\nD\n" || len(cl) != 0 {
		t.Fatalf("got %q %+v", got, cl)
	}
}

func TestMerge3_LastLineWithoutNewline(t *testing.T) {
	got, cl := Merge3("a\nb", "a\nb", "a\nB")
	if got != "a\nB" || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
	got, cl = Merge3("a\nb\nc", "A\nb\nc", "a\nb\nC")
	if got != "A\nb\nC" || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
	// Mine adds a newline at the end, theirs edits the last line: a clash,
	// and nothing is glued together.
	got, cl = Merge3("a\nb", "a\nb\n", "a\nB")
	if len(cl) != 1 || strings.Contains(got, "bB") {
		t.Fatalf("got %q %+v", got, cl)
	}
}

func TestMerge3_CRLFKept(t *testing.T) {
	got, cl := Merge3("a\r\nb\r\nc\r\n", "A\r\nb\r\nc\r\n", "a\r\nb\r\nC\r\n")
	if got != "A\r\nb\r\nC\r\n" || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
	_, cl = Merge3("a\r\nb\r\n", "a\r\nm\r\n", "a\r\nt\r\n")
	if len(cl) != 1 || cl[0].Mine != "m\r\n" || cl[0].Theirs != "t\r\n" {
		t.Fatalf("clash %+v", cl)
	}
}

func TestMerge3_TableCellsMergeCellByCell(t *testing.T) {
	base := "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n"
	mine := "| a | b | c |\n| --- | --- | --- |\n| 1 | two | 3 |\n| 4 | 5 | 6 |\n"
	theirs := "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | three |\n| 4 | 5 | 6 |\n"
	got, cl := Merge3(base, mine, theirs)
	want := "| a | b | c |\n| --- | --- | --- |\n| 1 | two | three |\n| 4 | 5 | 6 |\n"
	if got != want || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
	// Same cell on both sides: a clash on that row.
	theirs2 := "| a | b | c |\n| --- | --- | --- |\n| 1 | deux | 3 |\n| 4 | 5 | 6 |\n"
	got, cl = Merge3(base, mine, theirs2)
	if len(cl) != 1 || cl[0].Mine != "| 1 | two | 3 |\n" || cl[0].Theirs != "| 1 | deux | 3 |\n" {
		t.Fatalf("got %q %+v", got, cl)
	}
	// Neighbouring rows edited by each side merge without a clash.
	m3 := "| a | b | c |\n| --- | --- | --- |\n| 1 | two | 3 |\n| 4 | 5 | 6 |\n"
	t3 := "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | five | 6 |\n"
	got, cl = Merge3(base, m3, t3)
	if got != "| a | b | c |\n| --- | --- | --- |\n| 1 | two | 3 |\n| 4 | five | 6 |\n" || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
	// A row that gained a column on one side is not cell-merged.
	t4 := "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 | x |\n| 4 | 5 | 6 |\n"
	_, cl = Merge3(base, mine, t4)
	if len(cl) != 1 {
		t.Fatalf("clashes %+v", cl)
	}
}

func TestMerge3_FrontMatterKeysMergePerKey(t *testing.T) {
	base := "---\ntitle: A\nowner: ana\n---\n\nbody\n"
	mine := "---\ntitle: B\nowner: ana\n---\n\nbody\n"
	theirs := "---\ntitle: A\nowner: bo\nweight: 3\n---\n\nbody\n"
	got, cl := Merge3(base, mine, theirs)
	want := "---\ntitle: B\nowner: bo\nweight: 3\n---\n\nbody\n"
	if got != want || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
}

func TestMerge3_FrontMatterKeyChangedOnBothSidesClashes(t *testing.T) {
	base := "---\ntitle: A\nowner: ana\n---\n\nbody\n"
	mine := "---\ntitle: B\nowner: ana\n---\n\nbody\n"
	theirs := "---\ntitle: C\nowner: bo\n---\n\nbody\n"
	got, cl := Merge3(base, mine, theirs)
	if got != "---\ntitle: B\nowner: bo\n---\n\nbody\n" {
		t.Fatalf("merged %q", got)
	}
	if len(cl) != 1 || !cl[0].Front || cl[0].Key != "title" || cl[0].Mine != "title: B\n" || cl[0].Theirs != "title: C\n" || cl[0].Base != "title: A\n" {
		t.Fatalf("clashes %+v", cl)
	}
	// Same change on both sides agrees.
	got, cl = Merge3(base, mine, "---\ntitle: B\nowner: ana\n---\n\nbody\nmore\n")
	if len(cl) != 0 || got != "---\ntitle: B\nowner: ana\n---\n\nbody\nmore\n" {
		t.Fatalf("got %q %v", got, cl)
	}
}

func TestMerge3_FrontMatterDeleteAgainstEditClashes(t *testing.T) {
	base := "---\ntitle: A\nowner: ana\n---\n\nbody\n"
	mine := "---\ntitle: A\n---\n\nbody\n"
	theirs := "---\ntitle: A\nowner: bo\n---\n\nbody\n"
	got, cl := Merge3(base, mine, theirs)
	if got != mine || len(cl) != 1 || cl[0].Key != "owner" || cl[0].Mine != "" || cl[0].Theirs != "owner: bo\n" {
		t.Fatalf("got %q %+v", got, cl)
	}
}

func TestMerge3_FrontMatterBodyAndBlockMergeTogether(t *testing.T) {
	base := "---\ntitle: A\n---\n\nx\n\ny\n"
	mine := "---\ntitle: A\n---\n\nX\n\ny\n"
	theirs := "---\ntitle: T\n---\n\nx\n\nY\n"
	got, cl := Merge3(base, mine, theirs)
	if got != "---\ntitle: T\n---\n\nX\n\nY\n" || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
}

func TestMerge3_FrontMatterAddedByTheirsOnly(t *testing.T) {
	got, cl := Merge3("body\n", "body!\n", "---\ntitle: T\n---\n\nbody\n")
	if got != "---\ntitle: T\n---\n\nbody!\n" || len(cl) != 0 {
		t.Fatalf("got %q %v", got, cl)
	}
}

func TestMerge3_InvalidFrontMatterIsOneUnit(t *testing.T) {
	base := "---\n[: bad\n---\n\nbody\n"
	mine := "---\n[: worse\n---\n\nbody\n"
	theirs := "---\n[: other\n---\n\nbody\n"
	got, cl := Merge3(base, mine, theirs)
	if got != mine || len(cl) != 1 || !cl[0].Front || cl[0].Key != "" {
		t.Fatalf("got %q %+v", got, cl)
	}
}

func TestDiffLines_AppliesBack(t *testing.T) {
	a := strings.Split("a b c d e f g", " ")
	b := strings.Split("a x c d y z g h", " ")
	var out []string
	at := 0
	for _, e := range diffLines(a, b) {
		out = append(out, a[at:e.start]...)
		out = append(out, e.lines...)
		at = e.end
	}
	out = append(out, a[at:]...)
	if strings.Join(out, " ") != strings.Join(b, " ") {
		t.Fatalf("got %v", out)
	}
}
