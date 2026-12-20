package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// c4Shot is one C4 scene: a Mermaid source drawn by view.Build.
type c4Shot struct {
	Name, Desc, Source string
	W, H               int
}

// The C4 sources are invented, in the shapes the C4 model names. Together they
// cover each element the view draws.
const (
	srcC4Context = `C4Context
    UpdateLayoutConfig($c4ShapeInRow="3")
    title System context of the Library
    Person(reader, "Reader", "Borrows and returns books")
    Person_Ext(guest, "Guest", "Browses the catalogue")
    Enterprise_Boundary(lib, "City Library") {
        System(catalogue, "Catalogue", "Lists every book and who holds it")
        SystemDb(loans, "Loan records", "Keeps the history of loans")
        System_Boundary(back, "Back office") {
            System(stock, "Stock control", "Orders and shelves books")
            SystemQueue(orders, "Order queue", "Waits for the supplier")
        }
    }
    System_Ext(publisher, "Publisher", "Supplies books")
    Rel(reader, catalogue, "Searches")
    Rel(guest, catalogue, "Browses")
    Rel(catalogue, loans, "Reads and writes")
    Rel(stock, orders, "Queues orders")
    Rel(orders, publisher, "Sends orders to")
    BiRel(catalogue, stock, "Shares stock levels")
`
	srcC4Container = `C4Container
    title Containers of the Catalogue
    Person(reader, "Reader")
    System_Ext(mail, "Mail system", "Sends reminders")
    Container_Boundary(cat, "Catalogue") {
        Container(web, "Web application", "Go, HTML", "Shows the catalogue to readers")
        Container(api, "API", "Go, JSON over HTTPS", "Answers searches and records loans")
        ContainerDb(db, "Database", "PostgreSQL", "Stores books, members and loans")
        ContainerQueue(jobs, "Reminder jobs", "AMQP", "Due-date reminders waiting to go out")
    }
    Rel(reader, web, "Uses", "HTTPS")
    Rel(web, api, "Calls", "JSON/HTTPS")
    Rel(api, db, "Reads and writes", "SQL")
    Rel(api, jobs, "Queues reminders")
    Rel(jobs, mail, "Sends mail", "SMTP")
`
	srcC4Component = `C4Component
    title Components of the API
    Container(web, "Web application", "Go", "Calls the API")
    ContainerDb(db, "Database", "PostgreSQL")
    Container_Boundary(api, "API") {
        Component(search, "Search controller", "Go handler", "Answers catalogue searches")
        Component(loans, "Loan controller", "Go handler", "Records loans and returns")
        ComponentDb(repo, "Repository", "Go package", "Reads and writes the database")
        Component_Ext(auth, "Sign-in library", "Third party", "Checks who is calling")
    }
    Rel(web, search, "Searches", "JSON/HTTPS")
    Rel(web, loans, "Borrows", "JSON/HTTPS")
    Rel(search, repo, "Uses")
    Rel(loans, repo, "Uses")
    Rel(loans, auth, "Asks")
    Rel(repo, db, "Reads and writes", "SQL")
`
	srcC4Dynamic = `C4Dynamic
    title Borrowing a book
    Person(reader, "Reader")
    Container(web, "Web application", "Go")
    Container(api, "API", "Go")
    ContainerDb(db, "Database", "PostgreSQL")
    RelIndex(1, reader, web, "Asks to borrow", "HTTPS")
    RelIndex(2, web, api, "Sends the request", "JSON")
    RelIndex(3, api, db, "Records the loan", "SQL")
    RelIndex(4, api, web, "Confirms")
`
	srcC4Deployment = `C4Deployment
    title Deployment of the Catalogue
    Deployment_Node(dc, "City data centre", "Linux", "Two racks in the basement") {
        Node(app, "Application server", "Debian 12", "Runs the web and API containers") {
            Container(web, "Web application", "Go")
            Container(api, "API", "Go")
        }
        Node(dbs, "Database server", "Debian 12") {
            ContainerDb(db, "Database", "PostgreSQL")
        }
    }
    Node_L(cdn, "Content network", "Edge") {
        Container(cache, "Page cache", "Varnish")
    }
    Rel(cache, web, "Fetches pages", "HTTP")
    Rel(web, api, "Calls", "JSON")
    Rel(api, db, "Reads and writes", "SQL")
`
	srcC4Styled = `C4Context
    UpdateLayoutConfig($c4ShapeInRow="3")
    title Styles as written
    Person(a, "Librarian", "Styled with all three colours")
    System(b, "Catalogue", "Styled fill only")
    System_Ext(c, "Publisher", "External, unstyled")
    SystemDb(d, "Records", "Unstyled, with a link", $link="#records")
    Boundary(x, "Premises", "building") {
        System(e, "Stock control")
    }
    Rel(a, b, "Uses")
    Rel(b, c, "Orders from")
    Rel(b, d, "Stores in")
    Rel(a, e, "Checks")
    UpdateElementStyle(a, $bgColor="#7b3f00", $fontColor="#ffffff", $borderColor="#ffb300")
    UpdateElementStyle(b, $bgColor="#1b5e20")
    UpdateElementStyle(x, $borderColor="#d81b60")
    UpdateRelStyle(a, b, $textColor="#d81b60", $lineColor="#d81b60")
    UpdateRelStyle(b, c, $lineColor="#1b5e20")
`
	srcC4Narrow = `C4Context
    UpdateLayoutConfig($c4ShapeInRow="2")
    Person(a, "Reader", "Borrows books")
    System(b, "Catalogue", "Lists the books")
    SystemDb(c, "Records", "Keeps loans")
    System_Ext(d, "Publisher", "Supplies books")
    Rel(a, b, "Searches")
    Rel(b, c, "Reads and writes")
    Rel(b, d, "Orders from")
`
)

// c4Shots lists the scenes, in stable order.
func c4Shots() []c4Shot {
	return []c4Shot{
		{"c4-context", "A context diagram: persons, systems, a database, a queue, an external person and system, nested boundaries and every arrow kind.", srcC4Context, 820, 684},
		{"c4-container", "A container diagram: technology in brackets on cards and lines, a database, a queue, and a boundary.", srcC4Container, 1404, 420},
		{"c4-component", "A component diagram with a database component and an external one.", srcC4Component, 1140, 444},
		{"c4-dynamic", "A dynamic diagram: relations numbered in the order they are written.", srcC4Dynamic, 1450, 162},
		{"c4-deployment", "A deployment diagram: nested deployment nodes with their technology under the title.", srcC4Deployment, 1312, 342},
		{"c4-styled", "UpdateElementStyle and UpdateRelStyle colours drawn as written, beside unstyled elements in the theme's tones, and a linked element.", srcC4Styled, 942, 598},
		{"c4-narrow", "Two elements to a row (UpdateLayoutConfig) in a narrow room: the diagram is scaled to fit.", srcC4Narrow, 360, 218},
	}
}

func init() {
	for _, s := range c4Shots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
