# Editor — Markdown Document

CommonMark + GFM on a chrome-free surface. Lossless round-trip. Pins FlavorKind and Variant because the behavior and chrome are the shape.

Widget overview: [index.md](index.md). Link model: [links.md](links.md).

Tables: see [tables.md](tables.md). Images: see [images.md](images.md) for image bytes going to the host (`OnInsertImage`), supported formats, and image pasting. Emoji and icons: see [emoji-and-icons.md](emoji-and-icons.md).

**Escapes:** `\-` and `&nbsp;` show as the character they stand for and stay in
the file as they are spelled (see [glfm.md](../../../glfm.md)). To the caret, a
double-click, the find bar and the word count they are ordinary text. A selection
of unmarked text is copied as it shows; one with marks, links or several blocks is
copied as markdown, whose escapes are read when it is pasted into an editor of
the same program. A backslash in text pasted from elsewhere, or typed, stays a
backslash.

**Linked pictures** open like linked text: a click when reading, Ctrl+click
(Cmd+click) when editing.

Page chrome: no border slots — a chrome-free surface has no border to paint.

**Inspector:** `Source`, `Editable`, `MinRows`, `MaxRows`, `Fill`, `TextColor`.

**Use when:** documents, wiki bodies, and read-mostly prose.
