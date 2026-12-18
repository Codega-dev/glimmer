package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// stateShot is one state diagram scene: a Mermaid source drawn by view.Build.
type stateShot struct {
	Name, Desc, Source string
	W, H               int
}

// The state sources are invented, except srcState (the composite scene), which
// is a corpus file. Together they cover each element the view draws.
const (
	// srcStateBasic: the start and end dots, labelled transitions, a
	// self-transition, and a state with several descriptions.
	srcStateBasic = `stateDiagram-v2
    [*] --> Draft
    Draft --> Review : submit
    Review --> Draft : changes
    Review --> Review : comment
    Review --> Approved : approve
    Approved --> [*]
    Draft : Draft
    Draft : created by an author
    Draft : not yet visible
`
	// srcStateNested: composites inside composites, each with its own start
	// and end, and transitions to and from a composite.
	srcStateNested = `stateDiagram-v2
    [*] --> Active
    state Active {
        [*] --> Idle
        Idle --> Working : start
        state Working {
            [*] --> Reading
            Reading --> Writing : parse
            Writing --> [*]
        }
        Working --> Idle : done
    }
    Active --> Paused : pause
    Paused --> Active : resume
    Active --> [*] : quit
`
	// srcStateRegions: a composite with two concurrency regions.
	srcStateRegions = `stateDiagram-v2
    [*] --> Running
    state Running {
        [*] --> LeftOff
        LeftOff --> LeftOn : press
        LeftOn --> LeftOff : press
        --
        [*] --> RightOff
        RightOff --> RightOn : press
        RightOn --> RightOff : press
    }
    Running --> [*] : power off
`
	// srcStateForkJoin: bars across a top-down flow.
	srcStateForkJoin = `stateDiagram-v2
    state split <<fork>>
    state merge <<join>>
    [*] --> split
    split --> Build
    split --> Lint
    split --> Test
    Build --> merge
    Lint --> merge
    Test --> merge
    merge --> Release
    Release --> [*]
`
	// srcStateForkJoinLR: the same bars stand upright across a left-to-right flow.
	srcStateForkJoinLR = `stateDiagram-v2
    direction LR
    state split <<fork>>
    state merge <<join>>
    [*] --> split
    split --> Build
    split --> Test
    Build --> merge
    Test --> merge
    merge --> [*]
`
	// srcStateChoice: a diamond that sends the flow three ways.
	srcStateChoice = `stateDiagram-v2
    state check <<choice>>
    [*] --> Input
    Input --> check
    check --> Accepted : valid
    check --> Rejected : invalid
    check --> Retry : unclear
    Retry --> Input
    Accepted --> [*]
    Rejected --> [*]
`
	// srcStateNotes: notes on the right, on the left, and both on one state.
	srcStateNotes = `stateDiagram-v2
    [*] --> Idle
    Idle --> Busy : start
    Busy --> Idle : finish
    note right of Idle : Waiting for work
    note left of Busy
        Holds the lock
        until it finishes
    end note
    note right of Busy : Only one at a time
`
	// srcStateStyled: classDef, class, :::, and a style on a state and a composite.
	srcStateStyled = `stateDiagram-v2
    classDef good fill:#d4f4dd,stroke:#2e7d32,color:#1b5e20
    classDef bad fill:#fde0dc,stroke:#c62828,color:#7f1d1d
    [*] --> Pending
    Pending --> Passed
    Pending --> Failed
    Passed:::good --> [*]
    Failed --> [*]
    class Failed bad
    state Checks {
        Lint --> Unit
    }
    Pending --> Checks
    style Pending fill:#fff3c4,stroke:#b58900,stroke-width:3px,color:#5c4500
    style Checks fill:#e8eaf6,stroke:#3949ab,stroke-dasharray:5 3
`
)

// stateShots lists the scenes, in stable order.
func stateShots() []stateShot {
	return []stateShot{
		{"state-basic", "Start and end dots, labelled transitions, a self-transition and a state with three descriptions.", srcStateBasic, 260, 470},
		{"state-composite", "Two composite states with labels, left to right, and transitions between a composite's members and the states around it.", srcState, 820, 180},
		{"state-nested", "A composite inside a composite, each with its own start and end, and transitions to and from the outer one.", srcStateNested, 230, 770},
		{"state-regions", "A composite with two concurrency regions, a dashed divider between them.", srcStateRegions, 200, 730},
		{"state-fork-join", "A fork and a join drawn as bars across a top-down flow.", srcStateForkJoin, 330, 430},
		{"state-fork-join-lr", "The same bars stand upright across a left-to-right flow.", srcStateForkJoinLR, 380, 180},
		{"state-choice", "A choice as a small diamond with three labelled ways out.", srcStateChoice, 390, 420},
		{"state-notes", "Notes beside their state, on either side, joined by a dotted link.", srcStateNotes, 580, 330},
		{"state-styled", "classDef, class and style colours on states and a composite; unstyled parts keep the theme.", srcStateStyled, 380, 450},
	}
}

func init() {
	for _, s := range stateShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
