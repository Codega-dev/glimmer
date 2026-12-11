// Package oksvg is a copy of github.com/srwiley/oksvg at
// v0.0.0-20221011165216-be6e8873101c, used under the BSD 3-Clause licence in
// LICENSE. It exists only so the XML decoder does not link
// golang.org/x/net/html/charset, which keeps every CJK encoding table
// (about 0.78 MB) in a browser binary. charset.go and the CharsetReader line
// in public.go (with its dropped import) are the only changes; every other
// file is upstream's byte for byte, so the copy stays diffable.
//
// **invariant:** the parser and renderer are upstream's, unchanged; only the
// charset reader differs, and it accepts UTF-8, US-ASCII and ISO-8859-1 and
// refuses every other declared encoding with an error.
package oksvg
