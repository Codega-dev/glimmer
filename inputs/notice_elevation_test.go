package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// This file is an external test package: the themes package imports
// inputs (catalog registration), so package inputs cannot import themes.

// snackbarLevel is the Material 3 snackbar elevation the Inverse surface
// must cast (inputs.snackbarElevation, restated for the external package).
const snackbarLevel = 3

// noticeShadowMargin is the page margin laid around a notice in these
// tests: wider than the level-3 shadow's reach (7px below) so the whole
// shadow lands on the surface.
const noticeShadowMargin = 16

// noticeShadowThemes are the two built-in themes the shadow must read in:
// a dark bar on a light page and a light bar on a dark page.
var noticeShadowThemes = []struct {
	name string
	th   func() *theme.Theme
}{
	{"light", themes.Light},
	{"dark", themes.Dark},
}

func useNoticeTheme(t *testing.T, th *theme.Theme) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
	return theme.Active().Tokens
}

// pageSurface is a w×h CPU surface pre-filled with the page colour.
func pageSurface(w, h int, page color.RGBA) *canvas.CPUSurface {
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), page)
	return s
}

// drawNoticeOnPage lays n out at its measure inside a noticeShadowMargin
// page margin and draws it, returning the surface and the notice bounds.
func drawNoticeOnPage(n *inputs.Notice, page color.RGBA) (*canvas.CPUSurface, render.Rect) {
	sz := n.Measure(render.Constraints{})
	r := render.Rect{X: noticeShadowMargin, Y: noticeShadowMargin, W: sz.W, H: sz.H}
	n.Layout(r)
	s := pageSurface(sz.W+2*noticeShadowMargin, sz.H+2*noticeShadowMargin, page)
	n.Draw(s)
	return s, r
}

func luminance(c color.RGBA) int {
	return 299*int(c.R) + 587*int(c.G) + 114*int(c.B)
}

// darkestInBand is the lowest-luminance pixel in rows [y0, y1) between x0
// and x1 (clamped to the image).
func darkestInBand(img *image.RGBA, x0, x1, y0, y1 int) color.RGBA {
	b := img.Bounds()
	best := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	found := false
	for y := max(y0, b.Min.Y); y < min(y1, b.Max.Y); y++ {
		for x := max(x0, b.Min.X); x < min(x1, b.Max.X); x++ {
			c := img.RGBAAt(x, y)
			if !found || luminance(c) < luminance(best) {
				best, found = c, true
			}
		}
	}
	return best
}

func within(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) bool {
		v := int(x) - int(y)
		return v >= -tol && v <= tol
	}
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
}

// assertLevel3ShadowBelow checks the band under r on img: a pixel 3px below
// the bottom edge at the horizontal centre is darker than the page, the
// darkest pixel in the 8px band matches the same band under a level-3
// DrawElevationShadowRounded reference (±2 per channel), and rows 9px or
// more below the edge are the page.
func assertLevel3ShadowBelow(t *testing.T, img *image.RGBA, r render.Rect, radius int, page color.RGBA) {
	t.Helper()
	bottom := r.Y + r.H // first row below the notice
	cx := r.X + r.W/2
	if got := img.RGBAAt(cx, bottom+2); luminance(got) >= luminance(page) {
		t.Errorf("pixel 3px below the notice = %v, want darker than page %v (no drop shadow)", got, page)
	}

	ib := img.Bounds()
	ref := pageSurface(ib.Dx(), ib.Dy(), page)
	render.DrawElevationShadowRounded(ref, r, radius, snackbarLevel)
	x0, x1 := r.X-noticeShadowMargin, r.X+r.W+noticeShadowMargin
	got := darkestInBand(img, x0, x1, bottom, bottom+8)
	want := darkestInBand(ref.Image(), x0, x1, bottom, bottom+8)
	if !within(got, want, 2) {
		t.Errorf("darkest pixel in the 8px band below = %v, want the level-3 reference %v (±2)", got, want)
	}

	for y := bottom + 8; y < ib.Max.Y; y++ {
		for x := ib.Min.X; x < ib.Max.X; x++ {
			if c := img.RGBAAt(x, y); c != page {
				t.Fatalf("pixel (%d,%d), %d px below the notice = %v, want the page %v", x, y, y-bottom+1, c, page)
			}
		}
	}
}

// TestInverseNoticeCastsLevel3Shadow pins the snackbar elevation: an
// Inverse notice floats at Material 3 level 3 in both themes.
func TestInverseNoticeCastsLevel3Shadow(t *testing.T) {
	for _, tc := range noticeShadowThemes {
		t.Run(tc.name, func(t *testing.T) {
			tok := useNoticeTheme(t, tc.th())
			n := inputs.NewNotice("snack", "Saved")
			n.Surface = inputs.NoticeInverse
			s, r := drawNoticeOnPage(n, tok.Surface)
			assertLevel3ShadowBelow(t, s.Image(), r, theme.ShapeRadius(n.Shape(), r.W, r.H), tok.Surface)
		})
	}
}

// TestOtherNoticeSurfacesCastNoShadow pins that the in-page surfaces stay
// at level 0: nothing outside their bounds is painted.
func TestOtherNoticeSurfacesCastNoShadow(t *testing.T) {
	surfaces := []struct {
		name string
		s    inputs.NoticeSurface
	}{
		{"standard", inputs.NoticeStandard},
		{"filled", inputs.NoticeFilled},
		{"outlined", inputs.NoticeOutlined},
		{"row", inputs.NoticeRow},
	}
	for _, tc := range noticeShadowThemes {
		for _, sf := range surfaces {
			t.Run(tc.name+"/"+sf.name, func(t *testing.T) {
				tok := useNoticeTheme(t, tc.th())
				n := inputs.NewNotice("n", "Saved")
				n.Surface = sf.s
				s, r := drawNoticeOnPage(n, tok.Surface)
				img := s.Image()
				in := image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H)
				ib := img.Bounds()
				for y := ib.Min.Y; y < ib.Max.Y; y++ {
					for x := ib.Min.X; x < ib.Max.X; x++ {
						if (image.Point{X: x, Y: y}).In(in) {
							continue
						}
						if c := img.RGBAAt(x, y); c != tok.Surface {
							t.Fatalf("pixel (%d,%d) outside the notice = %v, want the page %v", x, y, c, tok.Surface)
						}
					}
				}
			})
		}
	}
}

// TestStandardToastCastsLevel3Shadow pins that every toast floats at level 3
// whatever its Surface: a Standard-surface toast casts the same level-3
// shadow the Inverse snackbar does.
func TestStandardToastCastsLevel3Shadow(t *testing.T) {
	for _, tc := range noticeShadowThemes {
		t.Run(tc.name, func(t *testing.T) {
			tok := useNoticeTheme(t, tc.th())
			nl := inputs.NewNotificationList("toasts-standard")
			nl.Surface = inputs.NoticeStandard
			nl.Anchor = inputs.NoticeAnchorBottomCenter
			nl.SetLayout(inputs.NotificationListLayoutToasts)
			nl.Post(inputs.NoticeData{Body: "Saved"})
			host, _ := core.FindByID(nl, nl.ID()+".stack").(*inputs.Container)
			if host == nil || len(host.Children()) != 1 {
				t.Fatalf("toast host missing or not holding exactly one toast")
			}
			toast, ok := host.Children()[0].(*inputs.Notice)
			if !ok {
				t.Fatalf("toast is %T, want *inputs.Notice", host.Children()[0])
			}
			if toast.Surface != inputs.NoticeStandard {
				t.Fatalf("toast surface = %v, want inputs.NoticeStandard", toast.Surface)
			}
			s := pageSurface(400, 300, tok.Surface)
			nl.DrawOverlay(s)
			r := toast.Bounds()
			assertLevel3ShadowBelow(t, s.Image(), r, theme.ShapeRadius(toast.Shape(), r.W, r.H), tok.Surface)
		})
	}
}

// TestStackStandardNoticeCastsNoShadow pins that in-page elevation is
// unchanged: a Standard Notice inside a Stack casts no drop shadow.
func TestStackStandardNoticeCastsNoShadow(t *testing.T) {
	for _, tc := range noticeShadowThemes {
		t.Run(tc.name, func(t *testing.T) {
			tok := useNoticeTheme(t, tc.th())
			nl := inputs.NewNotificationList("stack-standard")
			nl.Surface = inputs.NoticeStandard
			nl.SetLayout(inputs.NotificationListLayoutStack)
			nl.Post(inputs.NoticeData{Body: "Saved"})
			host, _ := core.FindByID(nl, nl.ID()+".stack").(*inputs.Container)
			if host == nil || len(host.Children()) != 1 {
				t.Fatalf("stack host missing or not holding exactly one notice")
			}
			notice, ok := host.Children()[0].(*inputs.Notice)
			if !ok {
				t.Fatalf("stack item is %T, want *inputs.Notice", host.Children()[0])
			}
			if notice.Surface != inputs.NoticeStandard {
				t.Fatalf("notice surface = %v, want inputs.NoticeStandard", notice.Surface)
			}
			s, r := drawNoticeOnPage(notice, tok.Surface)
			img := s.Image()
			in := image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H)
			ib := img.Bounds()
			for y := ib.Min.Y; y < ib.Max.Y; y++ {
				for x := ib.Min.X; x < ib.Max.X; x++ {
					if (image.Point{X: x, Y: y}).In(in) {
						continue
					}
					if c := img.RGBAAt(x, y); c != tok.Surface {
						t.Fatalf("pixel (%d,%d) outside the Stack notice = %v, want the page %v", x, y, c, tok.Surface)
					}
				}
			}
		})
	}
}

// TestToastShadowNotClipped pins that the overlay's ScreenMarginUnits pad
// leaves room for the full level-3 shadow under a bottom-centre toast.
func TestToastShadowNotClipped(t *testing.T) {
	for _, tc := range noticeShadowThemes {
		t.Run(tc.name, func(t *testing.T) {
			tok := useNoticeTheme(t, tc.th())
			nl := inputs.NewNotificationList("toasts")
			nl.Surface = inputs.NoticeInverse
			nl.Anchor = inputs.NoticeAnchorBottomCenter
			nl.SetLayout(inputs.NotificationListLayoutToasts)
			nl.Post(inputs.NoticeData{Body: "Saved"})
			host, _ := core.FindByID(nl, nl.ID()+".stack").(*inputs.Container)
			if host == nil || len(host.Children()) != 1 {
				t.Fatalf("toast host missing or not holding exactly one toast")
			}
			toast, ok := host.Children()[0].(*inputs.Notice)
			if !ok {
				t.Fatalf("toast is %T, want *inputs.Notice", host.Children()[0])
			}
			s := pageSurface(400, 300, tok.Surface)
			nl.DrawOverlay(s)

			if toast.Surface != inputs.NoticeInverse {
				t.Fatalf("toast surface = %v, want inputs.NoticeInverse", toast.Surface)
			}
			r := toast.Bounds()
			if gap := 300 - (r.Y + r.H); gap < 8 {
				t.Fatalf("toast sits %dpx above the screen edge, less than the level-3 reach", gap)
			}
			assertLevel3ShadowBelow(t, s.Image(), r, theme.ShapeRadius(toast.Shape(), r.W, r.H), tok.Surface)
		})
	}
}
