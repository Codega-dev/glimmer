package predicate

// OptionStatus names whether a ref has a live value list behind it. It
// decides what the value editor offers, never what the predicate means:
// every status edits and stores the same leaf.
type OptionStatus int

const (
	// OptionAbsent means the source carries no list for the ref: the
	// field's static Options apply, else free text. A nil source reads
	// as Absent for every ref.
	OptionAbsent OptionStatus = iota
	// OptionWarming means a fetch is in flight: free text (or the static
	// Options) until Poll reports the ref ready.
	OptionWarming
	// OptionReady means Options carries the ref's list.
	OptionReady
	// OptionOverflow means too many values to list: free text, so a
	// high-cardinality column never becomes an unusable thousand-row
	// dropdown.
	OptionOverflow
)

// OptionSource is a live value list behind one predicate namespace: the
// distinct values of a column, a related table's rows, or any other set
// that arrives after the editor is built. The widget layer owns when to
// ask; the host owns how the answers are fetched.
//
// The split keeps the framework free of consumer concepts: glimmer sees
// only Option values with labels, while the fetch (GraphQL, cache, caps)
// lives in the implementation beside the data it reads.
//
// **invariant:** Options never blocks and never performs I/O; it reports
// the latest fetched list (or Warming while one is in flight).
// **invariant:** every ref whose list changed since the last Poll call is
// named by Poll exactly once; Poll is safe to call from the UI goroutine.
type OptionSource interface {
	// Options reports the live list for ref and its status. Absent,
	// Warming and Overflow all mean "no list": the editor falls back to
	// the field's static Options, else free text.
	Options(ref string) ([]Option, OptionStatus)
	// Poll drains the refs whose list changed since the last Poll. The
	// host pumps it from its frame/update hook and refreshes its editors;
	// editors also converge lazily, since every rebuild re-reads Options.
	Poll() []string
}
