package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// classShot is one class diagram scene: a Mermaid source drawn by view.Build.
type classShot struct {
	Name, Desc, Source string
	W, H               int
}

// The class sources are invented, except srcClassWiki. Together they cover each
// element the view draws.
const (
	// srcClassBasic: three classes, inheritance and a labelled association
	// with cardinalities.
	srcClassBasic = `classDiagram
    Animal <|-- Duck
    Animal <|-- Fish
    Animal "1" --> "*" Meal : eats
    class Animal {
        +String name
        +eat() void
    }
    class Duck {
        +swim()
    }
    class Fish
    class Meal
`
	// srcClassMembers: every classifier a member can have, generics, several
	// annotations, a class with nothing in it, and members with no visibility.
	srcClassMembers = `classDiagram
    class Account {
        <<abstract>>
        #String owner
        -int count$
        +balance() Money*
        +describe() String
        +total()$ int
    }
    class Repository~T~ {
        <<interface>>
        <<service>>
        +find(id) T
        +all() List~T~
        +cache Map~String, T~
    }
    class Ledger {
        int entries
        post(amount)
        ~audit() bool
    }
    class Marker
    Account <|-- Ledger
    Repository <|.. Ledger
    Ledger ..> Marker
`
	// srcClassRelations: every relation kind, solid and dashed, one after the
	// other, each named on its line.
	srcClassRelations = `classDiagram
    A <|-- B : inheritance
    B *-- C : composition
    C o-- D : aggregation
    D "1" --> "0..*" E : association
    E -- F : link
    F ..> G : dependency
    G ..|> H : realization
    H .. I : dashed link
    I <|--|> J : two way
`
	// srcClassRelationsMore: a relation from a class to itself, two lines
	// between one pair, one with cardinalities at both ends, and a lollipop.
	srcClassRelationsMore = `classDiagram
    Worker --> Worker : retries
    Worker --> Queue : takes
    Worker ..> Queue : watches
    Queue "1" o-- "0..*" Job : holds
    Provider ()-- Queue : serves
`
	// srcClassNamespaces: namespaces, nested, with a relation across them, and
	// a namespace named like a class.
	srcClassNamespaces = `classDiagram
    namespace Shop {
        class Order
        class Line
    }
    namespace Shop.Billing {
        class Invoice
        class Payment
    }
    namespace Core {
        class Core
    }
    Order *-- Line
    Order --> Invoice
    Invoice o-- Payment
    Payment ..> Core
`
	// srcClassNotes: a free note, one attached to a class, and one in a
	// namespace.
	srcClassNotes = `classDiagram
    note "Read before changing"
    class Order {
        +total() Money
    }
    note for Order "Totals include tax.\nRounded per line."
    namespace Shop {
        class Cart
        class Line
        note for Cart "Emptied on checkout"
    }
    Cart *-- Line
`
	// srcClassStyled: classDef, class, :::, style, a link and a tooltip, a
	// callback, and the theme where nothing is set.
	srcClassStyled = `classDiagram
    classDef good fill:#d4f4dd,stroke:#2e7d32,color:#1b5e20
    classDef risk fill:#fde0dc,stroke:#c62828,color:#7f1d1d,stroke-width:3px
    class Passed:::good {
        +int count
    }
    class Failed
    class Pending {
        +check() bool
    }
    class Docs {
        +open()
    }
    class Plain
    class Failed:::risk
    style Pending fill:#fff3c4,stroke:#b58900,stroke-width:3px,color:#5c4500
    Pending --> Passed
    Pending --> Failed
    Docs --> Plain
    link Docs "#guide" "Open the guide"
    callback Plain "onPlain" "Does nothing here"
`
	// srcClassWiki: a diagram of the anonymised wiki corpus (wiki-26.mmd), byte
	// for byte; TestClassShotSources_MatchCorpus pins it.
	srcClassWiki = `classDiagram
    direction LR
    class Vopowiritonowe
    class Gemepebak
    class Henabiwahohoni
    class Minodesabokabu
    class Soviwiriheve

    Gemepebak ..> Vopowiritonowe
    Henabiwahohoni ..> Vopowiritonowe
    Minodesabokabu ..> Vopowiritonowe

    class Kuloresos
    Kuloresos --> Henabiwahohoni
    Kuloresos --> Minodesabokabu
    Kuloresos --> Soviwiriheve

    Gemepebak --> Henabiwahohoni
    Gemepebak --> Minodesabokabu
    Gemepebak --> Soviwiriheve
`
)

// classShots lists the scenes, in stable order.
func classShots() []classShot {
	return []classShot{
		{"class-basic", "Classes with members, inheritance and a labelled association with cardinalities.", srcClassBasic, 520, 460},
		{"class-members", "Abstract members in italics, static ones underlined, generics, annotations as stereotype lines, members with no visibility and a class with nothing in it.", srcClassMembers, 760, 660},
		{"class-relations", "Every relation kind, solid and dashed, and a two-way line, each named on its line.", srcClassRelations, 420, 1500},
		{"class-relations-more", "A relation from a class to itself, two lines between one pair, cardinalities at both ends and a lollipop interface.", srcClassRelationsMore, 820, 480},
		{"class-namespaces", "Namespaces as packages, one inside another, a namespace named like a class, and relations across them.", srcClassNamespaces, 760, 760},
		{"class-notes", "A free note, a note attached to a class by a dashed line and a note inside a namespace.", srcClassNotes, 640, 760},
		{"class-styled", "classDef, class and style colours, a link with a tooltip and a callback; unstyled parts keep the theme.", srcClassStyled, 700, 600},
		{"class-wiki", "A class diagram of the anonymised wiki corpus, left to right.", srcClassWiki, 820, 460},
	}
}

func init() {
	for _, s := range classShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
