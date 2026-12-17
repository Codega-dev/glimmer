// Package numfmt renders a number in one structured format, so a value reads
// the same wherever it is shown: charts' axis ticks and tooltips, data frames
// and garnish's value sinks all describe their output with a [Format] instead
// of each keeping its own compact or grouped rules.
//
// **invariant:** the package imports only the standard library.
// **invariant:** every function is a pure function of its arguments; there is
// no package state.
package numfmt
