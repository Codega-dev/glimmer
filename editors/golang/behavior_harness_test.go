package golang

// Go behavior rows: the same given/when/expect shape as the base
// editor-behavior suite, but every row runs on GoFlavor so it exercises
// the Go-specific input hooks (bracket/quote auto-close), keymap (tab
// indent, enter auto-indent, comment toggle), and the plain-line parse
// model (one paragraph per source line, no markdown prefixes).
//
// Harness notes: the doc model is line-based, so marker offsets map to
// positions by walking leaves (newline = one rune gap) instead of the
// base suite's sentinel injection, which exists for goldmark's nested
// blocks. Steps drive Editor.OnTextInput / OnKeyDown directly, exactly
// as the base harness does.

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
)

// goBehaviorCase is one DSL row: given and expect use the inline
// notation ('|' caret, '[...]' selection with '|' focus), when is a
// ';'-separated script of type:TEXT / key:NAME steps.
type goBehaviorCase struct {
	name   string
	given  string
	when   string
	expect string
}

// runGoBehaviorCase executes one row: build an editor from given, drive
// the when script, then compare Source and caret offset against expect.
func runGoBehaviorCase(t *testing.T, tc goBehaviorCase) {
	t.Helper()
	src, anchorOff, focusOff := parseGoMarkers(t, tc.given)
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Selection = editors.Range{
		Anchor: goOffsetToPosition(e, anchorOff),
		Focus:  goOffsetToPosition(e, focusOff),
	}
	for _, step := range strings.Split(tc.when, ";") {
		step = strings.TrimLeft(step, " \t")
		if step == "" {
			continue
		}
		applyGoStep(t, e, step)
	}

	wantSrc, wantAnchor, wantFocus := parseGoMarkers(t, tc.expect)
	if got := e.Source(); got != wantSrc {
		t.Fatalf("source mismatch\n  given:  %q\n  when:   %q\n  expect: %q\n  got:    %q",
			tc.given, tc.when, wantSrc, got)
	}
	if got := goCaretOffset(e, e.Selection.Anchor); got != wantAnchor {
		t.Fatalf("anchor mismatch\n  given:  %q\n  when:   %q\n  expect: %q (anchor at %d)\n  got:    %q (anchor at %d)",
			tc.given, tc.when, tc.expect, wantAnchor, e.Source(), got)
	}
	if got := goCaretOffset(e, e.Selection.Focus); got != wantFocus {
		t.Fatalf("focus mismatch\n  given:  %q\n  when:   %q\n  expect: %q (focus at %d)\n  got:    %q (focus at %d)",
			tc.given, tc.when, tc.expect, wantFocus, e.Source(), got)
	}
}

// parseGoMarkers strips the caret/selection markers from raw, returning
// the cleaned source plus anchor/focus rune offsets. Backslash escapes a
// marker to a literal. Mirrors the base suite's parseBehaviorSource for
// the marker subset the Go rows use.
func parseGoMarkers(t *testing.T, raw string) (string, int, int) {
	t.Helper()
	var sb strings.Builder
	anchor, focus := -1, -1
	written := 0
	runes := []rune(raw)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\\' && i+1 < len(runes) {
			next := runes[i+1]
			if next == '[' || next == ']' || next == '|' || next == '\\' {
				sb.WriteRune(next)
				written++
				i++
				continue
			}
		}
		switch r {
		case '|':
			focus = written
			if anchor < 0 {
				anchor = focus
			}
		case '[':
			anchor = written
		case ']':
			if focus < 0 {
				focus = written
			}
		default:
			sb.WriteRune(r)
			written++
		}
	}
	if focus < 0 {
		focus = written
		anchor = focus
	}
	return sb.String(), anchor, focus
}

// goOffsetToPosition maps a cleaned-source rune offset onto a document
// position. The Go parse model holds one leaf per line, so offsets walk
// leaves with a one-rune newline gap between blocks.
func goOffsetToPosition(e *editors.Editor, off int) editors.Position {
	for _, block := range e.Doc.Children() {
		for _, leaf := range editors.LeavesInOrder(block) {
			n := len([]rune(leaf.Text()))
			if off <= n {
				return editors.Position{NodeID: leaf.NodeID(), Offset: off}
			}
			off -= n + 1 // +1 for the '\n' joining blocks
		}
	}
	return editors.LastPosition(e.Doc)
}

// goCaretOffset maps a document position back to a cleaned-source rune
// offset, the inverse of goOffsetToPosition.
func goCaretOffset(e *editors.Editor, pos editors.Position) int {
	off := 0
	for _, block := range e.Doc.Children() {
		for _, leaf := range editors.LeavesInOrder(block) {
			if leaf.NodeID() == pos.NodeID {
				got := off + pos.Offset
				if got < 0 {
					return 0
				}
				return got
			}
			off += len([]rune(leaf.Text())) + 1
		}
	}
	return off
}

// applyGoStep drives one DSL step against the editor.
func applyGoStep(t *testing.T, e *editors.Editor, step string) {
	t.Helper()
	verb, arg, ok := strings.Cut(step, ":")
	if !ok {
		t.Fatalf("bad step %q: expected verb:arg", step)
	}
	switch verb {
	case "type":
		for _, r := range arg {
			e.OnTextInput(r)
		}
	case "key":
		key, mods := parseGoKey(t, arg)
		e.OnKeyDown(&core.KeyEvent{Key: key, Modifiers: mods})
	default:
		t.Fatalf("unknown step verb %q in step %q", verb, step)
	}
}

// parseGoKey maps the DSL's key specs (tab, shift+tab, enter, ctrl+/,
// backspace, delete, home, end, left, right, ctrl+a, ctrl+z, ctrl+y) to
// core keys. Only the vocabulary the Go rows use.
func parseGoKey(t *testing.T, spec string) (core.Key, core.Modifiers) {
	t.Helper()
	parts := strings.Split(strings.ToLower(spec), "+")
	var mods core.Modifiers
	var key core.Key
	found := false
	for _, p := range parts {
		switch p {
		case "ctrl", "control":
			mods |= core.ModCtrl
		case "shift":
			mods |= core.ModShift
		case "enter":
			key, found = core.KeyEnter, true
		case "tab":
			key, found = core.KeyTab, true
		case "backspace":
			key, found = core.KeyBackspace, true
		case "delete":
			key, found = core.KeyDelete, true
		case "home":
			key, found = core.KeyHome, true
		case "end":
			key, found = core.KeyEnd, true
		case "left":
			key, found = core.KeyArrowLeft, true
		case "right":
			key, found = core.KeyArrowRight, true
		case "a":
			key, found = core.KeyA, true
		case "z":
			key, found = core.KeyZ, true
		case "y":
			key, found = core.KeyY, true
		case "/", "slash":
			key, found = core.KeySlash, true
		default:
			t.Fatalf("unknown key %q in spec %q", p, spec)
		}
	}
	if !found {
		t.Fatalf("no key named in spec %q", spec)
	}
	return key, mods
}
func TestEditorBehavior_Go(t *testing.T) {
	cases := []goBehaviorCase{
		// ── Tab indent ─────────────────────────────────────────────────
		{
			name:   "G01 tab at line start inserts a literal tab",
			given:  "|",
			when:   "key:tab",
			expect: "\t|",
		},
		{
			name:   "G02 tab mid-identifier inserts a literal tab (no IDE-style word jump)",
			given:  "foo|bar",
			when:   "key:tab",
			expect: "foo\t|bar",
		},

		// ── Shift+Tab outdent ─────────────────────────────────────────
		{
			name:   "G04 shift+tab strips a leading tab and keeps the caret on its content position",
			given:  "\tfoo|",
			when:   "key:shift+tab",
			expect: "foo|",
		},
		{
			name:   "G05 shift+tab strips up to four leading spaces and preserves caret column-in-content",
			given:  "    foo|",
			when:   "key:shift+tab",
			expect: "foo|",
		},
		{
			name:   "G06 shift+tab on a line with no indent is a no-op",
			given:  "foo|",
			when:   "key:shift+tab",
			expect: "foo|",
		},
		{
			name:   "G06b shift+tab strips two leading spaces (less than four)",
			given:  "  foo|",
			when:   "key:shift+tab",
			expect: "foo|",
		},

		// ── Enter auto-indent ─────────────────────────────────────────
		{
			name:   "G07 enter at end of indented line carries indent to new line",
			given:  "\tfoo|",
			when:   "key:enter",
			expect: "\tfoo\n\t|",
		},
		{
			name:   "G08 enter after '{' adds an extra tab of indent",
			given:  "func main() {|",
			when:   "key:enter",
			expect: "func main() {\n\t|",
		},
		{
			name:   "G09 enter after '(' adds an extra tab",
			given:  "x(|",
			when:   "key:enter",
			expect: "x(\n\t|",
		},
		{
			name:   "G10 enter on an unindented plain line carries no indent",
			given:  "foo|",
			when:   "key:enter",
			expect: "foo\n|",
		},
		{
			name:   "G10b enter inside indented block keeps inherited indent",
			given:  "\t\tfoo|",
			when:   "key:enter",
			expect: "\t\tfoo\n\t\t|",
		},
		{
			name:   "G10c enter after '[' adds an extra tab",
			given:  "x \\[|",
			when:   "key:enter",
			expect: "x \\[\n\t|",
		},

		// ── Bracket auto-close ────────────────────────────────────────
		{
			name:   "G11 typing '(' at line end auto-closes to '()' with caret between",
			given:  "|",
			when:   "type:(",
			expect: "(|)",
		},
		{
			name:   "G12 typing '[' at line end auto-closes to '[]'",
			given:  "|",
			when:   "type:[",
			expect: "\\[|\\]",
		},
		{
			name:   "G13 typing '{' at line end auto-closes to '{}'",
			given:  "|",
			when:   "type:{",
			expect: "{|}",
		},
		{
			name:   "G14 auto-close declines when next char is an identifier rune",
			given:  "|foo",
			when:   "type:(",
			expect: "(|foo",
		},

		// ── Quote auto-close ──────────────────────────────────────────
		{
			name:   "G15 typing '\"' at line end auto-closes to a pair",
			given:  "|",
			when:   `type:"`,
			expect: `"|"`,
		},
		{
			name:   "G16 typing backtick at line end auto-closes to a pair",
			given:  "|",
			when:   "type:`",
			expect: "`|`",
		},
		{
			name:   "G16b quote auto-close declines when previous char is an identifier",
			given:  "abc|",
			when:   `type:"`,
			expect: `abc"|`,
		},
		{
			name:   "G16c typing the closing quote at an existing quote steps over it",
			given:  `"hello|"`,
			when:   `type:"`,
			expect: `"hello"|`,
		},

		// ── Closer skip-over ──────────────────────────────────────────
		{
			name:   "G17 typing ')' at an existing ')' steps over instead of inserting",
			given:  "(|)",
			when:   "type:)",
			expect: "()|",
		},
		{
			name:   "G18 typing '}' with no matching closer inserts a literal '}'",
			given:  "|",
			when:   "type:}",
			expect: "}|",
		},
		{
			name:   "G18b typing ']' at an existing ']' steps over",
			given:  "\\[|\\]",
			when:   "type:]",
			expect: "\\[\\]|",
		},

		// ── Comment toggle (Ctrl+/) ───────────────────────────────────
		{
			name:   "G19 ctrl+/ prefixes the current line with '// ' and shifts the caret right by 3",
			given:  "foo|",
			when:   "key:ctrl+/",
			expect: "// foo|",
		},
		{
			name:   "G20 ctrl+/ on a '// '-commented line strips the prefix and shifts caret left by 3",
			given:  "// foo|",
			when:   "key:ctrl+/",
			expect: "foo|",
		},
		{
			name:   "G21 ctrl+/ preserves leading indentation when commenting and shifts caret",
			given:  "\tfoo|",
			when:   "key:ctrl+/",
			expect: "\t// foo|",
		},
		{
			name:   "G22 ctrl+/ on a blank line is a no-op (nothing to toggle)",
			given:  "|",
			when:   "key:ctrl+/",
			expect: "|",
		},

		// ── Plain typing & basic editing in Go source ─────────────────
		{
			name:   "G23 typing a non-bracket char inserts it normally",
			given:  "|",
			when:   "type:a",
			expect: "a|",
		},
		{
			name:   "G24 typing a multi-char identifier inserts the run",
			given:  "|",
			when:   "type:hello",
			expect: "hello|",
		},
		{
			name:   "G25 backspace at offset 0 of second line merges with first",
			given:  "foo\n|bar",
			when:   "key:backspace",
			expect: "foo|bar",
		},
		{
			name:   "G26 delete at end of first line merges with second",
			given:  "foo|\nbar",
			when:   "key:delete",
			expect: "foo|bar",
		},
		{
			name:   "G27 home moves caret to start of line",
			given:  "foo|",
			when:   "key:home",
			expect: "|foo",
		},
		{
			name:   "G28 end moves caret to end of line",
			given:  "|foo",
			when:   "key:end",
			expect: "foo|",
		},

		// ── Undo / redo (default editor keymap; nothing Go-specific) ──
		{
			name:   "G29 ctrl+z reverts a typing run",
			given:  "|",
			when:   "type:abc; key:ctrl+z",
			expect: "|",
		},
		{
			name:   "G30 ctrl+z then ctrl+y replays the typing run",
			given:  "|",
			when:   "type:abc; key:ctrl+z; key:ctrl+y",
			expect: "abc|",
		},

		// ── Selection & arrow collapse (default keymap shared with markdown) ──
		{
			name:   "G31 arrow-right with a selection collapses to the right edge",
			given:  "[abc|]",
			when:   "key:right",
			expect: "abc|",
		},
		{
			name:   "G32 arrow-left with a selection collapses to the left edge",
			given:  "[abc|]",
			when:   "key:left",
			expect: "|abc",
		},
		{
			name:   "G33 ctrl+a selects entire document",
			given:  "foo bar baz|",
			when:   "key:ctrl+a",
			expect: "[foo bar baz|]",
		},
		{
			name:   "G34 typing replaces an active selection",
			given:  "[abc|]",
			when:   "type:X",
			expect: "X|",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			runGoBehaviorCase(t, tc)
		})
	}
}
