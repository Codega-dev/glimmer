package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// erShot is one entity relationship scene: a Mermaid source drawn by
// view.Build.
type erShot struct {
	Name, Desc, Source string
	W, H               int
}

// The ER sources are invented. Together they cover each element the view
// draws.
const (
	// srcERBasic: two entities, one relationship, and an entity with no
	// attributes.
	srcERBasic = `erDiagram
    CUSTOMER ||--o{ ORDER : places
    ORDER ||--|{ LINE_ITEM : contains
    CUSTOMER {
        string name
        string email
    }
    ORDER {
        int number
        date placed
    }
    LINE_ITEM
`
	// srcERAttributes: every column an attribute can have, in one entity, and
	// an entity that uses only some of them.
	srcERAttributes = `erDiagram
    ACCOUNT ||--o{ SESSION : opens
    ACCOUNT {
        uuid id PK "Never reused"
        string email UK "Lower case, checked on sign-up"
        string name
        uuid team_id FK, UK
        date created
    }
    SESSION {
        uuid id PK
        uuid account_id FK
        string agent "The browser or app that opened it, as it reported itself to the server"
    }
`
	// srcERCardinalities: every cardinality at both ends of a relationship,
	// solid for identifying ones and dashed for the rest. Read each line from its upper entity down: the marker nearer an entity is that entity's side.
	srcERCardinalities = `erDiagram
    R ||--|| A : "1 : 1"
    R ||--o| B : "1 : 0..1"
    A |o--o{ C : "0..1 : 0..*"
    A }o--|{ D : "0..* : 1..*"
    B ||..o{ F : "1 : 0..*"
    B }|--|| E : "1..* : 1"
    F }o..o| G : "0..* : 0..1"
    D }|..|{ H : "1..* : 1..*"
    E u--|| I : "parent : 1"
`
	// srcERSelfParallel: a relationship from an entity to itself, two between
	// one pair, and one with no role.
	srcERSelfParallel = `erDiagram
    PERSON ||--o{ PERSON : manages
    PERSON ||--o{ TASK : owns
    PERSON }o--o{ TASK : reviews
    TASK ||--|| PERSON : created_by
    TASK ||--o{ NOTE : ""
    PERSON {
        string name
    }
    TASK {
        string title
        string state
    }
`
	// srcERSubgraphs: groups, one inside another, and a group with a direction
	// of its own.
	srcERSubgraphs = `erDiagram
    subgraph shop
        subgraph sales
            CUSTOMER ||--o{ ORDER : places
            ORDER ||--|{ LINE : contains
            subgraph billing
                direction LR
                INVOICE ||--|{ PAYMENT : settled_by
            end
            ORDER ||--|| INVOICE : bills
        end
        subgraph stock
            PRODUCT ||--o{ BATCH : "comes in"
        end
        LINE }o--|| PRODUCT : lists
    end
    CUSTOMER {
        string name PK
    }
    PRODUCT {
        string sku PK
        string title
    }
`
	// srcERStyled: classDef, class and style colours; the rest keeps the theme.
	srcERStyled = `erDiagram
    classDef key fill:#d4f4dd,stroke:#2e7d32,color:#1b5e20
    classDef risk fill:#fde0dc,stroke:#c62828,color:#7f1d1d
    POST["A **bold** post"]
    USER:::key ||--o{ POST : "*is read* as **Markdown**"
    POST ||--o{ COMMENT : receives
    USER ||--o{ COMMENT : leaves
    COMMENT ||--o| FLAG : raises
    class FLAG risk
    style POST fill:#fff3c4,stroke:#b58900,stroke-width:3px,color:#5c4500
    USER {
        uuid id PK
        string handle UK
    }
    POST {
        uuid id PK
        uuid author FK
        string title
    }
    COMMENT {
        uuid id PK
        string body
    }
    FLAG {
        string reason
    }
`
	// srcERSchema: a denser schema of eight entities.
	srcERSchema = `erDiagram
    CUSTOMER ||--o{ ORDER : places
    ORDER ||--|{ ORDER_LINE : contains
    ORDER ||--o| PAYMENT : "paid by"
    ORDER }o--|| ADDRESS : "ships to"
    PRODUCT ||--o{ ORDER_LINE : "appears in"
    CATEGORY ||--o{ PRODUCT : groups
    SUPPLIER ||--o{ PRODUCT : supplies
    CUSTOMER {
        uuid id PK
        string name
        string email UK
    }
    ADDRESS {
        uuid id PK
        string city
        string postcode
    }
    ORDER {
        uuid id PK
        uuid customer_id FK
        uuid address_id FK
        date placed
    }
    ORDER_LINE {
        uuid order_id FK
        uuid product_id FK
        int quantity
    }
    PAYMENT {
        uuid id PK
        uuid order_id FK
        decimal amount
        string method
    }
    PRODUCT {
        uuid id PK
        uuid category_id FK
        uuid supplier_id FK
        string title
        decimal price
    }
    CATEGORY {
        uuid id PK
        string name
    }
    SUPPLIER {
        uuid id PK
        string name
        string country
    }
`
)

// erShots lists the scenes, in stable order.
func erShots() []erShot {
	return []erShot{
		{"er-basic", "Entities as cards, relationships with crow's feet, a role on each line, and an entity with no attributes.", srcERBasic, 560, 560},
		{"er-attributes", "Every attribute column: type, name, keys and comment, aligned, a long comment wrapped.", srcERAttributes, 560, 560},
		{"er-cardinalities", "Every cardinality at both ends, solid for identifying and dashed for non-identifying, and the parent cardinality, which Mermaid draws as a bare line end.", srcERCardinalities, 900, 640},
		{"er-self-parallel", "A relationship from an entity to itself, several between one pair, and one with an empty role.", srcERSelfParallel, 640, 760},
		{"er-subgraphs", "Subgraphs as nested groups, one with a direction of its own, and a relationship between groups.", srcERSubgraphs, 820, 1000},
		{"er-styled", "classDef, class and style colours, and Markdown in an entity name and a role; unstyled parts keep the theme.", srcERStyled, 700, 820},
		{"er-schema", "A denser schema of eight entities.", srcERSchema, 900, 900},
	}
}

func init() {
	for _, s := range erShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
