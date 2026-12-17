# MetaPanel

The properties panel of a document's front matter. It binds to an `editors.Editor` and shows the page's settings under a header: a one-line summary when collapsed, the settings as YAML text when expanded. Every change goes through the editor's metadata ops, so it undoes, syncs and diffs like any other edit.

Variant: [Outlined](outlined.md).

```go
panel := editors.NewMetaPanel("settings")
panel.SetTitle("Page settings")
panel.SetSchema(schema)      // see ../../editors/metadata.md
panel.SetNewTemplate([]editors.MetaPair{{Key: "title", Value: editors.MetaValue{Kind: editors.MetaString}}})
panel.Bind(ed)               // the editor must use a markdown flavor with FrontMatter on
```

## States

| State | What shows |
| --- | --- |
| No front matter | Title and an outlined "Add page settings" chip. The chip creates the block from the template and expands the panel. A read-only editor has no chip. |
| Collapsed | Chevron, title and a summary built from the schema fields marked `summary`: `Label “value”` joined with ` · `, or `No <label> *` for a required field that is missing. |
| Expanded | A "Edit as YAML" / "Back to the form" button. The form area lists the keys read-only until the schema-driven form fills it. |
| YAML view | A text field of the block. Keys of read-only schema fields (a signature log, say) are left out of the text and shown as label and value rows under it; they survive every edit unchanged. Emptying the text removes the block unless such a key remains. |
| Invalid YAML or TOML | The summary reads "These settings aren't valid YAML. Expand to fix." in the Error colour. Expanded, the whole raw text shows under the parser's message and the view button is disabled until the text parses. A half-typed edit is written as raw text, never dropped. |

The chosen view is state a host can keep: `YAMLView`, `SetYAMLView`, `SubscribeViewChanged`.

## Undo

Ctrl+Z, Ctrl+Shift+Z and Ctrl+Y inside the panel run the editor's `Undo` and `Redo`. The panel keeps no history of its own, so there is one timeline. Typing in the YAML view is one undo step until another edit intervenes.

## Shots

| Empty | Collapsed |
| --- | --- |
| ![](../../../shots/meta-panel-empty.png) | ![](../../../shots/meta-panel-collapsed.png) |

| YAML view | Invalid YAML |
| --- | --- |
| ![](../../../shots/meta-panel-yaml.png) | ![](../../../shots/meta-panel-invalid.png) |
