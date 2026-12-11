package golang

import (
	"context"
	"fmt"
	"github.com/ricochet2200/glimmer/editors"
	"go/parser"
	"go/scanner"
	"go/token"
	"strconv"
	"strings"
)

// GoFlavor's struct definition and analyzer wiring live in
// flavor_go_native.go (full go/analysis vet passes) and
// flavor_go_js.go (scanner + parser diagnostics only). This file holds
// the build-independent flavor logic: go/scanner highlighting, go/parser
// diagnostics, and source-byte → editor.Position translation through the
// byte-offset attrs stored on each token leaf.

// Rehighlight re-runs go/scanner over the current contents of root and
// updates each leaf's "spans" / "byteOffset" attrs in place. Preserves
// NodeIDs so live Positions, marks, and op references survive the
// refresh. Used by the changed-publisher subscription installed in
// RegisterValidators so paste / typed text picks up the same highlight
// colours that Parse-time text has.
func (GoFlavor) Rehighlight(root editors.Node) {
	if root == nil {
		return
	}
	src := GoFlavor{}.Serialize(root)
	highlights := scanGo(src)
	cursor := 0
	blocks := root.Children()
	for bi, block := range blocks {
		for _, leaf := range editors.LeavesInOrder(block) {
			if _, isEmbed := leaf.(*editors.EmbedNode); isEmbed {
				continue
			}
			text := leaf.Text()
			var lineSpans []editors.HighlightSpan
			for _, sp := range highlights {
				if sp.byteStart >= cursor+len(text) {
					continue
				}
				if sp.byteEnd <= cursor {
					continue
				}
				startByte := sp.byteStart - cursor
				if startByte < 0 {
					startByte = 0
				}
				endByte := sp.byteEnd - cursor
				if endByte > len(text) {
					endByte = len(text)
				}
				lineSpans = append(lineSpans, editors.HighlightSpan{
					Start: editors.ByteToRune(text, startByte),
					End:   editors.ByteToRune(text, endByte),
					Kind:  sp.kind,
				})
			}
			leaf.SetAttr("byteOffset", cursor)
			// Always overwrite — a previously-highlighted leaf whose
			// edit now leaves it as plain whitespace must shed its
			// stale spans, not keep them.
			leaf.SetAttr("spans", lineSpans)
			cursor += len(text)
		}
		if bi < len(blocks)-1 {
			cursor++ // inter-block '\n' to match Serialize
		}
	}
}

func (GoFlavor) Name() string               { return "go" }
func (GoFlavor) Mode() editors.FlavorMode   { return editors.ModeMonospace }
func (GoFlavor) HasGutter() bool            { return true }
func (GoFlavor) GutterText(line int) string { return strconv.Itoa(line + 1) }
func (GoFlavor) SoftWrap() bool             { return false }

func (GoFlavor) Parse(src string) editors.Node {
	doc := editors.NewDocNode()
	if src == "" {
		para := editors.NewParagraphNode()
		para.AppendChild(editors.NewTextRunNode(""))
		doc.AppendChild(para)
		return editors.FinishParse(doc)
	}
	// One ParagraphNode per source line; each line carries a single
	// TextRunNode whose "spans" attr is the highlight set produced by
	// scanning the whole file with go/scanner.
	highlights := scanGo(src)
	lines := strings.Split(src, "\n")
	cursor := 0 // running byte offset into src
	for _, line := range lines {
		para := editors.NewParagraphNode()
		leaf := editors.NewTextRunNode(line)
		// Filter highlights that fall on this line; convert to line-
		// relative rune offsets.
		var lineSpans []editors.HighlightSpan
		for _, sp := range highlights {
			if sp.byteStart >= cursor+len(line) {
				continue
			}
			if sp.byteEnd <= cursor {
				continue
			}
			startByte := sp.byteStart - cursor
			if startByte < 0 {
				startByte = 0
			}
			endByte := sp.byteEnd - cursor
			if endByte > len(line) {
				endByte = len(line)
			}
			lineSpans = append(lineSpans, editors.HighlightSpan{
				Start: editors.ByteToRune(line, startByte),
				End:   editors.ByteToRune(line, endByte),
				Kind:  sp.kind,
			})
		}
		// Record byte offset on the leaf so analyzer adapters can map
		// token.Pos → editor.Position quickly.
		leaf.SetAttr("byteOffset", cursor)
		if lineSpans != nil {
			leaf.SetAttr("spans", lineSpans)
		}
		para.AppendChild(leaf)
		doc.AppendChild(para)
		cursor += len(line) + 1 // +1 for the '\n'
	}
	return editors.FinishParse(doc)
}

func (GoFlavor) Serialize(root editors.Node) string {
	if root == nil {
		return ""
	}
	var b strings.Builder
	for i, ch := range root.Children() {
		if i > 0 {
			b.WriteByte('\n')
		}
		for _, leaf := range editors.LeavesInOrder(ch) {
			b.WriteString(leaf.Text())
		}
	}
	return b.String()
}

// scanGo runs go/scanner across src and returns highlight spans tagged
// with byte-offset start/end (not rune; line conversion happens in
// Parse). One pass; whitespace is uncolored.
type goSpan struct {
	byteStart, byteEnd int
	kind               string
}

func scanGo(src string) []goSpan {
	fset := token.NewFileSet()
	file := fset.AddFile("editor.go", fset.Base(), len(src))
	var s scanner.Scanner
	s.Init(file, []byte(src), nil, scanner.ScanComments)
	var out []goSpan
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		offset := file.Offset(pos)
		end := offset
		if lit != "" {
			end = offset + len(lit)
		} else if tok.IsOperator() || tok.IsKeyword() {
			end = offset + len(tok.String())
		}
		if end <= offset {
			continue
		}
		kind := goTokenKind(tok, lit)
		if kind == "" {
			continue
		}
		out = append(out, goSpan{byteStart: offset, byteEnd: end, kind: kind})
	}
	return out
}

func goTokenKind(tok token.Token, lit string) string {
	switch {
	case tok == token.COMMENT:
		return "comment"
	case tok == token.IDENT:
		// Predeclared identifiers get their own color slots; user
		// identifiers stay uncolored (the editor's default text color
		// applies).
		if k, ok := goPredeclared[lit]; ok {
			return k
		}
		return ""
	case tok == token.INT, tok == token.FLOAT, tok == token.IMAG:
		return "number"
	case tok == token.STRING, tok == token.CHAR:
		return "string"
	case tok.IsKeyword():
		return "keyword"
	case tok.IsOperator():
		return "operator"
	}
	return ""
}

// goPredeclared maps Go's predeclared identifiers to a SyntaxColor kind.
// Types map to "type"; built-in functions to "function"; predeclared
// constants (true/false/nil/iota) reuse the keyword color since they're
// keyword-shaped semantically.
var goPredeclared = map[string]string{
	// Types
	"any":        "type",
	"bool":       "type",
	"byte":       "type",
	"comparable": "type",
	"complex64":  "type",
	"complex128": "type",
	"error":      "type",
	"float32":    "type",
	"float64":    "type",
	"int":        "type",
	"int8":       "type",
	"int16":      "type",
	"int32":      "type",
	"int64":      "type",
	"rune":       "type",
	"string":     "type",
	"uint":       "type",
	"uint8":      "type",
	"uint16":     "type",
	"uint32":     "type",
	"uint64":     "type",
	"uintptr":    "type",

	// Constants
	"true":  "keyword",
	"false": "keyword",
	"iota":  "keyword",
	"nil":   "keyword",

	// Built-in functions
	"append":  "function",
	"cap":     "function",
	"clear":   "function",
	"close":   "function",
	"complex": "function",
	"copy":    "function",
	"delete":  "function",
	"imag":    "function",
	"len":     "function",
	"make":    "function",
	"max":     "function",
	"min":     "function",
	"new":     "function",
	"panic":   "function",
	"print":   "function",
	"println": "function",
	"real":    "function",
	"recover": "function",
}

func (GoFlavor) Validate(ctx context.Context, root editors.Node) []editors.Diagnostic {
	if ctx.Err() != nil {
		return nil
	}
	src := GoFlavor{}.Serialize(root) // any flavor's serialize would do; reuse helper
	if strings.TrimSpace(src) == "" {
		return nil
	}
	fset := token.NewFileSet()
	_, err := parser.ParseFile(fset, "editor.go", src, parser.ParseComments|parser.AllErrors)
	if err == nil {
		return nil
	}
	var diags []editors.Diagnostic
	if list, ok := err.(scanner.ErrorList); ok {
		for _, e := range list {
			diags = append(diags, goDiagnosticFromError(root, fset, e))
		}
		return diags
	}
	// Single error.
	if e, ok := err.(*scanner.Error); ok {
		diags = append(diags, goDiagnosticFromError(root, fset, e))
		return diags
	}
	// Generic fallback.
	diags = append(diags, editors.Diagnostic{
		Range:    editors.Range{Anchor: editors.FirstPosition(root), Focus: editors.FirstPosition(root)},
		Severity: editors.SeverityError,
		Message:  err.Error(),
		Source:   "go",
	})
	return diags
}

func goDiagnosticFromError(root editors.Node, fset *token.FileSet, e *scanner.Error) editors.Diagnostic {
	pos := goPositionFromTokenPos(root, e.Pos)
	end := pos
	if leaf := editors.FindNode(root, pos.NodeID); leaf != nil {
		end.Offset = leaf.RuneCount()
	}
	return editors.Diagnostic{
		Range:    editors.Range{Anchor: pos, Focus: end},
		Severity: editors.SeverityError,
		Message:  e.Msg,
		Source:   "go",
	}
}

// goPositionFromTokenPos translates a token.Position (line + column) to
// an editor.Position by walking the doc's lines. Line numbers from the
// Go scanner are 1-based; columns are byte offsets within the line.
func goPositionFromTokenPos(root editors.Node, p token.Position) editors.Position {
	if !p.IsValid() {
		return editors.FirstPosition(root)
	}
	idx := p.Line - 1
	blocks := root.Children()
	if idx < 0 || idx >= len(blocks) {
		return editors.LastPosition(root)
	}
	leaves := editors.LeavesInOrder(blocks[idx])
	if len(leaves) == 0 {
		return editors.Position{}
	}
	leaf := leaves[0]
	col := p.Column - 1
	if col < 0 {
		col = 0
	}
	runeOff := editors.ByteToRune(leaf.Text(), col)
	if runeOff < 0 {
		runeOff = leaf.RuneCount()
	}
	return editors.Position{NodeID: leaf.NodeID(), Offset: runeOff}
}

// goPositionFromOffset translates a raw byte offset (e.g. token.Pos via
// fset.Position(pos).Offset) to an editor.Position by binary-searching
// the per-line byteOffset attrs. Used by the analyzer adapter.
func goPositionFromOffset(root editors.Node, byteOffset int) editors.Position {
	if root == nil {
		return editors.Position{}
	}
	blocks := root.Children()
	if len(blocks) == 0 {
		return editors.Position{}
	}
	for _, block := range blocks {
		leaves := editors.LeavesInOrder(block)
		if len(leaves) == 0 {
			continue
		}
		leaf := leaves[0]
		base, _ := leaf.Attr("byteOffset").(int)
		end := base + len(leaf.Text())
		if byteOffset >= base && byteOffset <= end {
			runeOff := editors.ByteToRune(leaf.Text(), byteOffset-base)
			if runeOff < 0 {
				runeOff = 0
			}
			return editors.Position{NodeID: leaf.NodeID(), Offset: runeOff}
		}
	}
	return editors.LastPosition(root)
}

// goErrorString satisfies the scanner.Error.Error contract for the rare
// case where we synthesize one from a non-scanner error.
func goErrorString(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprint(err)
}
