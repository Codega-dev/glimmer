// Package emojinames is the list of Unicode emoji with their English names, in
// Unicode's nine groups and order, for a picker or a completion list. Only a
// program that imports it carries the list (about 40 KB).
//
// The list holds the emoji recommended for general interchange, fully
// qualified, up to Emoji 16.0. An emoji that takes a skin tone is listed once,
// in its default form.
//
// The data is emoji.txt, written by cmd/genemoji from the npm package
// unicode-emoji-json 0.8.0 (MIT, see LICENSE-unicode-emoji-json.txt), which
// derives it from Unicode's emoji-test.txt (© Unicode, Inc., Unicode License
// v3, https://www.unicode.org/license.txt).
//
// **invariant:** every emoji of the list appears once, in one group, and has a
// name.
package emojinames
