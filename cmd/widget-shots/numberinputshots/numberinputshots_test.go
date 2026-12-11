package numberinputshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

func TestCaptionsNameTheDrawnVariant(t *testing.T) {
	for _, s := range All() {
		w := s.Make()
		v := w.Variant()
		combined := s.Desc + "\n" + s.Expect
		if v == theme.TextInputFilled {
			if !strings.Contains(strings.ToLower(s.Name), "filled") {
				t.Errorf("%s: Variant is Filled but name does not contain filled", s.Name)
			}
			continue
		}
		if strings.Contains(combined, "Filled") && !strings.Contains(strings.ToLower(s.Name), "filled") {
			t.Errorf("%s: default variant (Outlined) caption mentions Filled: %q", s.Name, combined)
		}
	}
}
