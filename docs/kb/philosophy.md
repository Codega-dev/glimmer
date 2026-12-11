# Philosophy

glimmer makes a handful of deliberate bets. Understanding them explains why the
framework looks the way it does — why there are fewer widgets than you might expect,
why styling goes through tokens, and why the same code targets both the web and the
desktop.

## A small, stable core

glimmer keeps its public surface area deliberately small. Fewer types, fewer
concepts, fewer ways to do the same thing. A small core is easier to learn, easier to
keep correct, and easier to keep *stable* over time.

The long-term commitment is a **Go 1.0-style compatibility promise**: code you write
against glimmer's public API should keep compiling and behaving as the framework
evolves, the way Go programs from 2012 still build today.

**glimmer is not at 1.0 yet.** Until it gets there, the public API can and will
change between versions. Treat the compatibility promise as the *direction of
travel* — the reason the core stays small and the API is added to cautiously — not as
a guarantee you can rely on today. When 1.0 lands, that changes.

## Web and standalone, from one codebase

glimmer is built to run as a **full replacement for HTML, CSS, and JavaScript** on the
web. You write your entire interface in Go — layout, styling, behavior — and it
compiles to WebAssembly and renders onto a canvas. There is no DOM to manipulate and
no stylesheet to maintain; glimmer owns the pixels.

The *same* program also runs **standalone** as a native desktop application. You are
not choosing a web framework or a desktop framework — you are writing one glimmer app
and deciding where it runs at build time.

This goal drives real constraints. For instance, glimmer avoids runtime reflection in
its public APIs, favoring typed closures and code generation, so apps stay viable
under TinyGo and small WebAssembly builds. When a framework decision seems strict,
the web target is usually the reason.

## Fewer widgets, expressed as variants

Many UI toolkits grow a separate type for every visual treatment — a `FilledButton`,
an `OutlinedButton`, a `TextButton`, a `TonalButton`. glimmer ships **one** Button and
expresses those treatments as **variants**.

A variant is a named, token-derived style. Learn the Button once and you have every
button; switch a treatment by naming a different variant rather than reaching for a
different type. This keeps the widget catalog small and the mental model flat — and it
means a project can add its *own* variant of a built-in widget without forking it.

The variant vocabulary takes inspiration from Material 3 and MUI — they're a good
reference for *which* variants a widget should offer — but glimmer expresses them
through its own tokens rather than reproducing either pixel-for-pixel.

## Themed by default, overridable everywhere

glimmer ships a coherent default theme built on a vocabulary of **design tokens** —
named colors, spacing, radii, typography, motion, and state-layer values. Widgets
paint with tokens, never with hard-coded colors or dimensions.

Because everything routes through tokens, the theme is **yours to override**. Change a
token's value and every widget that uses it updates. Register a custom variant to
restyle one widget. Swap the whole token set to retheme the entire app — all without
touching widget code. The default theme is a starting point, not a cage.

## Custom widgets are a first-class path

A small built-in catalog is not a closed set. Building your **own** widget — one that
composes glimmer's primitives and participates fully in layout, theming, variants,
input, and focus, exactly like a built-in — is an encouraged, supported path, not a
workaround.

When you write a custom widget the glimmer way (own your size hints, paint with
tokens, compose existing widgets rather than re-implementing them), it behaves like a
native part of the framework and slots into the same tree. See
[Custom widgets](widgets/custom-widgets/index.md) for how.

## See also

- [Introduction](introduction.md) — what glimmer is and what you can build with it.
- [Architecture](architecture.md) — how the core fits together.
- [Variants & styles](variants-and-styles.md) and [Theme & tokens](theme-and-tokens.md)
  — the mechanics behind the theming and variant bets above.
- [Contributing](contributing.md) — the internal rules that keep these promises true,
  for people hacking *on* glimmer.
