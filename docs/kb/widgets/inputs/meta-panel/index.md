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
| Expanded | A "Edit as YAML" / "Back to the form" button, and the form: one control per schema field (see below). The button's tooltip lists the keys the form has no field for ("Also in this page's YAML: a, b"). |
| YAML view | A text field of the block. Keys of read-only schema fields (a signature log, say) are left out of the text and shown as label and value rows under it; they survive every edit unchanged. Emptying the text removes the block unless such a key remains. |
| Invalid YAML or TOML | The summary reads "These settings aren't valid YAML. Expand to fix." in the Error colour. Expanded, the whole raw text shows under the parser's message and the view button is disabled until the text parses. A half-typed edit is written as raw text, never dropped. |

## The form

The form is a grid of two columns where the width allows and one where it does not; a field marked `wide` spans the row. Each control writes only its own key through one metadata op, so everything else in the block stays byte for byte, and each edit undoes through the editor.

| Field type | Control | Writes |
| --- | --- | --- |
| `text` | text input | a quoted string; empty removes the key |
| `longtext` | multi-line text input | a quoted string; a list or map value is shown as read-only text, so it is never flattened |
| `number` | text input that writes only a number (`3`, `-1`, `2.5`) | a bare number; blank removes the key and `0` shows blank; half-typed text such as `-` stays in the field unwritten |
| `switch` | checkbox with the help text under it | on writes `true`; off removes the key, or writes `false` when the field is `default_on`; `invert` shows the opposite of the value |
| `date` | date field in year-month-day order | a bare `2026-03-01`; clearing removes the key |
| `person` | free-entry combo box; `SetPeople(source)` suggests names as the user types | a quoted string |
| `tags` | chip input; entries split on commas, semicolons and spaces | a block list; empty removes the key |
| `choice` | select combo box over `choices`; clearable unless required | the choice's value |
| `record` | no control: a row of label and value under the form | never written |

- A key the file spells by an alias (`order` for `weight`) is edited under that spelling; a new key uses the schema's own key.
- `SetContext("folder")` shows fields whose `applies_to` names it and hides the others. `context_help` replaces `help` in the first context that has an entry.
- `SetGroupsInUse("control")` shows fields whose `group` is named; a field with a group the host has not marked in use is not on the form.
- A `read_only` field shows its value in a read-only control. A `yaml_only` field and any key the schema does not name have no control.
- A required field's label ends in an asterisk.

## Errors

Each control shows the problem `MetaValidator` finds for its key, such as "Title is required." or a value of the wrong type. Errors are held back while focus is inside the panel, so a half-typed value is not a mistake, and show when it leaves. An error clears with the edit that fixes it. `Validate` makes the panel an `inputs.Validator`, so `inputs.ValidateAll(page)` covers it; on failure every error shows at once and a collapsed panel opens. A panel over a read-only editor is skipped.

The chosen view is state a host can keep: `YAMLView`, `SetYAMLView`, `SubscribeViewChanged`.

## Undo

Ctrl+Z, Ctrl+Shift+Z and Ctrl+Y inside the panel run the editor's `Undo` and `Redo`. The panel keeps no history of its own, so there is one timeline. Typing in the YAML view is one undo step until another edit intervenes.

## Shots

| Empty | Collapsed |
| --- | --- |
| ![](../../../../shots/meta-panel-empty.png) | ![](../../../../shots/meta-panel-collapsed.png) |

| YAML view | Invalid YAML |
| --- | --- |
| ![](../../../../shots/meta-panel-yaml.png) | ![](../../../../shots/meta-panel-invalid.png) |

| Form | Form with errors |
| --- | --- |
| ![](../../../../shots/meta-panel-form.png) | ![](../../../../shots/meta-panel-form-errors.png) |
