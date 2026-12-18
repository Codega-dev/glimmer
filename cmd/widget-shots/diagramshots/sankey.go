package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// The sankey sources are invented, except the energy example (sankey_energy.go).
const (
	// srcSankeyBasic: a small budget, every default: gradient ribbons, values
	// under the names, justified columns.
	srcSankeyBasic = `sankey
Salary,Budget,4200
Freelance,Budget,800
Budget,Housing,1800
Budget,Food,900
Budget,Transport,500
Budget,Savings,1200
Budget,Leisure,600
Housing,Rent,1500
Housing,Utilities,300
`
	// srcSankeySettings: a prefix and suffix round each value, nodes aligned to
	// the left, ribbons in the colour of their target, and three nodes whose
	// colours the document sets (the rest come from the theme).
	srcSankeySettings = `---
config:
  sankey:
    prefix: "$"
    suffix: k
    nodeAlignment: left
    linkColor: target
    nodeColors:
      Salary: "#e07a5f"
      Savings: "#3d8361"
      Leisure: "#7b5ea7"
---
sankey
Salary,Budget,4.2
Freelance,Budget,0.8
Budget,Housing,1.8
Budget,Food,0.9
Budget,Transport,0.5
Budget,Savings,1.2
Budget,Leisure,0.6
Housing,Rent,1.5
Housing,Utilities,0.3
Rent,Deposit,0.2
`
	// srcSankeyLinkColour: one colour for every ribbon, nodes pushed to the right.
	srcSankeyLinkColour = `---
config:
  sankey:
    linkColor: "#c9a227"
    nodeAlignment: right
    showValues: false
---
sankey
Wheat,Flour,60
Rye,Flour,15
Flour,Bread,50
Flour,Pastry,20
Flour,Waste,5
Butter,Pastry,12
Bread,Shop,50
Pastry,Shop,32
`
	// srcSankeyCycle: a loop (Grid back to Storage), a link from a node to
	// itself, a zero and a negative value, and a repeated link.
	srcSankeyCycle = `sankey
Solar,Grid,40
Wind,Grid,55
Grid,Storage,30
Storage,Grid,12
Storage,Storage,5
Grid,Homes,70
Grid,Industry,35
Grid,Homes,8
Wind,Idle,0
Solar,Spill,-4
`
	// srcSankeyNarrow: the budget in a room too narrow for it.
	srcSankeyNarrow = srcSankeyBasic
)

type sankeyShot struct {
	Name, Desc, Source string
	W, H               int
}

// sankeyShots lists the scenes, in stable order.
func sankeyShots() []sankeyShot {
	return []sankeyShot{
		{"sankey-basic", "A small budget with every default: gradient ribbons, values under the names, justified columns.", srcSankeyBasic, 700, 440},
		{"sankey-energy", "The large energy example: seventy-odd links in six columns, no values; the figure is as tall as its fullest column needs.", srcSankeyEnergy, 1000, 700},
		{"sankey-settings", "prefix, suffix, nodeAlignment left, linkColor target and nodeColors: Salary, Savings and Leisure are drawn in the colours written, the rest come from the theme.", srcSankeySettings, 700, 440},
		{"sankey-link-colour", "linkColor as one colour, nodeAlignment right, showValues off.", srcSankeyLinkColour, 700, 440},
		{"sankey-cycle", "A loop, a self-link, a zero and a negative value, and a repeated link: the loops run below the nodes; the zero and negative values draw no ribbon but keep their nodes.", srcSankeyCycle, 700, 440},
		{"sankey-narrow", "The budget in a narrow room: the plot gives way, names are shortened or dropped and the hover card, or the summary, gives them back.", srcSankeyNarrow, 260, 520},
	}
}

func init() {
	for _, s := range sankeyShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
