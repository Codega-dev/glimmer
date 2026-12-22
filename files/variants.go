package files

import "github.com/ricochet2200/glimmer/catalog"

// registerFileExplorerVariants registers FileExplorer's built-in variants.
// Called from the init in catalog_register.go, right after the base registers,
// so base and variants are one registration order in one function and never
// depend on file-name order.
func registerFileExplorerVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "FileExplorer",
		Name:    "Tree",
		Summary: "VS Code-style file tree: undivided rows with indent guides (the resting look).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "MinimalChrome", Value: true},
			{Field: "IndentGuides", Value: true},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "FileExplorer",
		Name:    "List",
		Summary: "Divided rows without indent guides, for a listing read top to bottom; folders still expand.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "MinimalChrome", Value: false},
			{Field: "IndentGuides", Value: false},
		},
		InspectorFields: []string{"RootPath", "DragToMove", "Fill"},
	})
}


// registerOpenFileDialogVariants registers OpenFileDialog's built-in variants.
// Called from the init in catalog_register.go, right after the base registers,
// so base and variants are one registration order in one function and never
// depend on file-name order.
func registerOpenFileDialogVariants() {
	for _, v := range []struct {
		name    string
		mode    FileDialogMode
		summary string
	}{
		{"FilesOnly", DialogFilesOnly, "Accepts a file; a directory is navigated into, never accepted (the resting look)."},
		{"DirsOnly", DialogDirsOnly, "Accepts a directory, or the current directory when nothing is selected; a file is never accepted."},
		{"FilesOrDirs", DialogFilesOrDirs, "Accepts either a file or a directory."},
	} {
		catalog.RegisterBuiltinVariant(catalog.Variant{
			Base:            "OpenFileDialog",
			Name:            v.name,
			Summary:         v.summary,
			FieldOverrides:  []catalog.FieldOverride{{Field: "Mode", Value: v.mode}},
			InspectorFields: []string{"Title", "InitialDir", "ShowHidden"},
		})
	}
}
