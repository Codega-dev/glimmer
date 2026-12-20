# Editor — Word Document

Word .docx on a chrome-free surface. Binary side channel: OpenDocx in, SaveDocx out. The document's Meta is written to and read from Word's document properties (File > Properties). Pins FlavorKind and Variant because the behavior and chrome are the shape.

Registered by the `editors/docx` leaf package — import it to opt in.

Widget overview: [index.md](index.md).

Page chrome: no border slots — a chrome-free surface has no border to paint.

**Inspector:** `Source`, `Editable`, `MinRows`, `MaxRows`, `Fill`, `TextColor`.

**Use when:** round-tripping Word documents through the editor.
