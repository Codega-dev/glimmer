# Catalog snapshot: the `catalogsnapshot` package

`catalogsnapshot` is a pure-data mirror of the glimmer widget catalog's static
identity: the Name, Category, Summary and SourceFile of every registered
widget. It carries none of the widget packages' imports and so none of
Ebiten's cgo. It holds no widgets and builds nothing; it is a list you read.

## What it is

`catalogsnapshot.Entries` is a `[]Entry`, sorted by Name exactly as
`catalog.All()` is. Each `Entry` has:

- `Name` — the widget's canonical identifier ("Button", "Tree").
- `Category` — the designer-palette group ("inputs", "containers", …), empty
  for uncategorized entries.
- `Summary` — the widget's one-line description, phrased without reference to
  any downstream consumer.
- `SourceFile` — the repository-relative path of the file declaring the
  widget's type ("inputs/drawer.go"), or empty when no single file does (the
  type is declared in several, or is a constructor-only shell such as
  `DatePicker`). It exists so a consumer holding a source path can name the
  widget it belongs to, instead of deriving it from the file's basename.

It deliberately omits the live constructor (`New`) and the field-editor
closures (`Fields`), which cannot exist without importing the widget packages
— the whole reason the snapshot exists.

## Who reads it

Headless, cross-platform consumers that only need to enumerate widgets without
rendering: documentation generators, invariant extractors, the mci server on
Linux. They import `catalogsnapshot` instead of `catalog` plus the widget
packages, which would drag in the GL/X11 cgo stack.

If you need a widget's constructor or its field specs, import
[`catalog`](glimmer-files-and-catalog.md#the-widget-catalog) directly and accept
the Ebiten dependency. For the catalog's own API and the file format, see
[Files and the widget catalog](glimmer-files-and-catalog.md).

## How it is regenerated

The data is generated, never hand-maintained:

```sh
go generate ./catalogsnapshot
```

which runs `cmd/catalogsnapshot-gen`: it imports the real catalog and every
widget package, calls `catalog.All()`, and writes `catalogsnapshot/snapshot_gen.go`
("Code generated … DO NOT EDIT"). A drift test in that command fails when the
committed snapshot no longer matches the live catalog, so the two cannot
silently diverge.

## Example

```go
for _, e := range catalogsnapshot.Entries {
	if e.Category == "inputs" {
		fmt.Println(e.Name, "—", e.Summary)
	}
}
```
