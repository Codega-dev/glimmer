# From HTML to GLFM

glimmer shows the HTML in a markdown document as its source ([GLFM](glfm.md)). Package
`htmlmd` rewrites a document that was written for a web page, so that nothing in it needs
HTML. It is text in and text out, without a window: for an import, or for a command that
goes over a repository once.

```go
r := htmlmd.Rewrite(document, htmlmd.Options{PageWidth: 900})
// r.Text is the document, r.Changes what was done, with what was given up
```

| HTML | GLFM |
| --- | --- |
| `<br>` in a paragraph | a backslash at the line's end; two or more part the paragraph |
| `<br>` in a table cell | `<br>`; in a heading, a space; at an end or on its own, nothing |
| `<b>`, `<i>`, `<del>`, `<code>`, `<kbd>` and their like | `**`, `*`, `~~`, a code span |
| `<a href>`, `<img>` | a link; an image with its [size title](glfm.md) |
| `<iframe>`, `<video>`, `<audio>` | an image of that address, which the editor shows as a card |
| `<h1>` to `<h6>`, `<p>`, `<ul>`, `<ol>`, `<blockquote>`, `<hr>`, `<pre>` | their markdown |
| `<table>` | a pipe table; joined cells leave empty ones, lists in cells become lines with `•` |
| `<sup>`, `<sub>` | `²`, `₂` for digits, `^-3` for a power with a sign, else plain text |
| `<details>` | its summary as a heading, or in bold where a heading would take in what follows |
| `<div>`, `<span>`, `<u>`, `<font>` | what is inside |
| comments, `<script>`, `<style>` | nothing; the change holds a comment's text |
| `<your name>` and other text in angle brackets | the same text, escaped |

A browser hides text in angle brackets that is no tag of HTML. It becomes visible, as its
author meant it to be.

`Change.Lost` names what GLFM has no way to say: `folding`, `underline`, `colour or size`,
`layout`, `joined cells`. Code, front matter and lines without a tag stay byte for byte, and
a second run is safe: it changes nothing where the HTML was well formed, and may find something
more in broken markup (the package's comment says when). The time a document takes grows with
its length, whatever is in it.

An application with elements of its own reads them in `Options.Element`, which is asked
before the table above:

```go
Element: func(e htmlmd.Element) (string, bool) {
	if e.Name == "span" && e.Attrs["class"] == "material-icons" {
		return "![" + htmlmd.EscapeText(e.Text) + "](icon:" + e.Text + ")", true
	}
	return "", false
}
```
