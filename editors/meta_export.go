package editors

// MetaExportTarget is a file format that carries document metadata.
type MetaExportTarget uint8

// The MetaExportTarget values. HTML has no target until an exporter exists.
const (
	MetaExportDocx MetaExportTarget = iota
	MetaExportPDF
)

// MetaExported is what MetaExport decided leaves with a document. Standard
// holds the values that go to a format's own fields; Custom holds the rest,
// in source order, for formats that carry custom properties.
type MetaExported struct {
	Standard map[MetaStandard]MetaValue
	Custom   []MetaPair
}

// pdfStandards are the only slots a PDF carries: its Title, Author, Subject
// and Keywords.
var pdfStandards = []MetaStandard{MetaTitle, MetaAuthors, MetaDescription, MetaTags}

// MetaExport applies the export policy to meta for target:
//   - a field flagged internal never leaves;
//   - a key supplying a well-known slot goes out as that slot (StandardValue's
//     order decides which key supplies it);
//   - every other key, defined by the schema or not, goes out as a custom
//     property, in docx only;
//   - a PDF carries just title, authors, description and tags.
//
// A nil or invalid Meta exports nothing.
func MetaExport(meta *Meta, schema MetaSchema, target MetaExportTarget) MetaExported {
	out := MetaExported{Standard: map[MetaStandard]MetaValue{}}
	if !meta.Valid() {
		return out
	}
	chosen := map[string]bool{}
	for _, slot := range metaStandards {
		if key, v, ok := standardSource(meta, schema, slot, true); ok {
			chosen[key] = true
			out.Standard[slot] = v
		}
	}
	if target == MetaExportPDF {
		for slot := range out.Standard {
			if !inSlots(pdfStandards, slot) {
				delete(out.Standard, slot)
			}
		}
		return out
	}
	for _, key := range meta.Keys() {
		if chosen[key] {
			continue
		}
		if f, ok := schema.Field(key); ok && f.Export == MetaExportInternal {
			continue
		}
		v, _ := meta.Get(key)
		if f, ok := schema.Field(key); ok && isTextType(f.Type) &&
			(v.Kind == MetaNumber || v.Kind == MetaBool || v.Kind == MetaDate) {
			if lex, ok := meta.Lexeme(key); ok {
				v = MetaValue{Kind: MetaString, Str: lex}
			}
		}
		out.Custom = append(out.Custom, MetaPair{Key: key, Value: v})
	}
	return out
}

func inSlots(list []MetaStandard, s MetaStandard) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
