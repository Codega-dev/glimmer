package glimmer_test
import ("image/color";"testing";"github.com/ricochet2200/glimmer/core")
func TestDSReloadMeasure(t *testing.T) {
	inst, _ := dsFeeder("Discussion", dsRows)
	pr := dsPaint(t, inst)
	dsHang("Discussion", inst)
	pa := dsPaint(t, inst)
	t.Logf("ink rows=%d after=%d diff=%d", dsInkCount(pr, color.RGBA{}), dsInkCount(pa, color.RGBA{}), dsDiffCount(pa, pr))
	_ = core.FindByID
}
