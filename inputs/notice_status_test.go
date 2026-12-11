package inputs_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

var noticeSeverities = []struct {
	name string
	s    inputs.NoticeSeverity
	// onContainer picks the severity's On*Container token.
	onContainer func(theme.Tokens) color.RGBA
	// role and on pick its saturated role and on-colour (a Filled notice).
	role, on func(theme.Tokens) color.RGBA
}{
	{"Info", inputs.NoticeInfo,
		func(t theme.Tokens) color.RGBA { return t.OnInfoContainer },
		func(t theme.Tokens) color.RGBA { return t.Info },
		func(t theme.Tokens) color.RGBA { return t.OnInfo }},
	{"Success", inputs.NoticeSuccess,
		func(t theme.Tokens) color.RGBA { return t.OnSuccessContainer },
		func(t theme.Tokens) color.RGBA { return t.Success },
		func(t theme.Tokens) color.RGBA { return t.OnSuccess }},
	{"Warning", inputs.NoticeWarning,
		func(t theme.Tokens) color.RGBA { return t.OnWarningContainer },
		func(t theme.Tokens) color.RGBA { return t.Warning },
		func(t theme.Tokens) color.RGBA { return t.OnWarning }},
	{"Error", inputs.NoticeError,
		func(t theme.Tokens) color.RGBA { return t.OnErrorContainer },
		func(t theme.Tokens) color.RGBA { return t.Error },
		func(t theme.Tokens) color.RGBA { return t.OnError }},
}

// noticeMargin is the ground left around a painted notice.
const noticeMargin = 4

// paintedNotice is a notice drawn at its measure on a ground-filled CPU
// surface, with the colours its icon and title resolved to.
type paintedNotice struct {
	img         *image.RGBA
	bounds      render.Rect
	icon, title color.RGBA
}

// paintNoticeOn draws a titled notice of severity s and surface sf at its
// measure (360 wide), noticeMargin in from the corner of a CPU surface
// filled with ground, and reads back the colours its icon and title
// labels were tinted with.
func paintNoticeOn(t *testing.T, s inputs.NoticeSeverity, sf inputs.NoticeSurface, ground color.RGBA) paintedNotice {
	t.Helper()
	n := inputs.NewNotice("n", "The nightly export finished.")
	n.SetTitle("Export")
	n.SetSeverity(s)
	n.Surface = sf
	const w = 360
	sz := n.Measure(render.Constraints{MaxW: w})
	r := render.Rect{X: noticeMargin, Y: noticeMargin, W: w, H: sz.H}
	n.Layout(r)
	cw, ch := w+2*noticeMargin, sz.H+2*noticeMargin
	surf := canvas.NewCPUSurface(cw, ch)
	surf.FillRect(image.Rect(0, 0, cw, ch), ground)
	n.Draw(surf)

	p := paintedNotice{img: surf.Image(), bounds: r}
	var iconL, titleL *inputs.Label
	for _, c := range n.Children() {
		l, ok := c.(*inputs.Label)
		if !ok {
			continue
		}
		switch {
		case strings.HasSuffix(c.ID(), ".icon"):
			iconL = l
		case strings.HasSuffix(c.ID(), ".title"):
			titleL = l
		}
	}
	if iconL == nil || titleL == nil {
		t.Fatal("notice has no icon or title label")
	}
	p.icon = iconL.TextColor.Or(color.RGBA{})
	if st := titleL.Style(); st != nil && st.TextColor != nil {
		p.title = *st.TextColor
	} else {
		t.Fatal("notice title resolved no text colour")
	}
	return p
}

// interior is the notice's composited body pixel: on the vertical centre
// line, a few pixels in from the leading edge, inside the ring and clear of
// the icon (which sits a full inset in).
func (p paintedNotice) interior() color.RGBA {
	return p.img.RGBAAt(p.bounds.X+3, p.bounds.Y+p.bounds.H/2)
}

// ring is the composited pixel on the notice's leading edge.
func (p paintedNotice) ring() color.RGBA {
	return p.img.RGBAAt(p.bounds.X, p.bounds.Y+p.bounds.H/2)
}

// An Outlined notice is transparent: on a SurfaceHigh ground its interior is
// SurfaceHigh, its 1px ring is the severity's On*Container, and its title is
// On*Container at text contrast against that ground, in both themes.
func TestOutlinedNoticeTransparent(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			tok := withStatusTheme(t, th.build())
			for _, sv := range noticeSeverities {
				p := paintNoticeOn(t, sv.s, inputs.NoticeOutlined, tok.SurfaceHigh)
				onC := sv.onContainer(tok)
				if got := p.interior(); !rgbNear(got, tok.SurfaceHigh, 1) {
					t.Errorf("%s: interior %v, want the SurfaceHigh ground %v (±1)", sv.name, got, tok.SurfaceHigh)
				}
				if got := p.ring(); !rgbNear(got, onC, 3) {
					t.Errorf("%s: ring %v, want On*Container %v (±3)", sv.name, got, onC)
				}
				if p.title != onC {
					t.Errorf("%s: title %v, want On*Container %v", sv.name, p.title, onC)
				}
				if p.icon != onC {
					t.Errorf("%s: icon %v, want On*Container %v", sv.name, p.icon, onC)
				}
				if got := render.ContrastRatio(p.title, tok.SurfaceHigh); got < render.TextContrastMin {
					t.Errorf("%s: title on SurfaceHigh = %.2f:1, want ≥ %.1f", sv.name, got, render.TextContrastMin)
				}
			}
		})
	}
}

// Every notice's icon reads as a mark (render.MarkContrastMin) and its title
// as text (render.TextContrastMin) against the background it is composited
// on, measured, for Standard, Outlined and Row of each severity, on the page
// and on a raised SurfaceHigh ground, in both themes. A status hue on a
// non-filled surface is the On*Container token; Filled's on-colour reads as
// text on its saturated fill.
func TestNoticeIconsReadable(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			tok := withStatusTheme(t, th.build())
			grounds := []struct {
				name string
				c    color.RGBA
			}{{"Surface", tok.Surface}, {"SurfaceHigh", tok.SurfaceHigh}}
			for _, g := range grounds {
				for _, sv := range noticeSeverities {
					onC := sv.onContainer(tok)
					for _, sf := range []struct {
						name string
						s    inputs.NoticeSurface
					}{
						{"Standard", inputs.NoticeStandard},
						{"Outlined", inputs.NoticeOutlined},
						{"Row", inputs.NoticeRow},
					} {
						p := paintNoticeOn(t, sv.s, sf.s, g.c)
						bg := p.interior()
						where := g.name + "/" + sv.name + "/" + sf.name
						if p.icon != onC {
							t.Errorf("%s: icon %v, want On*Container %v", where, p.icon, onC)
						}
						if got := render.ContrastRatio(p.icon, bg); got < render.MarkContrastMin {
							t.Errorf("%s: icon %v on measured %v = %.2f:1, want ≥ %.1f",
								where, p.icon, bg, got, render.MarkContrastMin)
						}
						if got := render.ContrastRatio(p.title, bg); got < render.TextContrastMin {
							t.Errorf("%s: title %v on measured %v = %.2f:1, want ≥ %.1f",
								where, p.title, bg, got, render.TextContrastMin)
						}
					}

					p := paintNoticeOn(t, sv.s, inputs.NoticeFilled, g.c)
					fill, on := p.interior(), sv.on(tok)
					if !rgbNear(fill, sv.role(tok), 1) {
						t.Errorf("%s/%s/Filled: body %v, want the saturated role %v", g.name, sv.name, fill, sv.role(tok))
					}
					if p.title != on || p.icon != on {
						t.Errorf("%s/%s/Filled: icon %v / title %v, want the on-colour %v", g.name, sv.name, p.icon, p.title, on)
					}
					if got := render.ContrastRatio(on, fill); got < render.TextContrastMin {
						t.Errorf("%s/%s/Filled: on-colour %v on measured fill %v = %.2f:1, want ≥ %.1f",
							g.name, sv.name, on, fill, got, render.TextContrastMin)
					}
				}
			}
		})
	}
}
