package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// sequenceShot is one sequence scene: a Mermaid source drawn by view.Build.
type sequenceShot struct {
	Name, Desc, Source string
	W, H               int
}

// The sequence sources are invented, except srcSequenceWiki, which is the
// anonymised corpus diagram byte for byte (TestShotSources_MatchCorpus pins
// it). Together they cover each element the view draws.
const (
	// srcSequenceBasic: three participants, a request and its replies, a
	// message to self and a title.
	srcSequenceBasic = `sequenceDiagram
    title Signing in
    participant Browser
    participant Server
    participant Store
    Browser->>Server: Sign in
    Server->>Store: Look up the account
    Store-->>Server: Account
    Server->>Server: Check the password
    Server-->>Browser: Session cookie
`
	// srcSequenceKinds: every participant symbol, with an alias on some.
	srcSequenceKinds = `sequenceDiagram
    participant P as Participant
    actor A as Actor
    participant B@{ "type": "boundary" } as Boundary
    participant C@{ "type": "control" } as Control
    participant E@{ "type": "entity" } as Entity
    participant D@{ "type": "database" } as Database
    participant L@{ "type": "collections" } as Collections
    participant Q@{ "type": "queue" } as Queue
    P->>A: one
    A->>B: two
    B->>C: three
    C->>E: four
    E->>D: five
    D->>L: six
    L->>Q: seven
`
	// srcSequenceArrows: every line and head, solid and dotted, both ends, a
	// central connection, and a message to self with each of two heads.
	srcSequenceArrows = `sequenceDiagram
    participant A
    participant B
    A->B: open line
    A-->B: dotted open line
    A->>B: arrow
    A-->>B: dotted arrow
    A-xB: cross
    A--xB: dotted cross
    A-)B: async
    A--)B: dotted async
    A-|\B: solid top half
    A-|/B: solid bottom half
    A-\\B: stick top half
    A-//B: stick bottom half
    A/|-B: reverse solid top half
    A<<->>B: both ends
    A<<-->>B: dotted both ends
    A->>()B: central connection
    A->>A: to self
    B-xB: cross to self
`
	// srcSequenceActivations: bars opened by + and activate, nested bars on
	// one lifeline, and one nothing closes.
	srcSequenceActivations = `sequenceDiagram
    participant U as User
    participant S as Service
    participant W as Worker
    U->>+S: Request
    S->>+W: Start job
    W->>+W: Retry
    W-->>-W: Retried
    W-->>-S: Done
    S->>S: Tidy up
    activate S
    S-->>-U: Reply
    U->>W: Ping
    activate W
`
	// srcSequenceFragments: loop, alt with branches, opt, par and critical,
	// nested, over a rect fill.
	srcSequenceFragments = `sequenceDiagram
    participant C as Client
    participant S as Server
    participant D as Database
    loop Every minute
        C->>S: Poll
        alt Has news
            S->>D: Read
            D-->>S: Rows
            opt Large reply
                S-->>C: Compressed
            end
        else Nothing new
            S-->>C: Empty
        else Server busy
            S-->>C: Try later
        end
    end
    par Left
        C->>S: A
    and Right
        C->>D: B
    end
    critical Connect
        C->>D: Open
    option Timeout
        C->>C: Give up
    end
    break Stop
        C->>S: Cancel
    end
`
	// srcSequenceNotes: a note on each side, over one and over two, one that
	// wraps and one with line breaks, and one over a message to self.
	srcSequenceNotes = `sequenceDiagram
    participant A as Alice
    participant B as Bob
    participant C as Carol
    Note left of A: Left of Alice
    Note right of C: Right of Carol
    A->>B: Hello
    Note over B: Over Bob
    Note over A,C: Over Alice and Carol, spanning Bob
    B->>B: Think
    Note right of B: A note beside a message to self
    B->>C: Reply
    Note over C: Two lines<br/>in one note
    Note over A,B: wrap: A long note that wraps within the room it has between two neighbouring participants
`
	// srcSequenceBoxes: boxes with colours (one translucent) and a title,
	// and rect fills around messages, with the theme's ink on each.
	srcSequenceBoxes = `sequenceDiagram
    box Aqua Frontend
        participant W as Web
        participant M as Mobile
    end
    box rgba(200, 120, 255, 0.25) Backend
        participant A as Api
        participant Q as Queue
    end
    participant X as Third party
    rect rgb(191, 223, 255)
        W->>A: Request
        A->>Q: Enqueue
    end
    rect rgba(255, 180, 60, 0.3)
        M->>A: Request
        rect rgba(0, 160, 0, 0.25)
            A-->>M: Reply
        end
        A->>X: Notify
    end
    Q-->>A: Done
`
	// srcSequenceCreateDestroy: a participant made by a message, one ended by
	// one, one that is created and destroyed, and a message to self that
	// creates.
	srcSequenceCreateDestroy = `sequenceDiagram
    participant A as Alice
    participant B as Bob
    A->>B: Hello
    create participant C as Carol
    B->>C: Join
    create actor D as Dave
    C->>D: Invite
    D-->>C: Thanks
    destroy C
    B-xC: Remove
    destroy B
    A-xB: Goodbye
`
	// srcSequenceAutonumber: numbering from 1, switched off, restarted at 10
	// in steps of 5, and a bidirectional and a reverse arrow with a badge.
	srcSequenceAutonumber = `sequenceDiagram
    autonumber
    participant A
    participant B
    participant C
    A->>B: One
    B->>C: Two
    C-->>A: Three
    autonumber off
    A->>B: Not numbered
    autonumber 10 5
    B->>C: Ten
    C<<->>A: Fifteen
    A/|-B: Twenty
    C->>C: Twenty five
`
	// srcSequenceConfig: the settings of Mermaid's config, in front matter:
	// no mirrored heads, numbers on every message, and one unused
	// participant left out.
	srcSequenceConfig = `---
config:
  sequence:
    mirrorActors: false
    showSequenceNumbers: true
    hideUnusedParticipants: true
    wrap: true
---
sequenceDiagram
    participant A as Alice
    participant B as Bob
    participant U as Unused
    A->>B: A message long enough to need more than the room between two participants, so it wraps
    B-->>A: Short
`
	// srcSequenceLinks: participants with one link and with several.
	srcSequenceLinks = `sequenceDiagram
    participant A as Docs
    participant B as Source
    link A: Handbook @ https://example.com/handbook
    links B: {"Repository": "https://example.com/repo", "Issues": "https://example.com/issues"}
    A->>B: Reads
`
	// srcSequenceWiki: the corpus diagram, copied byte for byte from
	// diagram/mermaid/testdata/corpus/wiki/wiki-32.mmd.
	srcSequenceWiki = `sequenceDiagram
actor PM 
actor UX
actor PO 
actor Har
actor QA

loop
    PM->QA: Ravudovupugof rar lamenug sizadov/wusedu je Jujakesi Milefinotu gupe
    Note over PM: Dise dadunav
    Note over PM: Jifepet zo Tozopuru Nuw
    Note over PM: Jifepet vuhedegak<br>pitefed wutohuhizova
    Note over PM: Bubanome Gatok
    Note over UX: Bubanome kalofefe nuw
    Note over UX: Nifeguv jujakesi<br>mudam/filabiwum
    Note over PO: Hosubuhef ratajudil
    Note over PO: Lamenug rijikutujap
    Note over Har: Dikimumag Jifepet<br>pidi vuripi milefinotu
    Note over QA: Ridivu jiwikem
end

Note over PO: Fimuwod fubu
Note over PO: Pumufeniwi fubu jemofu
Note over PM,QA: PO zuluhokuh Lamenug Wijepun Biwobit

loop
    PO->PM: Risijodumeti
    Note over UX: Fimuwod kususoli
    Note over PM: Vepuroles nuw rarod
end

loop
    PM->QA: Jemofu
    Note over UX: Fimuwod zotemos
    Note over PO: Rofonu rahufanelabi
    Note over Har: Puvafi Dadunav siji Noket
end

Note over PO: Javu Jemofu Pewara
Note over PO: Negafufegem fubu

loop
    PM->QA: Rikanafizad
    Note over Har: Rofonu pafu
    Note over UX: Rifewob zotemos
    Note over PO: Rifewob rahufanelabi
    Note over QA: Rofonu Foli<br>sobu rarod
    Note over PM,QA: Nahitof zofa
end

Note over PO: Kebogeratek zo Fese
Note over Har,QA: Buzudomu lamenug
Note over QA: Hupi zo Lub Buzudomu gupe
`
)

// sequenceShots lists the scenes, in stable order.
func sequenceShots() []sequenceShot {
	return []sequenceShot{
		{"sequence-basic", "A title, three participants, replies drawn dotted, a message to self.", srcSequenceBasic, 480, 400},
		{"sequence-kinds", "Every participant symbol: participant, actor, boundary, control, entity, database, collections and queue.", srcSequenceKinds, 820, 480},
		{"sequence-arrows", "Every line and head, solid and dotted, both ends, a central connection and messages to self.", srcSequenceArrows, 380, 900},
		{"sequence-activations", "Activation bars from + and activate, nested on one lifeline, and one nothing closes.", srcSequenceActivations, 440, 520},
		{"sequence-fragments", "loop, alt with two else branches, opt, par, critical and break, nested, with dashed dividers.", srcSequenceFragments, 460, 1010},
		{"sequence-notes", "Notes left of, right of and over one and two participants, wrapping, line breaks and one beside a message to self.", srcSequenceNotes, 680, 660},
		{"sequence-boxes", "Boxes with a colour, a translucent colour and a title, and rect fills; the text on a fill takes the ink that reads on it.", srcSequenceBoxes, 640, 500},
		{"sequence-create-destroy", "A participant made by a message, one ended by a message with a cross, and no footer under a destroyed one.", srcSequenceCreateDestroy, 480, 480},
		{"sequence-autonumber", "Numbers from 1, off, and restarted at 10 in steps of 5, with a badge at the start of each line.", srcSequenceAutonumber, 440, 500},
		{"sequence-config", "Settings from front matter: no mirrored heads, numbers on every message, an unused participant left out, and wrapping.", srcSequenceConfig, 400, 220},
		{"sequence-scaled", "The kinds diagram given less width than it needs: it scales down to fit, text and lines together, never below half.", srcSequenceKinds, 480, 340},
		{"sequence-links", "Participants with links: one link follows on a click, several open a menu.", srcSequenceLinks, 360, 180},
		{"sequence-wiki", "A diagram of the anonymised wiki corpus: notes inside a loop over five actors.", srcSequenceWiki, 700, 1940},
	}
}

func init() {
	for _, s := range sequenceShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
