package files

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	feFields, feFeatures, feStyle := explorerCatalogFields()
	ofdFields, ofdFeatures := openDialogCatalogFields()
	catalog.Register(catalog.Widget{
		Name:        "FileExplorer",
		Summary:     "Tree-based file system browser.",
		Category:    "inputs",
		Constructor: "NewFileExplorer",
		Qualifier:   "files",
		Signals:     []catalog.SignalEntry{{Name: "OpenFile", ParamType: "files.FileEntry"}},
		New:         func(id string) core.Widget { return NewFileExplorer(id) },
		Fields: append([]catalog.FieldSpec{
			{
				Name: "RootPath", Label: "Root path", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*FileExplorer).RootPath },
				Set: func(w core.Widget, v any) { w.(*FileExplorer).RootPath = v.(string) },
			},
		}, feFields...),
		Features: append([]catalog.FieldSpec{
			{
				Name: "DragToMove", Label: "Drag to move", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*FileExplorer).DragToMove },
				Set: func(w core.Widget, v any) { w.(*FileExplorer).DragToMove = v.(bool) },
			},
			{
				Name: "CaretFolds", Label: "Only the caret folds", Type: catalog.FieldBool, Default: false,
				Doc: "A click on a folder's name selects and opens it and never folds it; only its caret folds. For folders that are something to open themselves.",
				Get: func(w core.Widget) any { return w.(*FileExplorer).CaretFolds },
				Set: func(w core.Widget, v any) { w.(*FileExplorer).CaretFolds = v.(bool) },
			},
			{
				Name: "HideToolbar", Label: "Hide the button strip", Type: catalog.FieldBool, Default: false,
				Doc: "No strip with New File and New Folder above the rows, for a host that has these buttons in a header of its own. The context menu keeps them.",
				Get: func(w core.Widget) any { return w.(*FileExplorer).HideToolbar },
				Set: func(w core.Widget, v any) { fe := w.(*FileExplorer); fe.HideToolbar = v.(bool); fe.Repaint() },
			},
		}, feFeatures...),
		Style: append([]catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*FileExplorer).effFill() },
				Set: func(w core.Widget, v any) { w.(*FileExplorer).Fill = v.(theme.ColorValue) },
			},
			{
				Name: "MinimalChrome", Label: "Minimal chrome", Type: catalog.FieldBool, Default: true,
				Doc: "Drops the row dividers so rows read as a flat file list; hover and selection layers carry the state.",
				Get: func(w core.Widget) any { return w.(*FileExplorer).MinimalChrome },
				Set: func(w core.Widget, v any) { fe := w.(*FileExplorer); fe.MinimalChrome = v.(bool); fe.Repaint() },
			},
			{
				Name: "IndentGuides", Label: "Indent guides", Type: catalog.FieldBool, Default: true,
				Doc: "A hairline rule per ancestor level, so deep nesting stays scannable.",
				Get: func(w core.Widget) any { return w.(*FileExplorer).IndentGuides },
				Set: func(w core.Widget, v any) { fe := w.(*FileExplorer); fe.IndentGuides = v.(bool); fe.Repaint() },
			},
			{
				Name: "HideIcons", Label: "Hide icons", Type: catalog.FieldBool, Default: false,
				Doc: "Rows without a leading icon, for a tree whose entries are all of one kind.",
				Get: func(w core.Widget) any { return w.(*FileExplorer).HideIcons },
				Set: func(w core.Widget, v any) { fe := w.(*FileExplorer); fe.HideIcons = v.(bool); fe.Repaint() },
			},
		}, feStyle...),
	})

	catalog.Register(catalog.Widget{
		Name:        "OpenFileDialog",
		Summary:     "Native-style file / directory picker.",
		Category:    "inputs",
		Constructor: "NewOpenFileDialog",
		Qualifier:   "files",
		New:         func(id string) core.Widget { return NewOpenFileDialog(id) },
		Example: func(w core.Widget) {
			d := w.(*OpenFileDialog)
			if d.fs != nil {
				return
			}
			m := NewMemFS()
			for _, p := range []string{"/notes.txt", "/photo.png", "/docs/readme.md"} {
				m.WriteFile(p, []byte("sample"), func(error) {})
			}
			d.SetFS(m)
		},
		Fields: append([]catalog.FieldSpec{
			{
				Name: "Title", Label: "Title", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*OpenFileDialog).Title },
				Set: func(w core.Widget, v any) { w.(*OpenFileDialog).Title = v.(string) },
			},
			{
				Name: "InitialDir", Label: "Initial directory", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*OpenFileDialog).InitialDir },
				Set: func(w core.Widget, v any) { w.(*OpenFileDialog).InitialDir = v.(string) },
			},
		}, ofdFields...),
		Features: append([]catalog.FieldSpec{
			{
				Name: "Mode", Label: "Mode", Type: catalog.FieldEnum, Default: DialogFilesOnly,
				Options: []catalog.FieldOption{
					{Value: DialogFilesOnly, Label: "Files only"},
					{Value: DialogDirsOnly, Label: "Dirs only"},
					{Value: DialogFilesOrDirs, Label: "Files or dirs"},
				},
				Get: func(w core.Widget) any { return w.(*OpenFileDialog).Mode },
				Set: func(w core.Widget, v any) { w.(*OpenFileDialog).Mode = v.(FileDialogMode) },
			},
			{
				Name: "ShowHidden", Label: "Show hidden", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*OpenFileDialog).ShowHidden },
				Set: func(w core.Widget, v any) { w.(*OpenFileDialog).ShowHidden = v.(bool) },
			},
		}, ofdFeatures...),
	})
	// Both bases above register in this init, and each registers its variants
	// right after: base and variants in one init, so registration never
	// depends on file-name order.
	registerFileExplorerVariants()
	registerOpenFileDialogVariants()
}
