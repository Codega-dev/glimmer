# ColorWheel

Part of `inputs` — package overview: [../index.md](../index.md).

The standalone HSL selection surface — a full 360° hue ring around a
saturation/lightness triangle. No alpha track, no text fields.

The ring maps angle to hue (red at twelve o'clock, increasing clockwise), so all
360° are addressable at a uniform angular scale. The triangle is equilateral and
fixed — it does not rotate with hue, so changing hue leaves the S/L handle where
the user put it. Its corners are the pure hue (top), white (bottom-right) and
black (bottom-left); a point's barycentric weights mix the three, which makes
every tint, shade and the whole neutral axis reachable as a distinct point.

**Variants:** none. Subscribe via `SubscribeChanged` (RGBA) or `SubscribeHSLAChanged`
(HSLA); seed with `SetColor` / `SetHSLA`.

**Use when:** building a custom colour control — it's the designer building block
the chooser and dialog are made from.

## Variants

- [Default](default.md) - hue ring with saturation and lightness triangle.
