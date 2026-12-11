package glimmer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestUITextReadsARole enforces the owner decision that every piece of UI
// text reads a theme text style: no widget picks its own font size
// (docs/kb/contributing.md, docs/kb/text-units.md). It parses every non-test
// .go file under the repository root and reports, as
// "path:line: rule: message":
//
//   - scaled-text: a call to one of render's scaled / reference-em text APIs
//     (DrawUITextScaled, DrawUITextBoldScaled, MeasureUITextScaled,
//     UICaretOffsets, UILineHeightAtScale, UIBaselineAtScale,
//     MainLineHeightAtScale, MainBaselineAtScale, MeasureTextWidthScaled,
//     BaseEm). A size constant such as a former flowCountScale is caught here,
//     at its use.
//   - raw-font-size: a render.TextAttr composite literal whose FontSize or
//     EmPx element is not a selector ending in .FontSize (a theme.TextStyle's
//     size); a literal, a constant, arithmetic or render.BasicTextHeight is
//     flagged.
//   - size-constant: a const whose name has a Font / Text / Title / Label word
//     and ends in Size or Scale, with a numeric initialiser.
//   - mono-reference-text: a call to render.DrawBasicText or
//     render.MeasureTextWidth (the monospace reference face).
//
// Excluded: the type system itself (render/, canvas/, gpu/, theme/, themes/),
// tools and harnesses (cmd/, scenes/, tests/, testutil/, headless-render/,
// imagediff/, examples/), and editors/ except its chrome files
// (typeEditorChromeFiles). The rest of editors/ paints the document scale,
// 1.25 × the Body em (docs/kb/text-units.md), which reaches render's scaled
// API by design; the editor chrome around it is UI text and reads roles.
//
// A line carrying `// conformance:ignore <rule> <reason>` (on the same line
// or the line above) is skipped for that rule. Findings whose "path:rule"
// key is in typeBacklog pass; a backlog entry with no finding fails as stale.
func TestUITextReadsARole(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	found := typeScanRepo(t, repoRoot)
	seen := map[string]bool{}
	for _, f := range found {
		key := f.path + ":" + f.rule
		seen[key] = true
		if _, ok := typeBacklog[key]; !ok {
			t.Errorf("%s", f)
		}
	}
	for key, reason := range typeBacklog {
		if !seen[key] {
			t.Errorf("stale typeBacklog entry %q (%s): remove it", key, reason)
		}
	}
}

// typeBacklog is the text-size debt left when TestUITextReadsARole landed,
// keyed "path:rule" with a reason. It was seeded from a real run of the
// finished type batch. Shrink-only: never add an entry to pass a new widget.
// When no text role fits, a missing role is the owner's call: say so instead
// of pinning a size.
var typeBacklog = map[string]string{
	"editors/find.go:mono-reference-text": "paintFindMatches measures document runs (not chrome) with the monospace reference face for find-match rectangles; move it to the document-scale measure the text was laid out with, or split it out of the chrome file",
}

// typeExcludedDirs are the top-level directories the scan skips: the type
// system itself and tools / harnesses. editors/ is handled separately.
var typeExcludedDirs = map[string]bool{
	"render":          true,
	"canvas":          true,
	"gpu":             true,
	"theme":           true,
	"themes":          true,
	"cmd":             true,
	"scenes":          true,
	"tests":           true,
	"testutil":        true,
	"headless-render": true,
	"imagediff":       true,
	"examples":        true,
}

// typeEditorChromeFiles are the editors/ files that paint UI chrome (scanned);
// every other editors/ file is the document scale (not scanned).
var typeEditorChromeFiles = map[string]bool{
	"editors/chrome_type.go":      true,
	"editors/completion_popup.go": true,
	"editors/find.go":             true,
	"editors/hover_popup.go":      true,
}

// typeScaledAPIs are render's scaled / reference-em text entry points.
var typeScaledAPIs = map[string]bool{
	"DrawUITextScaled":       true,
	"DrawUITextBoldScaled":   true,
	"MeasureUITextScaled":    true,
	"UICaretOffsets":         true,
	"UILineHeightAtScale":    true,
	"UIBaselineAtScale":      true,
	"MainLineHeightAtScale":  true,
	"MainBaselineAtScale":    true,
	"MeasureTextWidthScaled": true,
	"BaseEm":                 true,
}

// typeMonoAPIs paint or measure in the monospace reference face.
var typeMonoAPIs = map[string]bool{
	"DrawBasicText":    true,
	"MeasureTextWidth": true,
}

const typeRenderPath = "github.com/ricochet2200/glimmer/render"

type typeFinding struct {
	path string
	line int
	rule string
	msg  string
}

func (f typeFinding) String() string {
	return f.path + ":" + strconv.Itoa(f.line) + ": " + f.rule + ": " + f.msg
}

// typeScanRepo walks repoRoot and checks every in-scope non-test .go file.
func typeScanRepo(t *testing.T, repoRoot string) []typeFinding {
	t.Helper()
	var out []typeFinding
	fset := token.NewFileSet()
	err := filepath.WalkDir(repoRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(repoRoot, p)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, ".") || name == "testdata" || name == "vendor" {
				return filepath.SkipDir
			}
			if !strings.Contains(rel, "/") && typeExcludedDirs[rel] {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		if strings.HasPrefix(rel, "editors/") && !typeEditorChromeFiles[rel] {
			return nil
		}
		f, perr := parser.ParseFile(fset, p, nil, parser.ParseComments)
		if perr != nil {
			t.Errorf("parse %s: %v", rel, perr)
			return nil
		}
		out = append(out, typeCheckFile(fset, f, rel)...)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", repoRoot, err)
	}
	return out
}

// typeCheckFile reports the rule findings in one parsed file (parsed with
// parser.ParseComments so ignore directives are visible).
func typeCheckFile(fset *token.FileSet, f *ast.File, path string) []typeFinding {
	renderName := ""
	for _, imp := range f.Imports {
		ip, err := strconv.Unquote(imp.Path.Value)
		if err != nil || ip != typeRenderPath {
			continue
		}
		renderName = "render"
		if imp.Name != nil {
			renderName = imp.Name.Name
		}
	}
	ignored := typeIgnoreDirectives(fset, f)
	var out []typeFinding
	report := func(pos token.Pos, rule, msg string) {
		line := fset.Position(pos).Line
		if ignored[line][rule] || ignored[line-1][rule] {
			return
		}
		out = append(out, typeFinding{path: path, line: line, rule: rule, msg: msg})
	}
	isRender := func(e ast.Expr) (string, bool) {
		sel, ok := e.(*ast.SelectorExpr)
		if !ok || renderName == "" || renderName == "_" || renderName == "." {
			return "", false
		}
		x, ok := sel.X.(*ast.Ident)
		if !ok || x.Name != renderName {
			return "", false
		}
		return sel.Sel.Name, true
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			name, ok := isRender(x.Fun)
			if !ok {
				return true
			}
			if typeScaledAPIs[name] {
				report(x.Pos(), "scaled-text", "render."+name+": text size is a role: use theme.UIText / theme.UITextMetrics")
			}
			if typeMonoAPIs[name] {
				report(x.Pos(), "mono-reference-text", "render."+name+" paints the monospace reference face: UI text reads a role (theme.UIText)")
			}
		case *ast.CompositeLit:
			if name, ok := isRender(x.Type); !ok || name != "TextAttr" {
				return true
			}
			for _, el := range x.Elts {
				kv, ok := el.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, ok := kv.Key.(*ast.Ident)
				if !ok || (key.Name != "FontSize" && key.Name != "EmPx") {
					continue
				}
				if sel, ok := kv.Value.(*ast.SelectorExpr); ok && sel.Sel.Name == "FontSize" {
					continue
				}
				report(kv.Pos(), "raw-font-size", "render.TextAttr."+key.Name+" is not a theme.TextStyle's FontSize: text size is a role: use theme.UIText")
			}
		case *ast.GenDecl:
			if x.Tok != token.CONST {
				return true
			}
			for _, spec := range x.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, id := range vs.Names {
					if i >= len(vs.Values) || !typeSizeConstName(id.Name) || !typeNumericExpr(vs.Values[i]) {
						continue
					}
					report(id.Pos(), "size-constant", "const "+id.Name+" pins a text size: text size is a role: use theme.UIText / theme.UITextMetrics")
				}
			}
		}
		return true
	})
	return out
}

// typeIgnoreDirectives maps a line to the rules a
// `// conformance:ignore <rule> <reason>` comment on it names. A directive
// with no reason is not honoured.
func typeIgnoreDirectives(fset *token.FileSet, f *ast.File) map[int]map[string]bool {
	out := map[int]map[string]bool{}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			rest, ok := strings.CutPrefix(text, "conformance:ignore ")
			if !ok {
				continue
			}
			fields := strings.Fields(rest)
			if len(fields) < 2 {
				continue
			}
			line := fset.Position(c.Pos()).Line
			if out[line] == nil {
				out[line] = map[string]bool{}
			}
			out[line][fields[0]] = true
		}
	}
	return out
}

// typeSizeConstName reports whether a const name has a font / text / title /
// label word and ends in Size or Scale (camelCase words, so clockHaloRingScale
// and contextSize do not match).
func typeSizeConstName(name string) bool {
	words := typeCamelWords(name)
	if len(words) < 2 {
		return false
	}
	last := words[len(words)-1]
	if last != "size" && last != "scale" {
		return false
	}
	for _, w := range words[:len(words)-1] {
		switch w {
		case "font", "text", "title", "label":
			return true
		}
	}
	return false
}

// typeCamelWords splits a camelCase / PascalCase / snake_case identifier into
// lower-cased words.
func typeCamelWords(name string) []string {
	var words []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			words = append(words, strings.ToLower(string(cur)))
			cur = cur[:0]
		}
	}
	for _, r := range name {
		switch {
		case r == '_':
			flush()
		case r >= 'A' && r <= 'Z':
			flush()
			cur = append(cur, r)
		default:
			cur = append(cur, r)
		}
	}
	flush()
	return words
}

// typeNumericExpr reports whether e is built only from numeric literals,
// operators, parentheses and conversions (float64(1.4)).
func typeNumericExpr(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BasicLit:
		return x.Kind == token.INT || x.Kind == token.FLOAT
	case *ast.ParenExpr:
		return typeNumericExpr(x.X)
	case *ast.UnaryExpr:
		return typeNumericExpr(x.X)
	case *ast.BinaryExpr:
		return typeNumericExpr(x.X) && typeNumericExpr(x.Y)
	case *ast.CallExpr:
		if _, ok := x.Fun.(*ast.Ident); ok && len(x.Args) == 1 {
			return typeNumericExpr(x.Args[0])
		}
	}
	return false
}

// TestUITextReadsARoleFlags runs the checker over in-memory fixtures: every
// case the rules must flag, and every role-reading or unrelated case they
// must leave alone.
func TestUITextReadsARoleFlags(t *testing.T) {
	const header = "package fixture\n\nimport (\n\t\"github.com/ricochet2200/glimmer/render\"\n\t\"github.com/ricochet2200/glimmer/theme\"\n)\n\nvar _ = theme.UIText\n\n"
	cases := []struct {
		name string
		src  string
		want []string // rules, in report order
	}{
		{"scaled draw", "func f(s render.Surface, c render.Color) { render.DrawUITextScaled(s, \"x\", 0, 0, c, 1.4) }", []string{"scaled-text"}},
		{"literal font size", "var a = render.TextAttr{FontSize: 22}", []string{"raw-font-size"}},
		{"constant font size", "const titleFontSize = 22\n\nvar a = render.TextAttr{FontSize: titleFontSize}", []string{"size-constant", "raw-font-size"}},
		{"literal em", "var a = render.TextAttr{EmPx: 15}", []string{"raw-font-size"}},
		{"arithmetic font size", "var a = render.TextAttr{FontSize: render.BasicTextHeight * 2}", []string{"raw-font-size"}},
		{"reference height", "var a = render.TextAttr{FontSize: render.BasicTextHeight}", []string{"raw-font-size"}},
		{"label scale constant", "const labelTextScale = 0.75", []string{"size-constant"}},
		{"mono draw", "func f(s render.Surface, c render.Color) { render.DrawBasicText(s, \"x\", 0, 0, c) }", []string{"mono-reference-text"}},
		{"mono measure", "var w = render.MeasureTextWidth(\"x\")", []string{"mono-reference-text"}},
		{"scale constant at its use", "var flowCountScale = 1.6\n\nvar h = render.UILineHeightAtScale(flowCountScale)", []string{"scaled-text"}},
		{"aliased import", "", []string{"scaled-text"}},
		{"ignore names another rule", "func f(s render.Surface, c render.Color) {\n\trender.DrawUITextScaled(s, \"x\", 0, 0, c, 1.4) // conformance:ignore raw-font-size wrong rule\n}", []string{"scaled-text"}},
		{"ignore without reason", "func f(s render.Surface, c render.Color) {\n\trender.DrawUITextScaled(s, \"x\", 0, 0, c, 1.4) // conformance:ignore scaled-text\n}", []string{"scaled-text"}},

		{"style font size", "func f(ts theme.TextStyle) render.TextAttr { return render.TextAttr{FontSize: ts.FontSize} }", nil},
		{"token role font size", "func f(tok theme.Tokens) render.TextAttr { return render.TextAttr{FontSize: tok.UITextStyles[theme.UITextStyleBody].FontSize} }", nil},
		{"role attr", "var a = theme.UIText(theme.UITextStyleCaption)", nil},
		{"role draw", "func f(s render.Surface, c render.Color) { render.DrawUIText(s, \"x\", 0, 0, c) }", nil},
		{"small role draw", "func f(s render.Surface, c render.Color) { render.DrawUITextSmall(s, \"x\", 0, 0, c) }", nil},
		{"ignore same line", "func f(s render.Surface, c render.Color) {\n\trender.DrawUITextScaled(s, \"x\", 0, 0, c, 1.4) // conformance:ignore scaled-text fixture reason\n}", nil},
		{"ignore line above", "func f(s render.Surface, c render.Color) {\n\t// conformance:ignore scaled-text fixture reason\n\trender.DrawUITextScaled(s, \"x\", 0, 0, c, 1.4)\n}", nil},
		{"geometry scale constant", "const clockHaloRingScale = 1.25", nil},
		{"unrelated size constant", "const contextSize = 4", nil},
		{"non-numeric text constant", "const labelTextSize = theme.UITextStyleLabel", nil},
		{"other package scaled name", "func f(o interface{ UILineHeightAtScale(float64) int }) int { return o.UILineHeightAtScale(1.4) }", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := header + tc.src + "\n"
			if tc.name == "aliased import" {
				src = "package fixture\n\nimport r \"github.com/ricochet2200/glimmer/render\"\n\nvar h = r.UILineHeightAtScale(1.4)\n"
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "fixture.go", src, parser.ParseComments)
			if err != nil {
				t.Fatalf("parse fixture: %v", err)
			}
			var got []string
			for _, fd := range typeCheckFile(fset, f, "fixture.go") {
				got = append(got, fd.rule)
				if !strings.HasPrefix(fd.String(), "fixture.go:") {
					t.Errorf("finding %q is not path:line: rule: message", fd)
				}
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("rules = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestTypeBacklogShape pins the backlog's shape: every key is
// "path:rule" with a known rule and a reason. Staleness against a real scan
// is enforced by TestUITextReadsARole.
func TestTypeBacklogShape(t *testing.T) {
	rules := map[string]bool{"scaled-text": true, "raw-font-size": true, "size-constant": true, "mono-reference-text": true}
	keys := make([]string, 0, len(typeBacklog))
	for k := range typeBacklog {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		i := strings.LastIndex(k, ":")
		if i < 0 || !rules[k[i+1:]] {
			t.Errorf("typeBacklog key %q is not path:rule with a known rule", k)
		}
		if strings.TrimSpace(typeBacklog[k]) == "" {
			t.Errorf("typeBacklog entry %q has no reason", k)
		}
	}
}
