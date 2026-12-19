package book

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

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
	// Contents is the title of the contents list.
	Contents string
	// Page is a format for a page number and the page count, with a %d for
	// each, in that order.
	Page string
	// Legal is a format for the year and Brand.LegalName, with a %s for each,
	// in that order: "© %s %s". A language that names the owner first writes
	// "%[2]s, %[1]s".
	Legal string
}

// Book is a document ready to print.
type Book struct {
	Title       string
	Description string
	// Brand is whose document it is.
	Brand Brand
	// Facts stand one to a line on the cover.
	Facts []Fact
	// Year is the year of the legal line. Empty takes it from the first of
	// Facts whose whole value is a date such as "2031-05-14", and with none the
	// line has no year.
	Year string
	// Edition is the short text at the right of the running header, such as
	// "Version 4"; Note is the one at the left of the footer.
	Edition, Note string
	// Contents is the contents list; none when empty. It stands on the cover
	// when it has at most eight top-level entries and all of it fits there, and
	// on sheets of its own otherwise, in two columns when that takes fewer.
	Contents []Entry
	// Numbered numbers the top-level entries of Contents 1, 2, 3, in the list,
	// above the block that declares the entry's Place, and in its bookmark.
	Numbered bool
	// Front goes between the cover and the contents, Pages after them.
	Front, Pages []core.Widget
	Words        Words
	Info         canvas.PDFInfo
}

// Render lays the book out on spec and draws it: the cover, Front, the contents
// (unless they are on the cover) and Pages, each on a fresh sheet. A book with
// nothing but a title is a cover.
// **On a sheet too small for the running header and footer:** it returns
// print.RenderSections's error.
func (b Book) Render(spec print.PageSpec) (*canvas.PDFDocument, error) {
	b.Words = b.Words.orEnglish()
	b.Contents = fromLevelOne(b.Contents)
	if b.Numbered {
		b.Front, b.Pages = b.numberedBlocks(b.Front), b.numberedBlocks(b.Pages)
	}
	onCover := b.contentsOnCover(spec)
	sections := []print.Section{{FullBleed: true, Build: func(page print.PageOf) []core.Widget {
		if !onCover {
			return []core.Widget{newCover(b, spec, nil)}
		}
		return []core.Widget{newCover(b, spec, b.rows(page))}
	}}}
	if len(b.Front) > 0 {
		sections = append(sections, print.Section{Blocks: b.Front})
	}
	if len(b.Contents) > 0 && !onCover {
		sections = append(sections, print.Section{Build: func(page print.PageOf) []core.Widget { return b.contents(spec, page) }})
	}
	if len(b.Pages) > 0 {
		sections = append(sections, print.Section{Blocks: b.Pages})
	}
	return print.RenderSections(sections, spec, print.Options{Header: b.header, Footer: b.footer, Info: b.Info})
}

// orEnglish is w with English for every word left empty.
func (w Words) orEnglish() Words {
	for _, d := range []struct {
		word    *string
		english string
	}{{&w.Contents, "Contents"}, {&w.Page, "Page %d of %d"}, {&w.Legal, "© %s %s"}} {
		if *d.word == "" {
			*d.word = d.english
		}
	}
	return w
}

// text is one line or paragraph in a role and a token's colour.
func text(id, s string, role theme.UITextStyleVariant, col theme.ColorToken) *inputs.Label {
	l := inputs.NewLabel(id, s)
	l.Typography = role
	l.TextColor = theme.TokenColor(col)
	return l
}

// inked is text in a colour of its own.
func inked(id, s string, role theme.UITextStyleVariant, col color.RGBA) *inputs.Label {
	l := inputs.NewLabel(id, s)
	l.Typography = role
	l.TextColor = theme.LiteralColor(col)
	return l
}

// header is the running header: the mark, the title, the edition, and a line.
func (b Book) header(print.PageContext) core.Widget {
	r := newRunning(text("book.title", b.Title, theme.UITextStyleCaption, theme.ColorOnSurfaceVariant),
		text("book.edition", b.Edition, theme.UITextStyleCaption, theme.ColorOnSurfaceVariant), false)
	r.setMark(b.Brand.Mark)
	return r
}

// footer is the running footer: the confidentiality line, the note and the
// page number.
func (b Book) footer(c print.PageContext) core.Widget {
	r := newRunning(text("book.note", b.Note, theme.UITextStyleCaption, theme.ColorOnSurfaceVariant),
		text("book.page", fmt.Sprintf(b.Words.Page, c.Page, c.Total), theme.UITextStyleCaption, theme.ColorPrimary), true)
	// The widest page number a book is likely to have, so the line wraps the
	// same on every sheet.
	const widest = 8888
	r.setNotice(b.Brand.Confidential, text("", fmt.Sprintf(b.Words.Page, widest, widest), theme.UITextStyleCaption, theme.ColorPrimary))
	return r
}

// Space the running header and footer keep from the page's content, the space
// between their text and their line, and between the mark and the title, in
// grid units.
const (
	runningGapMult  = 4
	runningLineMult = 1.5
	runningMarkMult = 2
)

// markAspect is the widest mark, as a multiple of the text's height.
const markAspect = 5

// running is a header or a footer: one text at each side and a hairline
// between them and the page. A header may have a mark before its left text, a
// footer a notice above it.
//
// **invariant:** its height depends on the theme, the notice and the width, and
// not on the page number, as print.Chrome asks.
type running struct {
	*core.BaseWidget
	left, right *inputs.Label
	mark        *inputs.Image
	markSize    render.Size
	notice      *inputs.Label // nil for none
	noticeRoom  int           // the width kept for the right text beside it
	foot        bool
}

func newRunning(left, right *inputs.Label, foot bool) *running {
	r := &running{BaseWidget: core.NewBaseWidget("book.running"), left: left, right: right, foot: foot}
	left.Truncate, right.Truncate = inputs.TruncateEllipsis, inputs.TruncateEllipsis
	r.AddChild(left)
	r.AddChild(right)
	return r
}

// setMark puts img before the left text, as high as the text.
func (r *running) setMark(img image.Image) {
	h := r.lineH()
	if r.mark, r.markSize = picture("book.mark", img, markAspect*h, h); r.mark != nil {
		r.AddChild(r.mark)
	}
}

// setNotice puts s at the left, over the left text. widest is the widest right
// text the footer will have.
func (r *running) setNotice(s string, widest *inputs.Label) {
	if strings.TrimSpace(s) == "" {
		return
	}
	r.notice = text("book.confidential", s, theme.UITextStyleCaption, theme.ColorOnSurfaceVariant)
	r.notice.Wrap = true
	r.noticeRoom = widest.Measure(render.Constraints{}).W
	r.AddChild(r.notice)
}

// lineH is the height of one line of text.
func (r *running) lineH() int { return r.right.Measure(render.Constraints{}).H }

// rightW is the width of a right text that asks for want, at most half of w.
func (r *running) rightW(w, want int) int { return min(want, w/2) }

// textHeight is the height of the texts in w.
func (r *running) textHeight(w int) int {
	if r.notice == nil {
		return r.lineH()
	}
	h := heightAt(r.notice, r.noticeW(w))
	if r.left.Text != "" {
		h += r.lineH()
	}
	return h
}

func (r *running) noticeW(w int) int {
	return max(1, w-r.rightW(w, r.noticeRoom)-theme.Active().Tokens.Space(theme.GapUnitLoose))
}

// Measure is the text, the hairline and the gap to the page.
func (r *running) Measure(c render.Constraints) render.Size {
	sp := theme.Active().Tokens.Space
	return render.Size{W: c.MaxW, H: r.textHeight(c.MaxW) + sp(runningLineMult) + sp(runningGapMult)}
}

// Layout puts the texts at the outer edge of the sheet.
func (r *running) Layout(b render.Rect) {
	r.SetBounds(b)
	sp := theme.Active().Tokens.Space
	h := r.lineH()
	y := b.Y
	if r.foot {
		y = b.Bottom() - r.textHeight(b.W)
	}
	rw := r.rightW(b.W, r.right.Measure(render.Constraints{}).W)
	r.right.Layout(render.Rect{X: b.Right() - rw, Y: y, W: rw, H: h})
	if r.notice != nil {
		y += put(r.notice, b.X, y, r.noticeW(b.W))
	}
	x := b.X
	if r.mark != nil {
		r.mark.Layout(render.Rect{X: x, Y: y + (h-r.markSize.H)/2, W: r.markSize.W, H: r.markSize.H})
		x += r.markSize.W + sp(runningMarkMult)
	}
	r.left.Layout(render.Rect{X: x, Y: y, W: max(1, b.Right()-rw-sp(theme.GapUnitLoose)-x), H: h})
}

// Draw paints the line and the texts.
func (r *running) Draw(s canvas.Surface) {
	tk := theme.Active().Tokens
	b := r.Bounds()
	y := b.Y + r.textHeight(b.W) + tk.Space(runningLineMult)
	if r.foot {
		y = b.Bottom() - r.textHeight(b.W) - tk.Space(runningLineMult)
	}
	s.FillRect(image.Rect(b.X, y, b.Right(), y+lineW()), tk.OutlineVariant)
	for _, ch := range r.Children() {
		ch.Draw(s)
	}
}

// lineW is a hairline on paper: half a logical pixel.
func lineW() int { return max(1, int(math.Round(render.UIScale()/2))) }
