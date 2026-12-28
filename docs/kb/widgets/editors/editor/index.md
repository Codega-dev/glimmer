# Editor

Part of `editors` — package overview: [../index.md](../index.md).

The designer selects behavior through variants; flavors implement it in
code. Pick a variant for the job — the flavor contracts (parsing,
serialization, validation, key bindings) live on the `Flavor` types in
`editors`, not here.

## Variants

| Variant | Behavior | Chrome | Use for |
|---|---|---|---|
| [Plain](plain.md) | Plain-text buffer, lossless round-trip | Field box | Form text, scratch buffers |
| [Markdown Document](markdown-document.md) | CommonMark + GFM, lossless round-trip | Chrome-free page | Documents, wiki bodies, read-mostly prose |
| [Rich Text](rich-text.md) | Styled runs (bold/italic/color/fonts); the tree is the truth — a save/reload keeps bold/italic structure for markdown hosts, but this variant re-parses as plain text, so prefer Glimmer Doc for rebuild-safe prose | Chrome-free page | Formatted blurbs, cards |
| [Glimmer Doc](glimmer-doc.md) | Markdown plus `{{kind:id}}` embeds | Chrome-free page | Documents with live widgets inside |
| [Go File](go-file.md) | Go source, gutter, parser diagnostics (`editors/golang` leaf — import to register) | Field box | Code viewing and editing |
| [Word Document](word-document.md) | Word .docx via a binary side channel (`editors/docx` leaf — import to register) | Chrome-free page | Word round-trips |

Each variant pins `FlavorKind` and `Variant` because the behavior and chrome
are the shape. Field-box variants (`Plain`, `Go File`) surface the
`BorderColor` / `BorderWidth` style slots; page variants leave them out
because a chrome-free surface has no border to paint. When the document
overflows, a page's scroll bar runs down the edge of the surface and stands in
the reading margin; a field's stays inside the border, and its text gives way.

Every variant surfaces the same instance fields: `Source` (the document,
bindable to a record column), `Editable` (interaction toggle — a look
never locks it), `MinRows` / `MaxRows`, and the `MaxContentWidth` (the longest
line, for a page wider than is good to read) / `Fill` / `TextColor` style slots. Host capabilities (image loaders, embed registries,
analyzers, build hooks, language-server clients) are wired in code
after selection and never persist in the variant.
