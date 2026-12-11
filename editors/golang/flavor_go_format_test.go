package golang

import "testing"
import "github.com/ricochet2200/glimmer/editors"

func TestGoFormat_FormatsBadlyIndentedSource(t *testing.T) {
	src := "package main\nfunc main(){println(\"hi\")}"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	if !goFormat(e) {
		t.Fatal("goFormat should report handled")
	}
	got := e.Source()
	want := "package main\n\nfunc main() { println(\"hi\") }\n"
	if got != want {
		t.Fatalf("formatted output:\n got %q\nwant %q", got, want)
	}
}

func TestGoFormat_NoOpOnAlreadyFormatted(t *testing.T) {
	src := "package main\n\nfunc main() { println(\"hi\") }\n"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	goFormat(e)
	if got := e.Source(); got != src {
		t.Fatalf("already-formatted source should round-trip:\n got %q\nwant %q", got, src)
	}
}

func TestGoFormat_PreservesCaretByLineCol(t *testing.T) {
	src := "package main\nfunc f(){\nx:=1\n_=x\n}"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	// Place caret on line 2 (`x:=1`), col 1 (between `x` and `:`).
	leaves := editors.LeavesInOrder(e.Doc)
	pos := editors.Position{NodeID: leaves[2].NodeID(), Offset: 1}
	e.Selection = editors.Range{Anchor: pos, Focus: pos}

	goFormat(e)

	caretLine, caretCol := goCaretLineCol(e)
	if caretLine != 2 {
		t.Errorf("caret line after format = %d, want 2", caretLine)
	}
	if caretCol != 1 {
		t.Errorf("caret col after format = %d, want 1", caretCol)
	}
}

func TestGoFormat_SilentOnParseError(t *testing.T) {
	// Missing closing brace.
	src := "package main\nfunc main(){"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	goFormat(e)
	if got := e.Source(); got != src {
		t.Fatalf("malformed source should be unchanged, got %q", got)
	}
}

func TestGoFormat_CommandRegistered(t *testing.T) {
	cmds := GoFlavor{}.Commands()
	if len(cmds) == 0 {
		t.Fatal("expected at least one command from GoFlavor")
	}
	gotFormat := false
	for _, c := range cmds {
		if c.Label == "Format" {
			gotFormat = true
		}
	}
	if !gotFormat {
		t.Fatal("expected `Format` command in GoFlavor.Commands()")
	}
}
