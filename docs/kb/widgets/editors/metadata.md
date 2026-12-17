# Metadata schema, validation and export policy

A host describes the front-matter keys it cares about in a `MetaSchema`, served
as JSON. glimmer reads it to validate a document's metadata and to decide which
keys leave in an export. The rules are data: glimmer knows nothing about the
host's domain, and a key the schema does not define is allowed and passes
through untouched, byte for byte.

## The JSON contract

```json
{
  "fields": [
    {"key": "title", "label": "Title", "type": "text", "required": true,
     "wide": true, "summary": true, "standard": "title"},
    {"key": "weight", "aliases": ["order"], "label": "Position", "type": "number"},
    {"key": "status", "label": "Status", "type": "choice",
     "choices": [{"value": "draft", "label": "Draft"}, {"value": "final", "label": "Final"}]},
    {"key": "collapsed", "label": "Collapsed", "type": "switch", "default_on": true,
     "applies_to": ["folder"], "group": "tree"},
    {"key": "audit", "label": "Audit log", "type": "record", "read_only": true,
     "export": "internal"}
  ]
}
```

Per field:

| JSON | Meaning |
| --- | --- |
| `key`, `aliases` | The key and its other accepted spellings. |
| `label`, `help`, `context_help`, `placeholder` | Text for a form. `context_help` is per page context, such as `folder`. |
| `type` | `text`, `longtext`, `number`, `switch`, `date`, `person`, `tags`, `choice` (needs `choices`), or `record` (read-only, any shape, never type-checked). |
| `required` | The key must be present and not empty. |
| `applies_to` | Page contexts the field applies in; empty means all. A field outside the current contexts is ignored entirely. |
| `group` | A feature group, so a host shows it only where the feature is in use. |
| `read_only`, `yaml_only`, `wide`, `summary`, `default_on`, `invert` | Form presentation hints. |
| `standard` | Maps the key onto a well-known slot. |
| `export` | `"internal"` keeps the key out of every export. |

`ParseMetaSchema` decodes and checks a schema (`MetaSchema.Check`): known types,
choices present, known slots, no key or alias used twice.

## Well-known keys

glimmer understands eight slots: `title`, `description`, `language`, `authors`,
`created`, `modified`, `tags`, `version` (`MetaTitle` and the rest). A host maps
its own key onto a slot with `standard`. `StandardValue(meta, schema, slot)`
reads the claiming field under its key or any alias first, then the slot's own
key. `authors` and `tags` accept a list or a string split on `,` and `;`.

## Validation

`editor.AddValidator(editors.MetaValidator(schema, contexts...))` reports:

- invalid YAML, as one whole-file error with the parser's message and no
  "required" findings on top;
- a required key that is missing or empty;
- a wrong type, or a choice outside its options;
- a key that differs from a defined key or alias only by letter case (`Order`
  for `order`): a warning with a quick fix that renames it in one undoable edit.

Every finding has `Source == MetaDiagnosticSource` and either `MetaKey` (the
schema's key) or `WholeFile`, with a zero `Range`. `Diagnostic.InBody()` is
false for these: they are never painted, never marked in the gutter, never
found by `DiagnosticsAt` and never a `JumpToDiagnostic` target. They belong to
the metadata panel and the diagnostics list.

To jump to one, call `editor.ActivateDiagnostic(d)`. For a `MetaKey` finding
it opens a `MetaPanel` bound to the editor and focuses that field's input
(`MetaPanel.FocusField(key)`, also callable directly); in the YAML view the
YAML text takes focus, and in the form a key with no control (YAML only, or
outside the panel's context) moves nothing. Body diagnostics move the caret.
A [DiagnosticsPill](../inputs/diagnostics-pill/index.md) does this for a user:
it lists every finding, metadata and whole-file ones included, and activates the
one that is picked.

## Export policy

`MetaExport(meta, schema, target)` says what leaves with a document:

- a key flagged `internal` never leaves, whatever its slot;
- a key supplying a well-known slot goes out as that slot;
- every other key, defined or unknown, goes out as a custom property in a
  **docx** only;
- a **PDF** carries just `title`, `authors`, `description` and `tags`.

The docx and PDF writers apply this policy; see the Word and printing pages.

### Word properties

`DocxFlavor` writes the document's `Meta` to `docProps/core.xml` and
`docProps/custom.xml`, registers both in `_rels/.rels` and
`[Content_Types].xml` so Word shows them under File > Properties, and reads
them back on open. A host's schema goes in `DocxFlavor.MetaSchema`; nil is the
default policy. With no `Meta` the archive is exactly what it was.

| Meta | Word |
| --- | --- |
| title | `dc:title` |
| description | `dc:subject` and `dc:description` (Comments); on read `dc:description` wins |
| authors (the key whose schema field has `standard: authors`) | `dc:creator`, joined with `; ` |
| tags | `cp:keywords`, joined with `, ` |
| version | `cp:version` |
| language | `dc:language` |
| created, modified | `dcterms:created`, `dcterms:modified` (W3CDTF) |
| any other exported key | a custom property |

Custom properties are typed where Word allows: text `lpwstr`, whole numbers
`i4` (else `r8`), bool, and date `filetime` (a date-only value is midnight UTC
and reads back date-only). Lists, maps and null have no Word type, so each is
JSON in an `lpwstr`, and the reserved `_glimmer_json` property names those keys:
a plain string that looks like JSON stays a string. A key that fills a text
slot, or a schema field of a text type, goes out as its source text, so
`1.10` stays `1.10`. Word matches names without regard to case, so of two keys
that differ only by case the first is written and the second is dropped
silently. Dates nested inside a list or
map are written as strings and read back as strings.

A single creator reads back as a string, several as a list; keywords always as
a list.

Opening and saving a Word file keeps what glimmer does not model. The original
`core.xml` and `custom.xml` are kept, and a save replaces only the elements
above (and the custom properties it read), copying every other element
(`lastModifiedBy`, `revision`, `category`, `contentStatus`, a `vt:vector`
property) through unchanged.
