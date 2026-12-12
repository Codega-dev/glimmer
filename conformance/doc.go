// Package conformance is the framework's conformance scan engine: it walks Go
// source trees, parses each file once, and hands the parse results to rules
// that look for violations of the framework's conventions.
//
// Rules are passed in by the caller — Run(cfg, rules) runs the rules it is
// given — and nothing is registered at package level. A consumer joins its own
// rules to the framework's and calls Run.
//
// **invariant:** every Finding carries a non-empty Rule and the File it is
// about, and Run returns findings sorted by file, line, rule.
package conformance
