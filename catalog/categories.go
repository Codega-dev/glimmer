package catalog

// Well-known category strings used by shipped widget registrations.
// Categories remain free-form — consumer registrations may invent new ones
// (e.g. the host registers "widgets" and "pages") — but host surfaces
// that hard-code group names should import these constants so a rename here
// ripples through callers.
const (
	// CategoryCustom is the suggested category for consumer-registered
	// widgets defined outside glimmer (e.g. project widgets emitted by a
	// downstream codegen step).
	CategoryCustom = "Custom"
)
