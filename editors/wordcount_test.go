package editors

import "testing"

func TestCountWords_PlainProse(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("hello world\n\nsecond para here")
	if got, want := CountWords(doc), 5; got != want {
		t.Errorf("CountWords = %d, want %d", got, want)
	}
}

func TestCountWords_EmptyDoc(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("")
	if got := CountWords(doc); got != 0 {
		t.Errorf("CountWords(empty) = %d, want 0", got)
	}
	if got := CountWords(nil); got != 0 {
		t.Errorf("CountWords(nil) = %d, want 0", got)
	}
}

func TestCountWords_PunctuationBreaks(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("don't — well... ok?")
	// don't=2, well=1, ok=1 (em dash and ellipsis break runs).
	if got, want := CountWords(doc), 4; got != want {
		t.Errorf("CountWords = %d, want %d", got, want)
	}
}

func TestCountWords_SkipsEmbeds(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("one ![alt](https://x/img.png) two")
	// Image alt text is an attr, not leaf text: only "one" and "two" count.
	if got, want := CountWords(doc), 2; got != want {
		t.Errorf("CountWords = %d, want %d", got, want)
	}
}

func TestCountWords_CountsCodeAndMarks(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("a **bold** word and `some code`")
	if got, want := CountWords(doc), 6; got != want {
		t.Errorf("CountWords = %d, want %d", got, want)
	}
}

func TestEditor_WordCount(t *testing.T) {
	e := NewEditorFromSource("e", "hello brave new world", MarkdownFlavor{})
	defer e.Close()
	if got, want := e.WordCount(), 4; got != want {
		t.Errorf("WordCount = %d, want %d", got, want)
	}
	var nilEditor *Editor
	if got := nilEditor.WordCount(); got != 0 {
		t.Errorf("nil WordCount = %d, want 0", got)
	}
}
