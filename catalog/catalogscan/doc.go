// Package catalogscan reads glimmer's widget catalog statically: it parses the
// catalog.Register calls in a set of packages and reports, for every FieldSpec
// a widget declares, which exported setter method or exported field its Set
// closure writes. Tools that save widgets as Go source (x.SetFoo(v) or
// x.Foo = v) rely on it instead of guessing from method names.
//
// It loads package file lists through go/packages and parses the source with
// go/parser; it never type-checks, imports or runs the packages it reads.
//
// **invariant:** Load never executes the code it reads: a widget's fields are
// derived from its source alone, so the result does not depend on init order
// or on what the reading program links.
// **invariant:** a Field's Set is SetMethod or SetField only when its Set
// closure is one of the recognized forms and the target is exported; every
// other Field is SetUnrecognized with a non-empty Reason.
package catalogscan
