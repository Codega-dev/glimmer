package editors

import "context"

// LifecycleFlavor is implemented by flavors that hold a resource tied to an
// open document (a language server's view of it). Editor.SetFlavor type-asserts
// it: the outgoing flavor is Closed and the incoming one Opened with the
// editor, so the resource follows the flavor rather than leaking.
//
// **invariant:** Close is safe to call more than once and without a prior Open.
type LifecycleFlavor interface {
	Flavor
	// Open announces e's current document to the flavor's backend.
	Open(ctx context.Context, e *Editor) error
	// Close releases the backend's view of the document.
	Close(ctx context.Context) error
}

// EditorFlavorKind names the built-in document behavior behind an Editor.
// It is the variant-selectable surface over the Flavor implementation
// pattern: the host and catalog variants name a kind, and the kind
// factories a default Flavor. Custom behaviors (Regex with rules,
// LSP with a client, GlimmerDoc with a populated EmbedRegistry,
// Markdown with an image loader, Go with analyzers or a build hook)
// bypass the kind entirely — hosts call SetFlavor directly with a
// fully-wired flavor value.
//
// **invariant:** every kind factories without host closures: the returned
// Flavor parses and serializes with no filesystem, network, or subprocess
// access. Host-owned capabilities (image loading, embed factories,
// language-server clients, build hooks, analyzers) are attached in code
// after the kind is selected, never stored in the kind.
type EditorFlavorKind int

const (
	// FlavorKindPlain is the trivial line buffer: lossless round-trip,
	// no syntax, no toolbar.
	FlavorKindPlain EditorFlavorKind = iota
	// FlavorKindRichText is proportional styled prose (bold, italic,
	// underline, color, size, fonts). The document tree is the truth;
	// Serialize emits a lossy markdown-ish dump.
	FlavorKindRichText
	// FlavorKindMarkdown is CommonMark + GFM with a lossless round-trip
	// (headings, lists, tables, task lists, code fences, links, images).
	FlavorKindMarkdown
	// FlavorKindGlimmerDoc is Markdown plus the {{kind:id}} widget-embed
	// sentinel. The default registry is empty, so unknown sentinels
	// round-trip as literal text until the host seeds EmbedRegistry.
	FlavorKindGlimmerDoc
	// FlavorKindGo is Go source with scanner highlighting and parser
	// diagnostics. The default carries no analyzers and no build hook;
	// hosts add them via RegisterValidators / OnBuild in code.
	FlavorKindGo
	// FlavorKindDocx is Word .docx through DocxFlavor: the markdown node
	// model with a binary side channel (OpenDocx/ParseDocx in, SaveDocx
	// out). Appended last so persisted earlier kinds keep their values.
	FlavorKindDocx
	// FlavorKindSlides is the source of a SlideScript deck, through the
	// leaf package editors/slidetext.
	FlavorKindSlides
)

// FlavorForKind returns the default Flavor for a built-in kind. Go, Docx
// and Slides are registered by their leaf packages (editors/golang,
// editors/docx and editors/slidetext) via RegisterFlavorKind: importing the leaf opts
// the kind back in, and without the import the kind degrades to plain
// text. Unknown values fall back to PlainTextFlavor so a stale persisted
// kind degrades to an editable buffer rather than failing.
func FlavorForKind(k EditorFlavorKind) Flavor {
	if factory := flavorFactoryForKind(k); factory != nil {
		return factory()
	}
	switch k {
	case FlavorKindRichText:
		return RichTextFlavor{}
	case FlavorKindMarkdown:
		return MarkdownFlavor{}
	case FlavorKindGlimmerDoc:
		return &GlimmerDocFlavor{}
	default:
		return PlainTextFlavor{}
	}
}

// FlavorKindFromFlavor maps a live Flavor back to its built-in kind by
// the flavor's Name. Custom flavors (LSP, Regex presets, test doubles)
// report FlavorKindPlain: the kind picker covers built-ins only, and a
// code-wired flavor keeps working through SetFlavor regardless of what
// the picker shows.
func FlavorKindFromFlavor(f Flavor) EditorFlavorKind {
	if f == nil {
		return FlavorKindPlain
	}
	switch f.Name() {
	case "richtext":
		return FlavorKindRichText
	case "markdown":
		return FlavorKindMarkdown
	case "glimmerdoc":
		return FlavorKindGlimmerDoc
	case "go":
		return FlavorKindGo
	case "docx":
		return FlavorKindDocx
	case "slides":
		return FlavorKindSlides
	default:
		return FlavorKindPlain
	}
}

// FlavorKind reports the editor's built-in flavor kind, derived from the
// live Flavor's Name. Custom code-wired flavors report FlavorKindPlain;
// use SetFlavor (not this) to install them.
func (e *Editor) FlavorKind() EditorFlavorKind {
	if e == nil || e.Flavor == nil {
		return FlavorKindPlain
	}
	return FlavorKindFromFlavor(e.Flavor)
}

// SetFlavorKind swaps the editor's document behavior to the default
// flavor for kind, preserving the current source text across the swap:
// the source is read through the old flavor, the new flavor is
// installed, and the source is re-parsed (Reload). Suggestion marks do not
// survive that, so the text of pending insertions and deletions is all kept
// as plain text rather than lost. Selection collapses
// to the document start and the dirty baseline resets to the re-parsed
// source, matching Reload. Validators attached via AddValidator are left
// in place; hosts own adding or clearing analyzers for the new kind.
func (e *Editor) SetFlavorKind(k EditorFlavorKind) {
	if e == nil {
		return
	}
	src := ""
	if e.Flavor != nil {
		src = e.flattenedSource(e.Doc)
	}
	e.SetFlavor(FlavorForKind(k))
	e.Reload(src)
}
