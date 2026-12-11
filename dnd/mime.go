package dnd

import "strings"

// mimeMatch reports whether an accepted type pattern matches a concrete
// payload type: equal bases, and every pattern parameter present and
// equal in the concrete type — web MIME semantics (type/subtype plus
// constraints). Extra concrete parameters are ignored, so patterns stay
// valid as payloads gain metadata, and a bare pattern ("application/x-foo")
// matches any parameterization of its base. Malformed segments (no '=')
// constrain nothing; existing paramless callers behave exactly as under
// the old equality check.
//
// Instance-scoped drops use this instead of host hooks: a drop target
// lists its own identity in its accepted patterns
// ("...;state=<own-id>") and a payload carries its origin the same way.
// Same-state matching then falls out of the type system — wrong-instance
// targets never even highlight, and no per-pair callback exists to write.
func mimeMatch(pattern, concrete string) bool {
	pBase, pParams := splitMime(pattern)
	cBase, cParams := splitMime(concrete)
	if pBase != cBase {
		return false
	}
	for k, v := range pParams {
		cv, ok := cParams[k]
		if !ok || cv != v {
			return false
		}
	}
	return true
}

// splitMime splits "base;k=v;k2=v2" into its base and parameter map.
// Malformed segments are dropped (never matched — see mimeMatch).
func splitMime(s string) (string, map[string]string) {
	parts := strings.Split(s, ";")
	base := strings.TrimSpace(parts[0])
	params := map[string]string{}
	for _, p := range parts[1:] {
		k, v, ok := strings.Cut(p, "=")
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if !ok || k == "" {
			continue
		}
		params[k] = v
	}
	return base, params
}
