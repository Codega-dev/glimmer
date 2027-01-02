# Hosting a window: the `mainwindow` package

`mainwindow` is the root of a glimmer application: `MainWindow` wires the input
dispatcher and all four layers (popup, overlay, drag-and-drop, resize), and
`Game` adapts it to Ebiten's game loop so a host does not hand-roll the frame
loop. Read this page when you are starting an app; for the widget tree itself
see the [widget reference](widgets/index.md), and for how the passes fit
together see [Architecture](architecture.md).

## Creating a window

```go
mw := mainwindow.NewMainWindow(root)
```

`NewMainWindow(root)`:

- installs Ebiten input as the input source,
- builds a fresh dispatcher and makes it the package-level active one,
- attaches the popup, overlay, drag and resize layers,
- makes the machine's own emoji show in text, unless the host chose a source
  ([Emoji](rendering.md#emoji)),

so the complete input and rendering pipeline is ready after the one call.
`mw.Root` is the tree it drives and `mw.Dispatcher()` hands you the dispatcher.

## Running the frame loop: `NewGame`

```go
if err := mainwindow.NewGame(mw).Run("glimmer", 900, 700); err != nil {
	log.Fatal(err)
}
```

`NewGame(mw)` returns the `ebiten.Game` adapter; `Run(title, w, h)` opens a
resizable window with that title and size and runs the loop until the window
closes. The adapter turns Ebiten's three callbacks into the window's methods:

| Ebiten callback | Game does | MainWindow does |
|---|---|---|
| `Update` | `mw.UpdateRoot()` | drains one frame of input through the dispatcher, then runs each widget's per-frame `Update` (caret blink, animations) |
| `Layout` | `mw.LayoutIfChanged(w, h)` | measures and lays out the root only when the size, the root or the tree changed |
| `Draw` | `mw.DrawRootIfChanged(screen)` | paints the tree and every overlay, only when the frame could differ from the last |

`Run` turns off Ebiten's per-frame screen clear (`SetScreenClearedEveryFrame(false)`);
`DrawRootIfChanged` clears the screen itself on the frames it does paint, so a
skipped frame keeps the previous image and an idle window does almost no work.

## Driving the window yourself

A host that needs raw frames every tick (a custom loop, a headless harness)
calls the methods directly instead of embedding `Game`:

- `mw.MeasureAndLayout(width, height)` — the unconditional layout pass. It measures
  everything afresh, so a change nothing marked shows.
- `mw.LayoutIfChanged(width, height)` — the same, skipped when nothing changed.
- `mw.DrawRoot(screen)` / `mw.DrawRootIfChanged(screen)` — paint now, or paint
  only when something changed.
- `mw.DrawSurface(surface)` — paint onto any `canvas.Surface`. A harness passes
  a CPU surface to photograph the running app: the same tree, overlays and
  order the window shows.
- `mw.UpdateRoot()` — one frame of input and per-widget updates.
- `mw.TakeFrameStats()` returns and resets the `FrameStats` counts
  (`Drawn`, `DrawSkipped`, `LaidOut`, `LayoutSkipped`); an idle window should
  show nearly every frame skipped.

One call to `mw.MeasureAndLayout(w, h)` before `Run` is a common habit: it gives
the first frame a laid-out tree at the window's size.

## Closing and unmounting the root

`mw.Close()` cancels this window's theme-change subscription and fires
`OnUnmount` down the whole `Root` subtree (through `core.FireUnmount`, which
also releases live token→color bindings and unmount cancels). A host that
replaces its MainWindow must call `Close` on the old one first, or the old
window's hook keeps firing for the life of the process.

## The web build

The same code compiles to WebAssembly. In your app's main package:

```sh
GOOS=js GOARCH=wasm go build -o app.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
```

Save this as `index.html` beside the two files:

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>
  html, body { margin: 0; }
  canvas { display: block; outline: none; touch-action: none; }
</style>
</head>
<body>
<script src="wasm_exec.js"></script>
<script>
  const go = new Go();
  WebAssembly.instantiateStreaming(fetch("app.wasm"), go.importObject)
    .then(result => go.run(result.instance))
    .catch(console.error);
</script>
</body>
</html>
```

Serve the directory with any web server that sends `.wasm` files as
`application/wasm`, which `instantiateStreaming` requires, and open the page. A
browser has no disk: code that reads or writes files at startup fails there. The
desktop and browser builds differ only in the platform files under
`mainwindow` (browser keys, touch cancel) and `emoji` (where the pictures are); your host code is the same.

## Example

```go
root := inputs.NewContainer("root")
root.SetLayout(layout.NewVerticalLayout(8))
root.AddChild(inputs.NewLabel("hello", "Hello, glimmer!"))

mw := mainwindow.NewMainWindow(root)
mw.MeasureAndLayout(400, 300)
if err := mainwindow.NewGame(mw).Run("glimmer", 400, 300); err != nil {
	log.Fatal(err)
}
```
