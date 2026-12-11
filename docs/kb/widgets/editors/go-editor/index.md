# GoEditor

Part of `editors/golang` — package overview: [../index.md](../index.md).

Editor preconfigured with the Go flavor — analyzers, indent, and formatting.

**Variants:** the two chromes of the editor, with the Go flavor fixed by the constructor.

- [`Field`](field.md) — Go source in a form box with gutter and parser diagnostics (the resting look). Surfaces the border slots.
- [`Page`](page.md) — Go source on a chrome-free surface, for code shown inside a document. Leaves the border slots out.

Each pins `Variant` because the chrome is the shape, so it is absent from both inspectors.
