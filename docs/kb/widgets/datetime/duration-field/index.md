# DurationField

Part of `datetime` — package overview: [../index.md](../index.md).

Segmented duration input over a chosen set of units. `NewDurationField(id, units...)`.

**Variants:** [`Field`](field.md) â€” one numeric input per unit, side by side (the
resting look). The units are fixed at construction (`units...`) and each is its
own `NumberInput`, so the variant pins nothing; it names the form and anchors
descendant styling.

**Catalog fields:** `Value`; features `Units`.

**Use when:** entering an elapsed duration (e.g. timeouts, run lengths).
