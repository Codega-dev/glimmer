// Package fileexplorershots provides FileExplorer widget shot factories for
// the widget-shots binary. Each shot feeds the explorer a fixed in-memory
// directory tree through the ReadDir hook, so rendering is deterministic and
// never touches the real filesystem.
package fileexplorershots

import (
	"image"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/files"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// shotInset mirrors cmd/widget-shots renderOneInFrame's canvas inset. Overlay
// shots lay the explorer out at this inset themselves (so RowAt resolves and
// the menu / dialog position against final bounds); the harness then re-runs
// Layout at the identical rect.
const shotInset = 8

// shotW, shotH is the single canvas every file explorer shot uses.
const shotW, shotH = 400, 340

// Shot describes one FileExplorer variant screenshot.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// projectDirs is the fixture directory tree every shot loads. Directories
// list children dirs-first then files, matching DefaultReadDir's ordering.
var projectDirs = map[string][]files.FileEntry{
	"/project": {
		{Path: "/project/src", Name: "src", IsDir: true},
		{Path: "/project/docs", Name: "docs", IsDir: true},
		{Path: "/project/README.md", Name: "README.md"},
		{Path: "/project/go.mod", Name: "go.mod"},
	},
	"/project/src": {
		{Path: "/project/src/lib", Name: "lib", IsDir: true},
		{Path: "/project/src/main.go", Name: "main.go"},
		{Path: "/project/src/server.go", Name: "server.go"},
		{Path: "/project/src/util.go", Name: "util.go"},
	},
	"/project/src/lib": {
		{Path: "/project/src/lib/parser.go", Name: "parser.go"},
		{Path: "/project/src/lib/lexer.go", Name: "lexer.go"},
	},
	"/project/docs": {
		{Path: "/project/docs/guide.md", Name: "guide.md"},
	},
}

// bigDirs is a flat directory with enough files to overflow a short panel,
// used by the scrolled shot.
var bigDirs = map[string][]files.FileEntry{
	"/pkg": {
		{Path: "/pkg/alpha.go", Name: "alpha.go"},
		{Path: "/pkg/beta.go", Name: "beta.go"},
		{Path: "/pkg/gamma.go", Name: "gamma.go"},
		{Path: "/pkg/delta.go", Name: "delta.go"},
		{Path: "/pkg/epsilon.go", Name: "epsilon.go"},
		{Path: "/pkg/zeta.go", Name: "zeta.go"},
		{Path: "/pkg/eta.go", Name: "eta.go"},
		{Path: "/pkg/theta.go", Name: "theta.go"},
		{Path: "/pkg/iota.go", Name: "iota.go"},
		{Path: "/pkg/kappa.go", Name: "kappa.go"},
		{Path: "/pkg/lambda.go", Name: "lambda.go"},
		{Path: "/pkg/mu.go", Name: "mu.go"},
	},
}

func readDir(tree map[string][]files.FileEntry) func(string) ([]files.FileEntry, error) {
	return func(path string) ([]files.FileEntry, error) {
		return tree[path], nil
	}
}

// materialIconFor resolves a file icon from the active theme's icon provider.
// Folders return no icon — the expand caret already marks them as folders, so
// a folder glyph is redundant; only files get a leading icon.
func materialIconFor(e files.FileEntry, _ bool) image.Image {
	if e.IsDir {
		return nil
	}
	p := theme.Active().Icons
	if p == nil {
		return nil
	}
	return p.Get(theme.IconFile, theme.Active().Tokens.Space(theme.IconUnitSm))
}

// All returns every FileExplorer shot in stable order.
func All() []Shot {
	return []Shot{
		shotBasic(),
		shotIcons(),
		shotNested(),
		shotToolbar(),
		shotSelection(),
		shotMultiSelection(),
		shotScrolled(),
		shotEmpty(),
		shotContextMenu(),
		shotRename(),
	}
}

// layoutForShot lays the explorer out at the rect the shot harness will use,
// so a factory that opens an overlay positions it against final bounds.
func layoutForShot(fe *files.FileExplorer, w, h int) {
	fe.Layout(render.Rect{X: shotInset, Y: shotInset, W: w - 2*shotInset, H: h - 2*shotInset})
}

// ── shot factories ────────────────────────────────────────────────────────

func shotBasic() Shot {
	return Shot{
		Name: "fileexplorer-basic", W: shotW, H: shotH,
		Desc:   "FileExplorer rooted at /project, root expanded, no IconFor hook wired. Default chrome: sticky toolbar strip on top, single hierarchical column below.",
		Expect: "A toolbar strip, then the 'project' root row (caret ▼), then its children: 'src' and 'docs' folders (carets ▶) and the 'README.md' / 'go.mod' files, one indent level in.",
		Make: func() core.Widget {
			fe := files.NewFileExplorer("fe")
			fe.ReadDir = readDir(projectDirs)
			fe.SetRoot("/project")
			return fe
		},
	}
}

func shotIcons() Shot {
	return Shot{
		Name: "fileexplorer-icons", W: shotW, H: shotH,
		Desc:   "Same /project tree with the IconFor hook wired to the theme's Material icon set — folders resolve to the folder glyph, files to the description glyph.",
		Expect: "Every row carries a 16dp leading icon: 'src'/'docs' show a folder glyph, the files show a document glyph, then the name label.",
		Make: func() core.Widget {
			fe := files.NewFileExplorer("fe")
			fe.ReadDir = readDir(projectDirs)
			fe.IconFor = materialIconFor
			fe.SetRoot("/project")
			return fe
		},
	}
}

func shotNested() Shot {
	return Shot{
		Name: "fileexplorer-nested", W: shotW, H: shotH,
		Desc:   "/project with src/ and src/lib/ both expanded, exercising multi-level indentation in the single hierarchical column.",
		Expect: "project ▸ src (expanded) ▸ lib (expanded, showing parser.go/lexer.go indented two levels) then src's .go files, then docs/ and the root files.",
		Make: func() core.Widget {
			fe := files.NewFileExplorer("fe")
			fe.ReadDir = readDir(projectDirs)
			fe.IconFor = materialIconFor
			fe.SetRoot("/project")
			expandByPath(fe, "/project/src")
			expandByPath(fe, "/project/src/lib")
			return fe
		},
	}
}

func shotToolbar() Shot {
	return Shot{
		Name: "fileexplorer-toolbar", W: shotW, H: shotH,
		Desc:   "OnNewFile and OnNewFolder hooks wired, so both toolbar IconButtons render (they are hidden entirely when their handler is nil — the no-dead-controls rule).",
		Expect: "The toolbar strip shows two icon buttons on its left — an 'add' (+) button and a 'folder' button — each a composed IconButton with an M3 hover target.",
		Make: func() core.Widget {
			fe := files.NewFileExplorer("fe")
			fe.ReadDir = readDir(projectDirs)
			fe.IconFor = materialIconFor
			fe.OnNewFile = func(string, string) error { return nil }
			fe.OnNewFolder = func(string, string) error { return nil }
			fe.SetRoot("/project")
			return fe
		},
	}
}

func shotSelection() Shot {
	return Shot{
		Name: "fileexplorer-selection", W: shotW, H: shotH,
		Desc:   "/project with a single file row selected — the Tree's selection highlight fill spans the row.",
		Expect: "The 'README.md' row carries the selection highlight band; every other row is unselected.",
		Make: func() core.Widget {
			fe := files.NewFileExplorer("fe")
			fe.ReadDir = readDir(projectDirs)
			fe.IconFor = materialIconFor
			fe.SetRoot("/project")
			selectByPath(fe, "/project/README.md")
			return fe
		},
	}
}

func shotMultiSelection() Shot {
	return Shot{
		Name: "fileexplorer-multi-selection", W: shotW, H: shotH,
		Desc:   "/project with three rows selected at once — FileExplorer runs SelectionMulti so ctrl/shift clicks accumulate a set.",
		Expect: "The 'src', 'README.md', and 'go.mod' rows all carry the selection highlight; 'docs' is unselected between them.",
		Make: func() core.Widget {
			fe := files.NewFileExplorer("fe")
			fe.ReadDir = readDir(projectDirs)
			fe.IconFor = materialIconFor
			fe.SetRoot("/project")
			selectByPath(fe, "/project/src", "/project/README.md", "/project/go.mod")
			return fe
		},
	}
}

func shotScrolled() Shot {
	return Shot{
		Name: "fileexplorer-scrolled", W: shotW, H: shotH,
		Desc:   "A flat /pkg directory of 12 files in a short panel, scrolled down — exercises FileExplorer's own scroll math (the toolbar stays pinned) and the scrollbar track/thumb. Toolbar handlers are wired so the pinned strip is visible.",
		Expect: "The toolbar strip with its two buttons stays fixed at the top; the rows below are scrolled (first entries clipped off the top) with a scrollbar thumb on the right edge sitting away from the track top.",
		Make: func() core.Widget {
			fe := files.NewFileExplorer("fe")
			fe.ReadDir = readDir(bigDirs)
			fe.IconFor = materialIconFor
			fe.OnNewFile = func(string, string) error { return nil }
			fe.OnNewFolder = func(string, string) error { return nil }
			fe.SetRoot("/pkg")
			fe.ScrollY = 120
			return fe
		},
	}
}

func shotEmpty() Shot {
	return Shot{
		Name: "fileexplorer-empty", W: shotW, H: shotH,
		Desc:   "FileExplorer rooted at an empty directory — the root expands but has no children.",
		Expect: "The toolbar strip and a single 'empty' root row; the body below it is blank Surface with no child rows.",
		Make: func() core.Widget {
			fe := files.NewFileExplorer("fe")
			fe.ReadDir = readDir(map[string][]files.FileEntry{"/empty": {}})
			fe.SetRoot("/empty")
			return fe
		},
	}
}

func shotContextMenu() Shot {
	const w, h = 300, 300
	return Shot{
		Name: "fileexplorer-context-menu", W: shotW, H: shotH,
		Desc:   "Right-clicking the README.md row opens the context menu — a composed menus.Menu (FileExplorer no longer hand-rolls a popup). All mutation handlers are wired so the full item set shows.",
		Expect: "The README.md row is selected; a menu paper floats at the click point with New File, New Folder, Rename, Delete, Refresh.",
		Make: func() core.Widget {
			fe := files.NewFileExplorer("fe")
			fe.ReadDir = readDir(projectDirs)
			fe.IconFor = materialIconFor
			fe.OnNewFile = func(string, string) error { return nil }
			fe.OnNewFolder = func(string, string) error { return nil }
			fe.OnRename = func(files.FileEntry, string) error { return nil }
			fe.OnDelete = func([]files.FileEntry) error { return nil }
			fe.SetRoot("/project")
			layoutForShot(fe, w, h)
			// Right-click README.md — visible row index 3 (project, src, docs, README.md).
			y := shotInset + fe.RowOffset + 3*fe.RowHeightPx() + fe.RowHeightPx()/2
			fe.OnContextMenu(&core.MouseEvent{
				Button: core.MouseButtonRight,
				Pos:    render.Point{X: shotInset + 70, Y: y},
			})
			return fe
		},
	}
}

func shotRename() Shot {
	return Shot{
		Name: "fileexplorer-rename", W: shotW, H: shotH,
		Desc:   "Pressing F2 on the selected README.md row opens the rename dialog — a Material 3 modal with the name pre-filled and the stem pre-selected.",
		Expect: "A backdrop scrim dims the explorer; a centered 'Rename' dialog shows a text field reading 'README.md' with Cancel / Rename action buttons.",
		Make: func() core.Widget {
			fe := files.NewFileExplorer("fe")
			fe.ReadDir = readDir(projectDirs)
			fe.IconFor = materialIconFor
			fe.OnRename = func(files.FileEntry, string) error { return nil }
			fe.SetRoot("/project")
			layoutForShot(fe, shotW, shotH)
			selectByPath(fe, "/project/README.md")
			fe.OnKeyDown(&core.KeyEvent{Key: core.KeyF2})
			return fe
		},
	}
}

// ── helpers ───────────────────────────────────────────────────────────────

// expandByPath expands the visible node whose FileEntry path matches.
func expandByPath(fe *files.FileExplorer, path string) {
	for _, n := range fe.VisibleNodes() {
		if e, ok := fe.EntryForNode(n); ok && e.Path == path {
			fe.ToggleExpand(n)
			return
		}
	}
}

// selectByPath sets the Tree selection to exactly the nodes at the given paths.
func selectByPath(fe *files.FileExplorer, paths ...string) {
	want := map[string]bool{}
	for _, p := range paths {
		want[p] = true
	}
	fe.ClearSelection()
	for _, n := range fe.VisibleNodes() {
		if e, ok := fe.EntryForNode(n); ok && want[e.Path] {
			fe.Select(n)
		}
	}
}
