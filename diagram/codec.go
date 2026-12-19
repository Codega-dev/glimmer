package diagram

import (
	"fmt"
	"sort"
	"sync"
)

// Codec maps one text format to and from [Doc].
//
// Parse never fails: a header the codec cannot place gives KindUnsupported and
// a statement it cannot read becomes a [RawStatement]. Write's contract:
//
//  1. An untouched document: Write(Parse(s)) == s for every string, byte for
//     byte, invalid content, CRLF, tabs and a missing final newline included.
//  2. A statement none of whose Refs changed (compared by Elem and Part
//     between the Doc and Source.Orig) is copied byte for byte.
//  3. A statement with a changed ref is re-emitted canonically, keeping its
//     indentation and terminator. A facet declared by several statements is
//     re-emitted in the one that set its final value.
//  4. An element removed from the model drops out of every statement that
//     mentioned it; a statement left empty is removed with its terminator.
//  5. An element with no statement is written canonically at the end of its
//     group's body, or at the end of the top level.
//  6. A Doc with nil Source, or from another codec, is written canonically.
//
// **invariant:** Parse is total: it returns a non-nil Doc for every input.
// **invariant:** Name is unique among registered codecs and stable for a process.
// **invariant:** Capabilities returns a value the caller may modify freely.
type Codec interface {
	Name() string
	// Sniff reports whether the text looks like this format; it is a cheap
	// guess, not a validation.
	Sniff(src string) bool
	Parse(src string) *Doc
	Write(d *Doc) string
	Capabilities() Capabilities
}

// PositionStore says how a codec keeps manual node positions.
type PositionStore int

// Position stores.
const (
	// PositionsNone means the format cannot hold positions; they are dropped.
	PositionsNone PositionStore = iota
	// PositionsComment keeps them in a comment the format ignores.
	PositionsComment
	// PositionsNative keeps them in a native attribute of the format.
	PositionsNative
)

// Capabilities describes what a codec can do.
type Capabilities struct {
	Kinds     []Kind
	Positions PositionStore
	// Edits is true when Write re-emits edited statements rather than only
	// round-tripping.
	Edits bool
}

var (
	regMu  sync.RWMutex
	codecs = map[string]Codec{}
)

// Register adds a codec at init time. It panics on a nil codec, an empty name
// or a duplicate name: those are programming errors found at start-up.
func Register(c Codec) {
	if c == nil {
		panic("diagram: Register of nil Codec")
	}
	name := c.Name()
	if name == "" {
		panic("diagram: Register of Codec with empty name")
	}
	regMu.Lock()
	defer regMu.Unlock()
	if _, dup := codecs[name]; dup {
		panic(fmt.Sprintf("diagram: codec %q registered twice", name))
	}
	codecs[name] = c
}

// Lookup returns the codec registered under name.
func Lookup(name string) (Codec, bool) {
	regMu.RLock()
	defer regMu.RUnlock()
	c, ok := codecs[name]
	return c, ok
}

// All returns every registered codec sorted by name. The slice is the
// caller's: changing it does not change the registry.
func All() []Codec {
	regMu.RLock()
	defer regMu.RUnlock()
	out := make([]Codec, 0, len(codecs))
	for _, c := range codecs {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}
