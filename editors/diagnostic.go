package editors

import "context"

// Severity classifies a Diagnostic. Visual treatment differs per level:
// red squiggle for errors, yellow for warnings, blue dotted underline for
// info, gray dotted underline for hints. Painting + the worker pipeline
// consume these; the types exist so Flavor.Validate can compile.
type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
	SeverityInfo
	SeverityHint
)

// Diagnostic is a single validator finding. Range may span node boundaries
// (e.g. an unclosed brace covering everything from `{` to EOF), which is
// why diagnostics live on the Editor rather than attached to nodes.
type Diagnostic struct {
	Range    Range
	Severity Severity
	Message  string
	Source   string
	Fixes    []Fix

	// MetaKey names the front-matter field this finding is about (the
	// schema's key, not a spelling in the file). A diagnostic with a MetaKey
	// belongs to the metadata panel: it has no place in the body, so it is
	// never painted, never marked in the gutter and never a jump target. Its
	// Range is zero.
	MetaKey string

	// WholeFile marks a finding about the document as a whole, with no
	// position (invalid front matter, for example). It is listed, never
	// painted, marked or jumped to. Its Range is zero.
	WholeFile bool
}

// InBody reports whether the diagnostic points into the document body, and
// so may be painted, marked in the gutter, found at the caret and jumped to.
func (d Diagnostic) InBody() bool { return d.MetaKey == "" && !d.WholeFile }

// Fix represents a quick-fix the user can apply to resolve a diagnostic.
// Apply is an arbitrary callback so a fix can perform any combination of
// mutations through the standard primitives. Apply is responsible for
// driving the OpLog (and thus undo + collab broadcast) via the Editor.
type Fix struct {
	Label string
	Apply func(*Editor)
}

// Validator computes diagnostics against a document tree. Validators run in
// a worker goroutine and must be pure functions of the input doc; the
// Editor passes a Clone to keep mutation off the worker. Wired into the
// Editor via AddValidator.
//
// ctx is cancelled when a new edit lands while this validator is still
// running, so slow / network / LSP-backed validators can bail early via
// ctx.Done(). Sync validators may ignore ctx.
type Validator func(ctx context.Context, root Node) []Diagnostic
