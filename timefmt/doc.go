// Package timefmt reads and renders timestamps in one place, so a date
// parses the same way — and reads as the same instant — wherever it is
// compared or shown: data's column inference and predicate's
// before/after operators both call ParseTime, and the Tree's default
// cells both detect (Detect) and render (Auto) through it.
//
// **invariant:** the package imports only the standard library. predicate
// is evaluated server-side (omni's workflow guards), so anything it depends
// on must not pull in glimmer's widget, render or font stack.
// **invariant:** the only package state is the active locale
// ([SetActiveLocale]); every other entry point is a pure function of its
// arguments, except Detect, which reads time.Local for zone-less forms.
package timefmt
