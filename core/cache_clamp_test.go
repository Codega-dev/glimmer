package core

import "testing"

// TestClampCacheDim guards against the atlas-overflow crash: an oversized
// widget (e.g. a fat-fingered fixed size in the designer) must not request a
// cache surface larger than the GPU texture limit. Normal sizes pass through.
func TestClampCacheDim(t *testing.T) {
	cases := []struct {
		w, h, wantW, wantH int
	}{
		{100, 200, 100, 200}, // normal: unchanged
		{maxCacheDim, maxCacheDim, maxCacheDim, maxCacheDim}, // exactly at cap
		{963, 30000, 963, maxCacheDim},                       // the reported crash: tall fixed size
		{50000, 50000, maxCacheDim, maxCacheDim},
	}
	for _, c := range cases {
		gotW, gotH := clampCacheDim(c.w, c.h)
		if gotW != c.wantW || gotH != c.wantH {
			t.Errorf("clampCacheDim(%d,%d) = (%d,%d); want (%d,%d)",
				c.w, c.h, gotW, gotH, c.wantW, c.wantH)
		}
	}
}
