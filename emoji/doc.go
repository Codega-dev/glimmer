// Package emoji reads emoji pictures from the machine glimmer runs on, for
// canvas to draw them in text. Nothing is bundled: a browser draws them with its
// own emoji font on a small canvas element that is read back, and a desktop
// program reads the system's font file (Apple Color Emoji on macOS, Noto Color
// Emoji on Linux and the BSDs). Windows keeps its emoji as layered outlines,
// which are not read: a desktop program there shows the missing-glyph box, a
// browser shows them.
//
// mainwindow installs System, so a windowed program needs nothing. A program
// without a window that wants emoji in its pictures and PDFs calls
// canvas.SetEmojiSource(emoji.System()).
//
// **invariant:** the machine is asked for its emoji when the first one is met,
// never before, and once: a program that shows none reads no file and makes no
// canvas element.
package emoji
