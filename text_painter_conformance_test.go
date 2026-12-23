package glimmer_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// textPainterPackages are the ten widget packages the painted-text gate
// scans. It keeps its original surface and does not widen with the
// composition gate's list.
var textPainterPackages = []string{
	"charts",
	"datetime",
	"dialogs",
	"dock",
	"editors",
	"files",
	"graphs",
	"inputs",
	"menus",
	"uml",
}

// TestTextPaintersReportTheirText enforces rule widget-reports-painted-text: a
// widget that paints text itself implements core.TextPainter, so a host's page
// checks (text truncation, contrast, drawable runes) can judge text they would
// otherwise never see — Labels are found by type, but a Button's label, a Tree's
// header titles or a list's options are painted by the widget itself.
//
// Over the ten textPainterPackages together, a widget type (exported or not;
// widget-ness is the composition gate's cross-package fixpoint by base type
// name: it embeds BaseWidget or another widget) is a text painter when one of
// its methods calls a render text-drawing function (render.Draw…Text…)
// directly, or calls a package-level function of the same package whose body
// does (one level). A generic receiver (pickerShell[V]) is matched by its base
// type name. A text painter must declare PaintedText() itself or embed a type
// that does (transitively). Pre-existing painters sit in textPainterBacklog,
// shrink-only: an entry that stops firing fails as stale.
func TestTextPaintersReportTheirText(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for _, pkgRel := range textPainterPackages {
		pkgDir := filepath.Join(repoRoot, filepath.FromSlash(pkgRel))
		pkgs, err := parser.ParseDir(fset, pkgDir, func(fi fs.FileInfo) bool {
			return !strings.HasSuffix(fi.Name(), "_test.go")
		}, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", pkgDir, err)
		}
		for _, pkg := range pkgs {
			if strings.HasSuffix(pkg.Name, "_test") {
				continue
			}
			for path, f := range pkg.Files {
				rel, err := filepath.Rel(repoRoot, path)
				if err != nil {
					rel = filepath.Base(path)
				}
				files[filepath.ToSlash(rel)] = f
			}
		}
	}
	sites := map[string]string{}
	found := map[string]int{}
	for _, f := range textPainterFindings(files, fset) {
		found[f.Key]++
		sites[f.Key] = f.Site
	}
	unlisted, over, under, stale := compareBacklog(found, entriesAsCounts(textPainterBacklog))
	for _, key := range unlisted {
		t.Errorf("%s: paints text (%s) but has no PaintedText; implement core.TextPainter or add to textPainterBacklog with a reason", key, sites[key])
	}
	for _, key := range append(append(over, under...), stale...) {
		t.Errorf("textPainterBacklog %s (%s): remove it and lower textPainterBacklogCeiling", key, textPainterBacklog[strings.SplitN(key, ":", 2)[0]])
	}
}

// textPainterBacklog is the text-painting widgets that did not report their
// text when the gate landed. It is shrink-only: implement core.TextPainter and
// delete the entry (an entry that stops firing fails as stale), never add.
var textPainterBacklog = map[string]string{
	"charts/Chart":            "chart labels and totals painted by the chart (arc.go and the other chart painters)",
	"datetime/AnalogClock":    "dial numerals (analog_clock.go)",
	"datetime/Calendar":       "calendar day and header text (calendar.go)",
	"datetime/pickerShell":    "toolbar title and subtitle (picker_shell.go)",
	"datetime/segmentedField": "segmented date/time field values (segmented_field.go)",
	"dock/DockGroup":          "dock tab titles (group.go)",
	"dock/FloatingFrame":      "floating frame title bar (floating.go)",
	"editors/Editor":          "multi-line editor text and completion popup rows (out of this task's scope)",
	"files/fileExplorerRow":   "file names in explorer rows (file_explorer.go)",
	"graphs/Graph":            "edge labels and ghost pills, one level through drawEdgeMidLabel / drawEdgeEndLabel / drawGhostPill",
	"inputs/DrawOverlay":      "step-mark numbers (drawoverlay.go)",
	"inputs/GanttBar":         "bar labels (gantt_bar.go)",
	"inputs/Stage":            "mark label chips (stage.go)",
}

// textPainterBacklogCeiling caps textPainterBacklog at the number of entries
// seeded when the gate landed. A change that removes entries lowers the
// constant to the new length, so the backlog can only shrink.
const textPainterBacklogCeiling = 13

// TestTextPainterBacklogCeiling fails when textPainterBacklog grew past its
// ceiling; implement core.TextPainter instead — the ceiling only goes down.
func TestTextPainterBacklogCeiling(t *testing.T) {
	if n := len(textPainterBacklog); n > textPainterBacklogCeiling {
		t.Errorf("textPainterBacklog has %d entries, ceiling is %d: implement core.TextPainter instead of adding entries", n, textPainterBacklogCeiling)
	}
}

// textPainterFinding is one widget type that paints text without reporting it.
type textPainterFinding struct {
	Key  string // <pkg>/<Type>
	Site string // <file>:<line> render.<Fn>
}

// isRenderTextDraw reports whether call is render.Draw…Text…(…) and returns
// the function name.
func isRenderTextDraw(call *ast.CallExpr) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	x, ok := sel.X.(*ast.Ident)
	if !ok || x.Name != "render" {
		return "", false
	}
	name := sel.Sel.Name
	if strings.HasPrefix(name, "Draw") && strings.Contains(name[len("Draw"):], "Text") {
		return name, true
	}
	return "", false
}

// firstTextDraw returns the position and name of the first direct
// render.Draw…Text… call in body, or "" when there is none.
func firstTextDraw(fset *token.FileSet, fileKey string, body ast.Node) string {
	site := ""
	ast.Inspect(body, func(n ast.Node) bool {
		if site != "" {
			return false
		}
		if ce, ok := n.(*ast.CallExpr); ok {
			if fn, ok := isRenderTextDraw(ce); ok {
				site = fmt.Sprintf("%s:%d render.%s", fileKey, fset.Position(ce.Pos()).Line, fn)
				return false
			}
		}
		return true
	})
	return site
}

// textPainterFindings scans the files of all packages together and reports
// the widget types that paint text but neither declare nor embed PaintedText.
// files is keyed by file name (or relative path); fset provides positions.
func textPainterFindings(files map[string]*ast.File, fset *token.FileSet) []textPainterFinding {
	type rec struct {
		pkg, name string
		embeds    []string
	}
	recs := map[string]*rec{}
	keys := sortedFileKeys(files)
	for _, key := range keys {
		f := files[key]
		if f == nil || f.Name == nil {
			continue
		}
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				r := &rec{pkg: f.Name.Name, name: ts.Name.Name}
				for _, fl := range st.Fields.List {
					if len(fl.Names) == 0 {
						r.embeds = append(r.embeds, compBaseIdent(fl.Type))
					}
				}
				recs[r.pkg+"/"+r.name] = r
			}
		}
	}
	// Widget fixpoint across all packages, by base type name (the composition
	// gate's rule).
	widget := map[string]bool{}
	for grew := true; grew; {
		grew = false
		for _, r := range recs {
			if widget[r.name] {
				continue
			}
			for _, e := range r.embeds {
				if e == "BaseWidget" || widget[e] {
					widget[r.name], grew = true, true
					break
				}
			}
		}
	}

	// Package-level functions that draw text directly, per package.
	helperSite := map[string]string{} // <pkg>/<func> → site
	for _, key := range keys {
		f := files[key]
		if f == nil || f.Name == nil {
			continue
		}
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil || (fd.Recv != nil && len(fd.Recv.List) > 0) {
				continue
			}
			if site := firstTextDraw(fset, key, fd.Body); site != "" {
				helperSite[f.Name.Name+"/"+fd.Name.Name] = site
			}
		}
	}

	// Methods: who declares PaintedText, and the first text-drawing site.
	declares := map[string]bool{} // base type name → declares PaintedText
	paints := map[string]string{} // <pkg>/<Type> → first site
	for _, key := range keys {
		f := files[key]
		if f == nil || f.Name == nil {
			continue
		}
		pkg := f.Name.Name
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || len(fd.Recv.List) == 0 {
				continue
			}
			typeName := compBaseIdent(fd.Recv.List[0].Type)
			if typeName == "" {
				continue
			}
			if fd.Name.Name == "PaintedText" {
				declares[typeName] = true
			}
			if fd.Body == nil {
				continue
			}
			tk := pkg + "/" + typeName
			if _, done := paints[tk]; done {
				continue
			}
			site := firstTextDraw(fset, key, fd.Body)
			if site == "" {
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					if site != "" {
						return false
					}
					if ce, ok := n.(*ast.CallExpr); ok {
						if id, ok := ce.Fun.(*ast.Ident); ok {
							if s, ok := helperSite[pkg+"/"+id.Name]; ok {
								site = s
								return false
							}
						}
					}
					return true
				})
			}
			if site != "" {
				paints[tk] = site
			}
		}
	}

	// A type reports when it declares PaintedText or embeds (transitively) a
	// type that does.
	reports := map[string]bool{}
	for name := range declares {
		reports[name] = true
	}
	for grew := true; grew; {
		grew = false
		for _, r := range recs {
			if reports[r.name] {
				continue
			}
			for _, e := range r.embeds {
				if reports[e] {
					reports[r.name], grew = true, true
					break
				}
			}
		}
	}

	var out []textPainterFinding
	for tk, site := range paints {
		r, ok := recs[tk]
		if !ok || !widget[r.name] || reports[r.name] {
			continue
		}
		out = append(out, textPainterFinding{Key: tk, Site: site})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// TestTextPainterRuleFixtures feeds textPainterFindings in-memory sources.
func TestTextPainterRuleFixtures(t *testing.T) {
	base := `package a

import "render"

type BaseWidget struct{}
`
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "widget Draw calls render.DrawUIText",
			src: base + `
type T struct{ *BaseWidget }
func (t *T) Draw() { render.DrawUIText(nil, "x", 0, 0, nil) }
`,
			want: []string{"a/T"},
		},
		{
			name: "widget Draw calls a package func that calls render.DrawUITextBold",
			src: base + `
type T struct{ *BaseWidget }
func (t *T) Draw() { paintTitle() }
func paintTitle() { render.DrawUITextBold(nil, "x", 0, 0, nil) }
`,
			want: []string{"a/T"},
		},
		{
			name: "generic receiver matched by base name",
			src: base + `
type shell[V any] struct{ *BaseWidget }
func (s *shell[V]) Draw() { render.DrawRichStyledText(nil, "x", 0, 0, nil, nil) }
`,
			want: []string{"a/shell"},
		},
		{
			name: "widget with PaintedText is not flagged",
			src: base + `
type T struct{ *BaseWidget }
func (t *T) Draw() { render.DrawUIText(nil, "x", 0, 0, nil) }
func (t *T) PaintedText() []int { return nil }
`,
		},
		{
			name: "type embedding a reporter is not flagged",
			src: base + `
type Label struct{ *BaseWidget }
func (l *Label) PaintedText() []int { return nil }
type Button struct{ *Label }
type Chip struct{ *Button }
func (c *Chip) Draw() { render.DrawUIText(nil, "x", 0, 0, nil) }
`,
		},
		{
			name: "non-widget struct that draws text is not flagged",
			src: base + `
type painter struct{}
func (p painter) Draw() { render.DrawUIText(nil, "x", 0, 0, nil) }
`,
		},
		{
			name: "two levels of helpers is out of reach",
			src: base + `
type T struct{ *BaseWidget }
func (t *T) Draw() { outer() }
func outer() { inner() }
func inner() { render.DrawUIText(nil, "x", 0, 0, nil) }
`,
		},
		{
			name: "non-text render call is not flagged",
			src: base + `
type T struct{ *BaseWidget }
func (t *T) Draw() { render.DrawBackgroundBorder(nil, nil, nil) }
`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "a/t.go", c.src, 0)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			var got []string
			for _, fnd := range textPainterFindings(map[string]*ast.File{"a/t.go": f}, fset) {
				got = append(got, fnd.Key)
			}
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Fatalf("findings = %v, want %v", got, c.want)
			}
		})
	}
}
