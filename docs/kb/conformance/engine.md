# The conformance scan engine

The `conformance` package is the framework's conformance scan engine: it
walks Go source trees, parses each file once, and hands the parse results to
rules that look for violations of the framework's conventions. It holds no
rules of its own, and nothing is registered at package level — the caller
passes the rules in.

## API

| Symbol | Purpose |
|---|---|
| `Severity` (`Blocking`, `Advisory`) | How a finding weighs against the gate. |
| `Tier` (`Framework`, `Consumer`) | Whose code a file belongs to. |
| `Root` | One directory tree the scan walks. |
| `Finding` | One violation a rule reports. |
| `Config` | The roots, exemptions and enabled rules a scan runs over. |
| `Rule` | One named check: a `Check` function plus the severity to stamp. |
| `Run(cfg, rules)` | Runs each enabled rule in order; returns findings sorted by file, line, rule. |
| `BlockingFindings` | Keeps the findings whose severity is Blocking. |
| `Config.Exempt` | Reports whether a key is exempted for a rule. |
| `Config.RuleEnabled` | Reports whether a rule runs; a nil or absent entry means on. |
| `Config.WithoutExemptions` | A copy of the config carrying no exemptions. |
| `Config.WithoutOneExemption` | A copy of the config with one exemption removed. |
| `StaleExemptions` | The exemption entries that no longer do any work. |
| `RuleScan` | The pseudo-rule that reports walk, read and parse errors. |
| `SourceFile` | One parsed Go file: its `Key` path, source bytes and AST. |
| `WalkFiles` | Walks the roots and hands each file to fn; skips test files, `testdata`, non-`.go` files and review mutants. |
| `LineCheck` | Runs a line matcher over every reached file, honouring exemptions and ignore directives. |
| `ImportsPkg` | The local name a file gives an import path. |
| `IgnoreDirective` | The comment text `conformance:ignore` that suppresses a finding. |
| `IgnoredOnLine` | Reports whether a directive suppresses a rule for a line. |
| `TierForDir` | Framework inside the framework's own module, Consumer everywhere else. |
| `IndexRow` | One row of a rule index table. |
| `ParseRuleIndex` | Parses the rule index table out of a markdown document. |

## Writing a rule

A rule is a `Rule` whose `Check` walks with `WalkFiles` — or uses `LineCheck`
for a purely line-oriented check — skips exempt keys with `Config.Exempt`,
skips lines where `IgnoredOnLine` is true, and stamps each finding's `Rule`
and `Severity` before returning it. Walk, read and parse errors are not the
rule's business: `WalkFiles` reports them itself, as `Blocking` findings
under the `RuleScan` pseudo-rule.

## The ignore directive

A `// conformance:ignore` comment suppresses a finding for the line it sits
on. Two forms name rules:

```go
// conformance:ignore <rule>[, <rule>...] [reason]
// conformance:ignore all [reason]
```

The directive counts when it is a trailing comment on the finding's line, or
a standalone comment ending on the line immediately above. It matches when it
names the rule or `all`, with names separated by commas, spaces, tabs or
colons.

## Running a scan

A consumer joins its own `[]Rule` to the framework's and calls `Run` with the
joined slice, the `Config` naming the roots to walk, the exemptions to honor,
and the rules to enable. `Run` returns the findings sorted by file, then
line, then rule; `BlockingFindings` narrows them to the ones that fail the
gate.

## Status

No rule runs through the engine yet. The root gate tests listed in
[rules.md](rules.md) are unchanged: they still walk the tree themselves.
