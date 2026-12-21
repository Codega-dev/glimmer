# Number format

`numfmt.Format` is one structured description of how a number is written, so
charts, data frames and garnish's value sinks share the same rules instead of
each keeping its own compact or grouped formatting.

```go
type Format struct {
	Kind         Kind
	Decimals     int
	FromFraction bool
}
```

It is pure data: a negative `Decimals` reads as 0, and `FromFraction`
multiplies by 100 before a percent is written (it is ignored by the other
kinds).

## Kinds

| Kind | Written as |
| --- | --- |
| `KindAuto` | the caller's own unit-based formatting; `numfmt` treats it like `KindNumber` |
| `KindNumber` | a plain number |
| `KindCurrency` | `$` after the sign |
| `KindPercent` | `%` after the number |

`Kind.String` and `ParseKind` convert between a kind and its name (`""`,
`"number"`, `"currency"`, `"percent"`); any other string parses as
`KindAuto`.

## Full versus Compact

`Full` is the grouped, exact form for labels, readouts and value sinks:
`12,500`, `$12.50`, `95%`, `-$45`, `1.0e+15`.

`Compact` is the short form for axis ticks: below a thousand it equals `Full`
(`950`, `0.5`); above it the value is scaled and suffixed `k`, `M`, `B` or `T`
with one decimal and a trailing `.0` trimmed (`$12.5k`, `1.2M`, `1k`). The
suffix is chosen after rounding, so `999950` reads `1M`, never `1000k`; and
because `Decimals` is ignored under a suffix, two nearby values can share a
label (`1050` and `1100` both read `1.1k`) — a caller that needs distinct
labels checks for that. Past `T` the value falls back to exponent notation
(`1.0e+15`), as do both forms above `1e15`. NaN and ±Inf read `—`.

## Owner decision (2026-12-16)

Only US-style separators (`,` every three digits) and USD (`$`) are supported.
There is no currency-code field: `Format` describes USD, and another currency
would need a new decision.
