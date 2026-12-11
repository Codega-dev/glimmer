// Package clock is glimmer's one wall-clock seam: every widget reads
// clock.Now, and tests and shot scenes pin it with Set(Fixed(t)).
//
// **invariant:** the package imports only the standard library.
// **invariant:** Now is safe to call from any goroutine; Set swaps the clock atomically.
// **invariant:** with no Set in effect, Now is time.Now.
package clock
