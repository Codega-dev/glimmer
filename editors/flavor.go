package editors

import (
	"context"

	"github.com/ricochet2200/glimmer/core"
)

// FlavorMode marks whether a flavor expects proportional (rich-text /
// markdown) or monospace (Go / JSON / logs) layout. Drives editor font
// selection: proportional flavors render with the UI face, monospace
// flavors with the fixed-cell code face.
//
// ModeMonospace is the zero value and BaseFlavor's default: a flavor that
// forgets to declare a mode renders monospace — the conservative choice,
// since column alignment never breaks code but a code editor that turned
// proportional would.
type FlavorMode int

const (
	ModeMonospace FlavorMode = iota
	ModeProportional
)

// Flavor encapsulates everything that varies per editor type: parsing,
// serialization, validation, key bindings, syntax highlighting, layout
// preferences. The Editor widget itself stays flavor-agnostic.
//
// Flavors are the implementation pattern behind the host's
// flavor-backed Editor variants (Plain, Markdown Document, Rich Text,
// Glimmer Doc, Go File): a variant pins the FlavorKind feature and the
// chrome, and the kind factories a default Flavor here. Host closures
// (image loaders, embed registries, analyzers, build hooks, LSP clients)
// are wired in code after selection and never persist in a variant.
//
// **invariant:** Parse always returns a non-nil Node with at least one
// editable leaf; Validate must not mutate the tree and must honor ctx
// cancellation for long-running checks.
type Flavor interface {
	Name() string

	// Parse turns source text into a document tree. Returns the root
	// (typically a *DocNode). Implementations should always return a
	// non-nil root with at least one editable position; an empty doc
	// should still have one empty paragraph.
	Parse(src string) Node
	// Serialize is the inverse of Parse. For round-trippable flavors
	// (markdown, plaintext, Go) Serialize(Parse(s)) should equal s.
	// Lossy flavors (rich-text) document the loss.
	Serialize(root Node) string
	// Validate computes diagnostics for the document. Default
	// (BaseFlavor) returns nil. Runs in a worker goroutine; must not
	// mutate the doc. ctx is cancelled when a new edit lands; slow
	// validators (e.g. LSP-backed) should honor it.
	Validate(ctx context.Context, root Node) []Diagnostic

	// NodeFactory constructs an empty node by registered type name. Used
	// by Op replay paths when reconstructing remote ops with
	// flavor-specific node types. The base implementation returns nil for any unknown type.
	NodeFactory(typ string) Node
	// Keymap returns flavor-specific key bindings. Merged ahead of the
	// editor's default keymap; first match wins.
	Keymap() Keymap
	// Commands returns toolbar buttons for this flavor. nil = no toolbar.
	// A host that wants other buttons embeds the flavor and overrides this:
	// it may leave out some of the embedded flavor's, by Label, or add its own.
	Commands() []Command
	// Highlighter returns a token-coloring helper, or nil for none. The
	// base implementation returns nil; flavors with syntax highlighting
	// override it.
	Highlighter() Highlighter
	Mode() FlavorMode
	HasGutter() bool
	// GutterText returns the text to paint in the gutter for the given
	// zero-based block (line) index. Only consulted when HasGutter()
	// returns true. Default (BaseFlavor) returns the empty string.
	GutterText(line int) string
	// OnTextInput is consulted before the editor's default rune
	// insertion. Return true to indicate the flavor handled the rune
	// (e.g. bracket auto-close inserted opener+closer and adjusted the
	// caret). Return false to fall through to e.InsertText.
	// Default (BaseFlavor) always returns false.
	OnTextInput(e *Editor, r rune) bool
	SoftWrap() bool
	// SupportsFonts reports whether this flavor stores and renders a per-run
	// font family. True for RichTextFlavor; false for monospace / markdown
	// flavors. The host shows a FontPicker in the toolbar only when
	// this returns true.
	SupportsFonts() bool
}

// BaseFlavor supplies no-op defaults for all the optional Flavor methods.
// Concrete flavors embed it and override what they need. Keeps the Flavor
// interface broad without forcing every flavor to implement boilerplate.
type BaseFlavor struct{}

func (BaseFlavor) Validate(ctx context.Context, root Node) []Diagnostic { return nil }
func (BaseFlavor) NodeFactory(typ string) Node                          { return nil }
func (BaseFlavor) Keymap() Keymap                                       { return nil }
func (BaseFlavor) Commands() []Command                                  { return nil }
func (BaseFlavor) Highlighter() Highlighter                             { return nil }
func (BaseFlavor) Mode() FlavorMode                                     { return ModeMonospace }
func (BaseFlavor) HasGutter() bool                                      { return false }
func (BaseFlavor) GutterText(line int) string                           { return "" }
func (BaseFlavor) OnTextInput(*Editor, rune) bool                       { return false }
func (BaseFlavor) SoftWrap() bool                                       { return true }
func (BaseFlavor) SupportsFonts() bool                                  { return false }

// KeyBinding is a single (Key, Modifiers) → action mapping. Run returns
// true to mark the key as handled and stop further dispatch. Mods may hold
// core.ModPrimary to mean the platform's primary modifier (Cmd on macOS,
// Ctrl elsewhere).
type KeyBinding struct {
	Key  core.Key
	Mods core.Modifiers
	Run  func(*Editor) bool
}

// Keymap is an ordered list of bindings. Lookup is linear (small N); first
// match wins. Use ConcatKeymap to layer flavor-specific bindings ahead of
// the editor defaults.
type Keymap []KeyBinding

// Match scans the keymap for a binding matching key + mods. Returns true
// if a binding's Run callback ran and reported it handled the event.
func (k Keymap) Match(key core.Key, mods core.Modifiers, e *Editor) bool {
	for _, b := range k {
		if b.Key == key && mods.Matches(b.Mods) {
			if b.Run != nil && b.Run(e) {
				return true
			}
		}
	}
	return false
}

// ConcatKeymap returns a new keymap with `front` checked before `back`.
func ConcatKeymap(front, back Keymap) Keymap {
	out := make(Keymap, 0, len(front)+len(back))
	out = append(out, front...)
	out = append(out, back...)
	return out
}

// Command is a flavor-contributed action surfaced as a toolbar button.
// Flavors that offer no commands return nil.
//
// Icon is the Material Symbols name (e.g. "save", "build", "code"). When
// set, the toolbar renders an icon-only button and uses Label as the
// tooltip / accessibility text. Empty Icon falls back to a text button.
type Command struct {
	Label string
	Icon  string
	// ShortcutKey and ShortcutMods name the key binding that fires this
	// command, for tooltip display only. The actual binding lives in the
	// flavor's Keymap; core.KeyNone means the command has no shortcut.
	// Display follows core.ChordText (⌘ on Mac, Ctrl elsewhere).
	ShortcutKey  core.Key
	ShortcutMods core.Modifiers
	Apply        func(*Editor)
	// ApplyAt, when set, runs in place of Apply on a click of the command's own
	// button, and gets the widget that was clicked: the button, or the menu it
	// is folded into. It is for a command that opens a popup under its button.
	ApplyAt func(e *Editor, button core.Widget)
	// IsActive marks a toggle command whose state is "on" at the caret
	// (Bold, H1, …) — the toolbar gives it the Material 3 selected (tonal) fill.
	IsActive func(*Editor) bool
	// IsEnabled marks an action command whose availability varies (Save
	// when dirty, Undo/Redo when there's history). The toolbar disables —
	// greys + makes unclickable — the button when it returns false, and
	// shows the normal enabled style otherwise. Distinct from IsActive: an
	// action toggles between disabled and normal, not normal and selected.
	IsEnabled func(*Editor) bool
	// Widget, when non-nil, causes the toolbar to mount this widget directly
	// as a fixed-width slot instead of building a button. WidgetWidth is the
	// horizontal space reserved; the widget is sized to (WidgetWidth, ButtonSize).
	// All other Command fields are ignored when Widget is set.
	Widget      core.Widget
	WidgetWidth int

	// Separator marks a divider between groups of related commands in the
	// toolbar — when true, all other fields are ignored. The toolbar
	// renders separators as a 1dp Outline divider with extra horizontal
	// margin so logical clusters (history | inline marks | headings | lists
	// | insert) read as distinct groups instead of one undifferentiated
	// strip. Flavors interleave Command{Separator: true} between groups.
	Separator bool
	// Menu, when non-nil, makes the toolbar render this command as a
	// dropdown — a text+chevron button that opens a popup menu of these
	// items on click. Apply is ignored; each menu item carries its own
	// Apply. Label is the dropdown's static fallback text; DynamicLabel,
	// when set, overrides it per-frame so the dropdown can reflect the
	// current state (e.g. "Heading 1" when the caret sits in an H1).
	Menu         []Command
	DynamicLabel func(*Editor) string
}

// Highlighter is the per-flavor token highlighter, resolved with the
// syntax theme slots.
//
// **invariant:** Highlight must not mutate src or retain a reference to
// it past the call; the returned spans must not overlap and must lie
// within [0, len(src)).
type Highlighter interface {
	// Highlight returns a list of (offset, length, kind) ranges for a
	// chunk of source text. Kind names map to the EditorStyles syntax
	// color slots (Keyword, String, Number, Comment, …).
	Highlight(src string) []HighlightSpan
}

// HighlightSpan is a single colored range produced by a Highlighter.
type HighlightSpan struct {
	Start, End int
	Kind       string
}
