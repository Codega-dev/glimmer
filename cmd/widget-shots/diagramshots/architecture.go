package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/scenes"
)

// architectureShot is one architecture scene: a Mermaid source drawn by view.Build.
type architectureShot struct {
	Name, Desc, Source string
	W, H               int
}

// The architecture sources are invented. Between them they cover each element the
// view draws.
const (
	// srcArchBasic: a group of four services and one outside it.
	srcArchBasic = `architecture-beta
    title Web shop
    group shop(cloud)[Shop]
    service web(server)[Web server] in shop
    service orders(database)[Orders] in shop
    service images(disk)[Product images] in shop
    service backup(disk)[Backup] in shop
    service visitor(internet)[Visitor]
    visitor:R --> L:web
    web:R --> L:orders
    web:B -- T:images
    orders:B --> T:backup
`
	// srcArchGroups: groups in groups, edges across their borders, and edges that
	// end at the border of a group.
	srcArchGroups = `architecture-beta
    group office(internet)[Head office]
    service desk(server)[Workstation] in office
    service printer(server)[Printer] in office
    group region(cloud)[Region]
    group public(cloud)[Public network] in region
    group private(cloud)[Private network] in region
    service balancer(server)[Load balancer] in public
    service app(server)[Application] in private
    service db(database)[Customers] in private
    service files(disk)[Attachments] in private
    group archive(disk)[Archive]
    service tapes(disk)[Tapes] in archive
    desk:B -- T:printer
    desk:R --> L:balancer
    balancer:B --> T:app
    app:R --> L:db
    db:B -- T:files
    db{group}:R -[nightly]-> L:tapes{group}
`
	// srcArchJunctions: a line of junctions that services hang from, and one where
	// four lines meet.
	srcArchJunctions = `architecture-beta
    service internet(internet)[Internet]
    service router(server)[Router]
    junction first
    junction second
    junction third
    service mail(server)[Mail]
    service web(server)[Web]
    service dns(server)[Name server]
    service files(disk)[File store]
    service logs(database)[Logs]
    internet:R -- L:router
    router:R -- L:first
    first:R -- L:second
    second:R -- L:third
    mail:B -- T:first
    files:T -- B:first
    web:B --> T:second
    dns:B -- T:third
    third:B --> T:logs
`
	// srcArchIcons: the five built-in icons, a name of an icon pack, a text in
	// place of an icon, and a service with neither.
	srcArchIcons = `architecture-beta
    service cloud(cloud)[Cloud]
    service database(database)[Database]
    service disk(disk)[Disk]
    service internet(internet)[Internet]
    service server(server)[Server]
    service queue(logos:aws-sqs)[Message queue]
    service model "Vision model v2" [Image recognition]
    service legacy[Legacy system]
`
	// srcArchEdges: each of the sixteen pairs of sides, plain, with a head at either
	// end or at both, and with titles.
	srcArchEdges = `architecture-beta
    service api(server)[API]
    service search(server)[Search]
    service cart(server)[Cart]
    service pay(server)[Payments]
    service stock(database)[Stock]
    api:T --> B:search
    api:R -[adds]-> L:cart
    api:B <--> T:pay
    api:L -- R:stock
    stock:T --> L:search
    search:R --> T:cart
    cart:B -[checkout]-> R:pay
    pay:L --> B:stock
    service scan(server)[Scanner]
    service sort(server)[Sorter]
    service ship(server)[Shipping]
    service bill(server)[Billing]
    scan:L <-- T:sort
    sort:B --> L:ship
    ship:R -[weighs]-> B:bill
    bill:T --> R:scan
    service main(database)[Primary]
    service copy(database)[Replica]
    main:R -[copies]-> R:copy
    main:L <--> L:copy
    service east(cloud)[East]
    service west(cloud)[West]
    east:T --> T:west
    east:B -[heartbeat]- B:west
`
	// srcArchAlign: services that edges alone would not line up, in rows and
	// columns by alignments.
	srcArchAlign = `architecture-beta
    service north(server)[North shop]
    service south(server)[South shop]
    service online(internet)[Online shop]
    service sales(database)[Sales]
    service report(server)[Reports]
    service export(disk)[Exports]
    service audit(disk)[Audit]
    north:B --> T:sales
    south:B --> T:sales
    online:B --> T:sales
    align row north south online
    align row report export audit
    align column north report
    align column south sales export
`
	// srcArchUnconnected: sets of services that nothing joins.
	srcArchUnconnected = `architecture-beta
    service gateway(internet)[Gateway]
    service api(server)[API]
    service store(database)[Store]
    gateway:R --> L:api
    api:B --> T:store
    service clock(server)[Time server]
    service mail(server)[Mail server]
    group spare(cloud)[Spare capacity]
    service one(server)[Node 1] in spare
    service two(server)[Node 2] in spare
    service three(server)[Node 3] in spare
    group empty(cloud)[Not used yet]
    service wiki(disk)[Wiki]
`
	// srcArchNarrow: a long chain in a narrow room: it scales down to fit, never below
	// half, and pans for the rest.
	srcArchNarrow = `architecture-beta
    group intake(cloud)[Intake]
    group lab(cloud)[Laboratory]
    service form(internet)[Order form] in intake
    service queue(server)[Queue] in intake
    service robot(server)[Robot] in lab
    service reader(server)[Plate reader] in lab
    service results(database)[Results] in lab
    service letter(disk)[Letters]
    form:R --> L:queue
    queue:R -[samples]-> L:robot
    robot:R --> L:reader
    reader:R -[values]-> L:results
    results:R --> L:letter
`
)

// architectureShots are the architecture scenes. Each canvas is the figure and the
// inset round it, 16 px in all, at zoom 1; only architecture-narrow is narrower than
// its figure. The figure's own width follows the text engine, so the groups canvas is
// one exact width per go-text/typesetting release (internal/typesetting): 654 at
// v0.3.0, where the figure is 638 wide, and 656 at v0.3.5, where it is 640.
func architectureShots() []architectureShot {
	return []architectureShot{
		{Name: "architecture-basic", Desc: "A shop of four services in a group and a visitor outside it, under the diagram's title.", Source: srcArchBasic, W: 368, H: 324},
		{Name: "architecture-groups", Desc: "Groups in groups, edges across their borders, and one from the border of a group to the border of another.", Source: srcArchGroups, W: typesetting.Pick(map[string]int{"v0.3.0": 654, "v0.3.5": 656}), H: 544},
		{Name: "architecture-junctions", Desc: "Junctions: services hang from a line that runs through three of them.", Source: srcArchJunctions, W: 524, H: 364},
		{Name: "architecture-icons", Desc: "The five built-in icons, the name of an icon pack in a quiet tile, a text in place of an icon, and a service with neither.", Source: srcArchIcons, W: 476, H: 256},
		{Name: "architecture-edges", Desc: "Edges between every pair of sides, opposite, next to each other and equal, with heads at one end, at both and at neither, and with titles.", Source: srcArchEdges, W: 684, H: 624},
		{Name: "architecture-align", Desc: "Rows and columns by alignments, across services that edges join and services none does.", Source: srcArchAlign, W: 324, H: 372},
		{Name: "architecture-unconnected", Desc: "Sets that nothing joins, side by side and on a second row, and a group with nothing in it.", Source: srcArchUnconnected, W: 622, H: 424},
		{Name: "architecture-narrow", Desc: "A chain of services given less width than it needs: it scales down to fit, never below half.", Source: srcArchNarrow, W: 356, H: 96},
	}
}

func init() {
	for _, s := range architectureShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
