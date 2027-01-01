# Menus

Menus in glimmer are split across two packages, which is worth getting straight
before you wire one up:

- **`menus`** is a dependency-light home for the *data* type only —
  `MenuItem`, the type widgets across glimmer populate. It deliberately holds no
  widget.
- **`inputs`** owns the *widgets* — `Menu` and `MenuBar` — built on
  `display.Popover` + the `List` row body, living on the hit-tested popup layer.

So you describe menu contents with `menus.MenuItem` and show them with
`inputs.Menu`. For the whole catalog see the [Widget reference](index.md); for the
framework overview see [../index.md](../index.md).

---

### MenuItem

One row in a menu — pure data (`menus`).

```go
menus.MenuItem{Label: "Rename", IconName: theme.IconEdit, OnClick: rename}
```

Fields: `Label` (an **empty label renders as a separator**), `OnClick`,
`Disabled` (greys the row and skips `OnClick`), `IconName` (an optional
leading Material Symbols icon), `Detail` (an optional quiet second line under
the label) and `Initials` (an optional leading Avatar with those initials;
`IconName` wins when both are set).

`ActionID` names an action in the `action.Registry` the owning menu was
given (see `Menu.SetActions` below). A literal `Label` with `OnClick` keeps
working exactly as before — `ActionID` is only read when the menu has a
registry.

**Variants:** none — it's a struct. This same type populates `Button.Menu`, Tree
column menus, the file-explorer context menu, editor/toolbar overflow menus, and
a host's canvas context menus.

### Menu

A popup list of `MenuItem`s hosted in a `display.Popover` on the popup layer
(`inputs`). `NewMenu(id, items)`. Items render as List rows — label,
leading icon, disabled dimming, blank-label separators — with row hover,
single-click activation, and scrolling from the List, and anchoring / flip /
click-outside-dismiss from the Popover.

**Variants:** none. `Dense` shrinks the row height (MUI dense MenuList); set it
before showing.

**Use when:** any dropdown or **context menu**. Two ways to open it:

- `ShowAnchored(widget)` — drops the menu beneath an anchor widget (the
  dropdown / menu-button pattern). `Button.Menu` does this for you.
- `Show(point)` — opens at a screen point (the right-click context-menu pattern).

`Hide` closes it; click-outside dismisses automatically. A press on the button
that opened it with `ShowAnchored` closes it too, and the click of that press does
not open it again: the host calls `ShowAnchored` on every click and need not ask
whether the menu is open. A row with a submenu is no such button: a click on it
leaves its submenu open, whichever was open before. That holds while the click is being handled; a host that
opens its menu later, after an answer from elsewhere, has to decide by itself. There is no separate
"context menu" type — a context menu is just a `Menu` opened at the cursor with
`Show`.

### Action rows

`SetActions(reg)` makes the menu a view of the registry: each time it opens,
an item with an `ActionID` resolves from the anchor widget it was opened for
(the focused widget for a `Show`-at-point open). A resolved item shows the
action's `Label` and `Icon`, shows the bound chord's text in the detail
position when one exists, and runs the action through the registry when
picked. An item whose action does not resolve from there — or whose action
needs a required parameter — is omitted, and separators left dangling first,
last or doubled by omissions collapse away (a sealed scope hides
application-wide actions here too). An explicit `Label`, `IconName` or
`Detail` on the item wins over the action's. `MenuBar`, `Button.Menu` and
`Toolbar` each forward one registry to the menus they own with their own
`SetActions`, so a whole bar can name actions.

### MenuBar

A horizontal strip of top-level menu titles; clicking a title pops up the
corresponding `Menu` beneath it on the popup layer (`inputs`).
`NewMenuBar(id)`, then `Add(title, menu)` per top-level menu.

**Variants:** none.

**Use when:** a classic application menu bar (File / Edit / View …). Each title
owns a `Menu`; `AddChild` also accepts a `*Menu` directly, using its `MenuBarTitle`
as the strip label so the designer's tree-building path works.
