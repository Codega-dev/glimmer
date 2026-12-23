# glimmer

glimmer is a UI framework written entirely in Go. You describe your interface
as a tree of widgets in Go code, and glimmer lays it out, draws it, and routes
input to it — there is no separate markup, stylesheet, or template language.
It runs from the same source either compiled to WebAssembly, as a full
replacement for HTML/CSS/JS in the browser, or standalone as a native desktop
application on Windows, macOS, and Linux.

## Features

- **Widget catalog** — containers, inputs, data (tables, trees, lists), display,
  a rich text/code editor with pluggable flavors, date/time pickers, node
  graphs, dialogs, and menus.
- **Variants** — each widget exposes its visual vocabulary through named
  variants rather than one-off flags.
- **Themes** — a vocabulary of design tokens (color, spacing, radii,
  typography, motion) that every widget paints through; override a token and
  every widget that reads it updates.
- **Layout** — a measure/layout pass (vertical, horizontal, grid, and more)
  kept separate from drawing, so the same tree adapts to a resized window
  without recomputation.
- **CPU and GPU backends** — widgets render through Ebiten (GPU) or through a
  pure-Go CPU surface with no cgo and no window, for headless rendering and CI.
- **wasm** — the same widget tree runs in the browser with no DOM or CSS.

## Hello window

```go
root := inputs.NewContainer("root")
root.SetLayout(layout.NewVerticalLayout(8))
root.AddChild(inputs.NewLabel("hello", "Hello, glimmer!"))
root.AddChild(inputs.NewButton("ok", "OK"))

mw := mainwindow.NewMainWindow(root)
if err := mainwindow.NewGame(mw).Run("glimmer", 400, 300); err != nil {
	log.Fatal(err)
}
```

`mainwindow.NewGame` returns the `ebiten.Game` adapter that drives the window
(`Update`, `Draw`, `Layout`); `Run` opens a resizable window and runs the game
loop — see `cmd/demo` for the full wiring.

## Running the demos

```sh
go run ./cmd/showcase   # every widget glimmer ships, in one window
go run ./cmd/demo       # a small themed app with a live theme toggle
```

## wasm build

```sh
GOOS=js GOARCH=wasm go build -o web/demo.wasm ./cmd/demo
go run ./cmd/webserve
```

Then open the served page in a browser.

## Gate

```sh
go test ./...           # full suite including conformance
go test -short ./...    # fast loop (conformance self-skips under -short)
```

## Learn more

- [Knowledge base](docs/kb/index.md) — orientation, subsystems, and building
  on glimmer.
- [Contributing](docs/kb/contributing.md) — the rules for changes to glimmer
  itself.

LICENSE: see repository root.
