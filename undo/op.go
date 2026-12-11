package undo

// Op is a single, reversible mutation. Consumers implement Apply on their
// own state (a document, a widget tree, a config). Inverse must be called
// BEFORE Apply on the pre-mutation state so it can capture any data the
// inverse needs (deleted node, prior attribute value, prior text).
//
// **invariant:** Inverse(state) returns an Op which, when Applied to the
// post-Apply state, restores it to the pre-Apply state. History.Apply
// enforces the ordering — Inverse runs first, then Apply.
type Op interface {
	// Apply mutates state in place. Returns an error if the op is no
	// longer valid against the current state (referenced node removed,
	// drift between captured and live state, etc.). On error, History
	// rolls back: it does not push the inverse and returns the error.
	Apply(state any) error

	// Inverse captures whatever the reverse op needs from the
	// pre-mutation state. Called by History.Apply before the forward
	// Apply — it MUST NOT mutate state.
	Inverse(state any) Op

	// Label is the human-readable description of this op for menu /
	// status display ("Delete widget", "Set color"). Optional but
	// useful; consumers that don't need it can return "".
	Label() string
}
