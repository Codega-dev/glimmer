package files

import "github.com/ricochet2200/glimmer/catalog"

// FileExplorer ships Tree and List, both over the Tree it embeds, and both
// keep the hierarchy: a flat variant would strip the carets and leave folders
// unreachable, which is a dead control, not a look.
//
// Tree is the default and shows every field. List swaps the VS Code-style
// minimal rows for divided rows and drops the guides, for a listing read
// top to bottom more than navigated.
//
// Registered from this file so the base in catalog_register.go is Get-able
// first (init() runs in file-name order).
func init() {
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

// OpenFileDialog ships one variant per FileDialogMode: FilesOnly, DirsOnly and
// FilesOrDirs. What the dialog lets the user pick is its shape, which is why
// each pins Mode (a Features field); the names follow the enum constants so a
// source that set the enum directly converges onto them.
func init() {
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
