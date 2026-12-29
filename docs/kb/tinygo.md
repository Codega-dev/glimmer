# TinyGo builds

glimmer compiles with TinyGo for wasm: no runtime reflection in public APIs, and
the web build differs from the desktop build only by `js` build tags. garnish's
web app is built with standard Go, so nothing ships with TinyGo today. This page
says what is checked, what was seen when a full app was built, and what does not
work.

## What is checked

`TestGlimmerBuildsWithTinyGo` in `tests/tinygo` compiles every package an app
can import with TinyGo **0.45.0**. It finds the packages with `go list`, so a new
package is covered without being listed anywhere.

```sh
go test -v ./tests/tinygo/
```

It skips under `-short` and where `tinygo` is not on `PATH`. CI's `tinygo` job
installs TinyGo and runs it on every push.

The test stops at LLVM bitcode. It proves that TinyGo accepts glimmer's code. It
does **not** prove that an app runs: a build can compile and then panic on the
first frame, or draw nothing. Open a real app in a browser to know that.

## Building an app

```sh
tinygo build -target wasm -opt=z -no-debug -stack-size 1MB -o app.wasm .
cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" .
```

- `-stack-size 1MB`: TinyGo's default wasm stack is small, and font parsing,
  shaping and layout recursion use deep call chains.
- `-opt=z` and `-no-debug` make the file smaller.
- Use **TinyGo's own `wasm_exec.js`**. Standard Go's copy is not guaranteed to
  drive a TinyGo build.
- The page that loads it is the one in
  [Hosting a window](mainwindow.md#the-web-build).

## What was seen in December 2026

A demo app with several tabs of widgets, built with the command above, took
about 19 minutes on the development machine. It came to 34,636,430 bytes, or
6,248,225 with Brotli.

glimmer needed no change to compile. In a browser the app showed a blank page,
under standard Go as well as TinyGo, because its `main` made a temporary
directory and exited when that failed. With an in-memory `files.MemFS` in place
of the directory, both builds drew. Only the first tab was looked at.

## What does not work in a browser

- **The disk.** Code that reads or writes files fails. Give a file widget an
  in-memory `files.FS` such as `files.NewMemFS()`.
- **`editors/golang` native analyzers and importer.** They run the `go` command,
  so they are `//go:build !js`. The `js` flavor keeps highlighting and parser
  diagnostics.
- **`files/watch`.** fsnotify has no wasm implementation. `files` does without a
  watcher when the package is not imported.
- **`editors/lsp`.** The flavor compiles, but a browser cannot start a language
  server process.
- **The programs under `cmd/`.** They are desktop tools and are not checked.

## See also

- [Hosting a window](mainwindow.md): the web build.
- [Ebiten upgrade](ebiten-upgrade.md): the Ebiten fork and wasm sizes on
  standard Go.
- [Contributing](contributing.md): the TinyGo/wasm candidate bar.
