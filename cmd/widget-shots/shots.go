package main

// Blank imports: each shot package registers its scenes with scenes
// from its own init, so linking it is what puts its scenes in scenes.All().
import (
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/badgelayershots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/cardshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/chartshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/conditionshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/containershots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/noticeshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/propertygridshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/ruleeditorshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/spacershots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/typeshots"
)
