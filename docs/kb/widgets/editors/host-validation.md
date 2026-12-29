# Host validation

Some rules need knowledge an editor does not have, such as whether a link's
target exists or an image is in the repository. The host owns that knowledge.
`HostValidator` runs the host's checker through the editor's validator seam and
puts each finding on the link, image, front-matter key or whole file it is
about. The editor knows nothing about the host's domain, transport or rules.

```go
e.AddValidator(editors.HostValidator(fetch, editors.HostValidatorOptions{
    Flavor: flavor,                       // required: serializes the document
    Path:   func() string { return path }, // optional: names the document
}))
```

`fetch` is `func(ctx context.Context, req HostRequest) ([]HostDiagnostic, error)`.
`req.Source` is the document as the flavor serializes it now, unsaved edits and
front matter included. `fetch` may call over the network; it runs on the worker
goroutine and must return when `ctx` is cancelled.

## When it runs

- After the editor's usual idle debounce (about 300 ms), plus `Delay` (default
  700 ms, negative for none), so typing does not cause a call per pause. A newer
  edit during the wait cancels it.
- A newer edit while `fetch` is running cancels `ctx`, and the editor drops any
  answer for older text. A stale finding never lands.
- Validators of one run report together, so a slow checker delays the local
  validators' findings for that run. Keep `fetch` quick or cache on the host side.

## The answer

```json
[
  {"severity": "error", "message": "This links to guides/instal.md, which doesn't exist.",
   "anchor": {"kind": "link", "target": "instal.md", "occurrence": 0},
   "fixes": [{"label": "Change to install.md", "replace": "install.md"}]},
  {"severity": "warning", "message": "Unknown owner.",
   "anchor": {"kind": "key", "key": "owner"}},
  {"severity": "error", "message": "The page can't be parsed."}
]
```

| Field | Meaning |
| --- | --- |
| `severity` | `error`, `warning`, `info` or `hint` |
| `message` | shown to the author |
| `anchor.kind` | `file` (the default), `key`, `link` or `image` |
| `anchor.key` | for `key`: the front-matter key, as the schema spells it. The finding becomes a `MetaKey` diagnostic |
| `anchor.target` | for `link` and `image`: the destination or address exactly as the document holds it, or the start of it and `…`, for a long `data:` address |
| `anchor.occurrence` | 0-based index among the links (or images, counted apart) that share `target`, in document order. Links inside table cells count, in row order, and are marked on the table |
| `fixes` | optional replacements for the target of that link or image: `label` and `replace`. Ignored for other anchors |

A reference link counts by its resolved destination. Code spans and code blocks
hold no links.

## Placement

- `link` and `image` anchors land on the Nth match. A link made of several runs
  (bold inside it, say) is one range.
- A `key` anchor becomes a `MetaKey` diagnostic: listed, never painted.
- A `file` anchor, and any anchor whose target or occurrence is no longer in the
  document, becomes a whole-file diagnostic. Its fixes are dropped.
- Each fix is a quick fix (Ctrl+.) that rewrites that one target through the
  OpLog as one undo step. It looks the Nth match up again when applied and does
  nothing if the link or image is gone.

## Errors

When `fetch` fails (not because a newer edit cancelled it) the result is one
whole-file `info` diagnostic naming the error, and `OnError` sees it. It is
never a crash, and the editor's other diagnostics are unaffected. A panic in
`fetch` is caught by the editor like any validator's, reported through
`OnValidatorError`.
