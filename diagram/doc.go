// Package diagram is glimmer's format-neutral model of a diagram, plus the
// codec contract that maps text to and from it.
//
// The model holds meaning, not syntax. A codec (Mermaid first, others later)
// parses text into a [Doc] and writes a [Doc] back; a view draws a [Doc]. No
// field of the model names a text format: a fact only one format has travels in
// [Extras] under that format's namespace, or in the codec's [Source] map.
//
// Why a model at all: the editor must write a diagram back without disturbing
// text the author did not touch, and must not lose what it cannot yet draw.
// So the model keeps unread statements as [RawStatement]s and keeps, beside
// the model, a [Source] that covers the parsed text without gaps.
//
// **invariant:** exactly one payload pointer of a Doc (Graph, Sequence, Pie,
// XY, Sankey, Gantt) is non-nil, chosen by Kind; Doc.Validate reports a mismatch.
// **invariant:** Source.Stmts cover Source.Text contiguously with no gap or
// overlap; Source.Check asserts it, and byte-for-byte writing depends on it.
// **invariant:** Doc.Clone shares no mutable memory with its receiver.
// **invariant:** a colour parsed from content is held as a theme.ColorValue
// literal built from data; this package declares no constant colour.
// **invariant:** the chart payloads (Pie, XYChart, Sankey) hold what a text wrote, a number
// beside the text it was written as; what a renderer derives (an XY chart's missing ranges and
// x values) comes from XYChart.Resolve and is never stored in the written fields.
// **invariant:** the codec registry hands out copies; writing through what
// All returns never changes the registry.
package diagram
