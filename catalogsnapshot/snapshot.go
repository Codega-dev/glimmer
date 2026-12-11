package catalogsnapshot

//go:generate go run github.com/ricochet2200/glimmer/cmd/catalogsnapshot-gen -out snapshot_gen.go

// Entry is the pure-data identity of one catalog widget: the subset of
// catalog.Widget that is plain data. It deliberately omits the live
// constructor (New) and the field-editor closures (Fields), which cannot
// exist without importing the widget packages — the whole reason this
// snapshot exists. Consumers that need those must import catalog
// directly and accept the Ebiten dependency.
type Entry struct {
	// Name is the widget's canonical identifier (e.g. "Button", "Tree").
	Name string
	// Category groups entries and matches the widget's glimmer package
	// directory ("inputs", "containers", ...). Empty for uncategorized
	// entries.
	Category string
	// Summary is the widget's one-line description, phrased without
	// reference to any downstream consumer.
	Summary string
	// SourceFile is the repo-relative path of the file declaring this
	// widget's type ("inputs/drawer.go"), or "" when no single file
	// does — the type is declared in several, or is not a struct declaration
	// at all (a constructor-only shell such as DatePicker).
	//
	// It exists so a consumer holding a source path can name the widget it
	// belongs to. Deriving that from the file's BASENAME is what the
	// producers used to do, and it silently mis-resolved every widget whose
	// file is not named after it — DateTimeRangePicker lives in
	// range_pickers.go, DockArea in dock.go — which downgraded those findings
	// to a bare package path. Generated, so it cannot drift from the source.
	SourceFile string
}
