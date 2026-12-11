// Package all links every widget-shots scene package, so importing it (blank)
// fills the scenes registry. Consumers that look scenes up by name — the
// host's bug review, the sweep tests — import this; the scenes package
// itself cannot, because it must not import anything under cmd/.
//
// **invariant:** this package lists every cmd/widget-shots/*shots package; a
// shot package missing here is a family of scenes that Lookup cannot find.
package all
