package gpu

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// The GPU face measures a line break as a space, exactly as the CPU face does,
// so a widget measured on either backend and drawn on this one never differs
// from what the paint (canvas.SingleLine before text.Draw) puts on screen.
// Pixels can't be read back under plain `go test`; the metrics can.
func TestEbitenFace_LineBreakMeasuresAsASpace(t *testing.T) {
	face := NewEbitenFace(canvas.FamilySans, 14, 400, false)
	if a, b := face.Advance("ab\ncd"), face.Advance("ab cd"); a != b {
		t.Fatalf("Advance: with break %d, with space %d", a, b)
	}
	broken, spaced := face.CaretOffsets("ab\r\ncd"), face.CaretOffsets("ab  cd")
	if len(broken) != len([]rune("ab\r\ncd"))+1 {
		t.Fatalf("CaretOffsets must keep one stop per original rune, got %d", len(broken))
	}
	for i := range broken {
		if broken[i] != spaced[i] {
			t.Fatalf("CaretOffsets diverge at %d: %v vs %v", i, broken, spaced)
		}
	}
	// And the two backends agree with each other, break or no break.
	cpu := canvas.NewUIFace(14)
	if cpu.Advance("ab\ncd") != face.Advance("ab\ncd") {
		t.Fatalf("CPU %d vs GPU %d for the same broken string", cpu.Advance("ab\ncd"), face.Advance("ab\ncd"))
	}
}
