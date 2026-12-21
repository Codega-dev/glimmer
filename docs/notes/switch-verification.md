# Switch variant — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image.

## switch-off

![switch-off](../shots/switch-off.png)

**Config:** Switch group with the Off segment selected.

**Expect:** A pill track with a Primary hairline; the Off segment carries the thumb (white pill), On paints a dim label on the bare track.

## switch-on

![switch-on](../shots/switch-on.png)

**Config:** Switch group with the On segment selected.

**Expect:** A pill track with a Primary hairline; the On segment carries the thumb (white pill), Off paints a dim label on the bare track.

## switch-none

![switch-none](../shots/switch-none.png)

**Config:** Switch group at rest with no selection (the AllowNone state).

**Expect:** A pill track with a Primary hairline and no thumb — both segments paint dim labels on the bare track.

## switch-disabled

![switch-disabled](../shots/switch-disabled.png)

**Config:** Switch group with On selected and the whole rail disabled.

**Expect:** Same pill track and thumb as switch-on but everything paints dimmed, including the Primary hairline; no interaction cue.

