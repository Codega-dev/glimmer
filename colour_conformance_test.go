package glimmer_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestNoRawColourLiterals enforces the raw-colour rule (docs/kb/contributing.md,
// "No raw colors") over every package that defines a widget: a widget never
// constructs a colour from numbers, because a colour must be changeable
// without editing code. It walks every non-test Go file of the widget
// packages (a type embedding core.BaseWidget, directly or through another
// widget) and reports:
//
//   - a composite literal of color.RGBA, color.NRGBA, color.Gray or their
//     64-bit forms (color.RGBA64, color.NRGBA64, color.Gray16), keyed or
//     positional, hex or decimal, unless every channel is zero (the zero value
//     and the fully transparent sentinel are not colours);
//   - a call of a colour constructor in render or theme (listed in
//     colourConstructors) whose arguments are all numeric literals.
//
// A package or file that exists to define colours is exempt through
// rawColourExempt / rawColourExemptFiles, each with a reason. Pre-existing
// debt is grandfathered by rawColourBacklog, an exact per-file count that only
// shrinks: a new finding, a risen count or a stale entry fails the gate.
func TestNoRawColourLiterals(t *testing.T) {
	found, sites := rawColourFindings(trackedGoFiles(t))
	missing, over, stale := compareRawColourBacklog(rawColourBacklog, found)
	for _, f := range missing {
		t.Errorf("raw colours: %s has %d finding(s) with no backlog entry; use a theme token or add a backlog entry:\n  %s", f, found[f], strings.Join(sites[f], "\n  "))
	}
	for _, f := range over {
		t.Errorf("raw colours: %s rose to %d findings (entry %d); use a theme token or lower the entry:\n  %s", f, found[f], rawColourBacklog[f], strings.Join(sites[f], "\n  "))
	}
	for _, f := range stale {
		t.Errorf("stale rawColourBacklog entry %q (entry %d, now %d findings): lower it or drop it", f, rawColourBacklog[f], found[f])
	}
}

// rawColourExempt names the packages whose job is to define, compute or
// demonstrate colours, so a numeric literal there is the value itself (or a
// harness) rather than a widget picking a colour. Keyed by the top-level
// directory from the repository root; every file below it inherits the
// exemption.
var rawColourExempt = map[string]string{
	"theme":     "defines the token vocabulary and its colour values",
	"themes":    "builds the palette values the tokens resolve to",
	"render":    "the drawing layer below the theme: colour maths and state layers",
	"canvas":    "the raster surface: colour conversion and image formats",
	"icons":     "parses and recolours icon artwork, where colour is data from the SVG",
	"cmd":       "main programs and shot scenes, not shipped widget code",
	"scenes":    "scene registrations, not shipped widget code",
	"tests":     "test-only programs, not widget code",
	"testutil":  "test helpers, not widget code",
	"imagediff": "image comparison tooling, not widget code",
}

// rawColourExemptFiles exempts single files inside a widget package: the colour
// picker's own model code, which decides what a swatch shows rather than what
// chrome looks like.
var rawColourExemptFiles = map[string]string{
	"inputs/colorutil.go":      "the colour picker's model helpers: the cursor ring and checkerboard must read on any underlying colour, so they cannot be tokens",
	"inputs/color_wheel.go":    "the colour wheel's model: the hue wheel paints the full spectrum, which is the value, not chrome",
	"inputs/colorwheel_ops.go": "the colour wheel's model: conversions of the wheel's own hue/saturation values",
}

// colourTypes are the image/color composite literal types the rule reports:
// the 8-bit and 16-bit RGBA, NRGBA and Gray forms.
var colourTypes = map[string]bool{
	"RGBA":    true,
	"NRGBA":   true,
	"Gray":    true,
	"RGBA64":  true,
	"NRGBA64": true,
	"Gray16":  true,
}

// colourConstructors lists the render and theme functions whose result is a
// colour, so a call whose arguments are all numeric literals is a constructed
// colour rather than a derivation of a token. It is the colour-returning
// exported API of those two packages; a new colour constructor there belongs in
// this list.
var colourConstructors = map[string]bool{
	"render.HSLToRGB":          true,
	"render.ApplyStateLayer":   true,
	"render.BestInk":           true,
	"render.Darken":            true,
	"render.Desaturate":        true,
	"render.DisabledContent":   true,
	"render.DisabledFill":      true,
	"render.EnsureContrast":    true,
	"render.HoverColor":        true,
	"render.LerpColor":         true,
	"render.Lighten":           true,
	"render.MixRGB":            true,
	"render.Opaque":            true,
	"render.PressedColor":      true,
	"render.SelectedColor":     true,
	"render.SoftOver":          true,
	"render.ToneShift":         true,
	"render.TowardContrast":    true,
	"render.WithAlpha":         true,
	"render.WithLightness":     true,
	"render.WithOpacity":       true,
	"theme.CategoricalToward":  true,
	"theme.ColorRef":           true,
	"theme.ColorValueForColor": true,
	"theme.LiteralColor":       true,
	"theme.ParseHexColor":      true,
	"theme.ResolveColorRef":    true,
	"theme.SeriesColor":        true,
	"theme.TokenForColor":      true,
}

// rawColourBacklog grandfathers the raw colour literals present when the gate
// landed: per file, the exact number of findings. It only shrinks: replace the
// literal with a theme token (or a derivation of one) and lower or drop the
// entry. A file with no entry, a count above the entry, and an entry above the
// findings all fail the gate. Total: 2 findings in 1 file.
var rawColourBacklog = map[string]int{
	"print/book/brand.go": 2, // book cover inks: white/black page extremes and a contrast probe, not widget chrome
}

// rawColourFindings scans the tracked files for raw colour literals and returns
// the count per file plus the finding lines per file, for the gate's messages.
func rawColourFindings(files []trackedGoFile) (map[string]int, map[string][]string) {
	inWidget := widgetPackageDirs(files)
	counts := map[string]int{}
	sites := map[string][]string{}
	for _, tf := range files {
		if tf.IsTest || rawColourExempted(tf.Path) || !inWidget[dirOf(tf.Path)] {
			continue
		}
		for _, hit := range rawColourHits(tf.Fset, tf.AST) {
			counts[tf.Path]++
			sites[tf.Path] = append(sites[tf.Path], tf.Path+":"+hit)
		}
	}
	return counts, sites
}

// rawColourExempted reports whether a repo-relative slash path is exempt: a
// listed file, or any file under a listed top-level package.
func rawColourExempted(path string) bool {
	if _, ok := rawColourExemptFiles[path]; ok {
		return true
	}
	root, _, _ := strings.Cut(path, "/")
	_, ok := rawColourExempt[root]
	return ok
}

// rawColourHits returns one finding per raw colour in f, as "<line>: <detail>".
// A colour composite literal whose channels are all zero is not a finding (the
// zero value and the fully transparent sentinel are not colours), and neither
// is a constructor call with any non-numeric argument.
func rawColourHits(fset *token.FileSet, f *ast.File) []string {
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CompositeLit:
			name := colourTypeName(x.Type)
			if name == "" || !allConstantChannels(x.Elts) || zeroChannels(x.Elts) {
				return true
			}
			out = append(out, fmt.Sprintf("%d: raw color.%s literal; use a theme token, a derivation of one, or a theme.ColorValue", fset.Position(x.Pos()).Line, name))
		case *ast.CallExpr:
			name := colourCallName(x.Fun)
			if name == "" || !colourConstructors[name] || !allNumericLiterals(x.Args) {
				return true
			}
			out = append(out, fmt.Sprintf("%d: %s called with numeric literals; derive it from a theme token", fset.Position(x.Pos()).Line, name))
		}
		return true
	})
	return out
}

// colourTypeName returns the image/color base name of a composite literal type,
// or "" when the literal is not one of colourTypes.
func colourTypeName(e ast.Expr) string {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "color" || !colourTypes[sel.Sel.Name] {
		return ""
	}
	return sel.Sel.Name
}

// colourCallName renders a call's function as "<pkg>.<Name>" for a selector
// call, or "" for any other shape (a bare identifier, a method call, ...).
func colourCallName(fun ast.Expr) string {
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}
	return pkg.Name + "." + sel.Sel.Name
}

// zeroChannels reports whether every element of a composite literal is the
// integer literal 0 (or a keyed field set to 0): the zero value, which is also
// the fully transparent colour.
func zeroChannels(elts []ast.Expr) bool {
	for _, e := range elts {
		v := e
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			v = kv.Value
		}
		lit, ok := v.(*ast.BasicLit)
		if !ok || lit.Kind != token.INT {
			return false
		}
		n, err := strconv.ParseInt(lit.Value, 0, 64)
		if err != nil || n != 0 {
			return false
		}
	}
	return true
}

// allConstantChannels reports whether every element of a composite literal is a
// constant numeric expression (a literal, a negated literal, or arithmetic over
// them), i.e. the literal's channels are all constants rather than expressions
// over a token.
func allConstantChannels(elts []ast.Expr) bool {
	for _, e := range elts {
		v := e
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			v = kv.Value
		}
		if !isConstExpr(v) {
			return false
		}
	}
	return true
}

// isConstExpr reports whether e is a numeric literal, a unary expression over
// one, or a binary arithmetic expression of two.
func isConstExpr(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BasicLit:
		return x.Kind == token.INT || x.Kind == token.FLOAT
	case *ast.UnaryExpr:
		return isConstExpr(x.X)
	case *ast.BinaryExpr:
		return isConstExpr(x.X) && isConstExpr(x.Y)
	case *ast.ParenExpr:
		return isConstExpr(x.X)
	}
	return false
}

// allNumericLiterals reports whether every argument is an integer or float
// literal (optionally negated): the shape of a colour picked by number rather
// than derived from a token.
func allNumericLiterals(args []ast.Expr) bool {
	if len(args) == 0 {
		return false
	}
	for _, a := range args {
		switch x := a.(type) {
		case *ast.BasicLit:
			if x.Kind != token.INT && x.Kind != token.FLOAT {
				return false
			}
		case *ast.UnaryExpr:
			lit, ok := x.X.(*ast.BasicLit)
			if !ok || (lit.Kind != token.INT && lit.Kind != token.FLOAT) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// compareRawColourBacklog diffs the backlog's expected per-file counts against
// the observed ones. Missing lists observed files with no entry (new debt),
// over lists files whose count rose past the entry, and stale lists entries
// higher than the findings - including entries whose file is now clean. All
// three are sorted for stable output.
func compareRawColourBacklog(backlog, found map[string]int) (missing, over, stale []string) {
	for f, n := range found {
		if n <= 0 {
			continue
		}
		entry, ok := backlog[f]
		if !ok {
			missing = append(missing, f)
		} else if n > entry {
			over = append(over, f)
		}
	}
	for f, entry := range backlog {
		if found[f] < entry {
			stale = append(stale, f)
		}
	}
	sort.Strings(missing)
	sort.Strings(over)
	sort.Strings(stale)
	return missing, over, stale
}

// TestRawColourBacklogCompare unit-tests the raw-colour backlog comparison over
// synthetic inputs: an exact match passes silent, a file without an entry
// reports missing, a risen count reports over, and a high entry or a clean file
// reports stale.
func TestRawColourBacklogCompare(t *testing.T) {
	backlog := map[string]int{"a/one.go": 2, "b/two.go": 1}
	missing, over, stale := compareRawColourBacklog(backlog, map[string]int{"a/one.go": 2, "b/two.go": 1})
	if len(missing)+len(over)+len(stale) != 0 {
		t.Fatalf("exact match: missing %q over %q stale %q, want none", missing, over, stale)
	}
	missing, over, stale = compareRawColourBacklog(backlog, map[string]int{"a/one.go": 3, "c/new.go": 1})
	if got := strings.Join(missing, ","); got != "c/new.go" {
		t.Errorf("new file: missing = %q, want c/new.go", got)
	}
	if got := strings.Join(over, ","); got != "a/one.go" {
		t.Errorf("risen count: over = %q, want a/one.go", got)
	}
	if got := strings.Join(stale, ","); got != "b/two.go" {
		t.Errorf("clean listed file: stale = %q, want b/two.go", got)
	}
	if _, _, stale = compareRawColourBacklog(map[string]int{"a/one.go": 5}, map[string]int{"a/one.go": 2}); strings.Join(stale, ",") != "a/one.go" {
		t.Errorf("entry above findings: stale = %q, want a/one.go", stale)
	}
}

// TestRawColourFindingsFlags unit-tests the raw-colour scan over in-memory
// sources: every reported literal and constructor shape, and the shapes that
// pass (zero value, fully transparent, token expressions, named colours).
func TestRawColourFindingsFlags(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"positional RGBA", "package p\n\nimport \"image/color\"\n\nvar c = color.RGBA{1, 2, 3, 255}\n", 1},
		{"keyed NRGBA", "package p\n\nimport \"image/color\"\n\nvar c = color.NRGBA{R: 0x10, A: 0x80}\n", 1},
		{"hex Gray", "package p\n\nimport \"image/color\"\n\nvar c = color.Gray{0x7f}\n", 1},
		{"RGBA64", "package p\n\nimport \"image/color\"\n\nvar c = color.RGBA64{1, 2, 3, 4}\n", 1},
		{"NRGBA64", "package p\n\nimport \"image/color\"\n\nvar c = color.NRGBA64{1, 2, 3, 4}\n", 1},
		{"Gray16", "package p\n\nimport \"image/color\"\n\nvar c = color.Gray16{1}\n", 1},
		{"two literals", "package p\n\nimport \"image/color\"\n\nvar a, b = color.RGBA{1, 0, 0, 255}, color.RGBA{0, 1, 0, 255}\n", 2},
		{"zero value", "package p\n\nimport \"image/color\"\n\nvar c = color.RGBA{}\n", 0},
		{"fully transparent", "package p\n\nimport \"image/color\"\n\nvar c = color.RGBA{A: 0}\n", 0},
		{"token channels", "package p\n\nimport \"image/color\"\n\nfunc f(t color.RGBA) color.RGBA { return color.RGBA{R: t.R, G: t.G, B: t.B, A: 0xff} }\n", 0},
		{"named colour", "package p\n\nimport \"image/color\"\n\nvar c = color.White\n", 0},
		{"numeric constructor", "package p\n\nimport \"github.com/ricochet2200/glimmer/render\"\n\nvar c = render.HSLToRGB(0, 0, 1, 0xff)\n", 1},
		{"constructor over tokens", "package p\n\nimport \"image/color\"\n\nimport \"github.com/ricochet2200/glimmer/render\"\n\nfunc f(t color.RGBA) color.RGBA { return render.WithOpacity(t, 0.5) }\n", 0},
		{"constructor with a token argument", "package p\n\nimport \"github.com/ricochet2200/glimmer/render\"\n\nfunc f(t float64) float64 { return render.ContrastRatio(render.HSLToRGB(t, 0, 1, 0xff), render.HSLToRGB(0, 0, 0, 0xff)) }\n", 1},
		{"unknown constructor", "package p\n\nimport \"github.com/ricochet2200/glimmer/render\"\n\nvar n = render.ClampInt(3, 0, 4)\n", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "x.go", tc.src, 0)
			if err != nil {
				t.Fatalf("parse fixture: %v", err)
			}
			got := rawColourHits(fset, f)
			if len(got) != tc.want {
				t.Fatalf("rawColourHits = %v, want %d hit(s)", got, tc.want)
			}
		})
	}
}

// TestRawColourExemptions checks the exemption tables: every entry carries a
// reason, the colour-defining packages and the colour picker's model files are
// exempt, and a widget file is not.
func TestRawColourExemptions(t *testing.T) {
	for pkg, reason := range rawColourExempt {
		if strings.TrimSpace(reason) == "" {
			t.Errorf("rawColourExempt[%q] has no reason", pkg)
		}
	}
	for file, reason := range rawColourExemptFiles {
		if strings.TrimSpace(reason) == "" {
			t.Errorf("rawColourExemptFiles[%q] has no reason", file)
		}
	}
	for _, path := range []string{"theme/palette.go", "themes/light.go", "render/statelayer.go", "canvas/draw.go", "cmd/demo/main.go", "inputs/colorutil.go", "inputs/color_wheel.go"} {
		if !rawColourExempted(path) {
			t.Errorf("%s: not exempt, want exempt", path)
		}
	}
	for _, path := range []string{"inputs/button.go", "inputs/chip.go", "dialogs/dialog.go", "editors/editor.go", "graphs/graphstyles.go"} {
		if rawColourExempted(path) {
			t.Errorf("%s: exempt, want a widget file that is scanned", path)
		}
	}
}
