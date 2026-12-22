# Actions

Every application built on glimmer needs named actions that a menu, a
shortcut, a command palette, a chat `/command` and later a voice command can
all fire. glimmer holds only half of that today: `command.Cmd("id")` lets a
saved layout name an action, but glimmer cannot list, label or run one. The
`action` package is the other half: how actions are declared, scoped,
resolved and bound to keys. glimmer owns the mechanism, never a verb — no
action id, label or handler is defined in glimmer.

## What an action is

An `action.Action` declares one named action: its `ID`, `Label`, `Icon` (a
semantic icon name), `Doc` (one line) and `Params`. A `Param` names one
parameter: `Name`, `Label`, `Type` (a `catalog.FieldType`), `Required`,
`Doc`, and `Options` for an enum whose choices are known only at run time.
Only `FieldString`, `FieldBool`, `FieldInt`, `FieldFloat` and `FieldEnum`
are accepted; declaring any other type is an error.

Values for one run travel in an `action.Args`: in declaration order and by
name, with typed readers (`String`, `Bool`, `Int`, `Float`) and a positional
reader (`At`) for a handler bound by fallback. `ParseArgs(a, text)` builds
one from a typed command line: values bind to parameters in order, a quoted
value may contain spaces, the last string parameter takes the rest of the
line, and a missing required value or an unparsable number is an error
naming the parameter.

A run returns a `Result` (`Message`, the one line a surface may show).
A `Handler` runs it: `Run func(ctx, args) (Result, error)` plus `Enabled
func() bool` (nil means enabled).

## Declaring

An application owns one registry via `action.New()`; there is no
package-level registry. `Declare(a)` records an action. An id is declared
once: a second declaration of the same id is an error. Declaration order
never changes behaviour.

## Scopes and resolution

`Handle(scope, id, h)` binds a handler at a widget; a nil scope binds
application-wide. Binding an undeclared id is an error (the second return
from `Handle`). It returns a remove func that unbinds the handler.

`Resolve(from, id)` walks from `from` up `Parent()`: at each widget it tries
the bound handler, then that scope's fallback; after the root it tries
application-wide handlers, then application-wide fallbacks. A handler whose
`Enabled` returns false is skipped and the walk continues. `Run(ctx, from,
id, args)` resolves and runs; an unresolved id is an `UnresolvedError`.
`Available(from)` returns the declared actions that an enabled bound handler
answers from `from`, in declaration order, as copies. Fallbacks are not
counted: a fallback answers ids that have no bound handler, so its presence
does not make a declared action available.

`HandleFallback(scope, fn)` answers ids that have no bound handler at that
scope, declared or not: `fn(ctx, id, args) (Result, bool, error)` reports
handled=false to decline so resolution keeps walking. This is how a host
forwards unknown ids. Fallbacks at one scope run in registration order.

`SubscribeChanged(fn)` fires when a declaration, handler, fallback, seal or
binding is added or removed.

## Sealing and why it exists

A plugin view or a saved view is a glimmer file from outside the
application. It must not be able to fire an application action by naming it.
`Seal(scope)` stops resolution at its edge: resolution that starts at or
below a sealed scope never continues above it and never reaches
application-wide handlers. The sealed scope's own handler and fallback
still resolve. Sealing returns a remove func that lifts the seal.

## Parameters

Parameters are optional and declared as data, with no reflection. A menu
item usually needs none; a chat `/command` and a model tool pass arguments
through `Args` or `ParseArgs`. The last-string-takes-the-rest rule is what
lets a command line end in free text.

## Bindings

A `Chord` (`Key core.Key`, `Mods core.Modifiers`) names one shortcut;
`String()` gives display text such as `Ctrl+Shift+S`. A chord may use
`core.ModPrimary` to mean the platform's primary key — Cmd on a Mac, Ctrl
elsewhere — while an exact chord wins over a `ModPrimary` match. `Bind(c, id)`
maps one chord to one action id (rebinding replaces), `Unbind(c)` drops it,
`ChordFor(id)` reads it back, `Bound(key, mods)` reports whether a chord is
bound whether or not its action would run now, and `HandleKey(ev, from)` runs
the bound action with no arguments when it resolves from `from` and has no
required parameter, reporting whether it did.

A key-run action that fails is not dropped: `HandleKey` still reports the key
handled (true), and the error is published once as a `Failure` (`ID string`,
`Err error`) to every `SubscribeFailed(fn)` subscriber. `SubscribeFailed`
returns an unsubscribe func, and a nil `fn` returns a no-op func. Failures are
published on the UI goroutine, exactly once per failed key-run action;
`Run` does not publish them, because its callers already receive the error.
This is a `core.Publisher` broadcast point like `SubscribeChanged`, not a
stored callback field.

## Display

`Chord.String()` is `core.ChordText(c.Key, c.Mods)`, so a chord reads the way
the platform's own keyboard reads: on macOS the modifiers are written as
symbols in ⌃⌥⇧⌘ order with no separators (⇧⌘S), and elsewhere as words joined
with `+` (`Ctrl+Shift+S`). The text follows `core.CurrentPlatform()`, so menus
opened with `SetActions` and the command palette's chord hints show the same
spelling the shortcut actually fires on — glimmer holds no table of its own.
A `core.ModPrimary` binding is spelled with the platform's primary key, never
with both spellings side by side.

## Threading

The registry is used on the UI goroutine only. `Run` is called there and
must not block; a handler that starts slow work returns at once.

## The split

glimmer owns how actions are declared, scoped, resolved and bound to keys.
It never owns a verb: no action id, label or handler is defined in glimmer.
A host usually sets its `command` resolver to run through its
`action.Registry`, so a saved layout's `command.Cmd("id")` dispatches to
the scoped action of the same id.

## Surfaces

One declaration feeds three surfaces, so an action's menu label, palette
row and shortcut never drift apart:

- **Menus.** `menus.MenuItem` can name an `ActionID` instead of a literal
  label and closure. `inputs.Menu.SetActions(reg)` resolves each action item
  at open time from the anchor widget (the focused widget for a
  `Show`-at-point open): resolved rows show the action's label and icon with
  the chord text as detail and run through the registry when picked;
  unresolved rows and actions needing a required parameter are omitted;
  explicit item fields win; stray separators collapse. `MenuBar`,
  `Button.Menu` and `Toolbar` forward one registry to the menus they own.
- **Command palette.** `inputs.ActionPaletteItems(reg, from)` returns one
  `PaletteItem` per available argument-free action — label from the action,
  hint from the chord, in declaration order. The palette itself stays dumb:
  it takes whatever items it is given.
- **Shortcuts.** `dispatch.SetActions(reg)` fires a bound chord on an
  unhandled key-down from the focused widget or the root. A widget that
  handles the key wins; repeats never fire.

Every surface hides what cannot run: no dead controls. A disabled handler
resolves past (or drops the row), a required parameter drops the menu and
palette rows and blocks the chord, and a sealed scope hides
application-wide actions from menus and palettes opened inside it.

## See also

- [Signals and pub/sub](signals-and-pubsub.md) — typed broadcast points;
  actions use `SubscribeChanged` and `SubscribeFailed`, not stored callback
  fields.
- [Architecture](architecture.md) — where the action registry sits.
