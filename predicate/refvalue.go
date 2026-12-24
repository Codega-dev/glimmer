package predicate

// RefValue builds a comparison value that means "the current value of ref,
// read through the same Resolver": Val holding the JSON object
// {"ref": "<ref>"}. It is one more shape of Val, beside literals and the
// driven shape {"widget","field"[,"column"]} that inputs.ValueSource writes
// and a host lowers before evaluation.
func RefValue(ref string) any {
	return map[string]any{"ref": ref}
}

// ValueRef reads a Val as a ref value, returning the referenced ref. It is
// false for any other shape — including the driven shape with widget and
// field keys — and for an empty ref. It works on a value that came through
// Decode (a map[string]any).
func ValueRef(v any) (string, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		return "", false
	}
	ref, ok := m["ref"].(string)
	if !ok || ref == "" || len(m) != 1 {
		return "", false
	}
	return ref, true
}

// isRefVal reports whether v is a ref value.
func isRefVal(v any) bool {
	_, ok := ValueRef(v)
	return ok
}
