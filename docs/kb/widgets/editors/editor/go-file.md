# Editor — Go File

Go source in a form box with gutter and parser diagnostics. Pins FlavorKind and Variant because the behavior and chrome are the shape.

Registered by the `editors/golang` leaf package — import it to opt in.

Widget overview: [index.md](index.md).

Field chrome: surfaces the border slots (`BorderColor`, `BorderWidth`) alongside `Fill` and `TextColor`.

**Inspector:** `Source`, `Editable`, `MinRows`, `MaxRows`, `Fill`, `TextColor`, `BorderColor`, `BorderWidth`.

**Use when:** code viewing and editing with analyzers, indent, and formatting.
