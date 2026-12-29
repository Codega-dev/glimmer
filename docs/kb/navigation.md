# Navigation: every widget has a URL

A notification button takes a person to the thing the notice is about: a page,
or a widget on a page. A bookmark in the browser does the same for a wasm
build, and a link in a document does the same on the desktop. glimmer names
that place with a URL, resolves it, reveals the widget through its ancestors,
and mirrors it into the browser's history when there is one.

A URL is a glimmer concept — the framework owns it end to end. The consumer
only registers its shell.

## The grammar

A URL names the **page and the widget, not the full ancestry**:

- `#/<page-id>` — a page.
- `#/<page-id>/<widget-id>` — a widget on a page.
- `#/<route>/<rest…>` — a route the app registered with `nav.Router.HandleRoute`; the
  route resolves the rest of the path itself, and a route wins over a page with the
  same id.

The leading `#` is optional on input and always present on output (hash
routing — see History below). Segments are widget ids, percent-encoded with
`url.PathEscape`; `nav.Parse` decodes them into a `Target{Page, Widget}`.
Extra middle segments are ignored on input — the first names the page, the
last the widget — so a hand-written ancestry URL still resolves.

Ancestry is resolved live at navigation time, never baked into the bookmark:
each ancestor is asked to reveal the child (see Revealer below). A bookmark
that baked in the ancestry would break the moment a designer wraps the widget
in a Card or moves it into a tab. Ids are unique within a page (a host's
reader rejects duplicates), so page + id is enough to find the widget and
ancestry is enough to show it.

`nav.URLOf(w)` and `nav.TargetOf(w)` derive the URL from the live tree via
the router's page host. A widget not under any page has no URL (`"", false`),
never a made-up one.

## The router

`nav.Router` navigates a `PageHost` between URLs:

```go
type PageHost interface {
    PageCount() int
    PageAt(i int) core.Widget
    Active() int
    Select(i int)
    SubscribePageChanged(fn func(int)) func()
}
```

A host `AppShell` (the [AppShell](widgets/containers/app-shell/index.md) widget, `inputs.AppShell`) satisfies this with no adapter.

- `Go(url)` selects the page, finds the widget within it with
  `core.FindByID` (which already walks `AllChildren`, so inactive tabs are
  searched), reveals it, focuses it when it accepts focus, and pushes
  history. With only a page it selects the page. An unknown page or widget
  returns an error and changes nothing — it never selects a "closest" page.
- `Current()` is the URL of the active page (or the last revealed widget on
  it). Page changes made by the person (shell clicks) flow in through
  `SubscribePageChanged` and are pushed to history too, so a bookmark of a
  page needs no widget.
- `Back()` / `Forward()` travel the router's own stack — also what the
  browser's Back lands on, via history arrivals.
- `Changed` (`core.Publisher[string]`) publishes once per navigation, never
  on a no-op.
- `Restore()` reads the browser history once at startup and goes there.
- `Showing(w, url)` says that `w` now shows what `url` names (a row picked in
  a list), so a refresh or a bookmark finds it again. It pushes history but
  selects no page and runs no route handler. The router remembers it per page:
  raising that page later goes to `url` instead of the bare page. An empty
  `url` clears it. Pages call the package-level `nav.Showing`.
- `HandleRoute(name, fn)` registers a route whose `name` is a first path segment.
  `fn` receives the remaining segments, percent-decoded, and returns an error to
  abort the navigation. Page changes and `Showing` calls made while `fn` runs
  add no history entries: the route is one navigation. It returns a function that removes the route. A route
  wins over a page with the same id.

No reflection, no global widget registry: the page host and `FindByID` are
the lookup.

The app-wide instance lives behind `SetDefault` / `Default`. Widgets navigate
with `Go` (which returns `ErrNoRouter` when no router is installed) and
`Open`: an app URL (leading `#/` or `/`) goes to `Go`, anything else opens in
the browser via `browser.OpenURL`. `inputs.Link` routes through `Open`, so a
link to `#/tickets` navigates in-app and one to `https://…` still opens the
browser. `browser.OpenURL` only ever calls an installed `browser.SetOpener`
opener with an `http`, `https` or `mailto` URL — every other scheme (`file:`,
`data:`, a bare path, a UNC path, any application protocol) is refused with
`browser.ErrSchemeNotAllowed` before the opener sees it.

## Revealer

```go
type Revealer interface{ RevealChild(child Widget) bool }
```

`core.Revealer` is implemented by a container that must change its own state
for a child to be seen. `nav.Reveal` walks `core.Path(w)` from the outermost
ancestor down and calls each implementing ancestor with the next widget on
the path:

- **TabView** selects the tab whose page contains the child.
- **StackedWidget** shows that page.
- **Accordion** expands the section.
- **Drawer** opens when temporary.
- **Container** scrolls (`ScrollTo`) so the child's bounds fall inside the
  viewport — the scroll-into-view leg of navigation.

A container that shows every child it holds does not implement it. Each
implementation publishes whatever it already publishes for that state change
(a tab select fires the tab's own signal) — revealing is not a silent path.
`core.Path`, `core.PathIDs`, `core.PageOf`, and `core.RootOf` are the tree-walking
primitives underneath; see [The core widget model](core-widget-model.md).

## History

```go
type History interface {
    Current() string
    Push(url string)
    Replace(url string)
    OnChange(fn func(url string)) func()
}
```

`browser/history.go` holds the interface, the setter, and the nil-safe
accessors; `browser/history_js.go` (`//go:build js`) implements it on
`location.hash` and the `hashchange` event, installed in `init()` so every
wasm app gets it with no host code. The desktop build sets no History;
`Back`/`Forward` work from the router's own stack.

The router wires both ways: `Go` pushes, while a `Restore` or an `OnChange`
arrival replaces (so Back does not loop), and arrivals navigate without
pushing. `Current()` returns `""` for a fragment that is not a route, so the
sign-in token (`#token=…`, stripped before the first frame) never collides
with a route (`#/...`).

## What a host must do

1. Build a shell satisfying `PageHost` (`PageCount` / `PageAt` / `Active` /
   `Select` / `SubscribePageChanged`).
2. Install the router: `nav.SetDefault(nav.New(shell))`.
3. Call `Restore()` after the first layout, so a bookmarked route lands on
   startup.
4. On wasm, nothing else: the `location.hash` history installs itself. On
   desktop, optionally wire `browser.SetOpener` so external links open. The
   opener is only ever called with an `http`, `https` or `mailto` URL; any
   other scheme is refused by `browser.OpenURL` with `ErrSchemeNotAllowed`.

## Links in documents

An editor resolves links by `core.ClassifyLink`. An app URL (`#/…`) — an href
whose fragment starts with `/` — is published to the editor's
`SubscribeLinkActivated` subscribers as `core.LinkApp` and then opened with
`nav.Open`, the way `inputs.Link` does; it never scrolls. A `#fragment` that
does not start with `/` is an in-document anchor: it never leaves the editor
and scrolls to the heading the fragment names, and is not published.

Every other target is classified by `core.ClassifyLink` and published to
`SubscribeLinkActivated` subscribers, which resolve it (external → browser,
internal slug / custom scheme → app).

The fragment is matched against heading slugs produced by one rule, GitHub's:
lower-case the heading text, keep Unicode letters, Unicode digits, `-` and
`_`, turn each space into `-`, drop every other character. The same rule
slugs a fragment, so an anchor written for GitHub matches here. Repeated
heading text is numbered in document order: the first "Notes" keeps `notes`,
the second gets `notes-1`, the third `notes-2`; a number some other heading
has already is passed over, so no two headings share an anchor. The search covers every
heading in the document tree, at any depth — inside block quotes and list
items included.

The rule is package `anchors`: `Slug` for one text and `Namer` for the headings
of a document in order. It imports only the standard library, so a server that
checks links, or an index that makes them, uses the same one. `Headings(doc)` in
`editors` lists a document's headings with their anchors.

A host that loads a page with `Reload` (or `SetSource`) and wants to land on
one of its sections calls `ScrollToAnchor(fragment)` after the load; the
fragment may carry the leading `#` and is percent-decoded, and the call
reports whether a heading matched. Called before the editor's next `Layout` —
while the layout cache is still empty — the request is remembered and
applied by that layout, once; a further `Reload` or `SetSource` drops it,
because it named the old document.

## See also

- [The core widget model](core-widget-model.md) — `Path`, `PageOf`, and the
  `Revealer` contract.
- [Signals & pub/sub](signals-and-pubsub.md) — the `Publisher` contract
  behind `Changed` and the per-widget signals reveal fires.
- [Containers](widgets/containers/index.md) — the widgets that implement
  `Revealer`.
