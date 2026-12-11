// Package avatargroupshots provides AvatarGroup (MUI AvatarGroup) widget
// shot factories: the stack on its own, with and without overflow, and the
// stack as a Table column bound to a row field holding a list of names.
//
// Every scene shares one canvas (TestCanvasUniformPerWidget holds a widget's
// scenes to the group's largest), the Table scene's 520x200.
package avatargroupshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// canvasW / canvasH are the AvatarGroup scenes' shared canvas: the Table
// scene's size, which the standalone scenes are raised to.
const canvasW, canvasH = 520, 200

// Shot describes one AvatarGroup scene.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// All returns every AvatarGroup shot in stable order.
func All() []Shot {
	return []Shot{
		shotFour(),
		shotOverflow(),
		shotTable(),
	}
}

// standalone builds a group for a bare-canvas scene. The ring takes the
// canvas colour (SurfaceDim) so each circle reads as cut out of the
// one below rather than haloed: the ring is the colour of what the group
// sits on, which on a Table row is the default Surface.
func standalone(id, names string) *inputs.AvatarGroup {
	g := inputs.NewAvatarGroup(id)
	g.Ring = theme.TokenColor(theme.ColorSurfaceDim)
	g.SetNames(names)
	return g
}

func shotFour() Shot {
	return Shot{
		Name: "avatargroup-four", W: canvasW, H: canvasH,
		Desc:   "AvatarGroup with four names (\"Ada Byron, Cy Dee, Ed Fu, Gil Ho\") and the default Max 4: every name shows, no overflow circle. Default geometry: 28dp circles overlapping by 8dp, a 2dp ring.",
		Expect: "Four overlapping circles left to right with initials AB, CD, EF, GH, each in its own hash tone. Each later circle sits on top of the one before it, separated by a thin ring in the canvas colour; no '+N' circle.",
		Make: func() core.Widget {
			return standalone("avatargroup-four", "Ada Byron, Cy Dee, Ed Fu, Gil Ho")
		},
	}
}

func shotOverflow() Shot {
	return Shot{
		Name: "avatargroup-overflow", W: canvasW, H: canvasH,
		Desc:   "AvatarGroup with seven names and Max 4: the first three names show, then a '+4' overflow circle standing for the other four (its tooltip lists them).",
		Expect: "Three overlapping initial circles (AB, CD, EF) followed by a fourth, neutral circle reading '+4' in OnSurfaceVariant on SurfaceHigh, on top of the third. Same size, overlap and ring as avatargroup-four.",
		Make: func() core.Widget {
			g := standalone("avatargroup-overflow", "Ada Byron, Cy Dee, Ed Fu, Gil Ho, Ida Jo, Kai Lu, Mo Ng")
			g.SetMax(4)
			return g
		},
	}
}

// tableIssue is one row of the Table scene: an issue and the people on it.
type tableIssue struct {
	key, issue string
	assignees  []string
}

var tableIssues = []tableIssue{
	{"ISS-201", "Checkout times out on large carts", []string{"Priya Nair", "Marcus Lee"}},
	{"ISS-202", "Password reset email arrives twice", []string{"Ana Souza", "Tom Becker", "Lena Park", "Omar Haddad", "Jun Ito", "Sara Kim"}},
	{"ISS-203", "Dashboard charts render blank", []string{"Lena Park"}},
}

func shotTable() Shot {
	return Shot{
		Name: "avatargroup-table", W: canvasW, H: canvasH,
		Desc:   "A Table with an Issue column and an Assignees column whose CellTemplate is {Widget: \"AvatarGroup\", Props: {\"Names\": \"assignees\"}}, over a SliceSource whose records hold []string assignees: two, six (Max 4 → three plus '+3') and one.",
		Expect: "Header 'Issue | Assignees'. Row 1 shows two overlapping circles (PN, ML); row 2 three circles (AS, TB, LP) and a neutral '+3'; row 3 one circle (LP). Every stack sits vertically centred in its row, rings in the row's Surface colour, and no stack is clipped by its column.",
		Make: func() core.Widget {
			tt := inputs.NewTable("avatargroup-table")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Issue", Field: "issue"},
				{Title: "Assignees", Field: "assignees", Sizing: inputs.ColumnContent,
					CellTemplate: &inputs.CellTemplate{Widget: "AvatarGroup", Props: map[string]string{"Names": "assignees"}}},
			})
			rows := make([]inputs.Row, len(tableIssues))
			for i, r := range tableIssues {
				rows[i] = inputs.Row{
					Key:    inputs.RowKey(r.key),
					Label:  r.issue,
					Record: map[string]any{"issue": r.issue, "assignees": r.assignees},
				}
			}
			tt.SetSource(&inputs.SliceSource[inputs.Row]{
				Items: rows,
				Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
				Row:   func(r inputs.Row) inputs.Row { return r },
			})
			return tt
		},
	}
}
