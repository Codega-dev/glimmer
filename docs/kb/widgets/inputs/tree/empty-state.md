# Tree — Empty state

What an empty Tree shows in its body, and when.

Widget overview: [index.md](index.md).

## Empty state

An empty Tree can fill its body with an
[EmptyState](../../display/empty-state/index.md) — icon, bold title, muted
hint and one Filled action — instead of a blank body. Four data Fields
configure it: `EmptyIcon` (default `inbox`; empty hides the icon),
`EmptyTitle`, `EmptyHint` (empty hides it) and `EmptyAction` (the button's
label, with an add icon; empty hides it). Clicking the button publishes the
catalog signal `EmptyAction` (`SubscribeEmptyAction(func()) func()`).

It shows only while all of these hold:

- `EmptyTitle` is set (nothing shows otherwise);
- the Tree lists zero rows;
- loading is finished: a static Tree's root has no children, a bound
  source's root level is complete (every page answered) and empty;
- no column rule is active — a filter that matches nothing is not empty
  data, so that body stays blank;
- no insert draft is open.

It is centred in the body viewport (below the header and any top band,
above the bottom bands): a body taller than the block splits the free space
equally above and below it; a content-sized Tree grows so its body is
exactly the block's height (and at least the block's width), so the whole
block shows. The header and the top band still paint. While shown it is
one of the Tree's `Children()`, so its button is clickable and focusable;
otherwise it is not, and `AllChildren()` always lists it once built. The
`tree-empty-state` scene shows the Issue / Owner / Status table empty.
