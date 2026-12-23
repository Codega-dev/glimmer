package gpu

import (
	"bytes"
	"fmt"
	"testing"

	typeshaping "github.com/go-text/typesetting/shaping"
	text "github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/ricochet2200/glimmer/canvas"
)

func TestAdvProbe(t *testing.T) {
	_, raw := canvas.BundledFont(canvas.FamilySans, false)
	src, err := text.NewGoTextFaceSource(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	mk := func(liga bool) *text.GoTextFace {
		f := &text.GoTextFace{Source: src, Size: 14}
		f.SetVariation(wghtTag, 400)
		if liga {
			f.SetFeature(ligaTag, 0)
		}
		return f
	}
	cpu := canvas.CPUFace(canvas.FamilySans, 14, 400, false)
	cases := []string{"Hamburgefonstiv", "a", "ab", "abc", "AV", "To", "Wa", "mm", "ii", "AVWA", "Hello World", "fi", "ff", "AV To Wa", "Av Wa"}
	fmt.Printf("%-18s %5s %9s %9s\n", "string", "cpu", "liga0", "default")
	for _, s := range cases {
		fmt.Printf("%-18q %5d %9.4f %9.4f\n", s, cpu.Advance(s), text.Advance(s, mk(false)), text.Advance(s, mk(true)))
	}
	_ = typeshaping.HarfbuzzShaper{}
}
