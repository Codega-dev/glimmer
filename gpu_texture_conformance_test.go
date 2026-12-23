package glimmer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestGPUTextureConformance enforces the GPU texture rule: a glimmer render
// target is an unmanaged ebiten image, and gpu/texture.go is the only place
// glimmer creates an ebiten image. A managed render target shares an atlas
// page that doubles up to 16384 x 16384 and never shrinks; 512 MB for a 52 MB
// image was measured on 2026-11-27.
//
// This is a textual scan, like TestDocConformance: every non-test .go file
// outside cmd, docs, web, testdata and .github is parsed, the file's own
// import of github.com/hajimehoshi/ebiten/v2 is resolved (it may be
// renamed), and any call to NewImage, NewImageWithOptions, NewImageFromImage
// or NewImageFromImageWithOptions fails unless the file is gpu/texture.go.
// gpu/texture.go itself must build render targets unmanaged.
//
// It has no backlog: step 2 of the plan leaves nothing to grandfather.
func TestGPUTextureConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	for _, h := range gpuTextureTrackedHits(trackedGoFiles(t)) {
		t.Errorf("%s", h)
	}
}

// gpuTextureTrackedHits applies both GPU texture rules to the shared tracked
// tree.
func gpuTextureTrackedHits(files []trackedGoFile) []string {
	var hits []string
	var texture *trackedGoFile
	for i := range files {
		tf := &files[i]
		if tf.IsTest {
			continue
		}
		if tf.Path == "gpu/texture.go" {
			texture = tf
		}
		skipped := false
		for _, dir := range slashAncestors(tf.Path) {
			if gpuTextureSkip[trackedBaseDir(dir)] {
				skipped = true
				break
			}
		}
		if skipped {
			continue
		}
		ebitenLocal := gpuEbitenLocalName(tf.AST)
		if ebitenLocal == "" || tf.Path == "gpu/texture.go" {
			continue
		}
		hits = append(hits, gpuTextureCallsInFile(tf.Fset, tf.AST, tf.Path, ebitenLocal)...)
	}
	if texture == nil {
		hits = append(hits, "gpu/texture.go: missing (create render targets with gpu.NewRenderTarget; an ebiten image created elsewhere is managed and shares an atlas page that can grow to 1 GB)")
	} else {
		hits = append(hits, gpuRenderTargetBodyHitsFile(texture.AST)...)
	}
	sort.Strings(hits)
	return hits
}

// gpuTextureSkip names the top-level directories the texture scan does not
// walk: cmd holds main programs and shot descriptions, docs and web hold no
// Go packages, testdata holds fixtures, and .github holds CI config. Hidden
// directories are skipped in the walk itself.
var gpuTextureSkip = map[string]bool{
	"cmd":      true,
	"docs":     true,
	"web":      true,
	"testdata": true,
	".github":  true,
}

// gpuTextureConstructors are the ebiten image constructors no file outside
// gpu/texture.go may call.
var gpuTextureConstructors = map[string]bool{
	"NewImage":                     true,
	"NewImageWithOptions":          true,
	"NewImageFromImage":            true,
	"NewImageFromImageWithOptions": true,
}

const ebitenImportPath = "github.com/hajimehoshi/ebiten/v2"

// gpuTextureHits scans repoRoot and returns one human-readable hit per
// violation of the GPU texture rule (both rules). Empty means conformance.
func gpuTextureHits(repoRoot string) ([]string, error) {
	var hits []string
	fset := token.NewFileSet()
	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if path != repoRoot && (gpuTextureSkip[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, e := range entries {
			n := e.Name()
			if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
				continue
			}
			full := filepath.Join(path, n)
			rel, err := filepath.Rel(repoRoot, full)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			src, err := os.ReadFile(full)
			if err != nil {
				return err
			}
			f, err := parser.ParseFile(fset, full, src, 0)
			if err != nil {
				return err
			}
			ebitenLocal := gpuEbitenLocalName(f)
			if ebitenLocal == "" {
				continue
			}
			if rel == "gpu/texture.go" {
				continue
			}
			for _, h := range gpuTextureCallsInFile(fset, f, rel, ebitenLocal) {
				hits = append(hits, h)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	rule2, err := gpuRenderTargetBodyHits(repoRoot)
	if err != nil {
		return nil, err
	}
	hits = append(hits, rule2...)
	sort.Strings(hits)
	return hits, nil
}

// gpuEbitenLocalName resolves the file's own import of ebiten to its local
// package name: the explicit rename if present, else "ebiten". It returns ""
// when the file does not import ebiten at all, so the rule keys on the
// file's own import and never on the literal identifier.
func gpuEbitenLocalName(f *ast.File) string {
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != ebitenImportPath {
			continue
		}
		if imp.Name != nil {
			if imp.Name.Name == "_" || imp.Name.Name == "." {
				return ""
			}
			return imp.Name.Name
		}
		return "ebiten"
	}
	return ""
}

// gpuTextureCallsInFile returns one hit per call to a banned ebiten image
// constructor in f, resolved through the file's own ebiten local name.
func gpuTextureCallsInFile(fset *token.FileSet, f *ast.File, rel, ebitenLocal string) []string {
	var out []string
	ast.Inspect(f, func(x ast.Node) bool {
		ce, ok := x.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ce.Fun.(*ast.SelectorExpr)
		if !ok || !gpuTextureConstructors[sel.Sel.Name] {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != ebitenLocal {
			return true
		}
		pos := fset.Position(ce.Pos())
		out = append(out, rel+":"+strconv.Itoa(pos.Line)+": "+sel.Sel.Name+": create render targets with gpu.NewRenderTarget; an ebiten image created elsewhere is managed and shares an atlas page that can grow to 1 GB")
		return true
	})
	return out
}

// gpuRenderTargetBodyHits checks rule 2: the body of NewRenderTarget in
// gpu/texture.go contains a composite literal of ebiten.NewImageOptions with
// Unmanaged: true and contains no call to ebiten.NewImage.
func gpuRenderTargetBodyHits(repoRoot string) ([]string, error) {
	full := filepath.Join(repoRoot, "gpu", "texture.go")
	src, err := os.ReadFile(full)
	if err != nil {
		return []string{"gpu/texture.go: missing (create render targets with gpu.NewRenderTarget; an ebiten image created elsewhere is managed and shares an atlas page that can grow to 1 GB)"}, nil
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, full, src, 0)
	if err != nil {
		return nil, err
	}
	return gpuRenderTargetBodyHitsFile(f), nil
}

// gpuRenderTargetBodyHitsFile checks rule 2 on the parsed gpu/texture.go.
func gpuRenderTargetBodyHitsFile(f *ast.File) []string {
	ebitenLocal := gpuEbitenLocalName(f)
	if ebitenLocal == "" {
		ebitenLocal = "ebiten"
	}
	var body *ast.BlockStmt
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "NewRenderTarget" || fd.Recv != nil || fd.Body == nil {
			continue
		}
		body = fd.Body
		break
	}
	if body == nil {
		return []string{"gpu/texture.go: NewRenderTarget missing (create render targets with gpu.NewRenderTarget; an ebiten image created elsewhere is managed and shares an atlas page that can grow to 1 GB)"}
	}
	hasUnmanaged := false
	hasNewImage := false
	ast.Inspect(body, func(x ast.Node) bool {
		switch n := x.(type) {
		case *ast.CompositeLit:
			sel, ok := n.Type.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "NewImageOptions" {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); !ok || id.Name != ebitenLocal {
				return true
			}
			for _, e := range n.Elts {
				kv, ok := e.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				k, ok := kv.Key.(*ast.Ident)
				if !ok || k.Name != "Unmanaged" {
					continue
				}
				if v, ok := kv.Value.(*ast.Ident); ok && v.Name == "true" {
					hasUnmanaged = true
				}
			}
		case *ast.CallExpr:
			sel, ok := n.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "NewImage" {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == ebitenLocal {
				hasNewImage = true
			}
		}
		return true
	})
	var out []string
	if !hasUnmanaged {
		out = append(out, "gpu/texture.go: NewRenderTarget must build an ebiten.NewImageOptions composite literal with Unmanaged: true (create render targets with gpu.NewRenderTarget; an ebiten image created elsewhere is managed and shares an atlas page that can grow to 1 GB)")
	}
	if hasNewImage {
		out = append(out, "gpu/texture.go: NewRenderTarget must not call ebiten.NewImage (create render targets with gpu.NewRenderTarget; an ebiten image created elsewhere is managed and shares an atlas page that can grow to 1 GB)")
	}
	return out
}

// TestGPUTextureScan exercises the texture scan on two small sources: one
// that calls ebiten.NewImage under a renamed import (flagged) and one that
// calls gpu.NewRenderTarget (clean).
func TestGPUTextureScan(t *testing.T) {
	root := t.TempDir()
	bad := "package p\n\nimport eb2 \"" + ebitenImportPath + "\"\n\nfunc f() { _ = eb2.NewImage(10, 10) }\n"
	good := "package p\n\nimport \"github.com/ricochet2200/glimmer/gpu\"\n\nfunc g() { _ = gpu.NewRenderTarget(10, 10) }\n"
	texture := "package gpu\n\nimport (\n\t\"image\"\n\n\teb2 \"" + ebitenImportPath + "\"\n)\n\nfunc NewRenderTarget(w, h int) *eb2.Image {\n\treturn eb2.NewImageWithOptions(image.Rect(0, 0, w, h), &eb2.NewImageOptions{Unmanaged: true})\n}\n"
	if err := os.WriteFile(filepath.Join(root, "bad.go"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "good.go"), []byte(good), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "gpu"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "gpu", "texture.go"), []byte(texture), 0o644); err != nil {
		t.Fatal(err)
	}
	hits, err := gpuTextureHits(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("want exactly 1 hit (the renamed-import NewImage call), got %d: %v", len(hits), hits)
	}
	if !strings.Contains(hits[0], "bad.go") || !strings.Contains(hits[0], "NewImage") {
		t.Fatalf("want the hit to flag bad.go NewImage, got %q", hits[0])
	}
}
