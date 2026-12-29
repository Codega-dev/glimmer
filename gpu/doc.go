// Package gpu is glimmer's ebiten (GPU) backend for the canvas.Surface seam. It
// is the ONE place that imports ebiten's rendering + text drawing: the live
// desktop/wasm app draws through gpu.EbitenSurface, while headless code draws
// through canvas.CPUSurface. Keeping ebiten quarantined here is what lets render
// and every widget package compile cgo-free — a headless build simply never
// imports gpu.
//
// **invariant:** EbitenSurface.Fill produces the same coverage as a single
// closed canvas path filled once, so translucent overlays don't double-blend.
//
// **invariant:** every render target the package hands out is an unmanaged
// ebiten image, and texture.go is the only file that creates one.
//
// A large rounded rectangle is rectangles plus corner paths: EbitenSurface
// implements canvas.RoundedRectSurface, drawing a rounded rectangle of
// 65,536 pixels or more as plain rectangles plus one small path per rounded
// corner instead of one window-sized path, so the stencil buffer stays small.
//
// Many small discs are textured quads: EbitenSurface implements
// canvas.DotSurface, drawing a batch of dots from one sheet of discs in one
// draw call, with no stencil at all.
package gpu
