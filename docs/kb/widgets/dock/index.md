# Dock

The `dock` package is a full docking-panel system — the IDE-style
workspace where panels live in tabbed groups, drag between groups, split the
layout, or tear off to float. Four types compose it: **DockArea** (the workspace),
**DockGroup** (a tabbed pane), **DockPanel** (one tab's content), and
**FloatingFrame** (a torn-off window).

For the whole catalog see the [Widget reference](index.md); for the framework
overview see [../index.md](../index.md).

---

- **[DockArea](dock-area/index.md)** — Splitter-based docking area with detachable floating frames. No MUI counterpart — themes that enforce MUI vocabulary group this entry under Other.

### DockGroup

A tabbed pane within a DockArea — one tab per `DockPanel`, the active panel's
content filling the area below the tab strip. `NewDockGroup(id)`.

The group implements the drop-target protocol, so a panel dragged from elsewhere
can be dropped to **merge** (center zone) or **split** the group (the four edge
zones — `DockZone` is `Center` / `Top` / `Right` / `Bottom` / `Left`, or `None`
between drags).

**Variants:** none.

**Use when:** holding a set of related panels as tabs; you rarely construct one
directly — `DockArea.AddPanel` and `Move` create and collapse groups as panels
flow around.

### DockPanel

Wraps a single content widget shown as one tab inside a DockGroup.
`NewDockPanel(id, title, content)`.

Notably, **DockPanel is not itself a Widget** — the `Content` is. The panel is
metadata + identity (ID, title, icon, host group) that the dock tree shuffles
around; keeping it non-Widget avoids an ambiguous "what is the panel's parent"
(it would be both the group's stack and the dock tree). The `ID` is the drag
payload and must be unique within its DockArea so `Move` can find it.

**Variants:** none. `Closable` (default true via the constructor) shows the tab's
"x"; set false for a panel that must always exist (e.g. a fixed Output panel).
`IconName` resolves through the theme at render time.

**Use when:** wrapping a view (an editor, a tree, an output log) so it can live in
the dock.

### FloatingFrame

A draggable, overlay-rendered window holding a single `DockGroup`. Created by
`DockArea.Float` to host a panel the user dragged outside any existing group.
`NewFloatingFrame(id, group)`.

Drawn via the Overlay protocol so it always paints above the main dock tree. The
frame itself isn't a drop target — its inner DockGroup is, so tabs can be dropped
into a floating frame to merge with its panels.

**Variants:** none.

**Use when:** the workspace needs tear-off windows; the DockArea creates these for
you when a drag ends outside the docked tree.

---

**How they compose:** a `DockArea` holds a tree of `Splitter`-separated
`DockGroup`s, each `DockGroup` holds tabbed `DockPanel`s, and any panel can be
torn off into a `FloatingFrame` that overlays the lot. Dragging a panel's tab and
dropping it on a group's center merges it; dropping on an edge splits; dropping in
empty space floats it.

## Observing and persisting the layout

A `DockArea` is observable. `SubscribeLayoutChanged` fires with a
`LayoutSnapshot` after every `Move`, `Float`, `ClosePanel`, finished
splitter-handle or floating-frame drag and `ApplyLayout`; `SubscribePanelClosed` and
`SubscribePanelSelected` fire with the `PanelID`. A `LayoutSnapshot` is a plain
value (a tree of `LayoutNode`s plus `FloatLayout`s) holding panel IDs, split
orientation and ratio, active tabs and float bounds — no widgets — so a host can
serialise it. To restore, add the panels to a fresh area as usual and call
`ApplyLayout(snapshot)`: it rearranges them into the saved tree.
