package view

import (
	"math"
	"sync/atomic"

	"github.com/ricochet2200/glimmer/render"
)

// routePrices are the flat prices of a route (a bend, a crossing, a border, a
// line on another) at the current UI scale. They are written in units of line
// length at scale 1, and a length grows with the scale, so a price that stayed
// where it was would be worth less beside it: a diagram at scale 3 would take
// more bends to save length than the same diagram at scale 1.
type routePrices struct {
	bend, cross, home, foreign, out, onTop, away int
	lost, shared, label, crooked, aside          int
}

// priceTable is the prices last worked out and the scale they are for.
var priceTable atomic.Pointer[struct {
	scale float64
	p     routePrices
}]

// prices are the route prices at the current UI scale.
//
// **Ensures:** the constants of route_tracks.go, route_order.go and
// route_tighten.go exactly at scale 1; safe to call from any goroutine.
func prices() *routePrices {
	u := render.UIScale()
	if e := priceTable.Load(); e != nil && e.scale == u {
		return &e.p
	}
	at := func(v int) int { return int(math.Round(float64(v) * u)) }
	e := &struct {
		scale float64
		p     routePrices
	}{scale: u, p: routePrices{
		bend: at(bendCost), cross: at(crossCost), home: at(homeCost), foreign: at(foreignCost),
		out: at(outCost), onTop: at(onTopCost), away: at(awayCost),
		lost: at(lostCost), shared: at(sharedCost), label: at(labelCost), crooked: at(crookedCost), aside: at(asideCost),
	}}
	priceTable.Store(e)
	return &e.p
}
