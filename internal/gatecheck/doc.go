// Package gatecheck holds source checks shared by glimmer's conformance
// gates and package tests: checks that need to run both over a package
// directory and over the whole repository's parsed sources.
//
// **invariant:** every check reads only the source it is given and reports
// the first finding in sorted file-name order; no check keeps state between
// calls.
package gatecheck
