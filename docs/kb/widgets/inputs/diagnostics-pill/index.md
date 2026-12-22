# DiagnosticsPill

The problem indicator of an `editors.Editor`: a pill with the number of errors and warnings, a button that steps to the next problem, and a list of every problem. It binds to an editor and follows the diagnostics the editor publishes, so format, schema and host validators all land in this one place.

Variant: [Pill](pill.md).

```go
pill := editors.NewDiagnosticsPill("problems")
pill.SetFieldLabels(map[string]string{"title": "Title"}) // the labels the MetaPanel's schema gives
pill.Bind(ed)                                            // the editor whose diagnostics it shows
```

Put it at the end of the editor's toolbar or file strip. A `MetaPanel` bound to the same editor needs nothing more: a problem about a page setting opens the panel and focuses that field.

## What shows

| State | What shows |
| --- | --- |
| No error or warning | Nothing. The pill is hidden, because a control with nothing to show or do would be dead. A host that wants a "no problems" mark draws its own. |
| Errors | A pill in the Error container colours with an error icon and the count: `3 errors`, or `2 errors, 1 warning`. |
| Warnings only | The same pill in the Warning container colours: `2 warnings`. |

Information and hint diagnostics are neither counted nor listed, so the number on the pill is the number of rows in the list. A bound pill reads the editor's last result, never a running total; it changes when the editor reports a new one (a finished validator run or `ValidateNow`).

## The list

Click the pill, or press Enter or Space on it, to open the list. Escape closes it, and the Up and Down keys move through the rows like any menu. Each row is the message with where it is under it:

| Kind | Detail line |
| --- | --- |
| Whole file (invalid front matter, say) | `Whole file` |
| A page setting | `Page settings · Title`: the field's label from `SetFieldLabels`, else its key |
| In the text | the diagnostic's source, else `In the text` |

Errors come before warnings. Within a severity the whole-file rows come first, then page settings, then text in document order.

Picking a row calls `Editor.ActivateDiagnostic`:

- a problem in the text moves the caret there and puts focus in the editor;
- a page-setting problem opens the bound `MetaPanel` and focuses that field;
- a whole-file row has nowhere to go, so picking it only closes the list.

## Next problem

The arrow button beside the pill steps to the next row that has somewhere to go, in list order, and wraps at the end. Each press activates the row as a pick does. The position restarts at the top when the editor reports new diagnostics. The button is hidden while no row has somewhere to go (only whole-file problems), so a pill of those is just the count. The editor's F8 and Shift+F8 still step through problems in the text by caret position.

## Without an editor

`SetDiagnostics(diags)` shows a set a host built itself. A pill with no editor has no next button, and its rows go nowhere.

## Shots

| None | A few |
| --- | --- |
| ![](../../../../shots/diagnostics-pill-none.png) | ![](../../../../shots/diagnostics-pill-few.png) |

| Warnings only | Many |
| --- | --- |
| ![](../../../../shots/diagnostics-pill-warnings.png) | ![](../../../../shots/diagnostics-pill-many.png) |

| The list |
| --- |
| ![](../../../../shots/diagnostics-pill-open.png) |
