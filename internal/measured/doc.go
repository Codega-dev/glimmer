// Package measured lets a container give again what it measured before.
//
// One layout pass asks the same subtree for its size many times: every container
// measures its children in Measure and again in Layout, so a widget is measured once
// for each level above it, and a row measures each child at the offered width and at
// the granted one. A Memo answers a question it has already answered.
//
// **invariant:** a Memo gives an answer again only until Forget is called, and core
// calls it on every invalidation that may alter a size, so a container measures the
// same with a Memo as without one.
package measured
