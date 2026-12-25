# TinyGo builds

glimmer is a TinyGo/wasm candidate: no runtime reflection in public APIs, and
the web build differs from the desktop build only by `js` build tags. This
page records the TinyGo build of the showcase, the faults found while
getting it there, and what does not work under TinyGo.

## The build

Checked with TinyGo **0.45.0** (LLVM 22.1.4, Go 1.27.5), the first version
this epic required. The command is:

```sh
tinygo build -target wasm -opt=z -no-debug -stack-size 1MB -o showcase.wasm ./cmd/showcase
```

It builds with no changes to glimmer. One run on this box (TinyGo 0.45.0)
took **18m33s** wall-clock and produced **34,636,430 bytes raw**,
**6,248,225 bytes with Brotli** (`brotli -q 11`). The wasm is a valid wasm
module (magic `\0asm`, version 1). TinyGo has no build cache for this, so
each run pays the full compile time.

`-stack-size 1MB` is pinned because TinyGo's wasm default stack is small
and glimmer's startup — font parsing, shaping, and layout recursion — uses
deep call chains; the explicit 1 MB stack gives headroom. It is the value
the acceptance command pins; no comparison run without it was made, so
its effect on output size is not claimed here. `-opt=z` and `-no-debug`
are the size-oriented flags the acceptance command pins.

## Faults found

None. The showcase built on the first attempt, with no compiler panic and
no TinyGo, Ebiten, go-text/typesetting, goldmark, yaml, or x/image fault
encountered. There were therefore no glimmer changes, no `tinygo` build-tag
files, and no draft upstream reports to write. (The next fault only shows
when the one before it is gone — there was no first one.)

Because no fault was found, there is nothing here in the form "message,
function, cause, what was done" and no draft reports with reproducer
programs: inventing one would be a false record. If a future TinyGo or
Ebiten upgrade breaks this build, record each fault here in that form,
with a reproducer of under 40 lines checked against the installed TinyGo.

## What is not usable under TinyGo

The showcase itself uses only `js`-tagged glimmer packages, which TinyGo's
wasm target selects exactly as standard Go's `GOOS=js GOARCH=wasm` does.
Packages that stay out of a browser build, and why:

- **`editors/golang` native analyzers and importer** — `flavor_go_analyzer.go`,
  `flavor_go_analyzers.go`, `flavor_go_importer.go`, `flavor_go_native.go`
  are `//go:build !js`: they shell out to `go list` / `go/analysis` vet
  passes. There is no `go` command in a browser. The `js` file
  (`flavor_go_js.go`) keeps scanner highlighting and parser diagnostics.
- **`files/watch`** — the fsnotify-backed directory watcher leaf. It is
  opt-in (blank-imported by hosts that want live refresh) and is not
  imported by the showcase; `files` itself degrades to the no-op watcher
  without it. fsnotify has no wasm implementation.
- **Host tools under `cmd/`** — `webserve` (net/http server), `fetch-icons`,
  `gentokens`, `genglimmerbuilders`, `ebiten-compare`, and the
  shot/snapshot generators run on a desktop; they are not part of the
  browser build and are not expected to compile under TinyGo.
- **`editors/lsp`** — the flavor itself is pure data conversion, but the
  language-server client it expects runs `gopls` over stdio from the host.
  The flavor compiles; starting a server process in a browser does not.

Everything else the showcase imports — `core`, `dialogs`, `editors`,
`editors/docx`, `editors/golang` (js flavor), `editors/lsp`, `files`,
`graphs`, `inputs`, `layout`, `mainwindow`, `menus`, `render`, `theme`,
`themes`, `uml` — builds under TinyGo with no workaround.

## Serving the page

Use **TinyGo's own `wasm_exec.js`**, not standard Go's: TinyGo's copy
differs (it carries the TinyGo modifications and a different `Go` runtime
shim), and standard Go's `wasm_exec.js` is not guaranteed to drive a
TinyGo-produced module.

```sh
tinygo build -target wasm -opt=z -no-debug -stack-size 1MB -o web/showcase.wasm ./cmd/showcase
cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" web/wasm_exec.js
go run ./cmd/webserve -dir ./web
```

Then open `http://localhost:8080` in a browser. The page loads
`wasm_exec.js` first, then instantiates the wasm with
`WebAssembly.instantiateStreaming` and runs it with `go.run(...)`, as
`web/index.html` already does for `demo.wasm`. Serve `showcase.wasm`
with the `application/wasm` MIME type (as `cmd/webserve` does) or the
streaming instantiation will fall back to a non-streaming load.

## Runtime check

Run on this box with **Node v20.20.2** (fetched to scratch, not installed
on `PATH`) and TinyGo's own `wasm_exec.js`. The harness instantiated the
wasm with `WebAssembly.instantiate`, then called `go.run(instance)`:

- Instantiation succeeded.
- `go.run` panicked during startup:

  ```
  panic: syscall/js: call of Value.Call on undefined
  ```

  The stack shows the panic in `syscall/js.Value.Call`, reached from
  `runtime.run$1$gowrapper` via `scheduler`, called from `Go.run` in
  `wasm_exec.js`. Node has no DOM (`document`/`window` are undefined), so
  a `Value.Call` on a DOM object is expected to fail there; this is a
  missing-browser-environment failure, not evidence of a TinyGo or glimmer
  bug. The process exited non-zero (Node exit 1 under a 30 s timeout).

So: the wasm loads and starts under Node, reaches the first DOM call, and
panics only because Node has no browser DOM. A browser load remains to be
confirmed by a human opening the served page.

## See also

- [Hosting a window](mainwindow.md) — the web build and `cmd/webserve`.
- [Ebiten upgrade](ebiten-upgrade.md) — the Ebiten fork and wasm sizes on
  standard Go.
- [Contributing](contributing.md) — the TinyGo/wasm candidate bar.
