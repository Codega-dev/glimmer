package editors

import (
	"context"
	"testing"
)

// Chat message bodies render markdown without linting it: model output
// and tool JSON routinely contain underscores, asterisks, and trailing
// whitespace that would otherwise paint squiggles (and hover popups) over
// a read-only transcript.
func TestQuietMarkdownSkipsValidation(t *testing.T) {
	src := "HANDLER_ERROR *oops trailing "
	e := NewEditorFromSource("q", src, quietMarkdown{})

	if diags := (quietMarkdown{}).Validate(context.Background(), e.Doc); len(diags) != 0 {
		t.Errorf("quiet flavor diagnostics = %+v, want none", diags)
	}
	if diags := (MarkdownFlavor{}).Validate(context.Background(), e.Doc); len(diags) == 0 {
		t.Error("setup: MarkdownFlavor should flag markers and trailing space in this doc")
	}
}
