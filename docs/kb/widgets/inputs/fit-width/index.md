# FitWidth

Part of `inputs` — package overview: [../index.md](../index.md).

Content that is made for a wider place than there is, shown smaller.
`NewFitWidth(id)` with `SetContent(w)` and `SetContentWidth(px)` lays the content out at that
width and draws it scaled down to its own width, so nothing folds or is cut off. The content takes clicks
and keys as usual and never knows that it is smaller. With room for it, or a
content width of 0, it has the widget's own bounds. It is never shown larger.

**Use when:** people work on a whole page beside other panels, as in a designer. For a
picture of content at another size that takes no clicks, use `Stage`.

## API

- `SetContent(w)` and `Content()` are the widget that is shown.
- `SetContentWidth(w)` changes the width that it is made for.
- `Scale()` is the size of a content pixel on the screen, 1 when it fits.
