package print

import (
	"github.com/ricochet2200/glimmer/render"
)

// PageSpec describes one printed page in device pixels at Spec.DPI.
// Margins reserve the header/footer/chrome zone; the paginator flows
// content into the ContentW x ContentH rect inside them.
type PageSpec struct {
	PageW, PageH int
	Margin       render.Box
	DPI          int
}

// ContentW reports the printable width: page width minus side margins,
// clamped at zero.
func (s PageSpec) ContentW() int {
	w := s.PageW - s.Margin.Left - s.Margin.Right
	if w < 0 {
		return 0
	}
	return w
}

// ContentH reports the printable height: page height minus top/bottom
// margins, clamped at zero.
func (s PageSpec) ContentH() int {
	h := s.PageH - s.Margin.Top - s.Margin.Bottom
	if h < 0 {
		return 0
	}
	return h
}

// printDPI is the pixel density print geometry is authored at. Screen CSS
// uses 96dpi; PDF points use 72dpi, so a pixel-authored layout scales by
// 72/96 = 0.75 when emitted as vector PDF. The raster path needs no scale:
// a PageW x PageH CPU surface is the page image at this DPI.
const printDPI = 96

// uniformMargin builds a PageSpec with equal margins on all sides.
func uniformMargin(pageW, pageH, margin int) PageSpec {
	return PageSpec{
		PageW:  pageW,
		PageH:  pageH,
		Margin: render.Box{Left: margin, Top: margin, Right: margin, Bottom: margin},
		DPI:    printDPI,
	}
}

// A4 returns the ISO A4 sheet at 96dpi (210x297mm) with half-inch margins.
func A4() PageSpec { return uniformMargin(794, 1123, 48) }

// Letter returns US Letter at 96dpi (8.5x11in) with half-inch margins.
func Letter() PageSpec { return uniformMargin(816, 1056, 48) }
