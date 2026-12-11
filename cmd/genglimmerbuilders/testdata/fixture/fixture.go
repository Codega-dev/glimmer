// Package fixture is the generator's test input: a glimmer file whose Build
// calls an unexported constructor with arguments, an exported uncatalogued
// constructor, a catalogued constructor and a non-widget helper.
package fixture

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
)

type Box struct{ *core.BaseWidget }

type Host struct{ *core.BaseWidget }

type RecHost struct {
	*core.BaseWidget
	Title string
}

func newBox(id string, gap int, tag string) *Box {
	return &Box{core.NewBaseWidget(id)}
}

// NewOpenBox has no catalog entry.
func NewOpenBox(id string) *Box { return &Box{core.NewBaseWidget(id)} }

// NewListed is registered in the catalog below.
func NewListed(id string) *Box { return &Box{core.NewBaseWidget(id)} }

func spacing() int { return 4 }

const defaultTag = "tag"

var catalogued = struct{ Constructor string }{Constructor: "NewListed"}

func NewHost(id string) *Host { return &Host{core.NewBaseWidget(id)} }

func NewRecHost(id string) *RecHost { return &RecHost{BaseWidget: core.NewBaseWidget(id)} }

var _ = layout.NewVerticalLayout
