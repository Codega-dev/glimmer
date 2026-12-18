package golang

import (
	"github.com/ricochet2200/glimmer/editors"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// Keymap returns the Go-specific bindings layered ahead of the default
// editor keymap. Implements the editing conventions a Go developer
// expects: tab indent, auto-indent on Enter, line-comment toggle, gofmt.
//
// Alt+I/J/K/L mirrors arrow-key caret movement on the homerow so a Go
// developer can navigate without leaving the writing position. Shift
// extends the selection, matching the arrow-key behavior in
// defaultEditorKeymap (see editor.go).
func (GoFlavor) Keymap() editors.Keymap {
	return editors.Keymap{
		{Key: core.KeyTab, Run: goTabIndent},
		{Key: core.KeyTab, Mods: core.ModShift, Run: goShiftTabOutdent},
		{Key: core.KeyEnter, Run: goEnterAutoIndent},
		{Key: core.KeySlash, Mods: core.ModPrimary, Run: goCommentToggle},
		{Key: core.KeyF, Mods: core.ModPrimary | core.ModShift, Run: goFormat},
		{Key: core.KeyF12, Run: func(e *editors.Editor) bool { e.GotoDefinitionAt(e.Selection.Focus); return true }},

		{Key: core.KeyJ, Mods: core.ModAlt, Run: func(e *editors.Editor) bool {
			e.MoveAndCollapse(editors.PrevPosition(e.Doc, e.Selection.Focus))
			return true
		}},
		{Key: core.KeyJ, Mods: core.ModAlt | core.ModShift, Run: func(e *editors.Editor) bool {
			e.ExtendFocus(editors.PrevPosition(e.Doc, e.Selection.Focus))
			return true
		}},
		{Key: core.KeyL, Mods: core.ModAlt, Run: func(e *editors.Editor) bool {
			e.MoveAndCollapse(editors.NextPosition(e.Doc, e.Selection.Focus))
			return true
		}},
		{Key: core.KeyL, Mods: core.ModAlt | core.ModShift, Run: func(e *editors.Editor) bool {
			e.ExtendFocus(editors.NextPosition(e.Doc, e.Selection.Focus))
			return true
		}},
		{Key: core.KeyI, Mods: core.ModAlt, Run: func(e *editors.Editor) bool {
			e.MoveAndCollapse(e.MovePositionVertical(e.Selection.Focus, -1))
			return true
		}},
		{Key: core.KeyI, Mods: core.ModAlt | core.ModShift, Run: func(e *editors.Editor) bool {
			e.ExtendFocus(e.MovePositionVertical(e.Selection.Focus, -1))
			return true
		}},
		{Key: core.KeyK, Mods: core.ModAlt, Run: func(e *editors.Editor) bool {
			e.MoveAndCollapse(e.MovePositionVertical(e.Selection.Focus, +1))
			return true
		}},
		{Key: core.KeyK, Mods: core.ModAlt | core.ModShift, Run: func(e *editors.Editor) bool {
			e.ExtendFocus(e.MovePositionVertical(e.Selection.Focus, +1))
			return true
		}},
	}
}

// Commands surfaces the Go-specific actions to the editor toolbar. The
// "Build" button only appears when the host has supplied a GoFlavor.OnBuild
// handler — without one the button would be dead, since glimmer can't run
// go build on its own.
func (f GoFlavor) Commands() []editors.Command {
	cmds := []editors.Command{
		{Label: "Format", Icon: theme.IconCode, Apply: func(e *editors.Editor) { goFormat(e) }},
	}
	if f.OnBuild != nil {
		cmds = append(cmds, editors.Command{Label: "Build", Icon: theme.IconBuild, Apply: f.OnBuild})
	}
	return cmds
}

// goTabIndent inserts a tab at the caret. If the selection spans more
// than one block, every block in the range gets a leading tab instead.
func goTabIndent(e *editors.Editor) bool {
	if !e.Editable() {
		return true
	}
	if !goSelectionSpansBlocks(e) {
		e.InsertText(e.Selection.Focus, "\t")
		return true
	}
	for _, block := range goSelectedBlocks(e) {
		leaves := editors.LeavesInOrder(block)
		if len(leaves) == 0 {
			continue
		}
		leaf := leaves[0]
		e.InsertText(editors.Position{NodeID: leaf.NodeID(), Offset: 0}, "\t")
	}
	return true
}

// goShiftTabOutdent strips one leading tab (or up to four leading
// spaces) from the current line, or from every line in a multi-block
// selection.
func goShiftTabOutdent(e *editors.Editor) bool {
	if !e.Editable() {
		return true
	}
	blocks := goSelectedBlocks(e)
	if len(blocks) == 0 {
		blocks = []editors.Node{editors.BlockOf(e.Doc, e.Selection.Focus.NodeID)}
	}
	anchor, focus := e.Selection.Anchor, e.Selection.Focus
	for _, block := range blocks {
		leaves := editors.LeavesInOrder(block)
		if len(leaves) == 0 {
			continue
		}
		leaf := leaves[0]
		text := leaf.Text()
		strip := goLeadingOutdent(text)
		if strip == 0 {
			continue
		}
		e.DeleteRange(editors.Range{
			Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: 0},
			Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: strip},
		})
		anchor = shiftPosForDelete(anchor, leaf.NodeID(), 0, strip)
		focus = shiftPosForDelete(focus, leaf.NodeID(), 0, strip)
	}
	// Restore the caret to where it sat *in the content*, not where
	// DeleteRange parked it (the deletion start). Without this an
	// outdent on "\tfoo|" lands the caret at column 0 instead of the
	// end of "foo", which is the wrong UX every time.
	e.Selection = editors.Range{Anchor: anchor, Focus: focus}
	return true
}

// goEnterAutoIndent splits the current block at the caret, then
// reproduces the previous line's leading whitespace on the new line.
// If the previous line ends (after trimming trailing whitespace) with
// `{`, `(`, or `[`, an extra tab is added.
func goEnterAutoIndent(e *editors.Editor) bool {
	if !e.Editable() {
		return true
	}
	caret := e.Selection.Focus
	leaf := editors.FindNode(e.Doc, caret.NodeID)
	indent := ""
	extra := ""
	if leaf != nil {
		text := leaf.Text()
		runes := []rune(text)
		cut := caret.Offset
		if cut > len(runes) {
			cut = len(runes)
		}
		before := string(runes[:cut])
		indent = goLeadingWhitespace(before)
		trimmed := strings.TrimRight(before, " \t")
		if n := len(trimmed); n > 0 {
			switch trimmed[n-1] {
			case '{', '(', '[':
				extra = "\t"
			}
		}
	}
	e.SplitNode(caret)
	if indent != "" || extra != "" {
		e.InsertText(e.Selection.Focus, indent+extra)
	}
	e.ResetCaretBlink()
	e.Repaint()
	return true
}

// goCommentToggle toggles `//` line comments on the current line, or on
// every line of a multi-block selection. If every non-blank line in the
// range already starts with `//` (after leading whitespace) the prefix
// is removed; otherwise `// ` is inserted at the leading-whitespace
// boundary.
func goCommentToggle(e *editors.Editor) bool {
	if !e.Editable() {
		return true
	}
	blocks := goSelectedBlocks(e)
	if len(blocks) == 0 {
		blocks = []editors.Node{editors.BlockOf(e.Doc, e.Selection.Focus.NodeID)}
	}
	allCommented := true
	anyContent := false
	for _, block := range blocks {
		leaves := editors.LeavesInOrder(block)
		if len(leaves) == 0 {
			continue
		}
		text := leaves[0].Text()
		body := strings.TrimLeft(text, " \t")
		if body == "" {
			continue
		}
		anyContent = true
		if !strings.HasPrefix(body, "//") {
			allCommented = false
			break
		}
	}
	if !anyContent {
		return true
	}
	anchor, focus := e.Selection.Anchor, e.Selection.Focus
	for _, block := range blocks {
		leaves := editors.LeavesInOrder(block)
		if len(leaves) == 0 {
			continue
		}
		leaf := leaves[0]
		text := leaf.Text()
		body := strings.TrimLeft(text, " \t")
		if body == "" {
			continue
		}
		indent := text[:len(text)-len(body)]
		insertAt := len([]rune(indent))
		if allCommented {
			// Strip "// " or "//".
			runes := []rune(body)
			strip := 2
			if len(runes) > 2 && runes[2] == ' ' {
				strip = 3
			}
			e.DeleteRange(editors.Range{
				Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: insertAt},
				Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: insertAt + strip},
			})
			anchor = shiftPosForDelete(anchor, leaf.NodeID(), insertAt, strip)
			focus = shiftPosForDelete(focus, leaf.NodeID(), insertAt, strip)
		} else {
			e.InsertText(editors.Position{NodeID: leaf.NodeID(), Offset: insertAt}, "// ")
			anchor = shiftPosForInsert(anchor, leaf.NodeID(), insertAt, 3)
			focus = shiftPosForInsert(focus, leaf.NodeID(), insertAt, 3)
		}
	}
	// Toggle adjusts text BEFORE the caret; the caret must follow the
	// content. DeleteRange / InsertText park the caret at the edit
	// site, which would land it before "foo" after `Ctrl+/` on "foo|".
	e.Selection = editors.Range{Anchor: anchor, Focus: focus}
	return true
}

// shiftPosForDelete returns p's new offset after [start, start+n) was
// removed from leafID. Carets before the range are unaffected; carets
// inside collapse to the deletion start; carets past the range slide
// left by the deletion size.
func shiftPosForDelete(p editors.Position, leafID string, start, n int) editors.Position {
	if p.NodeID != leafID || p.Offset <= start {
		return p
	}
	if p.Offset >= start+n {
		p.Offset -= n
		return p
	}
	p.Offset = start
	return p
}

// shiftPosForInsert returns p's new offset after n characters were
// inserted at pivot in leafID. Carets at or past pivot slide right by
// n; carets before pivot are unaffected.
func shiftPosForInsert(p editors.Position, leafID string, pivot, n int) editors.Position {
	if p.NodeID != leafID || p.Offset < pivot {
		return p
	}
	p.Offset += n
	return p
}

// goSelectionSpansBlocks reports whether the editor's selection touches
// more than one block (paragraph). Used to decide whether Tab inserts a
// character vs. indents whole lines.
func goSelectionSpansBlocks(e *editors.Editor) bool {
	if e.Selection.IsCollapsed() {
		return false
	}
	a := editors.BlockOf(e.Doc, e.Selection.Anchor.NodeID)
	f := editors.BlockOf(e.Doc, e.Selection.Focus.NodeID)
	return a != nil && f != nil && a.NodeID() != f.NodeID()
}

// goSelectedBlocks returns every block from selection start to selection
// end (inclusive), in document order. Returns nil for a collapsed
// selection.
func goSelectedBlocks(e *editors.Editor) []editors.Node {
	if e.Selection.IsCollapsed() {
		return nil
	}
	startID := editors.BlockOf(e.Doc, e.Selection.Start(e.Doc).NodeID).NodeID()
	endID := editors.BlockOf(e.Doc, e.Selection.End(e.Doc).NodeID).NodeID()
	var out []editors.Node
	collecting := false
	for _, block := range e.Doc.Children() {
		if block.NodeID() == startID {
			collecting = true
		}
		if collecting {
			out = append(out, block)
		}
		if block.NodeID() == endID {
			break
		}
	}
	return out
}

// goLeadingWhitespace returns the leading run of tabs and spaces from s.
func goLeadingWhitespace(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' {
			return s[:i]
		}
	}
	return s
}

// goLeadingOutdent returns the number of leading characters to strip
// for one outdent step: a single tab if present, otherwise up to four
// leading spaces.
func goLeadingOutdent(s string) int {
	if len(s) == 0 {
		return 0
	}
	if s[0] == '\t' {
		return 1
	}
	n := 0
	for n < 4 && n < len(s) && s[n] == ' ' {
		n++
	}
	return n
}
