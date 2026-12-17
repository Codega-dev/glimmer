package diagram

// Extras carries format-specific facts the model has no field for, keyed by
// namespace ("mermaid", "glimmer", later "dot"). A nil Extras is empty and
// every method accepts it.
//
// Set is copy-on-write: it returns a new Extras and never changes the
// receiver, so a Doc and its clone cannot alias a map by accident.
type Extras map[string]map[string]string

// Get returns the value at ns/key.
func (e Extras) Get(ns, key string) (string, bool) {
	v, ok := e[ns][key]
	return v, ok
}

// Set returns a copy of e with ns/key set to v.
func (e Extras) Set(ns, key, v string) Extras {
	out := e.Clone()
	if out == nil {
		out = Extras{}
	}
	if out[ns] == nil {
		out[ns] = map[string]string{}
	}
	out[ns][key] = v
	return out
}

// Clone deep-copies e; a nil Extras clones to nil.
func (e Extras) Clone() Extras {
	if e == nil {
		return nil
	}
	out := make(Extras, len(e))
	for ns, m := range e {
		c := make(map[string]string, len(m))
		for k, v := range m {
			c[k] = v
		}
		out[ns] = c
	}
	return out
}
