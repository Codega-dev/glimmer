package book

import (
	"fmt"
	"image"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Fact is one labelled line of the cover: a version, a date, an owner.
type Fact struct{ Label, Value string }

// Entry is one line of the contents list.
type Entry struct {
	// Level is the depth, 1 at the top.
	Level int
	Title string
	// Place is the name of the place it points to (editors.PrintOptions.Name
	// or a heading in it).
	Place string
}

// Words are the few words a book adds of its own, so a caller can give them
// in the document's language. The zero value is English.
type Words struct {
	Contents string
	// Page is a format for a page number and the page count, with a %d for
	// each, in that order.
	Page string
}

// Book is a document ready to print.
type Book struct {
	Title       string
	Description string
	// Logo is the cover's mark, nil for none.
	Logo image.Image
	// Facts stand in a row at the foot of the cover.
	Facts []Fact
	// Edition is the short text at the right of the running header, such as
	// "Version 4"; Note is the one at the left of the footer.
	Edition, Note string
	// Contents is the contents list; none when empty.
	Contents []Entry
	// Front goes between the cover and the contents, Pages after them.
	Front, Pages []core.Widget
	Words        Words
	Info         canvas.PDFInfo
}

// Render lays the book out on spec and draws it: the cover, Front, the contents
// and Pages, each on a fresh sheet. A book with nothing but a title is a cover.
// **On a sheet too small for the running header and footer:** it returns
// print.RenderSections's error.
func (b Book) Render(spec print.PageSpec) (*canvas.PDFDocument, error) {
	if b.Words.Contents == "" {
		b.Words.Contents = "Contents"
	}
	if b.Words.Page == "" {
		b.Words.Page = "Page %d of %d"
	}
	sections := []print.Section{{Blocks: []core.Widget{newCover(b, spec)}, FullBleed: true}}
	if len(b.Front) > 0 {
		sections = append(sections, print.Section{Blocks: b.Front})
	}
	if len(b.Contents) > 0 {
		sections = append(sections, print.Section{Build: b.contents})
	}
	if len(b.Pages) > 0 {
		sections = append(sections, print.Section{Blocks: b.Pages})
	}
	return print.RenderSections(sections, spec, print.Options{Header: b.header, Footer: b.footer, Info: b.Info})
}

// text is one line or paragraph in a role and a token's colour.
func text(id, s string, role theme.UITextStyleVariant, col theme.ColorToken) *inputs.Label {
	l := inputs.NewLabel(id, s)
	l.Typography = role
	l.TextColor = theme.TokenColor(col)
	return l
}

// header is the running header: the title, the edition, and a line.
func (b Book) header(print.PageContext) core.Widget {
	return newRunning(text("book.title", b.Title, theme.UITextStyleCaption, theme.ColorOnSurfaceVariant),
		text("book.edition", b.Edition, theme.UITextStyleCaption, theme.ColorOnSurfaceVariant), false)
}

// footer is the running footer: the note and the page number.
func (b Book) footer(c print.PageContext) core.Widget {
	return newRunning(text("book.note", b.Note, theme.UITextStyleCaption, theme.ColorOnSurfaceVariant),
		text("book.page", fmt.Sprintf(b.Words.Page, c.Page, c.Total), theme.UITextStyleCaption, theme.ColorPrimary), true)
}

// Space the running header and footer keep from the page's content, and the
// space between their text and their line, in grid units.
const (
	runningGapMult  = 4
	runningLineMult = 1.5
)

// running is a header or a footer: one text at each side and a hairline
// between them and the page.
//
// **invariant:** its height depends on the theme alone, as print.Chrome asks.
type running struct {
	*core.BaseWidget
	left, right *inputs.Label
	foot        bool
}

func newRunning(left, right *inputs.Label, foot bool) *running {
	r := &running{BaseWidget: core.NewBaseWidget("book.running"), left: left, right: right, foot: foot}
	left.Truncate = inputs.TruncateEllipsis
	r.AddChild(left)
	r.AddChild(right)
	return r
}

func (r *running) textHeight() int { return r.left.Measure(render.Constraints{}).H }

// Measure is a line of text, the hairline and the gap to the page.
func (r *running) Measure(c render.Constraints) render.Size {
	sp := theme.Active().Tokens.Space
	return render.Size{W: c.MaxW, H: r.textHeight() + sp(runningLineMult) + sp(runningGapMult)}
}

// Layout puts the texts at the outer edge of the sheet.
func (r *running) Layout(b render.Rect) {
	r.SetBounds(b)
	h := r.textHeight()
	y := b.Y
	if r.foot {
		y = b.Bottom() - h
	}
	rw := r.right.Measure(render.Constraints{MaxW: b.W}).W
	gap := theme.Active().Tokens.Space(theme.GapUnitLoose)
	r.left.Layout(render.Rect{X: b.X, Y: y, W: max(1, b.W-rw-gap), H: h})
	r.right.Layout(render.Rect{X: b.Right() - rw, Y: y, W: rw, H: h})
}

// Draw paints the line and the texts.
func (r *running) Draw(s canvas.Surface) {
	tk := theme.Active().Tokens
	b := r.Bounds()
	y := b.Y + r.textHeight() + tk.Space(runningLineMult)
	if r.foot {
		y = b.Bottom() - r.textHeight() - tk.Space(runningLineMult)
	}
	s.FillRect(image.Rect(b.X, y, b.Right(), y+lineW()), tk.OutlineVariant)
	r.left.Draw(s)
	r.right.Draw(s)
}

// lineW is a hairline on paper: half a logical pixel.
func lineW() int { return max(1, int(math.Round(render.UIScale()/2))) }
