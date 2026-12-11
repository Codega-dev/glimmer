// Package chipinputshots provides ChipInput widget shot factories: the four
// states of the comment-thread design's States board (empty, with chips,
// focused while typing, invalid address) at the narrow 380px and wide 800px
// widths. Dark renders come from widget-shots -dark.
package chipinputshots

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/scenes"
)

// Shot describes one ChipInput state.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

func input(values ...string) *inputs.ChipInput {
	c := inputs.NewChipInput("chipinput")
	c.SetPlaceholder("Add address")
	c.SetValidator(func(s string) error {
		if !strings.Contains(s, "@") {
			return errors.New("Not an email address")
		}
		return nil
	})
	c.SetValues(values)
	return c
}

// All returns every ChipInput shot in stable order.
func All() []Shot {
	var out []Shot
	for _, w := range []int{380, 800} {
		w := w
		out = append(out,
			Shot{
				Name: fmt.Sprintf("chipinput-empty-%d", w), W: w, H: 80,
				Desc:   "Empty ChipInput showing its placeholder.",
				Expect: "An outlined field with the 'Add address' placeholder and no chips.",
				Make:   func() core.Widget { return input() },
			},
			Shot{
				Name: fmt.Sprintf("chipinput-chips-%d", w), W: w, H: 100,
				Desc:   "ChipInput holding three removable chips; the chips wrap at narrow widths.",
				Expect: "Small chips with a trailing ✕ followed by the entry; wraps to a second row at 380px.",
				Make: func() core.Widget {
					return input("jane@acme.com", "sales@example.com", "priya.s@example.com")
				},
			},
			Shot{
				Name: fmt.Sprintf("chipinput-typing-%d", w), W: w, H: 100,
				Desc:   "Focused ChipInput with uncommitted text after one chip.",
				Expect: "One chip, then the entry holding 'alex.ch' with the focus caret.",
				Make: func() core.Widget {
					c := input("jane@acme.com")
					inputs.ChipInputTypeForShot(c, "alex.ch", true)
					return c
				},
			},
			Shot{
				Name: fmt.Sprintf("chipinput-invalid-%d", w), W: w, H: 110,
				Desc:   "ChipInput after a refused entry: error border and helper text.",
				Expect: "Error-tone border, the rejected text kept in the entry, 'Not an email address' beneath.",
				Make: func() core.Widget {
					c := input("jane@acme.com")
					inputs.ChipInputTypeForShot(c, "alex", false)
					inputs.ChipInputCommitForShot(c)
					return c
				},
			},
		)
	}
	return out
}

func init() {
	for _, s := range All() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget { return s.Make() })
	}
}
